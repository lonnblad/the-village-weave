package ui

import (
	"image/color"
	"math"
	"math/rand/v2"
)

// Town: city tiles that lie next to each other grow from a village into a
// small wooden town, after the old houses along Smedjegatan in Jönköping.
// Those are one- and two-storey timber houses clad in standing boards,
// painted ochre, falu red, buff or pale grey, with white corner boards and
// window frames and red tiled roofs. They stand shoulder to shoulder along
// narrow cobbled streets, with gateways through to the yards behind.
//
// The houses sit on lots laid out on a board-wide grid, the same way the
// grain fields do, so rows of houses and the cobbled streets in front of
// them carry on across neighboring town tiles. Every lot belongs to the
// tile its center lies in, so no two tiles ever build on the same spot.
// Edges that face other land are left as kitchen gardens with apple trees
// and plank fences, where the town gives way to the fields. The more town
// neighbors a tile has, the denser and taller it gets, and a tile (nearly)
// surrounded by town opens up into a small market square.

const (
	townRowPitch  = 0.3  // distance between rows of houses
	townLotPitch  = 0.4  // distance between neighboring lots in a row
	townSquare    = 0.34 // radius of the market square
	townSquareMin = 5    // town neighbors a tile needs for a square
	houseDepth    = 0.17 // depth of a house, in upright units
)

// isTown reports whether a city tile is part of a town rather than a lone
// village.
func (c tileCtx) isTown() bool { return c.connections() > 0 }

func cityGround(p pen, rng *rand.Rand, c tileCtx) {
	if c.isTown() {
		townGround(p, rng, c)
		return
	}
	villageGround(p, rng, c)
}

func cityObjects(p pen, rng *rand.Rand, c tileCtx) []prop {
	if c.isTown() {
		return townObjects(p, rng, c)
	}
	return villageObjects(p, rng, c)
}

// openMargin is how far a house must keep from an edge that faces other
// land: the front edges keep a deeper garden, so the houses don't hide the
// fence and the trees.
func openMargin(d int) float64 {
	if d == 4 || d == 5 { // south-west, south-east
		return 0.22
	}
	return 0.15
}

// townLot is one house plot: x is the middle of the house front and y is
// where the front wall stands, both in tile units.
type townLot struct {
	x, y    float64
	w       float64
	storeys int
}

// houseGroundDepth is how far back a house reaches on the ground.
const houseGroundDepth = houseDepth * 0.45 / tileSquash

// span returns how far the house reaches to the left and right of the
// lot, including the roof's overhang and the gable side that recedes up
// and to the right. It always fits in townLotPitch, so neighboring houses
// never overlap, whichever tile draws first.
func (l townLot) span() (x0, x1 float64) {
	return l.x - l.w/2 - roofOverhang, l.x + l.w/2 + houseDepth*0.55 + roofOverhang*0.4
}

// footprint returns sample points around the house's ground footprint.
func (l townLot) footprint() [][2]float64 {
	x0, x1 := l.span()
	x0, x1 = x0-0.01, x1+0.01
	y0, y1 := l.y-houseGroundDepth-0.02, l.y+0.02
	var pts [][2]float64
	for i := range 5 {
		x := x0 + (x1-x0)*float64(i)/4
		pts = append(pts, [2]float64{x, y0}, [2]float64{x, y1})
	}
	for _, y := range []float64{(y0 + y1) / 2} {
		pts = append(pts, [2]float64{x0, y}, [2]float64{x1, y})
	}
	return pts
}

// townStreetRow reports whether board-wide row k is left open as a wider
// street instead of a row of houses.
func townStreetRow(k int) bool { return mod(k, 4) == 3 }

// townLots chooses the tile's house plots.
func townLots(c tileCtx, rng *rand.Rand) []townLot {
	n := c.connections()
	skip := math.Max(0.03, 0.12-0.03*float64(n)) // alleys, yards and gaps
	tall := math.Min(0.75, 0.05+0.13*float64(n))
	square := n >= townSquareMin

	board := hexLayout{size: 1, sy: 1}
	own := board.hexAt(c.wx, c.wy)
	var lots []townLot
	kMin := int(math.Floor((c.wy - 1.2) / townRowPitch))
	kMax := int(math.Ceil((c.wy + 1.2) / townRowPitch))
	for k := kMin; k <= kMax; k++ {
		if townStreetRow(k) {
			continue
		}
		// Every other row is shifted half a lot, so the gaps between
		// houses don't line up into long straight alleys.
		off := 0.5 * float64(mod(k, 2)) * townLotPitch
		jMin := int(math.Floor((c.wx-1.2-off)/townLotPitch)) - 1
		jMax := int(math.Ceil((c.wx+1.2-off)/townLotPitch)) + 1
		for j := jMin; j <= jMax; j++ {
			w := 0.22 + rng.Float64()*0.05
			l := townLot{
				x:       float64(j)*townLotPitch + off - c.wx,
				y:       float64(k)*townRowPitch - c.wy,
				w:       w,
				storeys: 1,
			}
			if rng.Float64() < tall {
				l.storeys = 2
			}
			gap := rng.Float64() < skip || mod(j, 7) == 3 // narrow cross alleys
			// The lot belongs to the tile its center lies in. Rounding to
			// the nearest hex gives every point exactly one owner, even on
			// an edge.
			if board.hexAt(l.x+c.wx, l.y-houseGroundDepth/2+c.wy) != own {
				continue
			}
			if gap || !lotFits(l, c, square) {
				continue
			}
			lots = append(lots, l)
		}
	}
	return lots
}

// lotFits reports whether a house on l stays clear of the square and out of
// the gardens along edges that face other land.
func lotFits(l townLot, c tileCtx, square bool) bool {
	for _, pt := range l.footprint() {
		x, y := pt[0], pt[1]
		for d := range 6 {
			if c.same[d] {
				continue
			}
			ex, ey := edgeDir(d)
			if x*ex+y*ey > sqrt3/2-openMargin(d) {
				return false
			}
		}
		if square && x*x+y*y/0.8 < townSquare*townSquare {
			return false
		}
	}
	return true
}

func townGround(p pen, rng *rand.Rand, c tileCtx) {
	meadowGround(p, rng, meadow, meadowLight, meadowDark, 14)

	// Trodden yards between the houses, out to every town neighbor.
	var hex []float64
	for i := range 6 {
		x, y := cornerDir(i)
		hex = append(hex, x*1.1, y*1.1)
	}
	p.poly(townYard, hex...)
	for _, pt := range scatter(rng, 26, 1) {
		p.ellipse(pt[0], pt[1], 0.03+rng.Float64()*0.05, 0.015+rng.Float64()*0.02, dirtDark)
	}

	// A cobbled street along the front of every row of houses.
	kMin := int(math.Floor((c.wy - 1.2) / townRowPitch))
	kMax := int(math.Ceil((c.wy + 1.2) / townRowPitch))
	for k := kMin; k <= kMax; k++ {
		y := float64(k)*townRowPitch - c.wy
		if townStreetRow(k) {
			p.rect(-1.2, y-0.2, 2.4, 0.33, cobble)
			cobbleStones(p, rng, -1.1, y-0.04, 1.1, y-0.04, 0.15)
			continue
		}
		p.rect(-1.2, y-0.01, 2.4, 0.13, cobble)
		cobbleStones(p, rng, -1.1, y+0.055, 1.1, y+0.055, 0.05)
	}
	if c.connections() >= townSquareMin {
		p.ellipse(0, 0, townSquare+0.05, (townSquare+0.05)*math.Sqrt(0.8), cobble)
		for _, pt := range scatter(rng, 70, townSquare) {
			p.ellipse(pt[0], pt[1]*0.9, 0.016, 0.011, cobbleStone)
		}
	}

	// Kitchen gardens along edges that face other land.
	for d := range 6 {
		if !c.same[d] {
			edgeBand(p, d, 0.86, meadow)
		}
	}
	for d := range 6 {
		if c.same[d] {
			continue
		}
		for t := 0.15; t < 0.85; t += 0.14 {
			x, y := alongEdge(d, t, 0.9)
			p.ellipse(x, y, 0.035, 0.018, gardenBed)
		}
	}
}

// cobbleStones scatters cobbles along the line from (x0, y0) to (x1, y1),
// up to spread to either side.
func cobbleStones(p pen, rng *rand.Rand, x0, y0, x1, y1, spread float64) {
	l := math.Hypot(x1-x0, y1-y0)
	nx, ny := -(y1-y0)/l, (x1-x0)/l
	for i := 0; i < int(l/0.025); i++ {
		t := rng.Float64()
		s := (rng.Float64()*2 - 1) * spread
		x, y := x0+(x1-x0)*t+nx*s, y0+(y1-y0)*t+ny*s
		clr := cobbleStone
		if rng.IntN(3) == 0 {
			clr = cobbleLight
		}
		p.ellipse(x, y, 0.014, 0.01, clr)
	}
}

func townObjects(p pen, rng *rand.Rand, c tileCtx) []prop {
	var props []prop
	add := func(x, y float64, f func(pen)) {
		q := p.at(x, y)
		props = append(props, prop{y, func() { f(q) }})
	}

	for _, l := range townLots(c, rng) {
		h := newTownHouse(l, rng)
		add(l.x, l.y, h.draw)
	}

	if c.connections() >= townSquareMin {
		add(0.04, 0.06, waterPump)
		r := rand.New(rand.NewPCG(rng.Uint64(), 0))
		add(-0.16, -0.04, func(q pen) { birch(q, 0.4, r) })
	}

	// Apple trees in the gardens and a red plank fence along the front.
	for d := range 6 {
		if c.same[d] {
			continue
		}
		for _, t := range []float64{0.25, 0.7} {
			if rng.Float64() < 0.35 {
				continue
			}
			x, y := alongEdge(d, t+(rng.Float64()-0.5)*0.12, 0.88)
			r := rand.New(rand.NewPCG(rng.Uint64(), 0))
			add(x, y, func(q pen) { appleTree(q, r) })
		}
		if d != 4 && d != 5 {
			continue
		}
		for t := 0.1; t <= 0.9; t += 0.05 {
			x, y := alongEdge(d, t, 0.95)
			add(x, y, plankFence)
		}
	}
	return props
}

// townHouse is one wooden townhouse.
type townHouse struct {
	w, d      float64
	storeys   int
	wall      color.RGBA
	roof      [3]color.RGBA // tiles, shadowed courses, lit courses
	frontis   bool          // a small gable dormer (frontespis) on the roof
	gate      int           // position of a gateway to the yard, or -1
	door      int           // position of the front door
	chimney   float64       // where the chimney sits along the ridge
	whiteChim bool
}

var townWalls = []color.RGBA{townOchre, townOchre, faluRed, townBuff, townGrey, townSage}

func newTownHouse(l townLot, rng *rand.Rand) townHouse {
	h := townHouse{
		w:       l.w,
		d:       houseDepth,
		storeys: l.storeys,
		wall:    townWalls[rng.IntN(len(townWalls))],
		roof:    [3]color.RGBA{roofTile, roofTileDark, roofTileLight},
		gate:    -1,
		chimney: 0.25 + rng.Float64()*0.5,
	}
	if rng.Float64() < 0.15 {
		h.roof = [3]color.RGBA{roofBoard, roofBoardDark, roofBoardLight}
	}
	h.whiteChim = rng.IntN(2) == 0
	h.frontis = h.storeys == 1 && rng.Float64() < 0.45
	slots := h.slots()
	h.door = rng.IntN(slots)
	if slots > 2 && rng.Float64() < 0.4 {
		// A gateway through to the yard at one end of the house.
		h.gate = (slots - 1) * rng.IntN(2)
		if h.door == h.gate {
			h.door = slots / 2
		}
	}
	return h
}

const (
	storeyHeight = 0.14
	roofOverhang = 0.022
)

// slots is how many windows fit across the front.
func (h townHouse) slots() int { return max(2, int(h.w/0.055)) }

func (h townHouse) draw(p pen) {
	const plinth = 0.016
	x0, w := -h.w/2, h.w
	wallH := storeyHeight * float64(h.storeys)
	dx, dy := h.d*0.55, -h.d*0.45
	base := -plinth
	top := base - wallH
	wallDark := scale(h.wall, 0.78)
	board := scale(h.wall, 0.88)

	// Shadow, stone plinth.
	p.poly(shadow, x0+0.02, 0.012, x0+w+0.05, 0.012, x0+w+dx+0.05, dy+0.01, x0+dx, dy)
	p.rect(x0, base, w, plinth, graniteMid)
	p.poly(graniteDark, x0+w, 0, x0+w+dx, dy, x0+w+dx, dy+base, x0+w, base)

	// Front and gable walls, clad in standing boards.
	p.rect(x0, top, w, wallH, h.wall)
	p.poly(wallDark, x0+w, base, x0+w+dx, base+dy, x0+w+dx, top+dy, x0+w, top)
	for x := x0 + 0.016; x < x0+w-0.008; x += 0.016 {
		p.line(x, base, x, top, 0.003, board)
	}
	for t := 0.2; t < 1; t += 0.2 {
		x, y := x0+w+dx*t, dy*t
		p.line(x, base+y, x, top+y, 0.003, scale(h.wall, 0.7))
	}

	// Gable end, with a small attic window.
	rh := h.d * 0.62
	gx, gy := x0+w+dx/2, top+dy/2-rh
	p.poly(wallDark, x0+w, top, x0+w+dx, top+dy, gx, gy)
	p.rect(gx-0.008, gy+rh*0.45, 0.016, 0.022, townWhite)
	p.rect(gx-0.005, gy+rh*0.45+0.003, 0.01, 0.016, windowGlass)

	// White corner boards, belt between storeys and eave board.
	p.rect(x0, top, 0.012, wallH, townWhite)
	p.rect(x0+w-0.012, top, 0.012, wallH, townWhite)
	p.line(x0+w+dx, base+dy, x0+w+dx, top+dy, 0.008, townWhite)
	if h.storeys == 2 {
		p.line(x0, top+storeyHeight, x0+w, top+storeyHeight, 0.007, townWhite)
		p.line(x0+w, top+storeyHeight, x0+w+dx, top+storeyHeight+dy, 0.006, townWhite)
	}
	p.line(x0, top+0.004, x0+w, top+0.004, 0.008, townWhite)

	// Windows on every storey; the door and gateway on the ground floor.
	slots := h.slots()
	slotW := (w - 0.024) / float64(slots)
	for s := range h.storeys {
		ground := s == 0
		for i := range slots {
			cx := x0 + 0.012 + slotW*(float64(i)+0.5)
			floor := base - storeyHeight*float64(s)
			switch {
			case ground && i == h.gate:
				gateway(p, cx, floor, slotW)
			case ground && i == h.door:
				townDoor(p, cx, floor)
			default:
				townWindow(p, cx, floor-storeyHeight*0.62)
			}
		}
	}

	// Tiled roof: the front plane with rows of tiles, the gable's barge
	// boards and the ridge.
	ov := roofOverhang
	ax, ay := x0-ov, top+0.008
	bx, by := x0+w+ov*0.4, top+0.008
	cx2, cy2 := gx+ov*0.4, gy
	ex, ey := x0+dx/2-ov, gy
	p.poly(h.roof[0], ax, ay, bx, by, cx2, cy2, ex, ey)
	for i := 1; i < 6; i++ {
		t := float64(i) / 6
		clr := h.roof[1]
		if i%2 == 0 {
			clr = h.roof[2]
		}
		p.line(ax+(ex-ax)*t, ay+(ey-ay)*t, bx+(cx2-bx)*t, by+(cy2-by)*t, 0.004, clr)
	}
	p.poly(h.roof[1], bx, by, cx2, cy2, x0+w+dx+ov*0.4, dy+top+0.008, x0+w+dx+ov*0.4, dy+top+0.02, cx2, cy2+0.012, bx, by+0.012)
	p.line(bx, by, cx2, cy2, 0.007, townWhite)
	p.line(cx2, cy2, x0+w+dx+ov*0.4, dy+top+0.008, 0.007, townWhite)
	p.line(ex, ey, cx2, cy2, 0.008, h.roof[1])
	p.line(ax, ay+0.002, bx, by+0.002, 0.006, h.roof[1])

	if h.frontis {
		h.drawFrontis(p, x0+w*0.5, top, ay, gy)
	}

	// Chimney on the ridge.
	chx := ex + (cx2-ex)*h.chimney
	brick, cap := chimneyBrick, chimneyBrickDk
	if h.whiteChim {
		brick, cap = townWhite, chimneyStone
	}
	p.rect(chx-0.016, gy-0.05, 0.032, 0.06, brick)
	p.rect(chx-0.021, gy-0.058, 0.042, 0.011, cap)
}

// drawFrontis draws a small front-facing gable dormer in the middle of the
// roof, as on many one-storey town houses of the 1700s.
func (h townHouse) drawFrontis(p pen, cx, top, eave, ridge float64) {
	fw := math.Min(0.09, h.w*0.45)
	fh := (eave - ridge) * 0.55
	y0 := top + 0.004
	p.rect(cx-fw/2, y0-fh, fw, fh, h.wall)
	p.rect(cx-fw/2, y0-fh, 0.008, fh, townWhite)
	p.rect(cx+fw/2-0.008, y0-fh, 0.008, fh, townWhite)
	apex := y0 - fh - fw*0.45
	p.poly(h.wall, cx-fw/2, y0-fh, cx+fw/2, y0-fh, cx, apex)
	p.line(cx-fw/2-0.012, y0-fh+0.008, cx, apex-0.004, 0.012, h.roof[0])
	p.line(cx+fw/2+0.012, y0-fh+0.008, cx, apex-0.004, 0.012, h.roof[1])
	townWindow(p, cx, y0-fh*0.5)
}

// townWindow: a white-framed window with two casements of small panes.
// (cx, cy) is the window's middle.
func townWindow(p pen, cx, cy float64) {
	const w, h = 0.034, 0.054
	p.rect(cx-w/2-0.006, cy-h/2-0.006, w+0.012, h+0.012, townWhite)
	p.rect(cx-w/2, cy-h/2, w, h, windowGlass)
	p.line(cx, cy-h/2, cx, cy+h/2, 0.005, townWhite)
	p.line(cx-w/2, cy-h/6, cx+w/2, cy-h/6, 0.004, townWhite)
	p.line(cx-w/2, cy+h/6, cx+w/2, cy+h/6, 0.004, townWhite)
}

// townDoor: a panelled front door with a fanlight and a stone step.
func townDoor(p pen, cx, floor float64) {
	const w, h = 0.036, 0.09
	p.rect(cx-w/2-0.006, floor-h-0.012, w+0.012, h+0.012, townWhite)
	p.rect(cx-w/2, floor-h, w, h, doorGreen)
	p.rect(cx-w/2, floor-h-0.009, w, 0.007, windowGlass) // fanlight
	p.line(cx, floor-h, cx, floor, 0.003, scale(doorGreen, 0.75))
	p.rect(cx-w/2-0.008, floor, w+0.016, 0.012, graniteLight)
}

// gateway: a double gate (port) through the house to the yard behind.
func gateway(p pen, cx, floor, slotW float64) {
	w := math.Min(slotW*0.95, 0.06)
	h := storeyHeight * 0.85
	p.rect(cx-w/2-0.007, floor-h-0.007, w+0.014, h+0.007, townWhite)
	p.rect(cx-w/2, floor-h, w, h, door)
	for x := cx - w/2 + 0.01; x < cx+w/2; x += 0.01 {
		p.line(x, floor-h, x, floor, 0.002, birchEave)
	}
	p.line(cx, floor-h, cx, floor, 0.004, townWhite)
}

// waterPump: the town's wooden water pump on the square.
func waterPump(p pen) {
	dropShadow(p, 0.07)
	p.rect(-0.05, -0.02, 0.1, 0.02, graniteMid)
	p.rect(-0.018, -0.16, 0.036, 0.14, fenceWoodDk)
	p.rect(-0.022, -0.172, 0.044, 0.014, timberDark)
	p.line(0.018, -0.12, 0.06, -0.15, 0.008, fenceWood) // handle
	p.line(-0.018, -0.1, -0.045, -0.095, 0.008, fenceWoodDk)
	p.rect(-0.06, -0.06, 0.035, 0.04, timber) // bucket
}

// appleTree: a small fruit tree in a garden.
func appleTree(p pen, rng *rand.Rand) {
	dropShadow(p, 0.12)
	p.line(0, 0, 0, -0.11, 0.018, trunk)
	p.line(0, -0.08, -0.04, -0.13, 0.01, trunk)
	p.circle(0, -0.17, 0.085, appleLeafDk)
	p.circle(-0.035, -0.19, 0.06, appleLeaf)
	p.circle(0.035, -0.185, 0.055, appleLeaf)
	p.circle(0.005, -0.215, 0.05, appleLeafLt)
	for range 6 {
		a := rng.Float64() * 2 * math.Pi
		r := 0.03 + rng.Float64()*0.05
		p.circle(math.Cos(a)*r, -0.18+math.Sin(a)*r*0.8, 0.009, apple)
	}
}

// plankFence: one span of a red-painted plank fence along a town garden.
func plankFence(p pen) {
	for i := range 3 {
		x := -0.025 + float64(i)*0.019
		p.rect(x, -0.065, 0.015, 0.065, faluRed)
		p.poly(faluRed, x, -0.065, x+0.0075, -0.074, x+0.015, -0.065)
	}
	p.line(-0.03, -0.045, 0.03, -0.045, 0.005, faluRedDark)
}
