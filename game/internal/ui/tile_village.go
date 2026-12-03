package ui

import "math/rand/v2"

// City: a small Småland village (by) of the 1600s–1700s. Low log cottages
// with sod roofs, some painted falu red and some weathered timber, a
// storehouse (härbre) on stone footings, a well sweep, a roundpole fence,
// and birches around a trodden yard.

func villageGround(p pen, rng *rand.Rand) {
	meadowGround(p, rng, meadow, meadowLight, meadowDark, 22)
	// Trodden yard and paths leading off the tile.
	p.polyline(0.13, dirt, -0.1, 0.05, -0.45, 0.45, -0.6, 0.95)
	p.polyline(0.11, dirt, 0.05, 0.0, 0.5, 0.2, 1.0, 0.35)
	p.ellipse(-0.02, 0.05, 0.3, 0.2, dirt)
	for _, pt := range scatter(rng, 12, 0.3) {
		p.ellipse(pt[0]*0.8, 0.05+pt[1]*0.5, 0.03, 0.015, dirtDark)
	}
}

func villageObjects(p pen, rng *rand.Rand) []prop {
	var props []prop
	add := func(x, y float64, f func(pen)) {
		q := p.at(x, y)
		props = append(props, prop{y, func() { f(q) }})
	}
	add(-0.3, -0.28, func(q pen) { cottage(q, 0.42, 0.15, 0.24, redCottage, true) })
	add(0.38, -0.2, func(q pen) { cottage(q, 0.34, 0.13, 0.22, timberCottage, true) })
	add(0.22, 0.48, func(q pen) { cottage(q, 0.38, 0.14, 0.22, redCottage, true) })
	add(-0.5, 0.2, harbre)
	add(0.02, 0.1, wellSweep)
	add(0.0, -0.27, woodpile)

	// Roundpole fence along the lower left.
	n := 0
	for t := 0.0; t <= 1.0; t += 0.075 {
		x := -0.78 + t*0.5
		y := 0.42 + t*0.38
		if !insideHex(x, y, 0.86) {
			continue
		}
		stakes := n%3 == 0
		n++
		add(x, y, func(q pen) { fenceSection(q, stakes) })
	}

	for _, pt := range [][2]float64{{-0.7, -0.15}, {0.66, 0.1}, {-0.05, -0.62}} {
		r := rand.New(rand.NewPCG(rng.Uint64(), 0))
		h := 0.36 + rng.Float64()*0.08
		add(pt[0], pt[1], func(q pen) { birch(q, h, r) })
	}
	for _, pt := range [][2]float64{{-0.15, 0.62}, {0.6, -0.42}, {-0.62, -0.38}, {0.4, 0.05}} {
		r := rand.New(rand.NewPCG(rng.Uint64(), 0))
		add(pt[0], pt[1], func(q pen) { flowers(q, r, flowerWhite, flowerYellow, flowerBlue) })
	}
	return props
}
