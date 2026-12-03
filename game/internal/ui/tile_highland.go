package ui

import (
	"math"
	"math/rand/v2"
)

// Mountain: Småland's rocky highland. Rounded granite hills with lichen
// and moss, heather on the heath, and spruces clinging to the slopes. No
// alpine peaks, but the rock the region is known for.

func highlandGround(p pen, rng *rand.Rand) {
	meadowGround(p, rng, heath, mossLight, heathDark, 18)
	for _, pt := range scatter(rng, 14, 0.95) {
		p.ellipse(pt[0], pt[1], 0.03+rng.Float64()*0.03, 0.02+rng.Float64()*0.02, heather)
	}
	for _, pt := range scatter(rng, 8, 0.9) {
		p.ellipse(pt[0], pt[1], 0.07, 0.045, rockMid) // flat bedrock
		p.ellipse(pt[0]-0.015, pt[1]-0.01, 0.045, 0.025, rockLit)
	}
}

// hill draws a rounded granite hill (a "berg") with a sunny and a shaded
// side, sheet joints, lichen and moss at its foot. Origin at the base center.
func hill(p pen, w, h float64, rng *rand.Rand) {
	p.ellipse(w*0.12, 0.005, w*0.58, w*0.12, shadow)
	ax := (rng.Float64()*2 - 1) * w * 0.08 // where the sunlit side ends

	// Silhouette: a rounded dome with a slightly lumpy outline.
	const n = 16
	var sil, lit, shade []float64
	for i := 0; i <= n; i++ {
		t := float64(i)/n*2 - 1
		x := t * w / 2
		y := -h * math.Pow(1-t*t, 0.6) * (1 + (rng.Float64()*2-1)*0.035)
		sil = append(sil, x, y)
		if x <= ax+w*0.02 {
			lit = append(lit, x, y)
		}
		if x >= ax-w*0.02 {
			shade = append(shade, x, y)
		}
	}
	p.poly(rockMid, sil...)
	// Sunlit side: from the left base over the crown, then back down inside.
	lit = append(lit, ax-w*0.02, -h*0.55, ax-w*0.12, -h*0.15, -w*0.42, 0)
	p.poly(rockLit, lit...)
	// Shaded side: from the crown down the right flank.
	shade = append(shade, w*0.3, 0, ax+w*0.14, -h*0.3, ax+w*0.05, -h*0.7)
	p.poly(rockDark, shade...)

	// Sheet joints: curved cracks following the dome.
	for k := range 3 {
		f := 0.3 + float64(k)*0.2
		y := -h * f
		half := w / 2 * math.Sqrt(1-math.Pow(f, 1/0.6)) * 0.8
		x0 := -half + rng.Float64()*w*0.1
		p.polyline(0.006, rockCrack, x0, y+h*0.03, x0+half*0.5, y, x0+half*0.9, y+h*0.015)
	}
	// Lichen spots and moss at the foot.
	for range 7 {
		x := (rng.Float64()*2 - 1) * w * 0.3
		y := -h * (0.15 + rng.Float64()*0.6)
		p.circle(x, y, 0.007+rng.Float64()*0.008, lichen)
	}
	p.ellipse(-w*0.3, -h*0.06, w*0.16, h*0.06, moss)
	p.ellipse(w*0.32, -h*0.04, w*0.1, h*0.05, moss)
}

func highlandObjects(p pen, rng *rand.Rand) []prop {
	var props []prop
	add := func(x, y float64, f func(pen)) {
		q := p.at(x, y)
		props = append(props, prop{y, func() { f(q) }})
	}
	hills := []struct{ x, y, w, h float64 }{
		{-0.32, -0.15, 0.7, 0.5},
		{0.34, -0.05, 0.62, 0.42},
		{0.0, 0.3, 0.9, 0.62},
	}
	for _, hl := range hills {
		r := rand.New(rand.NewPCG(rng.Uint64(), 0))
		add(hl.x, hl.y, func(q pen) { hill(q, hl.w, hl.h, r) })
	}
	spruces := [][2]float64{{-0.62, 0.05}, {-0.55, 0.42}, {0.62, 0.3}, {0.5, -0.45}, {-0.05, -0.55}, {0.55, 0.55}}
	for _, pt := range spruces {
		h := 0.3 + rng.Float64()*0.12
		add(pt[0], pt[1], func(q pen) { spruce(q, h) })
	}
	for _, pt := range [][2]float64{{-0.35, 0.6}, {0.3, 0.68}, {-0.7, -0.25}} {
		r := rand.New(rand.NewPCG(rng.Uint64(), 0))
		size := 0.05 + rng.Float64()*0.03
		add(pt[0], pt[1], func(q pen) { boulder(q, size, false, r) })
	}
	return props
}
