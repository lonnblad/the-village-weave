package ui

import "math/rand/v2"

// Forest: Småland mixed woodland. Mostly spruce, with pines and birches,
// mossy granite boulders and lingonberry patches.

func forestGround(p pen, rng *rand.Rand) {
	meadowGround(p, rng, moss, mossLight, mossDark, 30)
	for _, pt := range scatter(rng, 10, 0.9) {
		p.ellipse(pt[0], pt[1], 0.05, 0.03, mossDark) // needle litter
	}
}

func forestObjects(p pen, rng *rand.Rand) []prop {
	var props []prop
	add := func(x, y float64, f func(pen)) {
		q := p.at(x, y)
		props = append(props, prop{y, func() { f(q) }})
	}
	for _, pt := range jitterGrid(rng, 0.27, 0.06, 0.8) {
		if rng.Float64() < 0.1 {
			continue // small clearings
		}
		h := 0.42 + rng.Float64()*0.16
		switch roll := rng.Float64(); {
		case roll < 0.58:
			add(pt[0], pt[1], func(q pen) { spruce(q, h) })
		case roll < 0.8:
			r := rand.New(rand.NewPCG(rng.Uint64(), 0))
			add(pt[0], pt[1], func(q pen) { pine(q, h+0.05, r) })
		default:
			r := rand.New(rand.NewPCG(rng.Uint64(), 0))
			add(pt[0], pt[1], func(q pen) { birch(q, h-0.04, r) })
		}
	}
	for _, pt := range scatter(rng, 2, 0.7) {
		r := rand.New(rand.NewPCG(rng.Uint64(), 0))
		size := 0.07 + rng.Float64()*0.03
		add(pt[0], pt[1], func(q pen) { boulder(q, size, true, r) })
	}
	for _, pt := range scatter(rng, 4, 0.8) {
		r := rand.New(rand.NewPCG(rng.Uint64(), 0))
		add(pt[0], pt[1], func(q pen) { berries(q, r) })
	}
	return props
}
