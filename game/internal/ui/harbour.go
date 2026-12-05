package ui

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// Harbours and canals (see core/harbour.go). A harbour town has a jetty
// out into each gap of its ring, with boats moored along it. A canal runs
// through its tile from the middle out to each edge with water (or another
// canal) beyond, lined with stone; roads cross it on bridges.

const (
	canalW      = 0.15 // the canal's water, in tile radii
	canalStoneW = 0.24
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

// canalGround paints the canal: a channel of water edged with stone.
func canalGround(p pen, c tileCtx) {
	if !c.hasCanal() {
		return
	}
	lines := c.canalLines()
	for _, ln := range lines {
		p.line(ln[0][0], ln[0][1], ln[1][0], ln[1][1], canalStoneW, quayStone)
	}
	p.circle(0, 0, canalStoneW/2, quayStone)
	for _, ln := range lines {
		p.line(ln[0][0], ln[0][1], ln[1][0], ln[1][1], canalW, lakeBase)
	}
	p.circle(0, 0, canalW/2, lakeBase)
	for _, ln := range lines {
		// A ripple down the middle.
		x0, y0 := ln[0][0]*0.3+ln[1][0]*0.7, ln[0][1]*0.3+ln[1][1]*0.7
		x1, y1 := ln[0][0]*0.6+ln[1][0]*0.4, ln[0][1]*0.6+ln[1][1]*0.4
		p.line(x0, y0, x1, y1, 0.012, lakeWave)
	}
}

// drawHarbours draws each harbour town's jetties, with boats moored along
// them, on the water of layout l at time t (seconds).
func drawHarbours(dst *ebiten.Image, l hexLayout, b *core.Board, t float64) {
	if l.size < boatMinPx {
		return
	}
	for centre, gaps := range b.Harbours() {
		cx, cy := l.center(centre)
		for _, g := range gaps {
			gx, gy := l.center(g)
			dx, dy := gx-cx, gy-cy
			// From under the town's edge out into the water.
			x0, y0 := cx+dx*0.42, cy+dy*0.42
			x1, y1 := cx+dx*0.8, cy+dy*0.8
			n := math.Hypot(dx, dy)
			ux, uy := dx/n, dy/n // along the jetty
			p := pen{dst: dst, u: 1, sy: 1}
			w := l.size * 0.09
			// Posts, then the planking on them.
			for k := range 4 {
				f := 0.47 + float64(k)*0.11
				px, py := cx+dx*f, cy+dy*f
				for _, side := range []float64{-1, 1} {
					sx, sy := px-uy*w*0.5*side, py+ux*w*0.5*side*tileSquash
					p.line(sx, sy, sx, sy+l.size*0.05, l.size*0.014, jettyPost)
				}
			}
			p.line(x0, y0+l.size*0.012, x1, y1+l.size*0.012, w, jettyShade)
			p.line(x0, y0, x1, y1, w, jettyPlank)
			for k := range 9 {
				f := 0.45 + float64(k)*0.04
				px, py := cx+dx*f, cy+dy*f
				p.line(px-uy*w*0.5, py+ux*w*0.5*tileSquash, px+uy*w*0.5, py-ux*w*0.5*tileSquash, l.size*0.004, jettyShade)
			}
			// A boat moored either side of the jetty's end.
			hash := spotHash(g)
			for i, side := range []float64{-1, 1} {
				if i == 1 && hash%2 == 0 {
					break // only one, now and then
				}
				bx := cx + dx*0.7 - uy*l.size*0.16*side
				by := cy + dy*0.7 + ux*l.size*0.16*side*tileSquash
				phase := float64(hash%1000)/1000*2*math.Pi + float64(i)
				bob := math.Sin(t*1.5 + phase)
				bp := pen{dst: dst, ox: bx, oy: by + bob*l.size*0.008, u: l.size, sy: 1}
				facing := 1.0
				if ux < 0 {
					facing = -1
				}
				drawBoat(bp, (hash>>3+uint32(i))%2 == 0, facing, bob)
			}
		}
	}
}
