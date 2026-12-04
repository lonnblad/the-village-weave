package ui

import "math"

// The town's ground: rather than filling its hexes, a town's trodden yards
// form one smooth shape around its centres, like the blobs of ink that
// merge when drops run together. Each centre adds a soft bump to a field;
// the town is where the field is high enough. A lone centre is a round
// town well inside its hex; neighboring centres merge into one rounded
// shape that runs across the edges between them and curves gently where
// it meets the hamlets. Two tiles that share an edge add up the same bumps
// near it, so the shape matches across the edge.
//
// Streets, house rows and houses all stay inside the shape, so nothing
// pokes out into the green, and a road from a hamlet turns from gravel to
// cobbles right where it enters the town.

const (
	townSpread = 0.6   // how far a centre's bump reaches
	townEdge   = 0.154 // the field's value at the town's edge: a lone town's radius is 0.82
)

func townBump(x, y float64) float64 {
	return math.Exp(-(x*x + y*y) / (townSpread * townSpread))
}

// townField returns how deep inside the town ground point (x, y) is: at
// least townEdge inside it, less outside.
func (c tileCtx) townField(x, y float64) float64 {
	f := townBump(x, y)
	for d := range 6 {
		if c.townNear[d] {
			ex, ey := edgeDir(d)
			f += townBump(x-ex*sqrt3, y-ey*sqrt3)
		}
	}
	return f
}

// inTown reports whether (x, y) is inside the town, with a margin: depth 1
// is the edge itself, higher is further in.
func (c tileCtx) inTown(x, y, depth float64) bool {
	return c.townField(x, y) >= townEdge*depth
}

// townOutline returns the town's edge around the tile's centre, as a
// polygon, at the given depth (see inTown). Out to the hex and a little
// beyond, the edge is found along each direction from the centre.
func (c tileCtx) townOutline(depth float64) []float64 {
	const n = 96
	pts := make([]float64, 0, 2*n)
	for i := range n {
		a := 2 * math.Pi * float64(i) / n
		dx, dy := math.Cos(a), math.Sin(a)
		r := 0.0
		for r < 1.25 && c.inTown(dx*(r+0.01), dy*(r+0.01), depth) {
			r += 0.01
		}
		pts = append(pts, dx*r, dy*r)
	}
	return pts
}

// townSpans calls f for each stretch of the row at y that lies inside the
// town at the given depth.
func (c tileCtx) townSpans(y, depth float64, f func(x0, x1 float64)) {
	const step = 0.01
	start, in := 0.0, false
	for x := -1.2; x <= 1.2+step; x += step {
		ok := x <= 1.2 && c.inTown(x, y, depth)
		switch {
		case ok && !in:
			start, in = x, true
		case !ok && in:
			f(start, x-step)
			in = false
		}
	}
}

// townEntry returns where a road along path (from the edge inwards) enters
// the town, and the index of the path's segment it enters on.
func (c tileCtx) townEntry(path [][2]float64) ([2]float64, int) {
	for i := 1; i < len(path); i++ {
		a, b := path[i-1], path[i]
		l := math.Hypot(b[0]-a[0], b[1]-a[1])
		for s := 0.0; s <= l; s += 0.01 {
			x, y := a[0]+(b[0]-a[0])*s/l, a[1]+(b[1]-a[1])*s/l
			if c.inTown(x, y, 1) {
				return [2]float64{x, y}, i
			}
		}
	}
	return path[len(path)-1], len(path) - 1
}
