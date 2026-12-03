package ui

import (
	"cmp"
	"image/color"
	"math/rand/v2"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// Tiles are small dioramas: a top face of ground (grass, fields, moss) with
// standing objects on it, and visible soil or granite sides below. Each tile
// is rendered once into an offscreen image and then reused every frame.

const (
	tileSquash    = 0.75 // vertical squash of the top face (three-quarter view)
	tileDepth     = 0.17 // side height, in hex radii
	tileHeadroom  = 0.95 // room above the top face for trees and roofs, in hex radii
	tileImagePadd = 10
)

// tileArt is a rendered tile and where its top-face center lies in the image.
type tileArt struct {
	img    *ebiten.Image
	cx, cy float64
}

type tileKey struct {
	t    core.TileType
	seed uint64
}

type tileRenderer struct {
	r     float64
	cache map[tileKey]*tileArt
}

func newTileRenderer(r float64) *tileRenderer {
	return &tileRenderer{r: r, cache: map[tileKey]*tileArt{}}
}

// seedFor gives each board position its own stable variation.
func seedFor(h core.Hex) uint64 {
	return uint64(int64(h.Q))*0x9E3779B97F4A7C15 ^ uint64(int64(h.R))*0xC2B2AE3D27D4EB4F
}

// draw draws the tile of type t at h with its top-face center at (cx, cy).
func (tr *tileRenderer) draw(dst *ebiten.Image, t core.TileType, h core.Hex, cx, cy float64) {
	art := tr.get(t, seedFor(h))
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(cx-art.cx, cy-art.cy)
	dst.DrawImage(art.img, op)
}

func (tr *tileRenderer) get(t core.TileType, seed uint64) *tileArt {
	k := tileKey{t, seed}
	if a, ok := tr.cache[k]; ok {
		return a
	}
	a := tr.render(t, seed)
	tr.cache[k] = a
	return a
}

// tileStyle describes how to paint one tile type.
type tileStyle struct {
	sides   [3]color.Color // left-facing, front-facing, right-facing side colors
	ground  func(p pen, rng *rand.Rand)
	objects func(p pen, rng *rand.Rand) []prop
}

func styleFor(t core.TileType) tileStyle {
	soil := [3]color.Color{soilLight, soilMid, soilDark}
	switch t {
	case core.Forest:
		return tileStyle{soil, forestGround, forestObjects}
	case core.Grain:
		return tileStyle{soil, grainGround, grainObjects}
	case core.Mountain:
		return tileStyle{[3]color.Color{graniteLight, graniteMid, graniteDark}, highlandGround, highlandObjects}
	case core.City:
		return tileStyle{soil, villageGround, villageObjects}
	}
	return tileStyle{soil, func(p pen, _ *rand.Rand) { p.rect(-1.2, -1.2, 2.4, 2.4, meadow) }, nil}
}

func (tr *tileRenderer) render(t core.TileType, seed uint64) *tileArt {
	r := tr.r
	sy := tileSquash
	depth := tileDepth * r
	w := int(2*r) + 2*tileImagePadd
	h := int(tileHeadroom*r+2*r*sy+depth) + 2*tileImagePadd
	cx := float64(w) / 2
	cy := float64(tileImagePadd) + tileHeadroom*r + r*sy

	style := styleFor(t)
	img := ebiten.NewImage(w, h)

	// Soft shadow on the water, then the sides.
	drawShadow(img, cx, cy, r, sy, depth)
	drawSides(img, cx, cy, r, sy, depth, style.sides)

	// Ground, clipped to the top face: paint it on its own image, then keep
	// only what falls inside the hex.
	ground := ebiten.NewImage(w, h)
	style.ground(pen{dst: ground, ox: cx, oy: cy, u: r, sy: sy}, rand.New(rand.NewPCG(seed, 1)))
	top := ebiten.NewImage(w, h)
	fillPath(top, hexTopPath(cx, cy, r, sy), color.White)
	top.DrawImage(ground, &ebiten.DrawImageOptions{Blend: ebiten.BlendSourceIn})
	img.DrawImage(top, nil)
	ground.Deallocate()
	top.Deallocate()

	// Rim: a dark outline, with a light edge along the sunny upper-left sides.
	strokePath(img, hexTopPath(cx, cy, r, sy), 2, rimDark)
	for _, i := range []int{3, 4, 5} {
		ax, ay := corner(cx, cy, r-1.5, sy, i)
		bx, by := corner(cx, cy, r-1.5, sy, (i+1)%6)
		pen{dst: img, u: 1, sy: 1}.line(ax, ay, bx, by, 1.5, rimLight)
	}

	// Standing objects, back to front.
	if style.objects != nil {
		props := style.objects(pen{dst: img, ox: cx, oy: cy, u: r, sy: sy}, rand.New(rand.NewPCG(seed, 2)))
		slices.SortStableFunc(props, func(a, b prop) int { return cmp.Compare(a.y, b.y) })
		for _, pr := range props {
			pr.draw()
		}
	}
	return &tileArt{img: img, cx: cx, cy: cy}
}

// prop is a standing object, drawn in order of its ground y (back to front).
type prop struct {
	y    float64
	draw func()
}

func drawShadow(dst *ebiten.Image, cx, cy, r, sy, depth float64) {
	fillPath(dst, hexTopPath(cx+4, cy+depth+5, r, sy), tileShade)
}

// drawSides draws the visible side faces below the top face's four lower
// edges, with a darker band at the top (turf) and a soil stratum line.
func drawSides(dst *ebiten.Image, cx, cy, r, sy, depth float64, sides [3]color.Color) {
	p := pen{dst: dst, u: 1, sy: 1}
	faces := []struct {
		from int
		clr  color.Color
	}{
		{0, sides[2]}, // right edge (vertical)
		{1, sides[1]}, // lower right
		{2, sides[0]}, // lower left
		{3, sides[0]}, // left edge (vertical)
	}
	for _, f := range faces {
		ax, ay := corner(cx, cy, r, sy, f.from)
		bx, by := corner(cx, cy, r, sy, f.from+1)
		p.poly(f.clr, ax, ay, bx, by, bx, by+depth, ax, ay+depth)
		p.poly(soilStratum, ax, ay+depth*0.55, bx, by+depth*0.55, bx, by+depth*0.62, ax, ay+depth*0.62)
		p.poly(rimDark, ax, ay, bx, by, bx, by+depth*0.18, ax, ay+depth*0.18)
	}
}

// scatter returns up to n random points inside the hex of radius maxR
// (unsquashed tile units).
func scatter(rng *rand.Rand, n int, maxR float64) [][2]float64 {
	out := make([][2]float64, 0, n)
	for len(out) < n {
		x, y := rng.Float64()*2-1, rng.Float64()*2-1
		if insideHex(x, y, maxR) {
			out = append(out, [2]float64{x, y})
		}
	}
	return out
}

// jitterGrid returns roughly evenly spaced points inside the hex of radius
// maxR, each nudged randomly, for natural-looking groves and clusters.
func jitterGrid(rng *rand.Rand, step, jitter, maxR float64) [][2]float64 {
	var out [][2]float64
	row := 0
	for y := -1.0; y <= 1.0; y += step * 0.85 {
		off := 0.0
		if row%2 == 1 {
			off = step / 2
		}
		row++
		for x := -1.0 + off; x <= 1.0; x += step {
			px := x + (rng.Float64()*2-1)*jitter
			py := y + (rng.Float64()*2-1)*jitter
			if insideHex(px, py, maxR) {
				out = append(out, [2]float64{px, py})
			}
		}
	}
	return out
}

// meadowGround paints a grassy surface with soft patches and grass tufts.
func meadowGround(p pen, rng *rand.Rand, base color.Color, light, dark color.Color, tufts int) {
	p.rect(-1.2, -1.2, 2.4, 2.4, base)
	for _, pt := range scatter(rng, 18, 1.1) {
		c := light
		if rng.IntN(2) == 0 {
			c = dark
		}
		p.ellipse(pt[0], pt[1], 0.08+rng.Float64()*0.14, 0.06+rng.Float64()*0.1, c)
	}
	for _, pt := range scatter(rng, tufts, 0.95) {
		grassTuft(p.at(pt[0], pt[1]).scaled(0.6), grassBlade)
	}
}

func grassTuft(p pen, clr color.Color) {
	p.line(0, 0, -0.03, -0.05, 0.008, clr)
	p.line(0, 0, 0, -0.06, 0.008, clr)
	p.line(0, 0, 0.03, -0.045, 0.008, clr)
}
