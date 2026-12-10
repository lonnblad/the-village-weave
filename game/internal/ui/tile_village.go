package ui

import (
	"math/rand/v2"
	"slices"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// City: a small Småland village (by) of the 1600s–1700s. Low log cottages
// with sod roofs, some painted falu red and some weathered timber, a
// storehouse (härbre) on stone footings, a well sweep, roundpole fences,
// and birches around a trodden yard.
//
// Neighboring villages are joined by roads that meet at the shared edge,
// so a group of village tiles reads as one settlement. Roads into a town
// carry on as its cobbled streets. Buildings sit in the
// six corner pockets, which roads never cross, and fences close off the
// front edges that don't lead to another village.
//
// A village with no village neighbors still has tracks out to the land
// around it. A track that leads nowhere doesn't just stop at the edge: it
// narrows into a footpath and ends at something – a gate into the fields,
// a woodpile at the forest edge, a cairn below the mountain.

func villageRoads(c tileCtx) []int {
	var roads []int
	for d := range 6 {
		// A town only takes roads in from some directions (see townGate).
		// A main road comes in from wherever it comes.
		if c.same[d] && (!c.townNear[d] || townGate((d+3)%6)) || c.way.Road[d] {
			roads = append(roads, d)
		}
	}
	if len(roads) > 0 {
		return roads
	}
	// A lone village has tracks out to the land next to it, fields first.
	rank := map[core.TileType]int{core.Grain: 0, core.Forest: 1, core.Mountain: 2}
	for d := range 6 {
		if _, ok := rank[c.near[d]]; ok {
			roads = append(roads, d)
		}
	}
	slices.SortStableFunc(roads, func(a, b int) int { return rank[c.near[a]] - rank[c.near[b]] })
	if len(roads) > 2 {
		roads = roads[:2]
	}
	if len(roads) == 0 {
		roads = []int{4, 0} // nothing but water: south-west and east
	}
	return roads
}

// Along a track that ends at the edge: the cart road narrows into a
// footpath at trackEnd and the footpath fades out at pathEnd (distances
// from the center, towards the edge's middle at sqrt3/2).
const (
	trackEnd = 0.58
	pathEnd  = 0.84
)

// track draws a village street with wheel ruts from the center out to dist
// along direction d.
func track(p pen, d int, dist float64) {
	ex, ey := edgeDir(d)
	p.line(0, 0.02, ex*dist, ey*dist+0.02, streetW, dirt)
	nx, ny := -ey*0.017, ex*0.017
	p.line(nx, ny, ex*dist+nx, ey*dist+ny, 0.008, dirtDark)
	p.line(-nx, -ny, ex*dist-nx, ey*dist-ny, 0.008, dirtDark)
}

// footpath draws a path from trackEnd that narrows to nothing at pathEnd.
func footpath(p pen, d int) {
	ex, ey := edgeDir(d)
	nx, ny := -ey, ex
	w0, w1 := streetW/2, 0.012
	a, b := trackEnd, pathEnd
	p.poly(dirt,
		ex*a+nx*w0, ey*a+ny*w0, ex*b+nx*w1, ey*b+ny*w1,
		ex*b-nx*w1, ey*b-ny*w1, ex*a-nx*w0, ey*a-ny*w0)
	p.ellipse(ex*b, ey*b, w1*1.5, w1, dirt)
}

func villageGround(p pen, rng *rand.Rand, c tileCtx) {
	meadowGround(p, rng, meadow, meadowLight, meadowDark, 22)
	for _, d := range villageRoads(c) {
		if c.way.Road[d] {
			continue // drawn with the main roads, over the seams (see wayGround)
		}
		if c.same[d] {
			track(p, d, 1.1) // on into the next village
			continue
		}
		track(p, d, trackEnd)
		footpath(p, d)
	}
	p.ellipse(0, 0.02, 0.3, 0.22, dirt)
	for _, pt := range scatter(rng, 12, 0.3) {
		p.ellipse(pt[0]*0.8, 0.02+pt[1]*0.5, 0.03, 0.015, dirtDark)
	}
}

func villageObjects(p pen, rng *rand.Rand, c tileCtx) []prop {
	var props []prop
	add := func(x, y float64, f func(pen)) {
		q := p.at(x, y)
		props = append(props, prop{y, func() { f(q) }})
	}

	// One building or feature per corner pocket.
	pockets := []func(x, y float64){
		func(x, y float64) { add(x, y, func(q pen) { cottage(q, 0.34, 0.13, 0.2, redCottage, true) }) },
		func(x, y float64) { add(x, y, func(q pen) { cottage(q, 0.32, 0.12, 0.2, redCottage, true) }) },
		func(x, y float64) { add(x, y, func(q pen) { cottage(q, 0.3, 0.12, 0.19, timberCottage, true) }) },
		func(x, y float64) { add(x, y, harbre) },
		func(x, y float64) {
			for i, o := range [][2]float64{{-0.06, -0.02}, {0.07, 0.03}} {
				r := rand.New(rand.NewPCG(rng.Uint64(), uint64(i)))
				h := 0.34 + rng.Float64()*0.08
				add(x+o[0], y+o[1], func(q pen) { birch(q, h, r) })
			}
		},
		func(x, y float64) {
			add(x, y, woodpile)
			r := rand.New(rand.NewPCG(rng.Uint64(), 0))
			add(x+0.1, y+0.05, func(q pen) { flowers(q, r, flowerWhite, flowerYellow, flowerBlue) })
		},
	}
	rng.Shuffle(len(pockets), func(i, j int) { pockets[i], pockets[j] = pockets[j], pockets[i] })
	for i, place := range pockets {
		x, y := cornerDir(i)
		if c.onCanal(x*0.52, y*0.52, 0.12) {
			continue // no room beside the canal
		}
		place(x*0.52, y*0.52)
	}

	// The well sweep stands in the yard, beside the roads.
	wx, wy := cornerDir(rng.IntN(6))
	if !c.onCanal(wx*0.13, wy*0.1+0.03, 0.04) {
		add(wx*0.13, wy*0.1+0.03, wellSweep)
	}

	// Roundpole fences along front edges that don't lead to another
	// village, and where a track leads out into the fields, a gate.
	fence := func(d int, from, to float64) {
		if c.wallEdge(d) {
			return // the town wall runs there
		}
		n := 0
		for t := from; t <= to; t += 0.035 {
			x, y := alongEdge(d, t, 0.84)
			stakes := n%4 == 0
			n++
			if c.onCanal(x, y, 0.03) {
				continue
			}
			add(x, y, func(q pen) { fenceSection(q, stakes) })
		}
	}
	ends := map[int]bool{}
	for _, d := range villageRoads(c) {
		ends[d] = !c.same[d] && !c.way.Road[d]
		if !ends[d] {
			continue
		}
		ex, ey := edgeDir(d)
		side := 1.0
		if rng.IntN(2) == 0 {
			side = -1
		}
		sx, sy := -ey*side, ex*side // beside the path
		switch c.near[d] {
		case core.Grain:
			x, y := alongEdge(d, 0.5, 0.84)
			props = append(props, prop{y, func() { fieldGate(p, x, y, d) }})
			if d != 4 && d != 5 { // a short stretch of fence either side
				fence(d, 0.3, 0.42)
				fence(d, 0.6, 0.7)
			}
		case core.Forest:
			add(ex*0.64+sx*0.08, ey*0.64+sy*0.08, woodpile)
		case core.Mountain:
			r := rand.New(rand.NewPCG(rng.Uint64(), 0))
			add(ex*0.7+sx*0.09, ey*0.7+sy*0.09, func(q pen) { cairn(q.scaled(0.8), r) })
		}
	}
	for _, d := range []int{4, 5} { // south-west, south-east
		end, road := ends[d] // end: the road stops here; road: there is one
		switch {
		case road && end && c.near[d] == core.Grain:
			fence(d, 0.2, 0.42) // with the gate in the gap
			fence(d, 0.6, 0.8)
		case road && c.way.Road[d] && !c.same[d], !road && c.way.Path[d]:
			fence(d, 0.2, 0.4) // with a gap for the road or path
			fence(d, 0.62, 0.8)
		case !road:
			fence(d, 0.2, 0.8)
		}
	}
	return props
}
