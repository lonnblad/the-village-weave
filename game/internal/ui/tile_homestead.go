package ui

import (
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// Homesteads: a farm, forest or mountain tile next to a settlement has a
// homestead on the side facing it (see core.Homesteads). The work is never
// done from a lone building: each homestead is a small group of a workplace,
// a cottage and a store around a trodden yard, with a footpath towards the
// settlement.
//
//	croft         a falu red cottage and a grey timber barn (lada); in the
//	              forest a small field cleared beside it, on a farm a stand
//	              of trees left in the fields
//	windmill      a post mill (stubbmölla) with the miller's cottage and a
//	              storehouse for the grain
//	charcoal kiln a smoking kolmila with the collier's turf hut and a
//	              charcoal shed, and stacked billets waiting their turn
//	sawmill       an open saw shed over a log on the trestle, with the
//	              sawyer's cottage, stacked planks drying on stickers and
//	              logs waiting
//	mine          an adit into the rock under a timber frame, an ore cart
//	              on its rails, a spoil heap and the miner's cottage
//	ironworks     a stone blast furnace glowing at its foot, with the
//	              charcoal shed, a heap of ore and the founder's cottage
//	farmstead     a croft grown into a gård: a two-storey house, a barn
//	              and stacked firewood round the yard
//	forestry      a forest croft grown into a skogsgård: the cottage and
//	              barn, a log pile, planks drying and stacked firewood
//	quarry        a stepped cut in the rock with a wooden derrick, stacked
//	              blocks, the stonecutter's cottage and a tool shed

const (
	homeDist = 0.44 // from the tile's center towards the settlement
	homeR    = 0.3  // how far the homestead's own ground reaches
)

func (c tileCtx) hasHome() bool { return c.home.Trade != core.NoTrade }

// homeCenter returns the middle of the homestead's yard: towards its
// settlement, or where a main road crosses the tile, beside the road on the
// side nearest the settlement.
func (c tileCtx) homeCenter() (x, y float64) {
	ex, ey := edgeDir(c.home.Dir)
	if !c.hasRoad() && !c.hasCanal() {
		return ex * homeDist, ey * homeDist
	}
	sx, sy := ex*sqrt3/2, ey*sqrt3/2 // where the settlement is
	best, bestX, bestY := math.Inf(1), 0.0, 0.0
	for i := range 24 {
		// Round the tile, and a little further out between a canal's arms.
		a, dist := float64(i%12)*math.Pi/6, homeDist
		if i >= 12 {
			if !c.hasCanal() {
				break
			}
			dist = homeDist + 0.08
		}
		px, py := math.Cos(a)*dist, math.Sin(a)*dist
		score := math.Hypot(px-sx, py-sy)
		if c.hasRoad() {
			if d, _, _ := c.roadDist(px, py); d < homeR+0.07 {
				score += 10 - d // only if nothing else is clear of the road
			}
		}
		if c.onCanal(px, py, homeR) {
			score += 5 // nor of the canal
		}
		if score < best {
			best, bestX, bestY = score, px, py
		}
	}
	return bestX, bestY
}

// homeDir returns the unit vector from the tile's center towards the
// homestead.
func (c tileCtx) homeDir() (x, y float64) {
	hx, hy := c.homeCenter()
	l := math.Hypot(hx, hy)
	return hx / l, hy / l
}

// homeExtra returns the center and radius of the extra ground a croft
// keeps on its tile's inner side: a field cleared in the forest, or a stand
// of trees left among the fields. A road leaves no room for it.
func (c tileCtx) homeExtra() (x, y, r float64, ok bool) {
	if c.home.Trade != core.Croft {
		return 0, 0, 0, false
	}
	nx, ny := c.homeDir()
	x, y, r = -nx*0.24, -ny*0.24, 0.17
	if c.onCanal(x, y, r) {
		return 0, 0, 0, false
	}
	if c.hasRoad() {
		if d, _, _ := c.roadDist(x, y); d < r+roadW {
			return 0, 0, 0, false
		}
	}
	return x, y, r, true
}

// homeClear reports whether the ground point (x, y) belongs to the
// homestead, widened by margin, so the tile keeps its own trees and stooks
// off it. The clear ground reaches further towards the viewer, so what
// stands in front doesn't hide the buildings.
func (c tileCtx) homeClear(x, y, margin float64) bool {
	if !c.hasHome() {
		return false
	}
	hx, hy := c.homeCenter()
	dy := y - hy
	if dy > 0 {
		dy *= 0.6
	}
	if math.Hypot(x-hx, dy) < homeR+margin {
		return true
	}
	fx, fy, fr, ok := c.homeExtra()
	return ok && math.Hypot((x-fx)*0.85, y-fy) < fr+margin
}

// homeGround paints the homestead's ground on a flat tile: a ragged patch
// of clr and the yard. Its path is drawn with the roads (see homePath).
func homeGround(p pen, rng *rand.Rand, c tileCtx, own core.TileType, clr color.Color) {
	if !c.hasHome() {
		return
	}
	hx, hy := c.homeCenter()
	// The clear ground, reaching further in front (see homeClear).
	ry := homeR * 1.3
	cy := hy + homeR*0.3
	p.ellipse(hx, cy, homeR, ry, clr)
	for i := range 12 {
		a := float64(i)/12*2*math.Pi + rng.Float64()*0.4
		r := 0.05 + rng.Float64()*0.05
		p.ellipse(hx+math.Cos(a)*homeR*0.92, cy+math.Sin(a)*ry*0.9, r, r*0.8, clr)
	}
	if fx, fy, fr, ok := c.homeExtra(); ok {
		if own == core.Forest {
			smallField(p, rng, fx, fy, fr)
		} else {
			p.ellipse(fx, fy, fr*1.1, fr*0.85, meadow)
			p.ellipse(fx-0.04, fy+0.02, fr*0.6, fr*0.4, mossLight)
		}
	}
	switch c.home.Trade {
	case core.CharcoalKiln, core.Ironworks:
		kx, ky := hx-0.12, hy+0.03
		p.ellipse(kx, ky, 0.2, 0.13, sootGround)
	case core.Sawmill:
		p.ellipse(hx-0.13, hy-0.01, 0.19, 0.11, sawdust)
		for _, pt := range scatter(rng, 5, 0.13) {
			p.ellipse(hx-0.13+pt[0], hy-0.01+pt[1]*0.6, 0.025, 0.012, sawdustLight)
		}
	}
	p.ellipse(hx, hy+0.02, 0.17, 0.11, dirt)
	for _, pt := range scatter(rng, 6, 0.12) {
		p.ellipse(hx+pt[0], hy+0.02+pt[1]*0.6, 0.02, 0.01, dirtDark)
	}
}

// homePath draws the homestead's paths: to the nearest point of a main
// road on its tile, or else out across the edge towards its settlement,
// where the village carries it on; and from a croft to each windmill or
// kiln it works, which carries it on to its own yard.
func homePath(p pen, c tileCtx) {
	if !c.hasHome() {
		return
	}
	for _, line := range c.homePathLines() {
		gravel(p, line, pathW, false)
	}
}

// homePathLines returns the homestead's paths as ground points: its own,
// then one to each workshop it works.
func (c tileCtx) homePathLines() [][][2]float64 {
	hx, hy := c.homeCenter()
	edge := func(d int) [][2]float64 {
		ex, ey := edgeDir(d)
		return [][2]float64{{hx, hy + 0.02}, {ex * 0.62, ey * 0.62}, {ex * 1.1, ey * 1.1}}
	}
	var out [][][2]float64
	if c.hasRoad() {
		_, rx, ry := c.roadDist(hx, hy)
		out = append(out, [][2]float64{{hx, hy + 0.02}, {rx, ry}})
	} else {
		out = append(out, edge(c.home.Dir))
	}
	for d, shop := range c.shops {
		if shop {
			out = append(out, edge(d))
		}
	}
	return out
}

// offPath moves a building's ground point (x, y) sideways if it would
// stand on the homestead's path or hide it: a building covers the ground
// behind it up to about its height.
// placed are the ground points of the buildings already set down, which a
// moved building keeps clear of.
func (c tileCtx) offPath(x, y float64, placed [][2]float64) (float64, float64) {
	var pts [][2]float64
	for _, line := range c.homePathLines() {
		for i := 0; i+1 < len(line); i++ {
			a, b := line[i], line[i+1]
			n := int(math.Hypot(b[0]-a[0], b[1]-a[1])/0.02) + 1
			for k := range n + 1 {
				t := float64(k) / float64(n)
				px, py := a[0]+(b[0]-a[0])*t, a[1]+(b[1]-a[1])*t
				if nrm, _ := hexNorm(px, py); nrm < 1 {
					pts = append(pts, [2]float64{px, py})
				}
			}
		}
	}
	hides := func(x, y float64) bool {
		for _, pt := range pts {
			if math.Abs(pt[0]-x) < 0.17 && pt[1] > y-0.4 && pt[1] < y+0.06 {
				return true
			}
		}
		return false
	}
	if !hides(x, y) {
		return x, y
	}
	crowds := func(x, y float64) bool {
		for _, q := range placed {
			if math.Abs(x-q[0]) < 0.25 && math.Abs(y-q[1]) < 0.15 {
				return true
			}
		}
		return false
	}
	for r := 0.03; r < 0.4; r += 0.03 {
		for k := range 8 {
			a := float64(k) * math.Pi / 4
			nx, ny := x+math.Cos(a)*r, y+math.Sin(a)*r*0.6
			if n, _ := hexNorm(nx, ny); n < 0.82 && !hides(nx, ny) && !crowds(nx, ny) {
				return nx, ny
			}
		}
	}
	return x, y
}

// smallField is a croft's patch of rye in a forest clearing, with its
// strips running across.
func smallField(p pen, rng *rand.Rand, x, y, r float64) {
	p.ellipse(x, y, r*1.25, r*0.95, meadow)
	w, h := r*1.6, r*1.1
	p.poly(rye, x-w/2, y-h/2+0.02, x+w/2, y-h/2-0.02, x+w/2, y+h/2-0.02, x-w/2, y+h/2+0.02)
	for v := -h/2 + 0.03; v < h/2-0.01; v += 0.04 {
		p.line(x-w/2+0.01, y+v+0.02, x+w/2-0.01, y+v-0.02, 0.006, ryeDark)
	}
	for range 14 {
		tx := x + (rng.Float64()-0.5)*w*0.9
		ty := y + (rng.Float64()-0.5)*h*0.8
		p.line(tx, ty, tx+0.004, ty-0.025, 0.005, ryeLight)
	}
}

// homeProps returns the homestead's buildings and things. lift returns the
// upright pen standing at a ground point (on a mountain, raised onto the
// terrain).
func homeProps(rng *rand.Rand, c tileCtx, own core.TileType, lift func(x, y float64) pen) []prop {
	if !c.hasHome() {
		return nil
	}
	var props []prop
	var placed [][2]float64
	hx, hy := c.homeCenter()
	add := func(dx, dy float64, f func(pen)) {
		x, y := c.offPath(hx+dx, hy+dy, placed)
		placed = append(placed, [2]float64{x, y})
		q := lift(x, y)
		props = append(props, prop{y, func() { f(q) }})
	}
	addAt := func(x, y float64, f func(pen)) {
		q := lift(x, y)
		props = append(props, prop{y, func() { f(q) }})
	}
	r := func() *rand.Rand { return rand.New(rand.NewPCG(rng.Uint64(), 0)) }

	switch c.home.Trade {
	case core.Croft:
		add(-0.15, -0.07, func(q pen) { cottage(q, 0.28, 0.11, 0.18, redCottage, true) })
		add(0.15, -0.05, lada)
		add(0.03, 0.11, woodpile)
		fr := r()
		add(0.1, 0.13, func(q pen) { flowers(q, fr, flowerWhite, flowerYellow) })
		if fx, fy, _, ok := c.homeExtra(); ok && own == core.Grain {
			// A stand of trees left among the fields.
			for i, o := range [][2]float64{{-0.07, -0.03}, {0.06, -0.05}, {0.0, 0.05}, {0.1, 0.04}} {
				tr := r()
				h := 0.32 + rng.Float64()*0.08
				if i == 1 {
					addAt(fx+o[0], fy+o[1], func(q pen) { spruce(q, h) })
					continue
				}
				addAt(fx+o[0], fy+o[1], func(q pen) { birch(q, h, tr) })
			}
		}
	case core.Windmill:
		mr := r()
		add(-0.19, -0.03, func(q pen) { postMill(q, mr) })
		add(0.02, -0.12, func(q pen) { cottage(q, 0.24, 0.11, 0.16, redCottage, true) })
		add(0.29, 0.07, harbre)
	case core.CharcoalKiln:
		kr := r()
		add(-0.12, 0.03, func(q pen) { kolmila(q, kr) })
		add(0.15, -0.1, kolbod)
		add(0.17, 0.1, kolkoja)
		add(-0.2, -0.12, billets)
		add(-0.07, -0.15, billets)
	case core.Sawmill:
		add(-0.15, -0.03, sawShed)
		add(0.16, -0.08, func(q pen) { cottage(q, 0.22, 0.1, 0.15, redCottage, true) })
		add(0.17, 0.11, plankStack)
		add(-0.22, -0.15, logPile)
		add(-0.04, 0.12, plankStack)
	case core.Mine:
		mr := r()
		add(-0.11, -0.06, func(q pen) { mineAdit(q, mr) })
		add(-0.02, 0.12, oreCart)
		add(0.17, -0.06, func(q pen) { cottage(q, 0.24, 0.1, 0.16, timberCottage, true) })
		add(0.2, 0.11, spoilHeap)
	case core.Ironworks:
		add(-0.12, 0.0, blastFurnace)
		add(0.15, -0.1, kolbod)
		add(0.17, 0.1, func(q pen) { cottage(q, 0.22, 0.1, 0.15, redCottage, true) })
		add(-0.2, -0.13, oreHeap)
	case core.Farmstead:
		add(-0.15, -0.07, func(q pen) { cottage(q, 0.3, 0.18, 0.18, redCottage, true) }) // two storeys
		add(0.15, -0.05, lada)
		add(0.03, 0.11, woodpile)
		fr := r()
		add(0.03, 0.13, func(q pen) { flowers(q, fr, flowerWhite, flowerYellow) })
	case core.Forestry:
		add(-0.15, -0.07, func(q pen) { cottage(q, 0.28, 0.11, 0.18, redCottage, true) })
		add(0.15, -0.05, lada)
		add(-0.2, 0.1, logPile)
		add(0.17, 0.11, plankStack)
		add(0.02, 0.12, woodpile)
	case core.Quarry:
		qr := r()
		add(-0.11, -0.06, func(q pen) { quarryFace(q, qr) })
		add(-0.02, 0.12, stoneBlocks)
		add(0.17, -0.06, func(q pen) { cottage(q, 0.24, 0.1, 0.16, timberCottage, true) })
		add(0.2, 0.11, toolShed)
	}
	return props
}

// lada: a barn of grey, weathered timber with a board roof and wide
// double doors.
func lada(p pen) {
	const w, h, d = 0.26, 0.12, 0.17
	x0 := -w / 2
	roof := [3]color.RGBA{roofBoard, roofBoardDark, roofBoardLight}
	gableBox(p, x0, w, h, d, 0.6, timberDark, roof)
	for y := -h + 0.02; y < 0; y += 0.024 {
		p.line(x0, y, x0+w, y, 0.004, timberLog)
	}
	logEnds(p, x0-0.007, h, timberEnd)
	// Double doors with a cross brace.
	dw, dh := 0.1, 0.095
	p.rect(-dw/2, -dh, dw, dh, timber)
	p.line(0, -dh, 0, 0, 0.005, timberLog)
	p.line(-dw/2, 0, 0, -dh, 0.004, timberLog)
	p.line(dw/2, 0, 0, -dh, 0.004, timberLog)
}

// postMill: a stubbmölla, the wooden post mill of the Swedish plains. The
// red body turns on a post standing in a trestle, with four lattice sails
// at the front and a tail pole to turn it into the wind.
func postMill(p pen, rng *rand.Rand) {
	dropShadow(p, 0.2)
	// Trestle and post on stone piers.
	for _, x := range []float64{-0.07, 0.07} {
		p.ellipse(x, -0.008, 0.022, 0.012, rockMid)
		p.line(x, -0.01, 0, -0.13, 0.012, fenceWoodDk)
	}
	p.line(0, 0, 0, -0.15, 0.018, fenceWood)
	p.line(-0.05, -0.05, 0.05, -0.05, 0.008, fenceWoodDk)
	// Tail pole and the steps up to the door.
	p.line(0.07, -0.16, 0.22, 0.0, 0.012, fenceWoodDk)
	p.line(-0.05, -0.16, -0.13, 0.0, 0.01, fenceWood)
	p.line(-0.03, -0.16, -0.11, 0.0, 0.01, fenceWood)
	for t := 0.15; t < 1; t += 0.2 {
		p.line(-0.05-0.08*t, -0.16+0.16*t, -0.03-0.08*t, -0.16+0.16*t, 0.006, fenceWoodDk)
	}
	// The body: tall and narrow, with a curved roof.
	body := p.at(0, -0.15)
	w, h, d := 0.13, 0.2, 0.1
	dx, dy := box(body, -w/2, 0, w, h, d, faluRed, faluRedDark, faluRedLog)
	body.poly(roofBoardDark, -w/2-0.01, -h, w/2+0.01, -h, w/2+dx+0.01, dy-h, w/2+dx/2, dy/2-h-0.06, 0, -h-0.065)
	body.poly(roofBoard, -w/2-0.012, -h+0.004, w/2+0.008, -h+0.004, w/2-0.005, -h-0.04, 0, -h-0.06, -w/2+0.005, -h-0.045)
	body.rect(-0.015, -0.07, 0.03, 0.07, door)
	body.rect(0.025, -0.15, 0.022, 0.022, windowFrame)
	// Sails, turned to wherever the wind left them.
	hx, hy := -0.005, -0.15-h*0.72
	a0 := math.Pi/8 + rng.Float64()*math.Pi/2
	const reach, inner, width = 0.26, 0.05, 0.05
	for i := range 4 {
		a := a0 + float64(i)*math.Pi/2
		ux, uy := math.Cos(a), math.Sin(a)
		vx, vy := -uy, ux // the side the sail hangs on
		p.line(hx, hy, hx+ux*reach, hy+uy*reach, 0.008, fenceWoodDk)
		x0, y0 := hx+ux*inner, hy+uy*inner
		x1, y1 := hx+ux*reach, hy+uy*reach
		p.poly(sailCloth, x0, y0, x1, y1, x1+vx*width, y1+vy*width, x0+vx*width*0.8, y0+vy*width*0.8)
		for t := 0.0; t <= 1; t += 0.25 {
			sx, sy := x0+(x1-x0)*t, y0+(y1-y0)*t
			w := width * (0.8 + 0.2*t)
			p.line(sx, sy, sx+vx*w, sy+vy*w, 0.004, fenceWoodDk)
		}
		p.line(x0+vx*width*0.8, y0+vy*width*0.8, x1+vx*width, y1+vy*width, 0.004, fenceWoodDk)
	}
	p.circle(hx, hy, 0.016, fenceWoodDk)
}

// kolmila: a charcoal kiln, a dome of stacked billets under a skin of
// earth and turf, smouldering for weeks with smoke seeping from its top.
func kolmila(p pen, rng *rand.Rand) {
	const w, h = 0.16, 0.13
	p.ellipse(0.02, 0.005, w*1.05, 0.04, shadow)
	var dome []float64
	for i := 0; i <= 16; i++ {
		a := math.Pi * float64(i) / 16
		dome = append(dome, -math.Cos(a)*w, -math.Sin(a)*h)
	}
	p.poly(kolEarth, dome...)
	// Lit from the upper left; turf patches and soot.
	p.ellipse(-w*0.35, -h*0.6, w*0.4, h*0.3, kolEarthLt)
	for range 6 {
		x := (rng.Float64()*2 - 1) * w * 0.7
		y := -rng.Float64() * h * 0.7
		p.ellipse(x, y, 0.02+rng.Float64()*0.015, 0.012, sodDark)
	}
	for i := range 5 {
		x := -w*0.8 + float64(i)*w*0.4
		p.rect(x-0.008, -0.025, 0.016, 0.025, firewoodDk) // the ring of billets at its foot
	}
	// Smoke from the top and a vent.
	for i := range 4 {
		r := 0.02 + float64(i)*0.01
		p.circle(0.01+float64(i)*0.025+rng.Float64()*0.01, -h-0.02-float64(i)*0.04, r, smoke)
	}
	p.circle(w*0.55, -h*0.55, 0.014, smoke)
}

// kolkoja: the collier's hut, a cone of poles covered in turf, where he
// slept beside the kiln he watched.
func kolkoja(p pen) {
	const w, h = 0.17, 0.2
	dropShadow(p, w)
	p.poly(sod, -w/2, 0, 0, -h, w/2, 0)
	p.poly(sodDark, 0, -h, w/2, 0, w*0.12, 0)
	p.poly(sodLight, -w/2+0.02, -0.01, -0.02, -h+0.04, -0.035, -h*0.5)
	// Pole tips at the top and the low door.
	p.line(-0.012, -h+0.005, -0.03, -h-0.035, 0.007, fenceWoodDk)
	p.line(0.012, -h+0.005, 0.028, -h-0.03, 0.007, fenceWoodDk)
	p.line(0, -h, 0, -h-0.04, 0.007, fenceWood)
	p.poly(door, -0.03, 0, -0.03, -0.07, 0, -0.085, 0.03, -0.07, 0.03, 0)
	p.line(-0.03, -0.07, 0, -0.085, 0.006, timberLog)
	p.line(0, -0.085, 0.03, -0.07, 0.006, timberLog)
}

// kolbod: an open shed under a lean-to roof where the charcoal is kept dry
// until it is carted off.
func kolbod(p pen) {
	const w, h, d = 0.2, 0.11, 0.12
	x0 := -w / 2
	dx, dy := d*0.55, -d*0.45
	p.poly(shadow, x0+0.02, 0.01, x0+w+0.05, 0.01, x0+w+dx+0.05, dy+0.01, x0+dx, dy)
	// Back wall and side, then the heap, posts and roof.
	p.poly(timberDark, x0+dx, dy, x0+w+dx, dy, x0+w+dx, dy-h-0.02, x0+dx, dy-h-0.02)
	p.poly(timberLog, x0+w, 0, x0+w+dx, dy, x0+w+dx, dy-h-0.02, x0+w, -h)
	p.ellipse(0.0, -0.02, w*0.42, 0.045, kolEarth)
	p.ellipse(-0.02, -0.035, w*0.3, 0.03, charcoal)
	for _, x := range []float64{x0 + 0.01, x0 + w - 0.01} {
		p.line(x, 0, x, -h, 0.01, fenceWoodDk)
	}
	p.poly(roofBoard, x0-0.02, -h+0.01, x0+w+0.015, -h+0.01, x0+w+dx+0.015, dy-h-0.02, x0+dx-0.02, dy-h-0.02)
	p.line(x0-0.02, -h+0.012, x0+w+0.015, -h+0.012, 0.007, roofBoardDark)
}

// billets: a stack of meter-long wood waiting to be built into a kiln.
func billets(p pen) {
	dropShadow(p, 0.1)
	p.rect(-0.07, -0.06, 0.14, 0.06, firewoodDk)
	for row := range 3 {
		for i := range 6 {
			x := -0.058 + float64(i)*0.023 + float64(row%2)*0.006
			y := -0.012 - float64(row)*0.019
			p.circle(x, y, 0.009, firewood)
		}
	}
	p.line(-0.075, 0, -0.075, -0.075, 0.008, fenceWoodDk)
	p.line(0.075, 0, 0.075, -0.075, 0.008, fenceWoodDk)
}

// rockBlock draws a squared block of cut stone in the same oblique view as
// the buildings, its top lit.
func rockBlock(p pen, x0, w, h, d float64) {
	dx, dy := d*0.55, -d*0.45
	p.rect(x0, -h, w, h, freshGranite)
	p.poly(rockMid, x0+w, 0, x0+w+dx, dy, x0+w+dx, dy-h, x0+w, -h)
	p.poly(freshGraniteLt, x0, -h, x0+w, -h, x0+w+dx, dy-h, x0+dx, dy-h)
}

// quarryFace: a granite outcrop with a fresh, stepped cut in its front,
// drill marks on the faces, and a wooden derrick for lifting the blocks
// out.
func quarryFace(p pen, rng *rand.Rand) {
	p.ellipse(0.03, 0.005, 0.22, 0.05, shadow)
	// The outcrop, lit from the upper left.
	p.poly(rockMid, -0.21, 0, -0.22, -0.1, -0.15, -0.2, -0.03, -0.25, 0.09, -0.22, 0.17, -0.14, 0.2, 0)
	p.poly(rockDark, 0.02, -0.24, 0.09, -0.22, 0.17, -0.14, 0.2, 0, 0.06, 0)
	p.poly(rockLit, -0.2, -0.11, -0.14, -0.19, -0.04, -0.23, -0.08, -0.17)
	p.ellipse(-0.02, -0.21, 0.035, 0.01, lichen)
	// The cut: two benches of fresh, reddish granite.
	p.rect(-0.14, -0.15, 0.17, 0.15, freshGranite)
	p.rect(-0.14, -0.155, 0.17, 0.012, freshGraniteLt)
	p.rect(-0.14, -0.07, 0.08, 0.07, freshGraniteLt)
	p.rect(-0.14, -0.075, 0.08, 0.01, quarrySpoil)
	for range 6 {
		x := -0.02 + rng.Float64()*0.04
		y := -0.14 + rng.Float64()*0.06
		p.line(x, y, x, y+0.04, 0.003, rockCrack)
	}
	for _, x := range []float64{-0.12, -0.1, -0.08} {
		p.line(x, -0.065, x, -0.035, 0.003, rockCrack)
	}
	// Derrick: a mast, its boom and a block hanging from the rope.
	mx := 0.12
	p.line(mx, 0, mx, -0.34, 0.012, fenceWoodDk)
	p.line(mx, -0.3, mx-0.2, -0.24, 0.009, fenceWood)
	p.line(mx, -0.34, mx-0.2, -0.24, 0.004, fenceWoodDk)
	p.line(mx-0.19, -0.24, mx-0.19, -0.13, 0.003, fenceWoodDk)
	rockBlock(p.at(mx-0.19, -0.1), -0.025, 0.05, 0.03, 0.04)
	p.line(mx, -0.02, mx+0.06, 0.0, 0.007, fenceWoodDk)
	p.line(mx, -0.02, mx-0.05, 0.005, 0.007, fenceWoodDk)
}

// stoneBlocks: cut blocks stacked ready for the cart.
func stoneBlocks(p pen) {
	p.ellipse(0.02, 0.005, 0.11, 0.03, shadow)
	rockBlock(p, -0.09, 0.08, 0.05, 0.07)
	rockBlock(p, 0.0, 0.08, 0.05, 0.07)
	rockBlock(p.at(0, -0.05), -0.05, 0.08, 0.045, 0.07)
}

// toolShed: a small board shed for the quarrymen's tools.
func toolShed(p pen) {
	const w = 0.14
	roof := [3]color.RGBA{roofBoard, roofBoardDark, roofBoardLight}
	gableBox(p, -w/2, w, 0.08, 0.1, 0.55, timber, roof)
	p.rect(-0.02, -0.065, 0.04, 0.065, door)
	p.line(-w/2+0.02, 0, -w/2+0.02, -0.09, 0.004, timberLog)
}

// sawShed: an open saw shed (sågbod) under a board roof, a log up on the
// trestle with the long frame saw standing in it.
func sawShed(p pen) {
	const w, h, d = 0.26, 0.13, 0.13
	x0 := -w / 2
	dx, dy := d*0.55, -d*0.45
	p.poly(shadow, x0+0.02, 0.01, x0+w+0.05, 0.01, x0+w+dx+0.05, dy+0.01, x0+dx, dy)
	// Back posts, the trestle and the log on it.
	for _, x := range []float64{x0 + dx + 0.01, x0 + w + dx - 0.01} {
		p.line(x, dy, x, dy-h-0.02, 0.009, fenceWoodDk)
	}
	for _, x := range []float64{-0.08, 0.08} {
		p.line(x-0.02, 0, x, -0.055, 0.008, fenceWoodDk)
		p.line(x+0.02, 0, x, -0.055, 0.008, fenceWood)
	}
	p.rect(-0.11, -0.085, 0.22, 0.032, firewoodDk)
	p.rect(-0.11, -0.085, 0.22, 0.012, firewood)
	p.ellipse(0.11, -0.069, 0.008, 0.016, timberEnd)
	// The frame saw: two uprights, the blade between them.
	p.line(-0.02, -0.125, -0.02, -0.035, 0.01, timberLog)
	p.line(0.04, -0.125, 0.04, -0.035, 0.01, timberLog)
	p.line(-0.025, -0.12, 0.045, -0.12, 0.01, timberLog)
	p.line(0.01, -0.12, 0.01, -0.04, 0.006, chimneyTop)
	// Front posts and the roof.
	for _, x := range []float64{x0 + 0.01, x0 + w - 0.01} {
		p.line(x, 0, x, -h, 0.01, fenceWoodDk)
	}
	p.poly(roofBoard, x0-0.02, -h+0.01, x0+w+0.015, -h+0.01, x0+w+dx+0.015, dy-h-0.02, x0+dx-0.02, dy-h-0.02)
	p.line(x0-0.02, -h+0.012, x0+w+0.015, -h+0.012, 0.007, roofBoardDark)
	// Sawdust under the log.
	p.ellipse(0.0, 0.0, 0.07, 0.015, sawdustLight)
}

// plankStack: sawn boards stacked to dry, a stick laid between each layer
// so the air gets through.
func plankStack(p pen) {
	const w, t = 0.15, 0.014
	dropShadow(p, w*0.6)
	for i := range 5 {
		y := -float64(i) * (t + 0.006)
		p.rect(-w/2, y-t, w, t, plankFace)
		p.line(-w/2, y-t, w/2, y-t, 0.003, plankLight)
		for _, x := range []float64{-w/2 + 0.02, w/2 - 0.02} {
			p.rect(x-0.006, y-t-0.006, 0.012, 0.006, fenceWoodDk)
		}
	}
	top := -5 * (t + 0.006)
	p.poly(roofBoard, -w/2-0.01, top, w/2+0.01, top, w/2, top-0.015, -w/2, top-0.015) // boards laid on top against the rain
}

// logPile: barked logs waiting for the saw, their cut ends to the viewer.
func logPile(p pen) {
	dropShadow(p, 0.1)
	for row := range 2 {
		n := 4 - row
		for i := range n {
			x := (float64(i) - float64(n-1)/2) * 0.04
			y := -0.02 - float64(row)*0.034
			p.circle(x, y, 0.021, timberDark)
			p.circle(x-0.002, y-0.002, 0.016, timberEnd)
			p.circle(x-0.002, y-0.002, 0.005, firewoodDk)
		}
	}
}

// mineAdit: a gruva, a drift driven into the rock, its mouth held up by a
// timber frame, with the rails of the ore cart running out of it.
func mineAdit(p pen, rng *rand.Rand) {
	p.ellipse(0.03, 0.005, 0.22, 0.05, shadow)
	p.poly(rockMid, -0.21, 0, -0.22, -0.1, -0.15, -0.2, -0.03, -0.25, 0.09, -0.22, 0.17, -0.14, 0.2, 0)
	p.poly(rockDark, 0.02, -0.24, 0.09, -0.22, 0.17, -0.14, 0.2, 0, 0.06, 0)
	p.poly(rockLit, -0.2, -0.11, -0.14, -0.19, -0.04, -0.23, -0.08, -0.17)
	for range 4 {
		x := -0.15 + rng.Float64()*0.3
		y := -0.2 + rng.Float64()*0.12
		p.ellipse(x, y, 0.012, 0.007, oreRust)
	}
	// The mouth and its frame.
	var arch []float64
	for i := 0; i <= 10; i++ {
		a := math.Pi * float64(i) / 10
		arch = append(arch, -math.Cos(a)*0.06, -0.1-math.Sin(a)*0.03)
	}
	arch = append(arch, 0.06, 0, -0.06, 0)
	p.poly(mineDark, arch...)
	p.line(-0.065, 0, -0.065, -0.11, 0.014, timberLog)
	p.line(0.065, 0, 0.065, -0.11, 0.014, timberLog)
	p.line(-0.085, -0.115, 0.085, -0.115, 0.016, timberLog)
	// Rails out of it.
	p.line(-0.03, 0, -0.04, 0.03, 0.004, rockCrack)
	p.line(0.03, 0, 0.04, 0.03, 0.004, rockCrack)
}

// oreCart: a small wooden cart heaped with ore, on its rails.
func oreCart(p pen) {
	dropShadow(p, 0.07)
	p.line(-0.08, 0.0, 0.08, 0.0, 0.004, rockCrack)
	p.line(-0.07, -0.012, 0.09, -0.012, 0.004, rockCrack)
	box(p, -0.05, 0, 0.1, 0.05, 0.05, timber, timberDark, timberLog)
	p.ellipse(-0.01, -0.055, 0.05, 0.02, oreRust)
	p.ellipse(0.01, -0.06, 0.03, 0.012, oreRustLight)
	for _, x := range []float64{-0.035, 0.035} {
		p.circle(x, 0, 0.013, timberLog)
	}
}

// spoilHeap: the waste rock tipped beside the mine.
func spoilHeap(p pen) {
	p.ellipse(0.0, 0.0, 0.1, 0.03, shadow)
	p.poly(quarrySpoil, -0.1, 0, -0.04, -0.07, 0.03, -0.08, 0.1, 0)
	p.poly(rockMid, 0.03, -0.08, 0.1, 0, 0.02, 0)
}

// blastFurnace: a masshytta's blast furnace, a tapering stone stack with
// the fire glowing at its foot and smoke from its top.
func blastFurnace(p pen) {
	const w, h = 0.16, 0.3
	dropShadow(p, w)
	p.poly(chimneyStone, -w/2, 0, -w*0.32, -h, w*0.32, -h, w/2, 0)
	p.poly(rockDark, w*0.1, 0, w*0.12, -h, w*0.32, -h, w/2, 0)
	for y := -0.04; y > -h; y -= 0.05 {
		k := -y / h
		hw := w/2 - (w/2-w*0.32)*k
		p.line(-hw, y, hw, y, 0.004, rockCrack)
	}
	// The tap arch with its glow, and the casting floor.
	p.poly(mineDark, -0.035, 0, -0.035, -0.045, 0, -0.06, 0.035, -0.045, 0.035, 0)
	p.poly(furnaceGlow, -0.022, 0, -0.022, -0.035, 0, -0.045, 0.022, -0.035, 0.022, 0)
	p.ellipse(0, 0.012, 0.05, 0.012, furnaceGlow)
	// Charging bridge and smoke.
	p.line(w*0.3, -h+0.02, w*0.9, -h*0.55, 0.01, fenceWoodDk)
	for i := range 4 {
		r := 0.02 + float64(i)*0.012
		p.circle(-0.01+float64(i)*0.02, -h-0.03-float64(i)*0.045, r, smoke)
	}
}

// oreHeap: roasted ore waiting for the furnace.
func oreHeap(p pen) {
	p.ellipse(0.0, 0.0, 0.09, 0.025, shadow)
	p.poly(oreRust, -0.09, 0, -0.03, -0.06, 0.04, -0.065, 0.09, 0)
	p.poly(oreRustLight, -0.07, -0.01, -0.03, -0.05, 0.0, -0.05, -0.02, -0.01)
}
