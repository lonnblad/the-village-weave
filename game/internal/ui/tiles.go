package ui

import (
	"cmp"
	"image/color"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// Tile art is drawn with vector shapes. Decoration positions and sizes are
// given in units of the hex radius, relative to the hex center, so the art
// scales with hexSize.

var (
	forestBase   = color.RGBA{0x6b, 0x9a, 0x55, 0xff}
	forestDark   = color.RGBA{0x2f, 0x5d, 0x34, 0xff}
	forestLight  = color.RGBA{0x45, 0x7d, 0x45, 0xff}
	trunk        = color.RGBA{0x6b, 0x4a, 0x2f, 0xff}
	grainBase    = color.RGBA{0xe6, 0xc8, 0x6e, 0xff}
	grainStalk   = color.RGBA{0xb8, 0x90, 0x2e, 0xff}
	grainHead    = color.RGBA{0xc9, 0x9a, 0x2e, 0xff}
	mountainBase = color.RGBA{0xa8, 0x9f, 0x8c, 0xff}
	rockLit      = color.RGBA{0x8f, 0x86, 0x77, 0xff}
	rockShadow   = color.RGBA{0x68, 0x60, 0x55, 0xff}
	snow         = color.RGBA{0xf7, 0xf7, 0xf2, 0xff}
	cityBase     = color.RGBA{0xa9, 0xbf, 0x7e, 0xff}
	plaza        = color.RGBA{0xd9, 0xcd, 0xb0, 0xff}
	wall         = color.RGBA{0xf4, 0xea, 0xd5, 0xff}
	wallShadow   = color.RGBA{0xd8, 0xca, 0xae, 0xff}
	roof         = color.RGBA{0xb5, 0x53, 0x3c, 0xff}
	towerRoof    = color.RGBA{0x7e, 0x3a, 0x2c, 0xff}
)

// drawTile draws a tile of type t centered on (cx, cy) with radius r.
func drawTile(dst *ebiten.Image, t core.TileType, cx, cy, r float64) {
	p := pen{dst: dst, cx: cx, cy: cy, r: r}
	switch t {
	case core.Forest:
		fillHex(dst, cx, cy, r, forestBase)
		drawForest(p)
	case core.Grain:
		fillHex(dst, cx, cy, r, grainBase)
		drawGrain(p)
	case core.Mountain:
		fillHex(dst, cx, cy, r, mountainBase)
		drawMountain(p)
	case core.City:
		fillHex(dst, cx, cy, r, cityBase)
		drawCity(p)
	}
	strokeHex(dst, cx, cy, r, 2, colorHexEdge)
}

func drawForest(p pen) {
	trees := [][2]float64{
		{-0.30, -0.42}, {0.12, -0.48}, {0.42, -0.22}, {-0.52, -0.08},
		{-0.10, -0.12}, {0.30, 0.10}, {-0.38, 0.30}, {0.05, 0.30},
		{0.45, 0.38}, {-0.12, 0.55},
	}
	slices.SortFunc(trees, func(a, b [2]float64) int { return cmp.Compare(a[1], b[1]) })
	for _, t := range trees {
		x, y := t[0], t[1]
		p.rect(x-0.025, y, 0.05, 0.1, trunk)
		p.poly(forestDark, x, y-0.30, x+0.15, y+0.02, x-0.15, y+0.02)
		p.poly(forestLight, x, y-0.30, x+0.15, y+0.02, x, y+0.02)
	}
}

func drawGrain(p pen) {
	row := 0
	for y := -0.50; y <= 0.56; y += 0.15 {
		off := 0.0
		if row%2 == 1 {
			off = 0.075
		}
		row++
		for x := -0.62 + off; x <= 0.62; x += 0.15 {
			if !insideHex(x, y, 0.72) {
				continue
			}
			p.line(x, y+0.07, x, y-0.04, 2, grainStalk)
			p.line(x, y+0.03, x+0.04, y-0.01, 1.5, grainStalk)
			p.ellipse(x, y-0.07, 0.025, 0.05, grainHead)
		}
	}
}

func drawMountain(p pen) {
	peak := func(x, base, w, h float64, capH float64) {
		top := base - h
		p.poly(rockLit, x, top, x, base, x-w/2, base)
		p.poly(rockShadow, x, top, x+w/2, base, x, base)
		// Snow cap with a jagged lower edge.
		cw := w / 2 * capH / h
		cy := top + capH
		p.poly(snow,
			x, top,
			x+cw, cy,
			x+cw*0.35, cy-capH*0.25,
			x, cy+capH*0.05,
			x-cw*0.45, cy-capH*0.3,
			x-cw, cy,
		)
	}
	peak(-0.32, 0.30, 0.62, 0.58, 0.16)
	peak(0.34, 0.36, 0.56, 0.50, 0.14)
	peak(0.00, 0.50, 0.80, 0.95, 0.24)
}

func drawCity(p pen) {
	p.ellipse(0, 0.05, 0.58, 0.50, plaza)

	type building struct {
		x, y, w, h, roofH float64
		roofClr           color.Color
	}
	bs := []building{
		{-0.34, 0.02, 0.24, 0.16, 0.12, roof},
		{0.34, 0.06, 0.24, 0.16, 0.12, roof},
		{0.00, -0.06, 0.18, 0.40, 0.18, towerRoof},
		{-0.16, 0.34, 0.24, 0.16, 0.12, roof},
		{0.20, 0.38, 0.22, 0.15, 0.11, roof},
	}
	slices.SortFunc(bs, func(a, b building) int { return cmp.Compare(a.y, b.y) })
	for _, b := range bs {
		// b.y is the bottom edge of the walls.
		left, top := b.x-b.w/2, b.y-b.h
		p.rect(left, top, b.w, b.h, wall)
		p.rect(b.x+b.w*0.2, top, b.w*0.3, b.h, wallShadow)
		p.poly(b.roofClr, left-0.02, top, b.x+b.w/2+0.02, top, b.x, top-b.roofH)
		p.rect(b.x-0.025, b.y-0.07, 0.05, 0.07, colorHexEdge) // door
	}
}

// insideHex reports whether (x, y) lies inside a pointy-top hex of radius r
// centered on the origin.
func insideHex(x, y, r float64) bool {
	x, y = math.Abs(x), math.Abs(y)
	return x <= r*sqrt3/2 && y+x/sqrt3 <= r
}

func hexPath(cx, cy, r float64) *vector.Path {
	var path vector.Path
	for i := range 6 {
		x, y := corner(cx, cy, r, i)
		if i == 0 {
			path.MoveTo(float32(x), float32(y))
		} else {
			path.LineTo(float32(x), float32(y))
		}
	}
	path.Close()
	return &path
}

func fillHex(dst *ebiten.Image, cx, cy, r float64, clr color.Color) {
	fillPath(dst, hexPath(cx, cy, r), clr)
}

func strokeHex(dst *ebiten.Image, cx, cy, r float64, width float32, clr color.Color) {
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(clr)
	vector.StrokePath(dst, hexPath(cx, cy, r), &vector.StrokeOptions{Width: width, LineJoin: vector.LineJoinRound}, op)
}

func fillPath(dst *ebiten.Image, path *vector.Path, clr color.Color) {
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(clr)
	vector.FillPath(dst, path, nil, op)
}

// pen draws shapes in tile-local units (multiples of the hex radius r,
// relative to the hex center).
type pen struct {
	dst    *ebiten.Image
	cx, cy float64
	r      float64
}

func (p pen) pt(x, y float64) (float32, float32) {
	return float32(p.cx + x*p.r), float32(p.cy + y*p.r)
}

// poly fills the polygon given as x0, y0, x1, y1, ...
func (p pen) poly(clr color.Color, xy ...float64) {
	var path vector.Path
	for i := 0; i+1 < len(xy); i += 2 {
		x, y := p.pt(xy[i], xy[i+1])
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	path.Close()
	fillPath(p.dst, &path, clr)
}

func (p pen) rect(x, y, w, h float64, clr color.Color) {
	p.poly(clr, x, y, x+w, y, x+w, y+h, x, y+h)
}

func (p pen) line(x0, y0, x1, y1 float64, width float32, clr color.Color) {
	ax, ay := p.pt(x0, y0)
	bx, by := p.pt(x1, y1)
	vector.StrokeLine(p.dst, ax, ay, bx, by, width, clr, true)
}

func (p pen) ellipse(x, y, rx, ry float64, clr color.Color) {
	const n = 20
	xy := make([]float64, 0, 2*n)
	for i := range n {
		a := 2 * math.Pi * float64(i) / n
		xy = append(xy, x+rx*math.Cos(a), y+ry*math.Sin(a))
	}
	p.poly(clr, xy...)
}
