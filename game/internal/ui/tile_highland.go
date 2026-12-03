package ui

import (
	"math"
	"math/rand/v2"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// Mountain: Småland's rocky highland. Rounded granite hills with lichen
// and moss, heather on the heath, and spruces clinging to the slopes. No
// alpine peaks, but the rock the region is known for.
//
// Neighboring mountain tiles join into a ridge: a chain of hills runs from
// the center towards each such neighbor, with a low saddle at the edge and
// bare bedrock underneath, so a line of mountain tiles reads as one ridge.
//
// The more mountain neighbors a tile has, the bigger it gets: the summit
// grows taller and wider, and in the heart of a cluster (three or more
// mountain neighbors) the ground is bare rock and scree, with heath only
// along edges that face other land. A cluster becomes one massif.

// massifThreshold is how many mountain neighbors turn a tile's ground to
// bare rock.
const massifThreshold = 3

func highlandGround(p pen, rng *rand.Rand, c tileCtx) {
	n := c.connections()
	if n >= massifThreshold {
		rockGround(p, rng)
		// Heath only along the edges that face other land.
		for d := range 6 {
			if !c.same[d] {
				edgeBand(p, d, 0.8, heath)
				for range 4 {
					x, y := alongEdge(d, 0.1+rng.Float64()*0.8, 0.88+rng.Float64()*0.08)
					p.ellipse(x, y, 0.035, 0.022, heather)
				}
			}
		}
		return
	}

	meadowGround(p, rng, heath, mossLight, heathDark, 18)
	for _, pt := range scatter(rng, 14, 0.95) {
		p.ellipse(pt[0], pt[1], 0.03+rng.Float64()*0.03, 0.02+rng.Float64()*0.02, heather)
	}
	for _, pt := range scatter(rng, 8, 0.9) {
		p.ellipse(pt[0], pt[1], 0.07, 0.045, rockMid) // flat bedrock
		p.ellipse(pt[0]-0.015, pt[1]-0.01, 0.045, 0.025, rockLit)
	}
	// A broad band of bedrock along the ridge towards each mountain
	// neighbor, so no green shows between the hills.
	for d := range 6 {
		if !c.same[d] {
			continue
		}
		ex, ey := edgeDir(d)
		for t := 0.0; t <= 1.05; t += 0.06 {
			x, y := ex*t, ey*t
			p.ellipse(x, y, 0.3, 0.2, rockMid)
			p.ellipse(x-0.04, y-0.03, 0.18, 0.1, rockLit)
		}
	}
}

// rockGround paints bare granite with scree, cracks and lichen.
func rockGround(p pen, rng *rand.Rand) {
	p.rect(-1.2, -1.2, 2.4, 2.4, rockMid)
	for _, pt := range scatter(rng, 22, 1.1) {
		c := rockLit
		if rng.IntN(3) == 0 {
			c = rockDark
		}
		p.ellipse(pt[0], pt[1], 0.08+rng.Float64()*0.14, 0.05+rng.Float64()*0.08, c)
	}
	for _, pt := range scatter(rng, 40, 1.0) {
		p.ellipse(pt[0], pt[1], 0.018, 0.012, rockDark) // scree
		p.ellipse(pt[0]-0.004, pt[1]-0.004, 0.011, 0.007, rockLit)
	}
	for _, pt := range scatter(rng, 8, 0.9) {
		p.polyline(0.008, rockCrack, pt[0], pt[1], pt[0]+0.08, pt[1]+0.02, pt[0]+0.14, pt[1]-0.01)
	}
	for _, pt := range scatter(rng, 12, 0.9) {
		p.circle(pt[0], pt[1], 0.012, lichen)
	}
}

// hill draws a granite hill (a "berg") with a sunny and a shaded side,
// sheet joints, lichen, and moss at its foot when mossy. peak shapes the
// outline: around 0.6 is a rounded dome, above 1 a pointed mountain.
// Origin at the base center.
func hill(p pen, w, h float64, mossy bool, peak float64, rng *rand.Rand) {
	if mossy {
		p.ellipse(w*0.12, 0.005, w*0.58, w*0.12, shadow)
	}
	ax := (rng.Float64()*2 - 1) * w * 0.08 // where the sunlit side ends

	// Silhouette: a rounded dome with a slightly lumpy outline.
	const n = 16
	var sil, lit, shade []float64
	for i := 0; i <= n; i++ {
		t := float64(i)/n*2 - 1
		x := t * w / 2
		y := -h * math.Pow(1-t*t, peak) * (1 + (rng.Float64()*2-1)*0.035)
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
		half := w / 2 * math.Sqrt(1-math.Pow(f, 1/peak)) * 0.8
		x0 := -half + rng.Float64()*w*0.1
		p.polyline(0.006, rockCrack, x0, y+h*0.03, x0+half*0.5, y, x0+half*0.9, y+h*0.015)
	}
	// Lichen spots and moss at the foot.
	for range 7 {
		x := (rng.Float64()*2 - 1) * w * 0.3
		y := -h * (0.15 + rng.Float64()*0.6)
		p.circle(x, y, 0.007+rng.Float64()*0.008, lichen)
	}
	if mossy {
		p.ellipse(-w*0.3, -h*0.06, w*0.16, h*0.06, moss)
		p.ellipse(w*0.32, -h*0.04, w*0.1, h*0.05, moss)
	}
}

func highlandObjects(p pen, rng *rand.Rand, c tileCtx) []prop {
	var props []prop
	add := func(x, y float64, f func(pen)) {
		q := p.at(x, y)
		props = append(props, prop{y, func() { f(q) }})
	}
	massif := c.connections() >= massifThreshold
	addPeak := func(x, y, w, h, peak float64) {
		r := rand.New(rand.NewPCG(rng.Uint64(), 0))
		add(x, y, func(q pen) { hill(q, w, h, !massif, peak, r) })
	}
	addHill := func(x, y, w, h float64) { addPeak(x, y, w, h, 0.6) }

	n := float64(c.connections())
	switch {
	case n == 0:
		addHill(-0.32, -0.15, 0.7, 0.5)
		addHill(0.34, -0.05, 0.62, 0.42)
		addHill(0.0, 0.3, 0.9, 0.62)

	case massif:
		// Deep in a cluster: one great peak per tile, so wide that its flanks
		// run into the neighboring tiles' peaks and the whole cluster reads
		// as a single mountain. The more mountain neighbors, the taller.
		// Peaks are taller than the distance between rows of tiles
		// (1.5 × the squash), so each row's peaks rise over the feet of the
		// row behind and no flat ground shows between them.
		addPeak(0, 0.04, min(1.95, 1.7+0.05*n), 1.12+0.06*n+rng.Float64()*0.12, 0.9+rng.Float64()*0.4)
		if !c.same[core.SouthEast] || !c.same[core.SouthWest] {
			addHill(0.2, 0.4, 0.46, 0.26) // a foothill on the open front
		}

	default:
		// A ridge: low saddles near the shared edges, shoulders halfway, and
		// a summit in the middle, all growing with the number of mountain
		// neighbors. Sizes vary and the hills step slightly off the ridge
		// line so it doesn't read as a row of teeth. Saddles and shoulders go
		// first so the summit is drawn on top when they share a ground line.
		for d := range 6 {
			if !c.same[d] {
				continue
			}
			ex, ey := edgeDir(d)
			px, py := -ey, ex // across the ridge
			o := (rng.Float64()*2 - 1) * 0.06
			addHill(ex*0.8+px*o, ey*0.8+py*o, 0.42+0.04*n+rng.Float64()*0.08, 0.22+0.05*n+rng.Float64()*0.08)
			o = (rng.Float64()*2 - 1) * 0.07
			addHill(ex*0.47+px*o, ey*0.47+py*o, 0.5+0.05*n+rng.Float64()*0.12, 0.34+0.07*n+rng.Float64()*0.12)
		}
		addHill(0, 0.02, 0.74+0.07*n, 0.56+0.1*n+rng.Float64()*0.1)
		// A small knoll in front of the summit for depth.
		if !c.same[core.SouthEast] && !c.same[core.SouthWest] {
			addHill(0.14, 0.3, 0.34, 0.2)
		}
	}

	// Spruces and boulders on the open sides.
	for d := range 6 {
		if c.same[d] {
			continue
		}
		ex, ey := edgeDir(d)
		if c.connections() == 0 && (d == 0 || d == 3) {
			continue // the classic layout already fills these sides
		}
		h := 0.3 + rng.Float64()*0.12
		f := 0.62 + rng.Float64()*0.12
		add(ex*f, ey*f, func(q pen) { spruce(q, h) })
	}
	for i := range 6 {
		if rng.Float64() < 0.5 {
			continue
		}
		x, y := cornerDir(i)
		_, d := hexNorm(x, y)
		if c.same[d] {
			continue
		}
		r := rand.New(rand.NewPCG(rng.Uint64(), 0))
		size := 0.05 + rng.Float64()*0.03
		add(x*0.68, y*0.68, func(q pen) { boulder(q, size, false, r) })
	}
	return props
}
