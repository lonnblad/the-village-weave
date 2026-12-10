package ui

import (
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// The map view: zoomed out past mapBelow, a tile is drawn plainly, from a
// few shapes instead of its full detail, like a map of the land. It keeps
// the tile's sides and colours, so the land reads the same:
//
//	forest    a few spruces, each a triangle
//	field     bands of ripe and green crop
//	mountain  one grey peak, lit from the left
//	village   a yard with a few red cottages
//	town      a church among tile-roofed houses
//
// Roads, homesteads, the walls round worked land and a town's palisade or
// stone wall are drawn too, as the
// things to find one's way by; zoomed out furthest, homesteads are left
// out. Map art is cheap, so it also stands in for
// a tile whose detailed art isn't rendered yet.

const (
	// mapBelow is the zoom below which the board is drawn as a map.
	mapBelow = 0.45
	// homesBelow is the zoom below which the map leaves out homesteads,
	// a few pixels each by then.
	homesBelow = 0.25
)

var mapWall = color.RGBA{0x9b, 0x96, 0x8c, 0xff}

// renderMap draws the map-view art of a tile of type t at res times the
// renderer's size.
func (tr *tileRenderer) renderMap(t core.TileType, seed uint64, ctx tileCtx, res float64) *tileArt {
	r := tr.r * res
	sy, depth := tileSquash, tileDepth*r
	pad := int(math.Ceil(tileImagePadd * res))
	w := int(2*r) + 2*pad
	h := int(tileHeadroom*r+2*r*sy+depth) + 2*pad
	cx, cy := float64(w)/2, float64(pad)+tileHeadroom*r+r*sy

	base := ebiten.NewImage(w, h)
	drawShadow(base, cx, cy, r, sy, depth, res)
	drawShallows(base, ctx, t, cx, cy, r, sy, depth, res)
	drawSides(base, ctx, t, rand.New(rand.NewPCG(seed, 5)), cx, cy, r, sy, depth, res, styleFor(t).sides)

	// The ground on its own image, kept to the top face (see render).
	groundImg := ebiten.NewImage(w, h)
	ground := pen{dst: groundImg, ox: cx, oy: cy, u: r, sy: sy}
	ground.rect(-1.2, -1.2, 2.4, 2.4, plainGround(t))
	props := ebiten.NewImage(w, h)
	up := pen{dst: props, ox: cx, oy: cy, u: r, sy: sy}
	rng := rand.New(rand.NewPCG(seed, 7))

	switch t {
	case core.Grain:
		for i, y := range []float64{-0.45, -0.15, 0.15, 0.45} {
			clr := color.Color(ryeDark)
			if i%2 == 1 {
				clr = youngCrop
			}
			hw := 0.86 - math.Abs(y)*0.55 // inside the hex
			ground.line(-hw, y, hw, y, 0.13, clr)
		}
	case core.City:
		if ctx.town {
			ground.poly(townYard, ctx.townOutline(1)...)
		}
	}

	for d, road := range ctx.way.Road {
		if road {
			ex, ey := edgeDir(d)
			ground.line(0, 0, ex*0.87, ey*0.87, 0.12, dirt)
		}
	}
	for d, wall := range ctx.wall {
		if wall {
			a, b := edgeCorners(d)
			ax, ay := cornerDir(a)
			bx, by := cornerDir(b)
			ground.line(ax*0.9, ay*0.9, bx*0.9, by*0.9, 0.06, mapWall)
		}
	}
	// The town's palisade or stone wall, a bold line inside its edges.
	for d := range 6 {
		if !ctx.wallEdge(d) {
			continue
		}
		clr, under := color.Color(palisadeLog), color.Color(palisadeLogDk)
		if ctx.rampart == core.StoneWall {
			clr, under = wallStone, wallJoint
		}
		a, b := edgeCorners(d)
		ax, ay := cornerDir(a)
		bx, by := cornerDir(b)
		ground.line(ax*0.86, ay*0.86+0.02, bx*0.86, by*0.86+0.02, 0.1, under)
		ground.line(ax*0.86, ay*0.86, bx*0.86, by*0.86, 0.08, clr)
	}
	canalGround(ground, ctx, t) // the walls stop at it
	top := ebiten.NewImage(w, h)
	fillPath(top, hexTopPath(cx, cy, r+0.8*res, sy), color.White)
	top.DrawImage(groundImg, &ebiten.DrawImageOptions{Blend: ebiten.BlendSourceIn})
	base.DrawImage(top, nil)
	groundImg.Deallocate()
	top.Deallocate()
	mapRim(base, cx, cy, r, sy, res, ctx)

	jit := func() float64 { return (rng.Float64() - 0.5) * 0.12 }
	switch t {
	case core.Forest:
		for _, s := range [][2]float64{{-0.35, -0.3}, {0.3, -0.35}, {-0.05, -0.05}, {-0.4, 0.3}, {0.4, 0.2}, {0.05, 0.45}} {
			mapSpruce(up.at(s[0]+jit(), s[1]+jit()), 0.85+rng.Float64()*0.3)
		}
	case core.Mountain:
		p := up.at(0, 0.3)
		p.poly(graniteMid, -0.62, 0, 0.62, 0, 0.05, -0.95)
		p.poly(graniteLight, -0.62, 0, 0.05, -0.95, -0.08, 0)
	case core.City:
		if ctx.town {
			houses := [][2]float64{{-0.42, -0.3}, {0.42, -0.3}, {-0.5, 0.15}, {0.5, 0.15}, {-0.25, 0.5}, {0.25, 0.5}}
			switch ctx.site.Hall {
			case core.Church:
				mapChurch(up.at(0, 0.05))
			case core.TownHall:
				mapHall(up.at(0, 0.05))
			default:
				houses = append(houses, [2]float64{0, 0.05})
			}
			for _, s := range houses {
				mapHouse(up.at(s[0], s[1]), churchShade, roofTile)
			}
		} else {
			for _, s := range [][2]float64{{-0.25, -0.15}, {0.28, -0.05}, {-0.05, 0.3}} {
				mapHouse(up.at(s[0]+jit(), s[1]+jit()), faluRed, sod)
			}
		}
	}
	if ctx.hasHome() && res >= homesBelow*disp.s*supersample { // rendered at supersample times the size
		ex, ey := edgeDir(ctx.home.Dir)
		mapHouse(up.at(ex*0.5, ey*0.5), faluRed, sod)
	}
	return &tileArt{base: base, props: props, cx: cx, cy: cy}
}

// mapRim outlines the edges that face the water.
func mapRim(img *ebiten.Image, cx, cy, r, sy, res float64, ctx tileCtx) {
	rim := pen{dst: img, u: 1, sy: 1}
	for d := range 6 {
		if ctx.near[d] != 0 {
			continue
		}
		a, b := edgeCorners(d)
		ax, ay := corner(cx, cy, r, sy, a)
		bx, by := corner(cx, cy, r, sy, b)
		if ctx.canal[d] { // broken where the canal runs out
			for _, s := range [][2]float64{{0, 0.5 - canalStoneW/2}, {0.5 + canalStoneW/2, 1}} {
				rim.line(ax+(bx-ax)*s[0], ay+(by-ay)*s[0], ax+(bx-ax)*s[1], ay+(by-ay)*s[1], 2*res, rimDark)
			}
			continue
		}
		rim.line(ax, ay, bx, by, 2*res, rimDark)
	}
}

// mapSpruce draws a spruce as a triangle, darker on its right.
func mapSpruce(p pen, k float64) {
	w, h := 0.15*k, 0.5*k
	p.poly(spruceLight, -w, 0, w, 0, 0, -h)
	p.poly(spruceDark, 0, 0, w, 0, 0, -h)
}

// mapHouse draws a house as a block with a roof.
func mapHouse(p pen, wall, roof color.Color) {
	p.rect(-0.11, -0.12, 0.22, 0.12, wall)
	p.poly(roof, -0.14, -0.11, 0.14, -0.11, 0, -0.25)
}

// mapHall draws a broad town hall with a tiled roof.
func mapHall(p pen) {
	p.rect(-0.22, -0.16, 0.44, 0.16, churchWhite)
	p.poly(roofTile, -0.25, -0.15, 0.25, -0.15, 0.17, -0.3, -0.17, -0.3)
	p.rect(-0.04, -0.36, 0.08, 0.08, churchWhite)
}

// mapChurch draws a white church with its tower.
func mapChurch(p pen) {
	p.rect(-0.16, -0.16, 0.32, 0.16, churchWhite)
	p.poly(roofBoard, -0.19, -0.15, 0.19, -0.15, 0.1, -0.27, -0.1, -0.27)
	p.rect(-0.07, -0.42, 0.14, 0.27, churchWhite)
	p.poly(roofBoardDark, -0.09, -0.41, 0.09, -0.41, 0, -0.62)
}
