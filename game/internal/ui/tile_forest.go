package ui

import (
	"math/rand/v2"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// Forest: Småland mixed woodland. Mostly spruce, with pines and birches,
// mossy granite boulders and lingonberry patches.
//
// Towards a neighboring forest the trees run right up to the edge so the
// canopy continues unbroken. Elsewhere the wood thins into a grassy fringe
// where birches take over, as at a real forest edge.

func forestGround(p pen, rng *rand.Rand, c tileCtx) {
	meadowGround(p, rng, moss, mossLight, mossDark, 30)
	for _, pt := range scatter(rng, 10, 0.9) {
		p.ellipse(pt[0], pt[1], 0.05, 0.03, mossDark) // needle litter
	}
	for d := range 6 {
		if c.near[d] == 0 {
			edgeBand(p, d, 0.9, meadowLight)
		}
	}
	homeGround(p, rng, c, core.Forest, meadow)
}

func forestObjects(p pen, rng *rand.Rand, c tileCtx) []prop {
	var props []prop
	add := func(x, y float64, f func(pen)) {
		q := p.at(x, y)
		props = append(props, prop{y, func() { f(q) }})
	}
	for _, pt := range jitterGrid(rng, 0.27, 0.06, 1.0) {
		n, d := hexNorm(pt[0], pt[1])
		limit := 0.82
		switch {
		case c.wall[d] || c.wallNear[d]:
			limit = 0.84 // inside the wall
		case c.same[d]:
			limit = 0.97
		case c.landSeam(d):
			limit = 0.88 // up to the shared grass strip
		}
		if n > limit || c.homeClear(pt[0], pt[1], 0.05) || c.onWay(pt[0], pt[1], 0.07) {
			continue
		}
		fringe := !c.same[d] && n > 0.58
		if !fringe && rng.Float64() < 0.1 {
			continue // small clearings
		}
		spruceP, pineP := 0.58, 0.8
		if fringe {
			spruceP, pineP = 0.25, 0.45
		}
		h := 0.42 + rng.Float64()*0.16
		switch roll := rng.Float64(); {
		case roll < spruceP:
			add(pt[0], pt[1], func(q pen) { spruce(q, h) })
		case roll < pineP:
			r := rand.New(rand.NewPCG(rng.Uint64(), 0))
			add(pt[0], pt[1], func(q pen) { pine(q, h+0.05, r) })
		default:
			r := rand.New(rand.NewPCG(rng.Uint64(), 0))
			add(pt[0], pt[1], func(q pen) { birch(q, h-0.04, r) })
		}
	}
	for _, pt := range scatter(rng, 2, 0.7) {
		r := rand.New(rand.NewPCG(rng.Uint64(), 0))
		if c.homeClear(pt[0], pt[1], 0.05) || c.onWay(pt[0], pt[1], 0.08) {
			continue
		}
		size := 0.07 + rng.Float64()*0.03
		add(pt[0], pt[1], func(q pen) { boulder(q, size, true, r) })
	}
	for _, pt := range scatter(rng, 4, 0.8) {
		r := rand.New(rand.NewPCG(rng.Uint64(), 0))
		if c.homeClear(pt[0], pt[1], 0) || c.onWay(pt[0], pt[1], 0.03) {
			continue
		}
		add(pt[0], pt[1], func(q pen) { berries(q, r) })
	}
	props = append(props, stoneWalls(p, rng, c)...)
	props = append(props, homeProps(rng, c, core.Forest, p.at)...)
	return append(props, strays(p, rng, c)...)
}
