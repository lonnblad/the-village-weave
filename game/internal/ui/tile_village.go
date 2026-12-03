package ui

import "math/rand/v2"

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

func villageRoads(c tileCtx) []int {
	var roads []int
	for d := range 6 {
		// A town only takes roads in from some directions (see townGate).
		if c.same[d] && (!c.townNear[d] || townGate((d+3)%6)) {
			roads = append(roads, d)
		}
	}
	if len(roads) == 0 {
		// A lone village still has tracks leading out across the fields.
		roads = []int{4, 0} // south-west and east
	}
	return roads
}

func villageGround(p pen, rng *rand.Rand, c tileCtx) {
	meadowGround(p, rng, meadow, meadowLight, meadowDark, 22)
	for _, d := range villageRoads(c) {
		ex, ey := edgeDir(d)
		p.line(0, 0.02, ex*1.1, ey*1.1+0.02, 0.15, dirt)
		// Wheel ruts.
		nx, ny := -ey*0.035, ex*0.035
		p.line(nx, ny, ex*1.1+nx, ey*1.1+ny, 0.008, dirtDark)
		p.line(-nx, -ny, ex*1.1-nx, ey*1.1-ny, 0.008, dirtDark)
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
		place(x*0.52, y*0.52)
	}

	// The well sweep stands in the yard, beside the roads.
	wx, wy := cornerDir(rng.IntN(6))
	add(wx*0.13, wy*0.1+0.03, wellSweep)

	// Roundpole fences along front edges that don't lead to another village.
	isRoad := map[int]bool{}
	for _, d := range villageRoads(c) {
		isRoad[d] = true
	}
	for _, d := range []int{4, 5} { // south-west, south-east
		if isRoad[d] {
			continue
		}
		n := 0
		for t := 0.2; t <= 0.8; t += 0.035 {
			x, y := alongEdge(d, t, 0.84)
			stakes := n%4 == 0
			n++
			add(x, y, func(q pen) { fenceSection(q, stakes) })
		}
	}
	return props
}
