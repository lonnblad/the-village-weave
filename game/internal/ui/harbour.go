package ui

import (
	"cmp"
	"image/color"
	"maps"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// Harbours and canals (see core/harbour.go). A harbour town has a timber
// wharf along its edge facing each gap of its ring, with a sailing ship
// moored at it. A canal runs
// through its tile from the middle out to each edge with water (or another
// canal) beyond, lined with stone; roads cross it on bridges.

const (
	canalW      = 0.15 // the canal's water, in tile radii
	canalStoneW = 0.3
)

// canalLines returns the canal as lines from the tile's middle out across
// each of its edges.
func (c tileCtx) canalLines() [][2][2]float64 {
	var out [][2][2]float64
	for d, on := range c.canal {
		if on {
			ex, ey := edgeDir(d)
			out = append(out, [2][2]float64{{0, 0}, {ex * 1.05, ey * 1.05}})
		}
	}
	return out
}

// canalChannel strokes the canal's course w wide, with its arms reaching
// reach times out to the edges: one stroke through the middle, so where
// it bends its sides run round in a smooth curve, and an inlet ends
// round in the middle.
func (c tileCtx) canalChannel(q pen, w, reach float64, clr color.Color) {
	var xy []float64
	for i, ln := range c.canalLines() {
		end := []float64{ln[1][0] * reach, ln[1][1] * reach}
		if i == 0 {
			xy = append(append(xy, end...), 0, 0)
		} else {
			xy = append(xy, end...)
		}
	}
	q.polyline(w, clr, xy...)
}

func (c tileCtx) hasCanal() bool { return c.canal != [6]bool{} }

// onCanal reports whether (x, y) is on the canal or its stone edging, or
// within margin of it.
func (c tileCtx) onCanal(x, y, margin float64) bool {
	for _, ln := range c.canalLines() {
		px, py := closestOnSegment(x, y, ln[0][0], ln[0][1], ln[1][0], ln[1][1])
		if math.Hypot(x-px, y-py) < canalStoneW/2+margin {
			return true
		}
	}
	return false
}

// canalBank returns how far below the ground the canal's water lies, as a
// part of the tile's side: the lake's level where the canal runs out to it
// (see cornerBank), so the canal meets the lake flush.
func (c tileCtx) canalBank(t core.TileType) float64 {
	sum, n := 0.0, 0
	for d, on := range c.canal {
		if on && c.facesWater(d) {
			a, b := edgeCorners(d)
			sum += (c.cornerBank(t, a) + c.cornerBank(t, b)) / 2
			n++
		}
	}
	if n == 0 {
		return shoreOf(t).bank()
	}
	return sum / float64(n)
}

// canalGround paints the canal on a tile of type t: a channel cut down
// into the land and lined with stone, its water level with the lake's.
// From above, the water shows lower down the channel than its edges, and
// the far wall of the cut shows above it.
func canalGround(p pen, c tileCtx, t core.TileType) {
	if !c.hasCanal() {
		return
	}
	lines := c.canalLines()
	channel := func(q pen, w, reach float64, clr color.Color) { c.canalChannel(q, w, reach, clr) }
	// The quay along each side, as at a harbour town's edge: paving, a
	// darker coping at the cut, and joints across.
	channel(p, canalStoneW, 1, quayStone)
	channel(p, canalW+0.05, 1, quayStoneDark)
	for _, ln := range lines {
		ex, ey := ln[1][0]/1.05, ln[1][1]/1.05
		for k := 1; k < 8; k++ {
			x, y := ex*float64(k)*0.13, ey*float64(k)*0.13
			for _, s := range []float64{-1, 1} {
				nx, ny := -ey*s, ex*s
				p.line(x+nx*canalW/2, y+ny*canalW/2, x+nx*canalStoneW/2, y+ny*canalStoneW/2, 0.005, quayJoint)
			}
		}
	}
	canalCut(p, c, t, func(m pen) { channel(m, canalW, 1, color.White) })
}

// canalCut paints what shows of the canal's cut where clip (given a pen
// like p, onto a mask) marks: the far wall of dressed stone in courses,
// and the water as far down as the lake. p is the tile's ground pen. The
// cut is drawn as if seen through the clip, on the top face within the
// channel, or through the bank where the canal runs out (see shoreSide),
// so the two meet.
func canalCut(p pen, c tileCtx, t core.TileType, clip func(pen)) {
	lines := c.canalLines()
	channel := func(q pen, w, reach float64, clr color.Color) { c.canalChannel(q, w, reach, clr) }
	drop := min(tileDepth*c.canalBank(t)/p.sy, 0.75*canalW)
	b := p.dst.Bounds()
	mask := ebiten.NewImage(b.Dx(), b.Dy())
	cut := ebiten.NewImage(b.Dx(), b.Dy())
	m, w := p, p
	m.dst, w.dst = mask, cut
	clip(m)
	at := func(f float64) pen { q := w; q.oy += f * drop * p.u * p.sy; return q }
	// Each band is the wall's top edge, lowered: a cap stone, then two
	// course joints.
	channel(w, canalW, 1.6, quayCap)
	channel(at(0.14), canalW, 1.6, quaySideMid)
	for _, f := range []float64{0.33, 0.66} {
		channel(at(f), canalW, 1.6, quayJoint)
		channel(at(f+0.12), canalW, 1.6, quaySideMid)
	}
	w = at(1)
	channel(w, canalW, 1.6, lakeBase) // on out past the edge, to meet the lake
	for _, ln := range lines {
		// A ripple down the middle.
		x0, y0 := ln[0][0]*0.3+ln[1][0]*0.7, ln[0][1]*0.3+ln[1][1]*0.7
		x1, y1 := ln[0][0]*0.6+ln[1][0]*0.4, ln[0][1]*0.6+ln[1][1]*0.4
		w.line(x0, y0, x1, y1, 0.012, lakeWave)
	}
	mask.DrawImage(cut, &ebiten.DrawImageOptions{Blend: ebiten.BlendSourceIn})
	p.dst.DrawImage(mask, nil)
	mask.Deallocate()
	cut.Deallocate()
}

// canalFootbridges lays a plank footbridge over the canal for each of a
// village's tracks (in directions dirs) and paths that crosses it: they all start
// in the middle of the tile, where the canal runs, so the bridges meet
// there. A main road crosses on its own (see wayGround), and a track
// along the canal has nothing to cross.
func canalFootbridges(p pen, c tileCtx, dirs []int) {
	const span = 0.21 // out past the stone edging, at the least slant
	w := streetW + 0.02
	var crossing []int
	for d := range 6 {
		if (slices.Contains(dirs, d) || c.way.Path[d]) && !c.canal[d] && !c.way.Road[d] {
			crossing = append(crossing, d)
		}
	}
	if len(crossing) == 0 {
		return
	}
	for _, d := range crossing {
		ex, ey := edgeDir(d)
		p.line(0, 0.02, ex*span, ey*span+0.02, w+0.02, jettyShade)
	}
	p.circle(0, 0.02, (w+0.02)/2, jettyShade)
	for _, d := range crossing {
		ex, ey := edgeDir(d)
		p.line(0, 0.02, ex*span, ey*span+0.02, w, jettyPlank)
	}
	p.circle(0, 0.02, w/2, jettyPlank)
	for _, d := range crossing {
		// Planks laid across the way.
		ex, ey := edgeDir(d)
		nx, ny := -ey*w/2, ex*w/2
		for k := w / 2; k < span; k += 0.03 {
			x, y := ex*k, ey*k+0.02
			p.line(x-nx, y-ny, x+nx, y+ny, 0.004, jettyShade)
		}
	}
}

// harbourSight is something of a harbour's, drawn with the tiles' props
// in order of depth: y is where it stands on screen.
type harbourSight struct {
	y    float64
	draw func(dst *ebiten.Image)
}

// harbourSights returns each harbour town's wharves, and the ships moored
// at them, on layout l at time t (seconds).
func harbourSights(l hexLayout, b *core.Board, t float64) []harbourSight {
	if l.size < boatMinPx {
		return nil
	}
	var out []harbourSight
	shipped := map[core.Hex]bool{} // one ship to a gap, which two towns may share
	centres := slices.SortedFunc(maps.Keys(b.Harbours()), func(a, c core.Hex) int { return cmp.Or(cmp.Compare(a.R, c.R), cmp.Compare(a.Q, c.Q)) })
	for _, centre := range centres {
		gaps := b.Harbours()[centre]
		cx, cy := l.center(centre)
		rc := rotateHex(centre, l.rot)
		for _, g := range gaps {
			// The edge of the town facing the gap, as seen on screen.
			nb := rc.Neighbors()
			d := slices.Index(nb[:], rotateHex(g, l.rot))
			gx, gy := l.center(g)
			hash := spotHash(g)
			out = append(out, harbourSight{(cy + gy) / 2, func(dst *ebiten.Image) { drawWharf(dst, l, cx, cy, d, hash) }})
			if !shipped[g] {
				shipped[g] = true
				out = append(out, harbourSight{gy + l.size*0.25, func(dst *ebiten.Image) { drawShip(dst, l, cx, cy, gx, gy, hash, t) }})
			}
		}
	}
	slices.SortFunc(out, func(a, b harbourSight) int { return cmp.Compare(a.y, b.y) })
	return out
}

// wharfOut is how far the wharf reaches out into the water, in tile radii.
const wharfOut = 0.3

// drawWharf draws a timber wharf at quay height along the edge of the town
// tile centred on (cx, cy) that faces screen direction d: planking, its
// front on posts down into the water, bollards, and goods stacked on it.
func drawWharf(dst *ebiten.Image, l hexLayout, cx, cy float64, d int, hash uint32) {
	r, sy := l.size, tileSquash
	a, b := edgeCorners(d)
	ax, ay := corner(cx, cy, r, sy, a)
	bx, by := corner(cx, cy, r, sy, b)
	ex, ey := edgeDir(d)
	ox, oy := ex*r*wharfOut, ey*r*wharfOut*sy // out over the water
	// Pulled in a little at the ends, clear of the ring's quays.
	inset := 0.08
	ax, ay, bx, by = ax+(bx-ax)*inset, ay+(by-ay)*inset, bx-(bx-ax)*inset, by-(by-ay)*inset
	p := pen{dst: dst, u: 1, sy: 1}
	thick := tileDepth * r * shoreQuay.bank()
	// The front, down to the water, on posts.
	p.poly(wharfFront, ax+ox, ay+oy, bx+ox, by+oy, bx+ox, by+oy+thick, ax+ox, ay+oy+thick)
	for k := range 7 {
		f := float64(k) / 6
		x, y := ax+ox+(bx-ax)*f, ay+oy+(by-ay)*f
		p.line(x, y, x, y+thick*1.15, r*0.018, jettyPost)
	}
	// The deck, plank by plank.
	p.poly(jettyPlank, ax, ay, bx, by, bx+ox, by+oy, ax+ox, ay+oy)
	for k := 1; k < 14; k++ {
		f := float64(k) / 14
		x, y := ax+(bx-ax)*f, ay+(by-ay)*f
		p.line(x, y, x+ox, y+oy, r*0.004, jettyShade)
	}
	p.line(ax+ox, ay+oy, bx+ox, by+oy, r*0.012, jettyShade)
	// Bollards along the front, and goods: barrels and crates.
	for _, f := range []float64{0.2, 0.8} {
		x, y := ax+ox*0.85+(bx-ax)*f, ay+oy*0.85+(by-ay)*f
		p.line(x, y, x, y-r*0.035, r*0.03, bollard)
		p.ellipse(x, y-r*0.035, r*0.017, r*0.008, bollardTop)
	}
	up := pen{dst: dst, u: r, sy: 1}
	for i := range 3 {
		f := 0.35 + float64(i)*0.1 + float64(hash>>uint(i)%3)*0.02
		x, y := ax+ox*0.45+(bx-ax)*f, ay+oy*0.45+(by-ay)*f
		if (hash>>uint(4+i))%2 == 0 {
			barrel(up.at0(x, y))
		} else {
			crate(up.at0(x, y))
		}
	}
}

// at0 returns an upright pen with its origin at the screen point (x, y).
func (p pen) at0(x, y float64) pen { return pen{dst: p.dst, ox: x, oy: y, u: p.u, sy: 1} }

func barrel(p pen) {
	p.poly(barrelWood, -0.03, 0, -0.03, -0.065, 0.03, -0.065, 0.03, 0)
	p.ellipse(0, 0, 0.03, 0.012, barrelWood)
	p.ellipse(0, -0.065, 0.03, 0.012, barrelTop)
	p.line(-0.03, -0.022, 0.03, -0.022, 0.006, barrelHoop)
	p.line(-0.03, -0.048, 0.03, -0.048, 0.006, barrelHoop)
}

func crate(p pen) {
	p.poly(crateSide, -0.04, 0, -0.04, -0.06, 0, -0.045, 0, 0.015)
	p.poly(crateFront, 0, 0.015, 0, -0.045, 0.045, -0.06, 0.045, 0)
	p.poly(crateTop, -0.04, -0.06, 0, -0.075, 0.045, -0.06, 0, -0.045)
}

// drawShip draws a two-masted coasting ship (a galeas) moored in the gap
// at (gx, gy), alongside the wharf of the town at (cx, cy): its hull
// rocking gently, its gaff sails half set.
func drawShip(dst *ebiten.Image, l hexLayout, cx, cy, gx, gy float64, hash uint32, t float64) {
	phase := float64(hash%1000) / 1000 * 2 * math.Pi
	bob := math.Sin(t*1.2 + phase)
	// Lying off the wharf, in the middle of the gap.
	x := gx + (cx-gx)*0.12
	y := gy + (cy-gy)*0.12 + bob*l.size*0.006
	f := 1.0
	if hash%2 == 0 {
		f = -1 // bow to the left
	}
	p := pen{dst: dst, ox: x, oy: y, u: l.size, sy: 1}
	tilt := bob * 0.01
	// Its reflection and the ripples round it.
	p.ellipse(0, 0.03, 0.42, 0.06, shipShadow)
	p.ellipse(0, 0.025, 0.46, 0.05, boatRipple)
	// The hull: tarred black below, a painted strake, the bow raised.
	p.poly(shipHull,
		-f*0.36, -0.07+tilt, f*0.4, -0.1-tilt,
		f*0.3, 0.02, -f*0.3, 0.02)
	p.poly(shipStrake,
		-f*0.36, -0.07+tilt, f*0.4, -0.1-tilt,
		f*0.385, -0.075-tilt, -f*0.355, -0.05+tilt)
	p.line(-f*0.36, -0.07+tilt, f*0.4, -0.1-tilt, 0.008, shipRail)
	// Two masts, the main mast aft and taller, with gaff sails and a jib.
	masts := []struct{ x, h float64 }{{-f * 0.12, 0.62}, {f * 0.14, 0.52}}
	for _, m := range masts {
		base := -0.075 - tilt*m.x/0.3*f
		p.line(m.x, base, m.x, base-m.h, 0.012, shipMast)
		// The sail, set aft of its mast, bellied a little by the wind.
		top, foot := base-m.h+0.06, base-0.06
		aft := m.x - f*0.24
		p.poly(shipSail,
			m.x, top, aft, top+0.04, aft-f*0.01, foot, m.x, foot)
		p.poly(shipSailShade,
			aft, top+0.04, aft-f*0.01, foot, aft+f*0.05, foot, aft+f*0.04, top+0.06)
		for k := 1; k < 4; k++ {
			fy := top + (foot-top)*float64(k)/4
			p.line(m.x, fy, aft-f*0.005, fy+0.01*float64(k), 0.004, shipSeam)
		}
	}
	// The jib from the foremast to the bowsprit.
	fm := masts[1]
	bow := f * 0.52
	p.line(f*0.38, -0.1, bow, -0.13, 0.01, shipMast)
	p.poly(shipSail, fm.x+f*0.01, -0.075-fm.h+0.05, bow-f*0.01, -0.125, fm.x+f*0.03, -0.12)
	// A pennant at the main masthead, streaming in the wind.
	mm := masts[0]
	top := -0.075 - mm.h
	flap := math.Sin(t*3+phase) * 0.01
	p.poly(shipPennant, mm.x, top, mm.x, top+0.025, mm.x-f*0.12, top+0.015+flap)
}
