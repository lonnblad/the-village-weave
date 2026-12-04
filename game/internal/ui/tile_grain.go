package ui

import (
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// Grain: strips of rye on cleared land, typical of a Småland farm. Strips
// cycle between ripe, green and harvested (with stooks drying).
//
// The strips are laid out in board-wide coordinates, so neighboring grain
// tiles continue each other's fields. Edges that don't border another
// field get a grassy margin. A dry-stone wall built from the stones cleared
// out of the soil rings the land each homestead works (see stoneWalls); a
// lone field also gets a clearance cairn.

const (
	fieldTilt   = 0.18 // the strips run slightly diagonally
	fieldPeriod = 0.62 // strip plus grass margin
	fieldWidth  = 0.5
)

func grainGround(p pen, rng *rand.Rand, c tileCtx) {
	meadowGround(p, rng, meadow, meadowLight, meadowDark, 14)

	type look struct{ base, row, tick color.Color }
	looks := [3]look{
		{rye, ryeDark, ryeLight},
		{youngCrop, youngDark, ryeLight},
		{stubble, stubbleDot, ryeLight},
	}
	// v is the board-wide coordinate across the strips.
	yAt := func(x, v float64) float64 { return v + fieldTilt*(x+c.wx) - c.wy }
	vMin := c.wy - fieldTilt*c.wx - 1.6
	vMax := c.wy - fieldTilt*c.wx + 1.6
	for k := int(math.Floor(vMin / fieldPeriod)); float64(k)*fieldPeriod < vMax; k++ {
		v0 := float64(k) * fieldPeriod
		v1 := v0 + fieldWidth
		l := looks[mod(k, 3)]
		p.poly(l.base, -1.2, yAt(-1.2, v0), 1.2, yAt(1.2, v0), 1.2, yAt(1.2, v1), -1.2, yAt(-1.2, v1))
		for v := v0 + 0.04; v < v1-0.02; v += 0.065 {
			p.line(-1.2, yAt(-1.2, v), 1.2, yAt(1.2, v), 0.007, l.row)
			for x := -1.1; x < 1.1; x += 0.035 {
				jx := x + rng.Float64()*0.02
				yy := yAt(jx, v) - 0.012
				p.line(jx, yy, jx+0.004, yy-0.03, 0.005, l.tick)
			}
		}
	}
	for d := range 6 {
		if !c.same[d] {
			raggedBand(p, rng, d, 0.85, meadow)
		}
	}
	homeGround(p, rng, c, core.Grain, meadow)
}

func grainObjects(p pen, rng *rand.Rand, c tileCtx) []prop {
	var props []prop
	add := func(x, y float64, f func(pen)) {
		q := p.at(x, y)
		props = append(props, prop{y, func() { f(q) }})
	}

	props = append(props, stoneWalls(p, rng, c)...)

	// Stooks in rows on harvested strips, on a board-wide grid so rows line
	// up across tiles.
	vMin := c.wy - fieldTilt*c.wx - 1.6
	for k := int(math.Floor(vMin / fieldPeriod)); float64(k)*fieldPeriod < vMin+3.2; k++ {
		if mod(k, 3) != 2 {
			continue
		}
		for i, dv := range []float64{0.15, 0.36} {
			v := float64(k)*fieldPeriod + dv
			off := float64(i) * 0.1
			start := math.Ceil((c.wx-1.0-off)/0.2)*0.2 + off - c.wx
			for x := start; x < 1.0; x += 0.2 {
				y := v + fieldTilt*(x+c.wx) - c.wy
				n, d := hexNorm(x, y)
				if n > 0.95 || (!c.same[d] && n > 0.78) || ((c.wall[d] || c.wallNear[d]) && n > 0.8) || c.homeClear(x, y, 0.04) || c.onWay(x, y, 0.04) {
					continue
				}
				add(x, y, stookProp)
			}
		}
	}

	// A lone field keeps a clearance cairn and a birch in one corner.
	if c.connections() <= 1 && !c.hasHome() && !c.hasRoad() {
		corner := rng.IntN(6)
		for c.same[corner] || c.same[(corner+5)%6] {
			corner = (corner + 1) % 6
		}
		x, y := cornerDir(corner)
		x, y = x*0.55, y*0.55
		r := rand.New(rand.NewPCG(rng.Uint64(), 0))
		add(x, y, func(q pen) { cairn(q, r) })
		r2 := rand.New(rand.NewPCG(rng.Uint64(), 0))
		add(x+0.08, y-0.04, func(q pen) { birch(q, 0.4, r2) })
	}

	props = append(props, homeProps(rng, c, core.Grain, p.at)...)

	// Cornflowers and daisies in the margins.
	for d := range 6 {
		if c.same[d] || rng.Float64() < 0.4 {
			continue
		}
		x, y := alongEdge(d, 0.2+rng.Float64()*0.6, 0.8)
		r := rand.New(rand.NewPCG(rng.Uint64(), 0))
		if c.onWay(x, y, 0.03) {
			continue
		}
		add(x, y, func(q pen) { flowers(q, r, flowerBlue, flowerWhite) })
	}
	return props
}

func mod(a, n int) int { return ((a % n) + n) % n }
