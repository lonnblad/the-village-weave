package ui

import (
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// Town: a city with cities on all six sides grows from a village into a
// small wooden town, after the old houses along Smedjegatan in Jönköping.
// Those are one- and two-storey timber houses clad in standing boards,
// painted ochre, falu red, buff or pale grey, with white corner boards and
// window frames and red tiled roofs. They stand shoulder to shoulder along
// narrow cobbled streets, with gateways through to the yards behind.
//
// The houses stand in rows, packed wall to wall between the roads, so the
// roads are lined with houses. Where towns join, the rows and the narrow
// streets between them are laid out board-wide, the same way the grain
// fields are, so they carry on across the tiles. Every house stays inside
// its own tile, so no two tiles ever build on the same spot.
//
// The villages ringing a town stay simple hamlets. Their gravel roads run
// on into the town, narrow into cobbled streets and meet in the middle,
// and towards them the town ends in a green fringe, so the hamlets sit
// around the town like its outskirts. A town ringed by villages has a
// small square with a pump where its roads meet. Edges that face other
// land (only possible on a board edited by hand) become kitchen gardens
// with apple trees and a plank fence.

const (
	townRowPitch = 0.22 // distance between rows of houses
	townSquare   = 0.22 // radius of the market square
	townRoad     = 0.06 // how close houses come to the middle of a road
	houseDepth   = 0.17 // depth of a house, in upright units
)

// townGate reports whether a town takes a road in from a village in
// direction d. Two straight roads cross the town, east–west and
// north-west–south-east, and meet at the square; villages in the other
// directions connect to the roads through their neighboring villages.
func townGate(d int) bool { return d == 0 || d == 2 || d == 3 || d == 5 }

// townRoadTo reports whether a road leads in from a village in direction d.
func (c tileCtx) townRoadTo(d int) bool { return c.same[d] && !c.townNear[d] && townGate(d) }

// townRoadPath returns the way the road from the village in direction d
// takes through the town, as points from the edge inwards. With a square it
// runs straight to the square; otherwise it runs in until it meets the
// nearest of the board-wide cobbled streets, so it joins the town's
// streets instead of ending among the houses.
func (c tileCtx) townRoadPath(d int) [][2]float64 {
	ex, ey := edgeDir(d)
	edge := [2]float64{ex * sqrt3 / 2, ey * sqrt3 / 2}
	if c.hasSquare() {
		return [][2]float64{edge, {0, 0}}
	}
	street, ok := c.nearestStreet()
	if !ok {
		return [][2]float64{edge, {0, 0}}
	}
	if math.Abs(ey) > 0.1 {
		// A diagonal road crosses the street's line somewhere.
		t := (street - edge[1]) / -ey
		if t > 0 {
			return [][2]float64{edge, {edge[0] - ex*t, street}}
		}
	}
	// A straight east–west road runs in to the middle, then turns into a
	// short lane to the street.
	return [][2]float64{edge, {0, 0}, {0, street}}
}

// nearestStreet returns the y of the cobbled street row nearest the middle
// of the tile, if it has one.
func (c tileCtx) nearestStreet() (float64, bool) {
	best, ok := 0.0, false
	kMin := int(math.Floor((c.wy - 1.2) / townRowPitch))
	kMax := int(math.Ceil((c.wy + 1.2) / townRowPitch))
	for k := kMin; k <= kMax; k++ {
		if !c.streetRow(k) {
			continue
		}
		// The street is the strip just above the row's line.
		y := float64(k)*townRowPitch - c.wy - 0.05
		if !ok || math.Abs(y) < math.Abs(best) {
			best, ok = y, true
		}
	}
	return best, ok
}

// nearRoad reports whether (x, y) is within dist of a road through the town.
func (c tileCtx) nearRoad(x, y, dist float64) bool {
	for d := range 6 {
		if !c.townRoadTo(d) {
			continue
		}
		path := c.townRoadPath(d)
		for i := 1; i < len(path); i++ {
			a, b := path[i-1], path[i]
			if distToSegment(x, y, a[0], a[1], b[0], b[1]) < dist {
				return true
			}
		}
	}
	return false
}

// hasSquare reports whether the town tile has a market square where the
// roads from the villages meet. Only a town ringed by villages has one; in
// a larger town the houses carry on from tile to tile.
// The town hall always stands on a large square.
func (c tileCtx) hasSquare() bool { return !c.joinsTown() || c.site.Hall == core.TownHall }

func cityGround(p pen, rng *rand.Rand, c tileCtx) {
	if c.town {
		townGround(p, rng, c)
		return
	}
	villageGround(p, rng, c)
}

func cityObjects(p pen, rng *rand.Rand, c tileCtx) []prop {
	if c.town {
		return townObjects(p, rng, c)
	}
	return villageObjects(p, rng, c)
}

// fringe is where the green fringe along edge d ends, as a fraction of the
// way out from the center.
func (c tileCtx) fringe(d int) float64 {
	if c.same[d] {
		return 0.8
	}
	return 0.86
}

// edgeMargin is how far a house must keep from edge d. Towards other land
// the front edges keep a deeper garden, so the houses don't hide the fence
// and the trees.
func (c tileCtx) edgeMargin(d int) float64 {
	switch {
	case c.townNear[d]: // another town: the houses stay just inside
		return 0.01
	case c.same[d]: // a village: the houses go right up to a thin fringe
		return 0.06
	case d == 4 || d == 5: // south-west, south-east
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
// and to the right.
func (l townLot) span() (x0, x1 float64) {
	return l.x - l.w/2 - roofOverhang, l.x + l.w/2 + houseDepth*0.55 + roofOverhang*0.4
}

// footprint returns sample points around the house's ground footprint.
func (l townLot) footprint() [][2]float64 {
	x0, x1 := l.span()
	x0, x1 = x0-0.01, x1+0.01
	y0, y1 := l.y-houseGroundDepth-0.02, l.y+0.02
	var pts [][2]float64
	for i := range 9 {
		x := x0 + (x1-x0)*float64(i)/8
		pts = append(pts, [2]float64{x, y0}, [2]float64{x, y1})
	}
	for _, y := range []float64{(y0 + y1) / 2} {
		pts = append(pts, [2]float64{x0, y}, [2]float64{x1, y})
	}
	return pts
}

// streetRow reports whether board-wide row k is left open as a wider
// street instead of a row of houses. Only towns that join other towns have
// these; a town ringed by villages uses the roads in as its streets. (Two
// neighboring towns always agree, since each has the other as a town
// neighbor.)
func (c tileCtx) streetRow(k int) bool { return c.joinsTown() && mod(k, 5) == 4 }

// joinsTown reports whether the town has another town as a neighbor.
func (c tileCtx) joinsTown() bool { return c.townNear != [6]bool{} }

// townLots chooses the tile's house plots.
func townLots(c tileCtx, rng *rand.Rand) []townLot {
	return packedLots(c, rng, c.rows())
}

// newTownLot returns a lot for a house of random width and height with its
// front at (x, y).
func newTownLot(rng *rand.Rand, x, y float64) townLot {
	l := townLot{x: x, y: y, w: 0.22 + rng.Float64()*0.05, storeys: 1}
	if rng.Float64() < 0.6 {
		l.storeys = 2
	}
	return l
}

// rows returns where the fronts of the tile's rows of houses stand. A town
// that joins other towns uses board-wide rows, so they carry on across the
// tiles; a town ringed by villages has its own rows around the main street.
func (c tileCtx) rows() []float64 {
	if !c.joinsTown() {
		return townRows
	}
	var ys []float64
	kMin := int(math.Floor((c.wy - 1.2) / townRowPitch))
	kMax := int(math.Ceil((c.wy + 1.2) / townRowPitch))
	for k := kMin; k <= kMax; k++ {
		if !c.streetRow(k) {
			ys = append(ys, float64(k)*townRowPitch-c.wy)
		}
	}
	return ys
}

// townRows are the fronts of the rows of houses in a town ringed by
// villages: the rows nearest the middle face the east–west main street
// from either side.
var townRows = []float64{-0.74, -0.52, -0.3, -0.08, 0.19, 0.41, 0.63}

// packedLots packs each row wall to wall with houses, between the roads,
// the square and the edges, so the houses run right up to the roads and
// line them. Every house stays inside its own tile, so houses from two
// tiles never overlap.
func packedLots(c tileCtx, rng *rand.Rand, rows []float64) []townLot {
	square := c.hasSquare()
	var lots []townLot
	for _, y := range rows {
		// Runs of houses standing wall to wall.
		var runs [][]townLot
		var run []townLot
		for x := -1.0; x < 1.0; {
			l := newTownLot(rng, x, y)
			x0, x1 := l.span()
			l.x += x - x0 // put the house's left end at x
			if lotFits(l, c, square) {
				run = append(run, l)
				x += x1 - x0 + 0.005
				continue
			}
			if len(run) > 0 {
				runs = append(runs, run)
				run = nil
			}
			x += 0.01
		}
		if len(run) > 0 {
			runs = append(runs, run)
		}
		// Center each run in the space it stands in, without moving it
		// into the next run.
		for i, r := range runs {
			limit := 0.3
			if i+1 < len(runs) {
				_, end := r[len(r)-1].span()
				next, _ := runs[i+1][0].span()
				limit = next - end - 0.005
			}
			shift := 0.0
			for s := 0.01; s < limit; s += 0.01 {
				if !runFits(r, s, c, square) {
					break
				}
				shift = s
			}
			for _, l := range r {
				l.x += shift / 2
				lots = append(lots, l)
			}
		}
	}
	return lots
}

func runFits(run []townLot, shift float64, c tileCtx, square bool) bool {
	for _, l := range run {
		l.x += shift
		if !lotFits(l, c, square) {
			return false
		}
	}
	return true
}

// lotFits reports whether a house on l stays clear of the square and the
// roads, and out of the fringe along edges that don't lead to another town.
func lotFits(l townLot, c tileCtx, square bool) bool {
	for _, pt := range l.footprint() {
		x, y := pt[0], pt[1]
		for d := range 6 {
			ex, ey := edgeDir(d)
			if x*ex+y*ey > sqrt3/2-c.edgeMargin(d) {
				return false
			}
		}
		if square && x*x+y*y/0.8 < c.squareR()*c.squareR() {
			return false
		}
		if c.hallZone(x, y) || c.nearRoad(x, y, townRoad) || !c.inTown(x, y, 1.25) {
			return false
		}
	}
	return true
}

func distToSegment(px, py, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	t := ((px-ax)*dx + (py-ay)*dy) / (dx*dx + dy*dy)
	t = math.Max(0, math.Min(1, t))
	return math.Hypot(px-(ax+dx*t), py-(ay+dy*t))
}

func townGround(p pen, rng *rand.Rand, c tileCtx) {
	meadowGround(p, rng, meadow, meadowLight, meadowDark, 14)

	// The trodden ground of the town, one smooth shape around its centres
	// (see townField), with a soft rim where it wears into the grass.
	p.poly(mix(townYard, meadow, 0.5), c.townOutline(0.8)...)
	p.poly(townYard, c.townOutline(1)...)
	for _, pt := range scatter(rng, 26, 1) {
		if c.inTown(pt[0], pt[1], 1.2) {
			p.ellipse(pt[0], pt[1], 0.03+rng.Float64()*0.05, 0.015+rng.Float64()*0.02, dirtDark)
		}
	}

	// A trodden path along the front of every row of houses, and a narrow
	// cobbled street where a row is left open, both ending with a rounded
	// end well inside the town.
	kMin := int(math.Floor((c.wy - 1.2) / townRowPitch))
	kMax := int(math.Ceil((c.wy + 1.2) / townRowPitch))
	for k := kMin; k <= kMax; k++ {
		y := float64(k)*townRowPitch - c.wy
		if c.streetRow(k) {
			c.townSpans(y-0.05, 1.6, func(x0, x1 float64) {
				p.line(x0, y-0.05, x1, y-0.05, 0.1, cobble)
				p.ellipse(x0, y-0.05, 0.05, 0.05, cobble)
				p.ellipse(x1, y-0.05, 0.05, 0.05, cobble)
				cobbleStones(p, rng, x0, y-0.05, x1, y-0.05, 0.035)
			})
			continue
		}
		c.townSpans(y+0.03, 1.4, func(x0, x1 float64) {
			p.line(x0, y+0.03, x1, y+0.03, 0.05, dirt)
			p.ellipse(x0, y+0.03, 0.025, 0.025, dirt)
			p.ellipse(x1, y+0.03, 0.025, 0.025, dirt)
		})
	}
	if c.hasSquare() {
		sq := c.squareR()
		p.ellipse(0, 0, sq+0.05, (sq+0.05)*math.Sqrt(0.8), cobble)
		for _, pt := range scatter(rng, int(30*sq/townSquare), sq) {
			p.ellipse(pt[0], pt[1]*0.9, 0.016, 0.011, cobbleStone)
		}
	}
	hallGround(p, c)

	// Kitchen gardens along edges that face other land.
	for d := range 6 {
		if c.same[d] {
			continue
		}
		for t := 0.15; t < 0.85; t += 0.14 {
			x, y := alongEdge(d, t, 0.9)
			p.ellipse(x, y, 0.035, 0.018, gardenBed)
		}
	}

	// Roads from the hamlets come in as gravel, as wide as on the hamlet's
	// side of the edge, narrow as they near the town and turn to cobbles
	// where they enter it, then run on to the square or the nearest street.
	for d := range 6 {
		if !c.townRoadTo(d) {
			continue
		}
		ex, ey := edgeDir(d)
		nx, ny := -ey, ex
		path := c.townRoadPath(d)
		path[0] = [2]float64{ex * 1.1, ey * 1.1}
		in, seg := c.townEntry(path)
		// Gravel from beyond the edge to the town, slightly offset like
		// the hamlet's tracks.
		const off = 0.02
		ax, ay := path[0][0], path[0][1]+off
		bx, by := in[0], in[1]+off*0.5
		p.poly(dirt,
			ax+nx*0.075, ay+ny*0.075, bx+nx*0.055, by+ny*0.055,
			bx-nx*0.055, by-ny*0.055, ax-nx*0.075, ay-ny*0.075)
		p.ellipse(bx, by, 0.055, 0.04, dirt)
		for _, w := range []float64{-0.03, 0.03} {
			p.line(ax+nx*w, ay+ny*w, bx+nx*w*0.8, by+ny*w*0.8, 0.008, dirtDark)
		}
		// Cobbles from the town's edge inwards.
		pts := append([][2]float64{in}, path[seg:]...)
		for i := 1; i < len(pts); i++ {
			a, b := pts[i-1], pts[i]
			p.line(a[0], a[1], b[0], b[1], 0.1, cobble)
			p.ellipse(a[0], a[1], 0.05, 0.05, cobble)
			p.ellipse(b[0], b[1], 0.05, 0.05, cobble)
			cobbleStones(p, rng, a[0], a[1], b[0], b[1], 0.03)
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

	lots := townLots(c, rng)
	shops := shopLots(c, lots)
	for i, l := range lots {
		shop := shops[i]
		switch shop {
		case core.Smithy:
			r := rand.New(rand.NewPCG(rng.Uint64(), 0))
			w := l.w
			add(l.x, l.y, func(q pen) { smithy(q, w, r) })
			continue
		case core.Inn, core.Apothecary:
			l.storeys = 2
		}
		h := newTownHouse(l, rng)
		h.shop = shop
		if shop == core.Store && h.storeys == 1 {
			h.frontis = true
		}
		add(l.x, l.y, h.draw)
	}
	props = append(props, hallProps(p, rng, c)...)

	if c.hasSquare() {
		add(0.04, 0.06, waterPump)
		r := rand.New(rand.NewPCG(rng.Uint64(), 0))
		add(-0.16, -0.04, func(q pen) { birch(q, 0.4, r) })
	}

	// Apple trees and a red plank fence in the gardens along edges that
	// face other land.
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
	shop      core.Landmark // what the house is, if it is a shop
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

	if h.shop != core.NoLandmark {
		h.drawShopExtras(p, ex+(cx2-ex)*(1-h.chimney), gy)
		h.drawSign(p)
	}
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
