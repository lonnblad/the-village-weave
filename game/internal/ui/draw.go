package ui

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// pen draws shapes in local units: a point (x, y) maps to
// (ox + x*u, oy + y*u*sy). Tile surfaces use sy < 1 to lay shapes flat on
// the tilted ground; standing objects use sy = 1.
type pen struct {
	dst    *ebiten.Image
	ox, oy float64
	u      float64
	sy     float64
}

func (p pen) pt(x, y float64) (float32, float32) {
	return float32(p.ox + x*p.u), float32(p.oy + y*p.u*p.sy)
}

// at returns an upright pen whose origin is the ground point (x, y), for
// drawing a standing object there.
func (p pen) at(x, y float64) pen {
	X, Y := p.pt(x, y)
	return pen{dst: p.dst, ox: float64(X), oy: float64(Y), u: p.u, sy: 1}
}

// scaled returns p with its unit multiplied by k.
func (p pen) scaled(k float64) pen {
	p.u *= k
	return p
}

// poly fills the polygon x0, y0, x1, y1, ...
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

// line strokes a line; width is in units.
func (p pen) line(x0, y0, x1, y1, width float64, clr color.Color) {
	ax, ay := p.pt(x0, y0)
	bx, by := p.pt(x1, y1)
	vector.StrokeLine(p.dst, ax, ay, bx, by, float32(width*p.u), clr, true)
}

// polyline strokes connected segments with round joins; width is in units.
func (p pen) polyline(width float64, clr color.Color, xy ...float64) {
	var path vector.Path
	for i := 0; i+1 < len(xy); i += 2 {
		x, y := p.pt(xy[i], xy[i+1])
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(clr)
	vector.StrokePath(p.dst, &path, &vector.StrokeOptions{
		Width: float32(width * p.u), LineJoin: vector.LineJoinRound, LineCap: vector.LineCapRound,
	}, op)
}

func (p pen) ellipse(x, y, rx, ry float64, clr color.Color) {
	const n = 24
	xy := make([]float64, 0, 2*n)
	for i := range n {
		a := 2 * math.Pi * float64(i) / n
		xy = append(xy, x+rx*math.Cos(a), y+ry*math.Sin(a))
	}
	p.poly(clr, xy...)
}

func (p pen) circle(x, y, r float64, clr color.Color) { p.ellipse(x, y, r, r, clr) }

func fillPath(dst *ebiten.Image, path *vector.Path, clr color.Color) {
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(clr)
	vector.FillPath(dst, path, nil, op)
}

func strokePath(dst *ebiten.Image, path *vector.Path, width float32, clr color.Color) {
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(clr)
	vector.StrokePath(dst, path, &vector.StrokeOptions{Width: width, LineJoin: vector.LineJoinRound}, op)
}

// hexTopPath is the outline of a tile's top face: a pointy-top hex of
// circumradius r, squashed vertically by sy, centered on (cx, cy).
func hexTopPath(cx, cy, r, sy float64) *vector.Path {
	var path vector.Path
	for i := range 6 {
		x, y := corner(cx, cy, r, sy, i)
		if i == 0 {
			path.MoveTo(float32(x), float32(y))
		} else {
			path.LineTo(float32(x), float32(y))
		}
	}
	path.Close()
	return &path
}

// insideHex reports whether (x, y) lies inside an unsquashed pointy-top hex
// of radius r centered on the origin.
func insideHex(x, y, r float64) bool {
	x, y = math.Abs(x), math.Abs(y)
	return x <= r*sqrt3/2 && y+x/sqrt3 <= r
}
