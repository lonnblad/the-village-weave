package ui

import (
	"image/color"
	"math/rand/v2"
)

// Grain: strips of rye on cleared land, typical of a Småland farm. One
// strip is ripe, one still green, one harvested with stooks drying. A
// dry-stone wall and a clearance cairn hold the stones picked from the soil.

const fieldTilt = 0.18 // the strips run slightly diagonally

// strip bounds in tile units, before tilt.
var grainStrips = [3][2]float64{{-1.05, -0.36}, {-0.27, 0.2}, {0.29, 1.05}}

func grainGround(p pen, rng *rand.Rand) {
	meadowGround(p, rng, meadow, meadowLight, meadowDark, 14)
	type look struct{ base, row, tick color.Color }
	looks := [3]look{
		{rye, ryeDark, ryeLight},
		{youngCrop, youngDark, ryeLight},
		{stubble, stubbleDot, ryeLight},
	}
	for i, s := range grainStrips {
		y0, y1 := s[0], s[1]
		l := looks[i]
		p.poly(l.base,
			-1.2, y0-fieldTilt*1.2, 1.2, y0+fieldTilt*1.2,
			1.2, y1+fieldTilt*1.2, -1.2, y1-fieldTilt*1.2)
		// Furrows and stalks along the strip.
		for y := y0 + 0.04; y < y1-0.02; y += 0.065 {
			p.line(-1.2, y-fieldTilt*1.2, 1.2, y+fieldTilt*1.2, 0.007, l.row)
			for x := -1.1; x < 1.1; x += 0.035 {
				jx := x + rng.Float64()*0.02
				yy := y + fieldTilt*jx - 0.012
				p.line(jx, yy, jx+0.004, yy-0.03, 0.005, l.tick)
			}
		}
	}
}

func grainObjects(p pen, rng *rand.Rand) []prop {
	var props []prop
	add := func(x, y float64, f func(pen)) {
		q := p.at(x, y)
		props = append(props, prop{y, func() { f(q) }})
	}
	// Dry-stone wall in the gap between the first two strips.
	wallY := (grainStrips[0][1] + grainStrips[1][0]) / 2
	for x := -0.95; x <= 0.95; x += 0.05 {
		y := wallY + fieldTilt*x
		if !insideHex(x, y, 0.86) {
			continue
		}
		r := rand.New(rand.NewPCG(rng.Uint64(), 0))
		w := 0.045 + rng.Float64()*0.02
		add(x, y, func(q pen) { fieldStone(q, w, r) })
		if rng.Float64() < 0.6 {
			r2 := rand.New(rand.NewPCG(rng.Uint64(), 0))
			add(x+0.02, y+0.001, func(q pen) { fieldStone(q.at(0, -0.035), 0.04, r2) })
		}
	}
	// Stooks in rows on the harvested strip.
	for _, row := range []float64{0.45, 0.68} {
		for x := -0.55; x <= 0.55; x += 0.2 {
			jx := x + (rng.Float64()*2-1)*0.03
			y := row + fieldTilt*jx
			if insideHex(jx, y, 0.8) {
				add(jx, y, stookProp)
			}
		}
	}
	// Clearance cairn with a birch in the corner of the green strip.
	{
		r := rand.New(rand.NewPCG(rng.Uint64(), 0))
		add(0.52, 0.02, func(q pen) { cairn(q, r) })
		r2 := rand.New(rand.NewPCG(rng.Uint64(), 0))
		add(0.6, -0.02, func(q pen) { birch(q, 0.4, r2) })
	}
	// Cornflowers along the margins.
	for _, pt := range [][2]float64{{-0.5, 0.24}, {0.05, 0.25}, {-0.2, -0.33}} {
		r := rand.New(rand.NewPCG(rng.Uint64(), 0))
		add(pt[0], pt[1]+fieldTilt*pt[0], func(q pen) { flowers(q, r, flowerBlue, flowerWhite) })
	}
	return props
}
