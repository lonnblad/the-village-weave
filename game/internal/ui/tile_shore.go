package ui

import (
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// Shores: where a tile meets the water, its edge shows what kind of land
// it is, both on the top face and down the side into the water:
//
//	field     a sandy beach, sloping down into the shallows
//	forest    smooth granite slabs (hällar) and boulders at the waterline
//	mountain  a cliff of cracked granite
//	city      a quay of dressed stone
//
// Every shore has light shallows and a line of foam where it meets the lake.

// bank returns how much of a tile's side shows above the water at a shore
// of kind k: a beach runs almost flush into the lake, a forest shore sits
// low, a quay stands a little higher and a cliff rises its full height.
func (k shoreKind) bank() float64 {
	return [...]float64{shoreBeach: 0.15, shoreSlabs: 0.4, shoreCliff: 1, shoreQuay: 0.7}[k]
}

// shoreKind is how a tile of type t meets the water.
type shoreKind int

const (
	shoreBeach shoreKind = iota
	shoreSlabs
	shoreCliff
	shoreQuay
)

func shoreOf(t core.TileType) shoreKind {
	switch t {
	case core.Forest:
		return shoreSlabs
	case core.Mountain:
		return shoreCliff
	case core.City:
		return shoreQuay
	}
	return shoreBeach
}

// cornerBank returns how much of the tile's side shows above the water at
// its corner i: the mean of the banks of the land that meets there. A
// field beside a mountain rises towards it and falls away to a beach
// further off, and neighbouring tiles agree on their shared corners, so
// the waterline runs on from one to the next without a step.
func (c tileCtx) cornerBank(t core.TileType, i int) float64 {
	sum, n := shoreOf(t).bank(), 1.0
	for _, d := range [2]int{(6 - i) % 6, (7 - i) % 6} {
		if nt := c.near[d]; nt != 0 {
			sum += shoreOf(nt).bank()
			n++
		}
	}
	return sum / n
}

// facesWater reports whether edge d of the tile faces open water.
func (c tileCtx) facesWater(d int) bool { return c.near[d] == 0 }

// shoreGround paints the land along each edge that faces the water: sand,
// granite slabs, a cliff top or the paving of a quay.
func shoreGround(p pen, rng *rand.Rand, c tileCtx, t core.TileType) {
	for d := range 6 {
		if !c.facesWater(d) {
			continue
		}
		switch shoreOf(t) {
		case shoreBeach:
			raggedBand(p, rng, d, 0.86, sand)
			edgeBand(p, d, 0.955, sandWet)
			for range 5 {
				x, y := alongEdge(d, 0.1+rng.Float64()*0.8, 0.9+rng.Float64()*0.05)
				p.ellipse(x, y, 0.012, 0.008, pebble)
			}
		case shoreSlabs:
			for k := range 4 {
				tt := (float64(k) + 0.2 + rng.Float64()*0.6) / 4
				x, y := alongEdge(d, tt, 0.93)
				rx := 0.07 + rng.Float64()*0.05
				p.ellipse(x, y, rx, rx*0.55, graniteSlab)
				p.ellipse(x-rx*0.2, y-rx*0.15, rx*0.6, rx*0.3, graniteSlabLight)
			}
		case shoreCliff:
			edgeBand(p, d, 0.93, graniteMid)
			for range 4 {
				tt := 0.1 + rng.Float64()*0.8
				x0, y0 := alongEdge(d, tt, 1.0)
				x1, y1 := alongEdge(d, tt+(rng.Float64()-0.5)*0.08, 0.92)
				p.line(x0, y0, x1, y1, 0.008, graniteDark)
			}
		case shoreQuay:
			edgeBand(p, d, 0.92, quayStone)
			edgeBand(p, d, 0.975, quayStoneDark)
			for k := 1; k < 8; k++ {
				x0, y0 := alongEdge(d, float64(k)/8, 0.975)
				x1, y1 := alongEdge(d, float64(k)/8, 0.92)
				p.line(x0, y0, x1, y1, 0.005, quayJoint)
			}
		}
	}
}

// faceDir returns the direction of the edge between corners from and
// from+1: the edge a side face hangs from.
func faceDir(from int) int {
	for d := range 6 {
		if a, _ := edgeCorners(d); a == from {
			return d
		}
	}
	return 0
}

// drawShallows paints the light shallows and the foam around the tile's
// water edges: below the side faces at the front, at the top face's edge
// at the back.
func drawShallows(dst *ebiten.Image, c tileCtx, t core.TileType, cx, cy, r, sy, depth, res float64) {
	p := pen{dst: dst, u: 1, sy: 1}
	for d := range 6 {
		if !c.facesWater(d) {
			continue
		}
		a, b := edgeCorners(d)
		ax, ay := corner(cx, cy, r, sy, a)
		bx, by := corner(cx, cy, r, sy, b)
		// Where the water meets the land: along the foot of the side faces
		// at the front, down the full height of the tile on the sides, and
		// at the top face's edge at the back.
		// The waterline, at each corner's own height (see cornerBank).
		da, db := depth*c.cornerBank(t, a), depth*c.cornerBank(t, b)
		switch d {
		case core.SouthEast, core.SouthWest:
			ay += da
			by += db
		case core.East:
			by += db // b is the lower corner
		case core.West:
			ay += da // a is the lower corner
		}
		ex, ey := edgeDir(d)
		ey *= sy
		if ey < 0 {
			ey *= 0.6 // the back shallows show less, seen from above at a slant
		}
		// A quay stands in deep water: only a thin line of foam at its foot.
		if shoreOf(t) == shoreQuay {
			p.line(ax, ay, bx, by, 1.5*res, foamLine)
			continue
		}
		// A beach runs on under the water: a sandy shelf in the shallows.
		if shoreOf(t) == shoreBeach {
			w := 0.16 * r
			p.poly(sandShelf,
				ax, ay, bx, by,
				bx+ex*w*0.6+(bx-ax)*0.04, by+ey*w*0.6+(by-ay)*0.04,
				(ax+bx)/2+ex*w, (ay+by)/2+ey*w,
				ax+ex*w*0.6-(bx-ax)*0.04, ay+ey*w*0.6-(by-ay)*0.04)
		}
		// Bands fading out; their ends reach round the corners so the
		// shallows of neighboring edges run on into each other.
		for _, band := range []struct {
			w   float64
			clr color.Color
		}{{0.24, shallows}, {0.18, shallows}, {0.12, shallows}, {0.07, shallowsNear}, {0.035, shallowsNear}} {
			w := band.w * r
			p.poly(band.clr,
				ax, ay, bx, by,
				bx+ex*w*0.75+(bx-ax)*0.08, by+ey*w*0.75+(by-ay)*0.08,
				(ax+bx)/2+ex*w, (ay+by)/2+ey*w,
				ax+ex*w*0.75-(bx-ax)*0.08, ay+ey*w*0.75-(by-ay)*0.08)
		}
		fw := 0.035 * r
		p.poly(foam,
			ax, ay, bx, by,
			bx+ex*fw*0.5, by+ey*fw*0.5,
			(ax+bx)/2+ex*fw, (ay+by)/2+ey*fw,
			ax+ex*fw*0.5, ay+ey*fw*0.5)
		p.line(ax, ay, bx, by, 1.2*res, foamLine)
	}
}

// shoreSide draws the side face between corners a and b (screen points,
// with the face full tall below them) for a shore of kind k.
// Only the bank above the water shows, bankA of the side's height at a
// and bankB at b (see cornerBank): the rest of the side is under it, a
// darker slope seen through the water. A canal running out through the
// face cuts down through the bank to the water: mouth, if not nil, draws
// what shows through the cut, given its outline (see canalCut).
func shoreSide(p pen, rng *rand.Rand, k shoreKind, shade int, ax, ay, bx, by, full, bankA, bankB, res float64, mouth func(xy ...float64)) {
	da, db := full*bankA, full*bankB
	under := full * max(0.75, bankA, bankB)
	p.poly(submerged, ax, ay+da, bx, by+db, bx, by+under, ax, ay+under)
	// band is the strip of the bank from f0 to f1 of its height.
	band := func(clr color.Color, f0, f1 float64) {
		p.poly(clr, ax, ay+da*f0, bx, by+db*f0, bx, by+db*f1, ax, ay+da*f1)
	}
	face := func(clr color.Color) { band(clr, 0, 1) }
	at := func(t, f float64) (float64, float64) {
		return ax + (bx-ax)*t, ay + (by-ay)*t + (da+(db-da)*t)*f
	}
	// offCanal reports whether a rock at t, rx across, keeps out of the
	// canal's mouth.
	offCanal := func(t, rx float64) bool {
		l := math.Hypot(bx-ax, by-ay)
		return mouth == nil || math.Abs(t-0.5)*l > canalStoneW/2*l+rx
	}
	defer func() {
		if mouth != nil {
			canalMouth(p, shade, at, res, mouth)
		}
	}()
	switch k {
	case shoreBeach:
		face([3]color.Color{sandSideLight, sandSideMid, sandSideDark}[shade])
		// The beach runs down into the water: a wet band at the bottom.
		band(sandWet, 0.65, 1)
		band(sandLip, 0, 0.12)
	case shoreSlabs:
		face([3]color.Color{soilLight, soilMid, soilDark}[shade])
		band(rimDark, 0, 0.18)
		// Boulders along the waterline, half in the water.
		n := int(math.Hypot(bx-ax, by-ay)/(full*0.6)) + 1
		for i := range n {
			t := (float64(i) + 0.3 + rng.Float64()*0.4) / float64(n)
			x, y := at(t, 0.95)
			rx := full * (0.22 + rng.Float64()*0.18)
			if !offCanal(t, rx) {
				continue
			}
			p.ellipse(x, y, rx, rx*0.6, [3]color.Color{graniteSlab, graniteLight, graniteMid}[shade])
			p.ellipse(x-rx*0.25, y-rx*0.25, rx*0.45, rx*0.22, graniteSlabLight)
		}
	case shoreCliff:
		face([3]color.Color{graniteLight, graniteMid, graniteDark}[shade])
		// Cracks down the cliff face.
		n := int(math.Hypot(bx-ax, by-ay)/(full*0.5)) + 1
		for i := range n {
			t := (float64(i) + rng.Float64()) / float64(n)
			x0, y0 := at(t, 0.1+rng.Float64()*0.2)
			x1, y1 := at(t+(rng.Float64()-0.5)*0.05, 0.7+rng.Float64()*0.3)
			p.line(x0, y0, x1, y1, 0.9*res, graniteCrack)
		}
		band(rimDark, 0, 0.1)
		// Fallen rock at its foot.
		m := int(math.Hypot(bx-ax, by-ay)/(full*1.2)) + 1
		for i := range m {
			t := (float64(i) + rng.Float64()) / float64(m)
			x, y := at(t, 1.0)
			rx := full * (0.12 + rng.Float64()*0.1)
			if !offCanal(t, rx) {
				continue
			}
			p.ellipse(x, y, rx, rx*0.6, [3]color.Color{graniteSlab, graniteLight, graniteMid}[shade])
		}
	case shoreQuay:
		face([3]color.Color{quaySideLight, quaySideMid, quaySideDark}[shade])
		// Courses of dressed stone, staggered.
		for row := range 2 {
			f := float64(row+1) / 2.5
			x0, y0 := at(0, f)
			x1, y1 := at(1, f)
			p.line(x0, y0, x1, y1, 0.8*res, quayJoint)
			n := int(math.Hypot(bx-ax, by-ay)/(full*0.4)) + 1
			for i := range n {
				t := (float64(i) + 0.5*float64(row%2)) / float64(n)
				xa, ya := at(t, f-1/2.5)
				xb, yb := at(t, f)
				p.line(xa, ya, xb, yb, 0.8*res, quayJoint)
			}
		}
		band(quayCap, 0, 0.14)
	}
}

// canalMouth draws where a canal runs out through a side face, at(t, f)
// being the point t along the face and f down its bank: a cut down
// through the bank to the water, lined with dressed stone, through which
// the canal's water, level with the lake's, shows running on into the
// tile (see canalGround). The canal crosses the edge at its middle.
func canalMouth(p pen, shade int, at func(t, f float64) (float64, float64), res float64, cut func(xy ...float64)) {
	strip := func(clr color.Color, t0, t1, f0, f1 float64) {
		x0, y0 := at(t0, f0)
		x1, y1 := at(t1, f0)
		x2, y2 := at(t1, f1)
		x3, y3 := at(t0, f1)
		p.poly(clr, x0, y0, x1, y1, x2, y2, x3, y3)
	}
	sw, cw := canalStoneW/2, canalW/2
	// The quay's face either side, in courses of dressed stone as at a
	// town's quay (see shoreSide).
	strip([3]color.Color{quaySideLight, quaySideMid, quaySideDark}[shade], 0.5-sw, 0.5+sw, 0, 1)
	for _, side := range [][2]float64{{0.5 - sw, 0.5 - cw}, {0.5 + cw, 0.5 + sw}} {
		for _, f := range []float64{0.4, 0.8} {
			x0, y0 := at(side[0], f)
			x1, y1 := at(side[1], f)
			p.line(x0, y0, x1, y1, 0.8*res, quayJoint)
		}
		mid := (side[0] + side[1]) / 2
		x0, y0 := at(mid, 0.4)
		x1, y1 := at(mid, 0.8)
		p.line(x0, y0, x1, y1, 0.8*res, quayJoint)
	}
	strip(quayCap, 0.5-sw, 0.5+sw, 0, 0.14)
	x0, y0 := at(0.5-cw, 0)
	x1, y1 := at(0.5+cw, 0)
	x2, y2 := at(0.5+cw, 1.02)
	x3, y3 := at(0.5-cw, 1.02)
	cut(x0, y0, x1, y1, x2, y2, x3, y3)
}
