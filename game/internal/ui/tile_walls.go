package ui

import (
	"cmp"
	"image/color"
	"math"
	"slices"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// Palisades and town walls (see core/walls.go). A town keeps a palisade
// of pointed stakes round it, a city a stone wall with a parapet; both run
// just inside the settlement's edges towards other land, each tile's
// stretch meeting the next tile's at the seam, so they read as one ring.
//
//   - Where a road leaves, the wall has a gate: posts and a lintel in the
//     palisade, a gatehouse with an arch in the stone wall.
//   - Where the wall comes to the water it ends in a tower at the shore: a
//     timber watchtower, or a round stone tower with a red cone roof. The
//     waterfront itself stays open, with its quays and boats.
//   - Where a canal leaves a harbour, a water gate spans it between the
//     shore towers: a log boom for a palisade, an arch with its portcullis
//     raised for a stone wall.
//   - The stone wall has a small tower where it turns a corner of a tile.

const (
	wallInset = 0.09 // how far inside the edge the wall runs
	gateHalf  = 0.1  // half the width of the gap at a gate, along the edge
)

// isLand reports whether t is land the town walls itself off from.
func isLand(t core.TileType) bool {
	return t == core.Grain || t == core.Forest || t == core.Mountain
}

// wallEdge reports whether the wall runs along edge d.
func (c tileCtx) wallEdge(d int) bool { return c.rampart != core.NoRampart && isLand(c.near[d]) }

// otherEdge returns the edge that shares corner k with edge d.
func otherEdge(d, k int) int {
	for _, e := range []int{(d + 1) % 6, (d + 5) % 6} {
		if a, b := edgeCorners(e); a == k || b == k {
			return e
		}
	}
	return d
}

// wallEnd returns where the wall along edge d ends at its corner k, on the
// ground, and whether it ends at the water there:
//
//   - turning along the next edge of the tile, at the inset corner;
//   - carrying on into the next tile, or stopping at the water, where its
//     line meets that edge, so the next tile's stretch meets it there.
func (c tileCtx) wallEnd(d, k int) (x, y float64, shore bool) {
	e := otherEdge(d, k)
	kx, ky := cornerDir(k)
	if c.wallEdge(e) {
		s := 1 - 2*wallInset/sqrt3
		return kx * s, ky * s, false
	}
	a, b := edgeCorners(e)
	far := a
	if far == k {
		far = b
	}
	fx, fy := cornerDir(far)
	t := 2 * wallInset / sqrt3
	return kx + (fx-kx)*t, ky + (fy-ky)*t, c.near[e] == 0
}

// wallGate says what opening edge d's wall has: a road's gate, a track's
// wicket, a canal's water gate, or none.
type wallGate int

const (
	noGate wallGate = iota
	roadGate
	trackGate
	canalGate
)

func (c tileCtx) gateAt(d int) wallGate {
	switch {
	case c.canal[d]:
		return canalGate
	case c.way.Road[d]:
		return roadGate
	case c.way.Path[d] || (!c.town && hasRoadTo(c, d)):
		return trackGate
	}
	return noGate
}

func hasRoadTo(c tileCtx, d int) bool {
	for _, r := range villageRoads(c) {
		if r == d {
			return true
		}
	}
	return false
}

// rampartProps returns the wall's pieces, gates and towers on a city tile,
// and the water gate on a canal tile, as props to sort with the rest.
func rampartProps(p pen, c tileCtx) []prop {
	var props []prop
	add := func(x, y float64, f func(pen)) {
		q := p.at(x, y)
		props = append(props, prop{y, func() { f(q) }})
	}
	for d := range 6 {
		if g := c.waterGate[d]; g != core.NoRampart {
			half := canalStoneW/2 + 0.05 // along the edge, of its length 1
			ax, ay := alongEdge(d, 0.5-half, 0.96)
			bx, by := alongEdge(d, 0.5+half, 0.96)
			props = append(props, prop{max(ay, by), func() { waterGate(p.at(0, 0), g, ax, ay, bx, by) }})
		}
		if !c.wallEdge(d) {
			continue
		}
		a, b := edgeCorners(d)
		ax, ay, shoreA := c.wallEnd(d, a)
		bx, by, shoreB := c.wallEnd(d, b)
		// Where along the stretch to leave a gap for the gate.
		gate := c.gateAt(d)
		var spans [][2]float64
		if gate == noGate {
			spans = [][2]float64{{0, 1}}
		} else {
			length := math.Hypot(bx-ax, by-ay)
			h := gateHalf / length
			if gate == trackGate {
				h *= 0.6
			}
			spans = [][2]float64{{0, 0.5 - h}, {0.5 + h, 1}}
			mx, my := (ax+bx)/2, (ay+by)/2
			ux, uy := (bx-ax)/length, (by-ay)/length
			g, kind := c.rampart, gate
			add(mx, my, func(q pen) { wallGateway(q, g, kind, ux, uy*p.sy) })
		}
		// The stretches, in short pieces so they sort among the houses.
		for _, s := range spans {
			n := max(1, int(math.Ceil((s[1]-s[0])*8)))
			for i := range n {
				t0 := s[0] + (s[1]-s[0])*float64(i)/float64(n)
				t1 := s[0] + (s[1]-s[0])*float64(i+1)/float64(n)
				x0, y0 := ax+(bx-ax)*t0, ay+(by-ay)*t0
				x1, y1 := ax+(bx-ax)*t1, ay+(by-ay)*t1
				r, q := c.rampart, p.at(0, 0)
				props = append(props, prop{(y0 + y1) / 2, func() { wallPiece(q, r, x0, y0, x1, y1) }})
			}
		}
		// Towers: at the shore, and for a stone wall at the tile's corners.
		for i, end := range [][3]float64{{ax, ay, b2f(shoreA)}, {bx, by, b2f(shoreB)}} {
			x, y, shore := end[0], end[1], end[2] == 1
			k := a
			if i == 1 {
				k = b
			}
			turn := c.wallEdge(otherEdge(d, k))
			switch {
			case shore:
				r := c.rampart
				add(x, y+0.001, func(q pen) { shoreTower(q, r) })
			case turn && c.rampart == core.StoneWall && i == 0:
				add(x, y+0.001, cornerTower) // once per corner
			}
		}
	}
	return props
}

// wallPiece draws a stretch of wall on the ground from (x0, y0) to
// (x1, y1), in tile units, with p at the tile's center.
func wallPiece(p pen, r core.Rampart, x0, y0, x1, y1 float64) {
	length := math.Hypot(x1-x0, y1-y0)
	if length == 0 {
		return
	}
	steps := max(1, int(math.Round(length/0.026)))
	switch r {
	case core.Palisade:
		const h = 0.13
		s := extrude(p, x0, y0, x1, y1, 0.035, 0, h, palisadeLog, palisadeTip)
		for i := range steps + 1 {
			x, y := s.alongFace(float64(i) / float64(steps))
			p.line(x, y, x, y-h, 0.004, palisadeLogDk)
			tx, ty := s.alongTop(float64(i) / float64(steps))
			p.poly(palisadeTip, tx-0.011, ty+0.002, tx, ty-0.024, tx+0.011, ty+0.002)
		}
		x, y := s.alongFace(0)
		u, v := s.alongFace(1)
		p.line(x, y-h*0.35, u, v-h*0.35, 0.007, palisadeLogDk)
	case core.StoneWall:
		const h = 0.12
		s := extrude(p, x0, y0, x1, y1, 0.06, 0, h, wallStone, wallStoneLt)
		x, y := s.alongFace(0)
		u, v := s.alongFace(1)
		for _, f := range []float64{0.33, 0.66} {
			p.line(x, y-h*f, u, v-h*f, 0.003, wallJoint)
		}
		merlons(p, s, max(1, steps/2))
	}
}

// merlons draws n merlons along the top of the strip s.
func merlons(p pen, s strip, n int) {
	for i := range n {
		tx, ty := s.alongTop((float64(i) + 0.5) / float64(n))
		p.rect(tx-0.012, ty-0.028, 0.024, 0.03, wallStone)
		p.rect(tx-0.012, ty-0.028, 0.024, 0.007, wallStoneLt)
	}
}

// strip is a block drawn by extrude: the near face's bottom and top
// edges, on screen.
type strip struct{ face, top [4]float64 }

func (s strip) alongFace(t float64) (x, y float64) {
	return s.face[0] + (s.face[2]-s.face[0])*t, s.face[1] + (s.face[3]-s.face[1])*t
}

func (s strip) alongTop(t float64) (x, y float64) {
	return s.top[0] + (s.top[2]-s.top[0])*t, s.top[1] + (s.top[3]-s.top[1])*t
}

// extrude draws a block th thick on the ground along (x0, y0)–(x1, y1),
// in tile units with p at the tile's center, from height lo up to hi:
// its shadow, the sides that show and its top. The face towards the
// viewer is shaded by which way it looks (the sun is up to the left).
func extrude(p pen, x0, y0, x1, y1, th, lo, hi float64, face, top color.Color) strip {
	length := math.Hypot(x1-x0, y1-y0)
	nx, ny := -(y1-y0)/length*th/2, (x1-x0)/length*th/2
	var base, roof []float64
	for _, c := range [][2]float64{{x0 + nx, y0 + ny}, {x1 + nx, y1 + ny}, {x1 - nx, y1 - ny}, {x0 - nx, y0 - ny}} {
		base = append(base, c[0], c[1]*tileSquash-lo)
		roof = append(roof, c[0], c[1]*tileSquash-hi)
	}
	f := 0 // the near long side (lower on screen) is the face that shows
	if base[1]+base[3] < base[5]+base[7] {
		f = 2
	}
	g := (f + 1) % 4
	s := strip{
		face: [4]float64{base[2*f], base[2*f+1], base[2*g], base[2*g+1]},
		top:  [4]float64{roof[2*f], roof[2*f+1], roof[2*g], roof[2*g+1]},
	}
	ax, ay, bx, by := s.face[0], s.face[1]+lo, s.face[2], s.face[3]+lo
	p.poly(shadow, ax+0.012, ay+0.01, bx+0.012, by+0.01, bx, by, ax, ay)
	p.poly(face, convexHull(append(slices.Clone(base), roof...))...)
	p.poly(top, roof...)
	if (bx-ax)*(by-ay) > 0 || math.Abs(bx-ax) < math.Abs(by-ay)*0.5 {
		p.poly(wallShade, s.face[0], s.face[1], s.face[2], s.face[3], s.top[2], s.top[3], s.top[0], s.top[1])
	}
	return s
}

// convexHull returns the convex hull of the points xy (x, y pairs), in
// order round it.
func convexHull(xy []float64) []float64 {
	pts := make([][2]float64, 0, len(xy)/2)
	for i := 0; i+1 < len(xy); i += 2 {
		pts = append(pts, [2]float64{xy[i], xy[i+1]})
	}
	slices.SortFunc(pts, func(a, b [2]float64) int {
		if a[0] != b[0] {
			return cmp.Compare(a[0], b[0])
		}
		return cmp.Compare(a[1], b[1])
	})
	cross := func(o, a, b [2]float64) float64 { return (a[0]-o[0])*(b[1]-o[1]) - (a[1]-o[1])*(b[0]-o[0]) }
	var hull [][2]float64
	for pass := range 2 {
		start := len(hull)
		for i := range pts {
			pt := pts[i]
			if pass == 1 {
				pt = pts[len(pts)-1-i]
			}
			for len(hull) >= start+2 && cross(hull[len(hull)-2], hull[len(hull)-1], pt) <= 0 {
				hull = hull[:len(hull)-1]
			}
			hull = append(hull, pt)
		}
		hull = hull[:len(hull)-1]
	}
	out := make([]float64, 0, 2*len(hull))
	for _, pt := range hull {
		out = append(out, pt[0], pt[1])
	}
	return out
}

// wallGateway draws the gate in the middle of a wall stretch running along
// (ux, uy): posts and a lintel for a palisade, a gatehouse for a wall.
func wallGateway(p pen, r core.Rampart, kind wallGate, ux, uy float64) {
	if kind == canalGate {
		return // the canal's water gate is drawn on its own (see waterGate)
	}
	half := gateHalf
	if kind == trackGate {
		half *= 0.6
	}
	switch r {
	case core.Palisade:
		for _, s := range []float64{-1, 1} {
			x, y := ux*half*s, uy*half*s
			p.rect(x-0.014, y-0.15, 0.028, 0.15, palisadeLogDk)
			p.poly(palisadeTip, x-0.014, y-0.15, x, y-0.175, x+0.014, y-0.15)
		}
		if kind == roadGate {
			p.line(-ux*half-0.02, -uy*half-0.13, ux*half+0.02, uy*half-0.13, 0.016, palisadeLog)
			p.line(-ux*half-0.02, -uy*half-0.11, ux*half+0.02, uy*half-0.11, 0.008, palisadeLogDk)
		}
	case core.StoneWall:
		if kind == trackGate {
			for _, s := range []float64{-1, 1} {
				x, y := ux*half*s, uy*half*s
				p.rect(x-0.02, y-0.13, 0.04, 0.13, wallStone)
			}
			return
		}
		// A gatehouse astride the road: a square tower with an arch.
		const w, h = 0.2, 0.22
		p.ellipse(0.02, 0.01, w*0.7, 0.03, shadow)
		p.rect(-w/2, -h, w, h, wallStone)
		p.poly(wallStoneDk, w/2, 0, w/2+0.04, -0.03, w/2+0.04, -h-0.03, w/2, -h)
		var arch []float64
		for i := 0; i <= 10; i++ {
			a := math.Pi * float64(i) / 10
			arch = append(arch, -math.Cos(a)*0.045, -0.08-math.Sin(a)*0.04)
		}
		arch = append(arch, 0.045, 0, -0.045, 0)
		p.poly(mineDark, arch...)
		for x := -w/2 + 0.01; x < w/2; x += 0.045 {
			p.rect(x, -h-0.03, 0.025, 0.03, wallStone)
		}
		p.rect(-0.01, -h*0.7, 0.02, 0.035, mineDark) // a window over the arch
		p.line(-w/2, -h*0.45, w/2, -h*0.45, 0.003, wallJoint)
	}
}

// shoreTower draws the tower the wall ends in at the water.
func shoreTower(p pen, r core.Rampart) {
	switch r {
	case core.Palisade:
		// A timber watchtower: four legs, a boarded platform, a roof.
		const w, h = 0.11, 0.2
		dropShadow(p, w)
		for _, x := range []float64{-w / 2, w / 2} {
			p.line(x, 0, x*0.8, -h, 0.012, palisadeLogDk)
		}
		p.line(-w/2, 0, w/2*0.8, -h*0.6, 0.006, palisadeLogDk)
		p.line(w/2, 0, -w/2*0.8, -h*0.6, 0.006, palisadeLogDk)
		p.rect(-w/2-0.01, -h-0.05, w+0.02, 0.05, palisadeLog)
		for x := -w / 2; x < w/2; x += 0.02 {
			p.line(x, -h-0.05, x, -h, 0.003, palisadeLogDk)
		}
		p.poly(roofBoard, -w/2-0.025, -h-0.05, 0, -h-0.12, w/2+0.025, -h-0.05)
		p.poly(roofBoardDark, 0, -h-0.12, w/2+0.025, -h-0.05, 0.01, -h-0.05)
	case core.StoneWall:
		// A round tower with a red cone roof.
		const w, h = 0.13, 0.22
		p.ellipse(0.02, 0.012, w*0.7, 0.03, shadow)
		p.rect(-w/2, -h, w, h, wallStone)
		p.ellipse(0, 0, w/2, 0.02, wallStone)
		p.rect(w*0.15, -h, w*0.35, h, wallStoneDk)
		p.ellipse(w*0.32, 0, w*0.18, 0.012, wallStoneDk)
		for _, y := range []float64{-h * 0.35, -h * 0.7} {
			p.ellipse(0, y, w/2, 0.012, wallJoint)
		}
		p.rect(-0.008, -h*0.62, 0.016, 0.04, mineDark)
		p.ellipse(0, -h, w/2+0.01, 0.022, wallStoneLt)
		p.poly(roofTile, -w/2-0.015, -h, 0, -h-0.13, w/2+0.015, -h)
		p.poly(roofTileDark, 0, -h-0.13, w/2+0.015, -h, w*0.15, -h+0.01)
	}
}

// cornerTower is a small square tower where the stone wall turns.
func cornerTower(p pen) {
	const w, h = 0.07, 0.15
	p.ellipse(0.01, 0.008, w*0.7, 0.02, shadow)
	p.rect(-w/2, -h, w, h, wallStone)
	p.poly(wallStoneDk, w/2, 0, w/2+0.025, -0.02, w/2+0.025, -h-0.02, w/2, -h)
	for x := -w / 2; x < w/2; x += 0.03 {
		p.rect(x, -h-0.025, 0.018, 0.025, wallStone)
	}
}

// waterGate draws the gate over a canal where it leaves a harbour: a
// tower on each bank, at (ax, ay) and (bx, by) on the ground in tile
// units (p is at the tile's center), with a log boom on floats between
// them for a palisade, or a bridge of wall with an arch for the boats and
// its portcullis raised for a stone wall.
func waterGate(p pen, r core.Rampart, ax, ay, bx, by float64) {
	if ay > by { // the far tower first, then the gate, then the near one
		ax, ay, bx, by = bx, by, ax, ay
	}
	tower := func(x, y float64) { shoreTower(p.at(x, y).scaled(0.8), r) }
	tower(ax, ay)
	switch r {
	case core.Palisade:
		s := extrude(p, ax, ay, bx, by, 0.03, -0.005, 0.02, palisadeLogDk, palisadeLog)
		for _, t := range []float64{0.3, 0.5, 0.7} {
			x, y := s.alongFace(t)
			p.ellipse(x, y+0.004, 0.016, 0.009, palisadeTip)
		}
	case core.StoneWall:
		const h = 0.17
		s := extrude(p, ax, ay, bx, by, 0.07, 0, h, wallStone, wallStoneLt)
		x0, y0 := s.alongFace(0)
		x1, y1 := s.alongFace(1)
		if math.Abs(x1-x0) > 0.1 { // the arch shows on a face seen from the front
			var arch []float64
			const n = 12
			for i := 0; i <= n; i++ {
				a := math.Pi * float64(i) / n
				x, y := s.alongFace(0.5 - math.Cos(a)*0.3)
				arch = append(arch, x, y-math.Sin(a)*0.1)
			}
			p.poly(canalArch, arch...)
			for i := 1; i < 6; i++ {
				x, y := s.alongFace(0.2 + 0.6*float64(i)/6)
				p.line(x, y-0.07, x, y-0.1, 0.004, mineDark)
			}
		}
		p.line(x0, y0-h*0.72, x1, y1-h*0.72, 0.003, wallJoint)
		merlons(p, s, 5)
	}
	tower(bx, by)
}

var (
	palisadeLog   = color.RGBA{0x8a, 0x6a, 0x48, 0xff}
	palisadeLogDk = color.RGBA{0x66, 0x4c, 0x33, 0xff}
	palisadeTip   = color.RGBA{0xc9, 0xa8, 0x78, 0xff}
	wallStone     = color.RGBA{0xb4, 0xab, 0x9e, 0xff}
	wallStoneDk   = color.RGBA{0x92, 0x8a, 0x7f, 0xff}
	wallStoneLt   = color.RGBA{0xcd, 0xc5, 0xb8, 0xff}
	wallJoint     = color.RGBA{0x84, 0x7c, 0x71, 0xff}
	canalArch     = color.RGBA{0x2f, 0x4a, 0x55, 0xff}
	wallShade     = color.RGBA{0, 0, 0, 0x22}
)
