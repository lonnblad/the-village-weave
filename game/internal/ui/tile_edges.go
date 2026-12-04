package ui

import (
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// Seams: where two different kinds of land meet, neither tile draws an
// outline. Instead both paint the same strip of grass along the shared edge,
// with the same ragged patches crossing it, so the ground runs on from one
// tile into the other. Each tile still keeps its own character up to the
// strip: the forest thins, the field ends at its stone wall, the village at
// its fences. Only edges facing the water keep the dark rim.

// landSeam reports whether edge d faces a different kind of land.
func (c tileCtx) landSeam(d int) bool { return c.near[d] != 0 && !c.same[d] }

// seamBand is how far in from the edge the shared grass strip reaches.
const seamBand = 0.92

// seamColor is the ground color both tiles paint along edge d. Towards a
// mountain it is heath, the color its slopes end in.
func (c tileCtx) seamColor(d int, own core.TileType) color.Color {
	if own == core.Mountain || c.near[d] == core.Mountain {
		return heath
	}
	return meadow
}

// seamSpot is a point on the ground near a shared edge, in the tile's own
// coordinates, with a size and a random value for picking variants.
type seamSpot struct {
	x, y, size, roll float64
}

// seamSpots returns n spots scattered along edge d, at most spread from it.
// The spots are chosen from the edge's position on the board (and salt, to
// get different sets), so both tiles that share the edge get the same spots
// in the same places.
func (c tileCtx) seamSpots(d, n int, spread float64, salt uint64) []seamSpot {
	ex, ey := edgeDir(d)
	mx, my := c.wx+ex*sqrt3/2, c.wy+ey*sqrt3/2 // the edge's middle on the board
	// Along and across the edge, the same way round from either side.
	tx, ty := -ey, ex
	if tx < -1e-9 || (math.Abs(tx) < 1e-9 && ty < 0) {
		tx, ty = -tx, -ty
	}
	nx, ny := ty, -tx
	rng := rand.New(rand.NewPCG(uint64(int64(math.Round(mx*64))), uint64(int64(math.Round(my*64)))^salt))
	out := make([]seamSpot, n)
	for i := range out {
		t := (rng.Float64() - 0.5) * 0.9
		o := (rng.Float64()*2 - 1) * spread
		out[i] = seamSpot{
			x:    mx + tx*t + nx*o - c.wx,
			y:    my + ty*t + ny*o - c.wy,
			size: rng.Float64(),
			roll: rng.Float64(),
		}
	}
	return out
}

// seamGround paints the shared grass strip along every edge that faces a
// different kind of land.
func seamGround(p pen, rng *rand.Rand, c tileCtx, own core.TileType) {
	for d := range 6 {
		if !c.landSeam(d) {
			continue
		}
		clr := c.seamColor(d, own)
		// A ragged inner edge, so the strip doesn't read as a lane.
		raggedBand(p, rng, d, seamBand, clr)
		// Patches that cross the edge, the same on both sides.
		for _, s := range c.seamSpots(d, 10, 0.07, 1) {
			r := 0.04 + s.size*0.05
			p.ellipse(s.x, s.y, r, r*0.7, clr)
		}
		if clr == color.Color(meadow) {
			for _, s := range c.seamSpots(d, 6, 0.05, 2) {
				shade := meadowLight
				if s.roll < 0.5 {
					shade = meadowDark
				}
				p.ellipse(s.x, s.y, 0.05+s.size*0.06, 0.03+s.size*0.03, shade)
			}
		}
	}
}

// strays returns a few young birches and junipers that have seeded from a
// forest across its edges onto neighboring land.
func strays(p pen, rng *rand.Rand, c tileCtx) []prop {
	var props []prop
	for d := range 6 {
		if !c.landSeam(d) || c.near[d] == core.Mountain {
			continue
		}
		for range 1 + rng.IntN(2) {
			t := 0.15 + rng.Float64()*0.7
			x, y := alongEdge(d, t, 1.02+rng.Float64()*0.05)
			if c.edgeWay(d, t) {
				continue
			}
			r := rand.New(rand.NewPCG(rng.Uint64(), 0))
			if rng.Float64() < 0.6 {
				h := 0.22 + rng.Float64()*0.08
				props = append(props, prop{y, func() { birch(p.at(x, y), h, r) }})
			} else {
				h := 0.16 + rng.Float64()*0.06
				props = append(props, prop{y, func() { spruce(p.at(x, y), h) }})
			}
		}
	}
	return props
}

// scree returns small stones where a mountain's slope runs out onto other
// land.
func scree(p pen, c tileCtx) []prop {
	var props []prop
	for d := range 6 {
		if !c.landSeam(d) {
			continue
		}
		for _, s := range c.seamSpots(d, 5, 0.06, 3) {
			r := rand.New(rand.NewPCG(uint64(s.roll*1e9), 7))
			if c.onWay(s.x, s.y, 0.03) {
				continue
			}
			size := 0.025 + s.size*0.025
			x, y := s.x, s.y
			props = append(props, prop{y, func() { boulder(p.at(x, y), size, s.roll < 0.4, r) }})
		}
	}
	return props
}

// fieldGate draws a grind, the wooden gate in a roundpole fence where a
// track leads out into the fields, standing at ground point (x, y) of the
// ground pen p and running along edge d.
func fieldGate(p pen, x, y float64, d int) {
	a, b := edgeCorners(d)
	ax, ay := cornerDir(a)
	bx, by := cornerDir(b)
	tx, ty := (bx-ax)*0.06, (by-ay)*0.06 // half the gate's width along the edge
	// up returns the screen point h above ground point (gx, gy).
	up := func(gx, gy, h float64) (float64, float64) {
		X, Y := p.pt(gx, gy)
		return float64(X), float64(Y) - h*p.u
	}
	flat := pen{dst: p.dst, u: 1, sy: 1}
	line := func(x0, y0, h0, x1, y1, h1, w float64, clr color.Color) {
		X0, Y0 := up(x0, y0, h0)
		X1, Y1 := up(x1, y1, h1)
		flat.line(X0, Y0, X1, Y1, w*p.u, clr)
	}
	for _, h := range []float64{0.03, 0.065, 0.1} {
		line(x-tx, y-ty, h, x+tx, y+ty, h, 0.009, fenceWood)
	}
	line(x-tx, y-ty, 0.03, x+tx, y+ty, 0.1, 0.008, fenceWood)
	line(x-tx, y-ty, 0, x-tx, y-ty, 0.12, 0.012, fenceWoodDk)
	line(x+tx, y+ty, 0, x+tx, y+ty, 0.12, 0.012, fenceWoodDk)
}

// raggedBand paints a strip along the inside of edge d, from the edge in to
// about the fraction inner of the way to the center, with an uneven inner
// edge.
func raggedBand(p pen, rng *rand.Rand, d int, inner float64, clr color.Color) {
	edgeBand(p, d, inner, clr)
	for t := 0.0; t <= 1.0; t += 0.06 {
		x, y := alongEdge(d, t, inner+0.01)
		r := 0.025 + rng.Float64()*0.045
		p.ellipse(x, y, r, r*0.7, clr)
	}
}

// wobble returns a smooth random offset along an edge, as a function of the
// position t along it, for walls and fences that don't run ruler-straight.
func wobble(rng *rand.Rand, amp float64) func(t float64) float64 {
	f1, f2 := 1+rng.Float64()*1.5, 2.5+rng.Float64()*2
	p1, p2 := rng.Float64()*2*math.Pi, rng.Float64()*2*math.Pi
	return func(t float64) float64 {
		return amp * (0.65*math.Sin(f1*2*math.Pi*t+p1) + 0.35*math.Sin(f2*2*math.Pi*t+p2))
	}
}
