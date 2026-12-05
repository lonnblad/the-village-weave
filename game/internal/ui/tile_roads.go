package ui

import (
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// Roads (see core.Ways) come in three widths, each joining the next:
//
//	main road   gravel with wheel ruts, as wide as a cobbled street, joining
//	            the settlements; it bends smoothly through the countryside
//	            tiles it crosses and runs on into the village it reaches
//	street      the narrower gravel between the tiles of one settlement
//	path        a trodden footpath from a homestead to a main road on its
//	            tile, or else on to the village it belongs to
//
// Roads and paths cross tile edges at the edge's middle, square to it and
// at the same width from both sides, and are painted after the seam strip
// so it doesn't cover them.

const (
	roadW   = 0.1
	streetW = 0.07
	pathW   = 0.05
	rutGap  = 0.022 // from the road's middle to each rut
)

func (c tileCtx) hasRoad() bool { return c.way.Road != [6]bool{} }

// roadLines returns the main roads across a countryside tile as polylines
// of ground points. Two roads through a tile join in one smooth bend; at a
// junction they meet in the middle.
func (c tileCtx) roadLines() [][][2]float64 {
	var edges []int
	for d, r := range c.way.Road {
		if r {
			edges = append(edges, d)
		}
	}
	out := func(d float64, e int) [2]float64 {
		x, y := edgeDir(e)
		return [2]float64{x * d, y * d}
	}
	switch len(edges) {
	case 0:
		return nil
	case 2:
		a, b := out(sqrt3/2, edges[0]), out(sqrt3/2, edges[1])
		line := [][2]float64{out(1.1, edges[0])}
		const n = 20
		for i := range n + 1 {
			t := float64(i) / n
			// A quadratic bend with its control point in the middle.
			k0, k2 := (1-t)*(1-t), t*t
			line = append(line, [2]float64{k0*a[0] + k2*b[0], k0*a[1] + k2*b[1]})
		}
		return [][][2]float64{append(line, out(1.1, edges[1]))}
	}
	var lines [][][2]float64
	for _, e := range edges {
		lines = append(lines, [][2]float64{out(1.1, e), {0, 0}})
	}
	return lines
}

// roadDist returns how far the ground point (x, y) is from the middle of
// the nearest main road on the tile, and the nearest point on it.
func (c tileCtx) roadDist(x, y float64) (dist, nx, ny float64) {
	dist = math.Inf(1)
	for _, line := range c.roadLines() {
		for i := 0; i+1 < len(line); i++ {
			a, b := line[i], line[i+1]
			px, py := closestOnSegment(x, y, a[0], a[1], b[0], b[1])
			if d := math.Hypot(x-px, y-py); d < dist {
				dist, nx, ny = d, px, py
			}
		}
	}
	return dist, nx, ny
}

// onWay reports whether (x, y) is within margin of a main road's verge
// or of a path where it crosses an edge.
func (c tileCtx) onWay(x, y, margin float64) bool {
	if c.onCanal(x, y, margin) {
		return true
	}
	if c.hasRoad() {
		if d, _, _ := c.roadDist(x, y); d < roadW/2+margin {
			return true
		}
	}
	if c.hasHome() {
		for _, line := range c.homePathLines() {
			for i := 0; i+1 < len(line); i++ {
				a, b := line[i], line[i+1]
				px, py := closestOnSegment(x, y, a[0], a[1], b[0], b[1])
				if math.Hypot(x-px, y-py) < pathW/2+margin {
					return true
				}
			}
		}
	}
	for d, p := range c.way.Path {
		if !p {
			continue
		}
		ex, ey := edgeDir(d)
		px, py := closestOnSegment(x, y, ex*0.45, ey*0.45, ex*1.1, ey*1.1)
		if math.Hypot(x-px, y-py) < pathW/2+margin {
			return true
		}
	}
	return false
}

// edgeWay reports whether edge d has a road or path crossing near the
// point a fraction t along it, so walls, fences and strays leave a gap.
func (c tileCtx) edgeWay(d int, t float64) bool {
	return (c.way.Road[d] || c.way.Path[d]) && t > 0.36 && t < 0.64
}

func closestOnSegment(px, py, ax, ay, bx, by float64) (float64, float64) {
	dx, dy := bx-ax, by-ay
	l2 := dx*dx + dy*dy
	if l2 == 0 {
		return ax, ay
	}
	t := math.Max(0, math.Min(1, ((px-ax)*dx+(py-ay)*dy)/l2))
	return ax + t*dx, ay + t*dy
}

// wayMarks returns the roads and the homestead path on the tile as round
// marks along them, for laying them onto terrain that isn't flat (see
// mountainShape.drawTriangle).
func (c tileCtx) wayMarks() []groundMark {
	var out []groundMark
	along := func(line [][2]float64, r, step float64, clr color.Color) {
		for i := 0; i+1 < len(line); i++ {
			a, b := line[i], line[i+1]
			n := int(math.Hypot(b[0]-a[0], b[1]-a[1])/step) + 1
			for k := range n + 1 {
				t := float64(k) / float64(n)
				out = append(out, groundMark{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t, r, clr})
			}
		}
	}
	if c.hasHome() {
		for _, line := range c.homePathLines() {
			along(line, pathW/2, 0.008, dirt)
		}
	}
	for _, line := range c.roadLines() {
		along(line, roadW/2, 0.012, dirt)
	}
	return out
}

// groundMark is a round patch of color on the ground.
type groundMark struct {
	x, y, r float64
	clr     color.Color
}

// gravel draws a polyline of road w wide, with wheel ruts when ruts.
func gravel(p pen, line [][2]float64, w float64, ruts bool) {
	xy := make([]float64, 0, 2*len(line))
	for _, pt := range line {
		xy = append(xy, pt[0], pt[1])
	}
	p.polyline(w, dirt, xy...)
	if !ruts {
		return
	}
	for _, side := range []float64{-1, 1} {
		off := make([]float64, 0, len(xy))
		for i, pt := range line {
			// The normal, from the neighboring points.
			a, b := line[max(0, i-1)], line[min(len(line)-1, i+1)]
			tx, ty := b[0]-a[0], b[1]-a[1]
			l := math.Hypot(tx, ty)
			if l == 0 {
				continue
			}
			off = append(off, pt[0]-ty/l*rutGap*side, pt[1]+tx/l*rutGap*side)
		}
		p.polyline(0.007, dirtDark, off...)
	}
}

// wayGround paints the tile's roads and paths over its ground and seams.
func wayGround(p pen, rng *rand.Rand, c tileCtx, t core.TileType) {
	if t == core.Mountain || c.town {
		return // a mountain tints its terrain instead (see drawTriangle)
	}
	if t == core.City {
		// A main road runs in to the village yard; a homestead's path to
		// its edge.
		for d := range 6 {
			ex, ey := edgeDir(d)
			if c.way.Road[d] {
				gravel(p, [][2]float64{{ex * 1.1, ey * 1.1}, {ex * 0.2, ey*0.2 + 0.02}}, roadW, true)
			} else if c.way.Path[d] {
				gravel(p, [][2]float64{{ex * 1.1, ey * 1.1}, {ex * 0.1, ey*0.1 + 0.02}}, pathW, false) // into the yard
			}
		}
		return
	}
	homePath(p, c)
	for _, line := range c.roadLines() {
		gravel(p, line, roadW, true)
	}
	if len(c.roadLines()) > 1 {
		p.circle(0, 0, roadW*0.7, dirt)
	}
	for range 5 {
		if d, x, y := c.roadDist(rng.Float64()*1.6-0.8, rng.Float64()*1.6-0.8); d < 0.5 {
			p.ellipse(x, y, 0.02, 0.01, color.Color(dirtDark))
		}
	}
}
