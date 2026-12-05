package ui

import (
	"cmp"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// Boats: a few small boats out on the water near the shore, rowing boats
// and little sailing boats, bobbing and drifting slowly round where they
// are moored. Which free spots have one is fixed by where the spot is, so
// a boat stays put until land is laid there.

const (
	boatApart = 3  // boats are at least this many hexes apart
	boatEvery = 4  // about one free spot in boatEvery has a boat
	maxBoats  = 6  // at most this many
	boatMinPx = 28 // tiles smaller than this (in pixels) are too small for boats
)

// spotHash mixes a hex's coordinates into a number to choose by.
func spotHash(h core.Hex) uint32 {
	x := uint32(h.Q)*73856093 ^ uint32(h.R)*19349663
	x ^= x >> 13
	x *= 0x5bd1e995
	return x ^ x>>15
}

// drawBoats draws the boats on the free spots of layout l at time t
// (seconds), leaving out skip (where a tile is being previewed).
// Harbour water has its own boats, moored (see drawHarbours).
func drawBoats(dst *ebiten.Image, l hexLayout, spots []core.Hex, skip core.Hex, b *core.Board, t float64) {
	if l.size < boatMinPx {
		return
	}
	// The candidates in an order fixed by their hashes, so each keeps its
	// boat as the board grows elsewhere; a boat too close to one already
	// placed stays ashore.
	var cands []core.Hex
	for _, h := range spots {
		if spotHash(h)%boatEvery == 0 && h != skip && !b.IsHarbourWater(h) {
			cands = append(cands, h)
		}
	}
	slices.SortFunc(cands, func(a, b core.Hex) int { return cmp.Compare(spotHash(a), spotHash(b)) })
	var moored []core.Hex
	for _, h := range cands {
		if len(moored) == maxBoats || slices.ContainsFunc(moored, func(m core.Hex) bool { return m.Distance(h) < boatApart }) {
			continue
		}
		moored = append(moored, h)
		hash := spotHash(h)
		phase := float64(hash%1000) / 1000 * 2 * math.Pi
		cx, cy := l.center(h)
		// Drifting slowly round its mooring, and bobbing on the waves.
		a := t*0.12 + phase
		x := cx + math.Cos(a)*l.size*0.18
		y := cy + math.Sin(a)*l.size*0.18*tileSquash + math.Sin(t*1.7+phase)*l.size*0.012
		facing := 1.0
		if math.Sin(a) < 0 {
			facing = -1 // drifting leftwards, it faces left
		}
		p := pen{dst: dst, ox: x, oy: y, u: l.size, sy: 1}
		drawBoat(p, hash%3 == 0, facing, math.Sin(t*1.7+phase))
	}
}

// drawBoat draws a boat centred on the pen's origin, in tile radii: a
// sailing boat or a rowing boat with someone at the oars, facing right
// (facing 1) or left (-1), tipped a little by the waves (tilt -1..1).
func drawBoat(p pen, sail bool, facing, tilt float64) {
	f := facing
	lean := tilt * 0.008
	// Ripples round the hull, and a short wake behind.
	p.ellipse(0, 0.015, 0.13, 0.03, boatRipple)
	p.polyline(0.006, boatWake, -f*0.12, 0.01, -f*0.2, 0.03)
	p.polyline(0.006, boatWake, -f*0.12, 0.02, -f*0.2, -0.005)
	// The hull: a wooden boat, its bow raised.
	p.poly(boatHull,
		-f*0.1, -0.025+lean, f*0.11, -0.035-lean,
		f*0.07, 0.012, -f*0.08, 0.012)
	p.poly(boatHullDark,
		-f*0.09, 0.0+lean, f*0.09, -0.008-lean,
		f*0.07, 0.012, -f*0.08, 0.012)
	p.line(-f*0.1, -0.025+lean, f*0.11, -0.035-lean, 0.007, boatGunwale)
	if sail {
		// Mast and a white sail.
		p.line(0, -0.03, 0, -0.2, 0.006, boatMast)
		p.poly(boatSail, 0, -0.195, 0, -0.04, f*0.085, -0.045)
		p.poly(boatSailShade, 0, -0.195, 0, -0.04, -f*0.04, -0.05)
		return
	}
	// Someone rowing: a body, a head, a hat, and the oars out.
	p.line(-f*0.06, -0.06, f*0.06, -0.005, 0.005, boatMast)
	p.line(f*0.06, -0.06, -f*0.06, -0.005, 0.005, boatMast)
	p.ellipse(0, -0.055, 0.018, 0.026, boatCoat)
	p.circle(0, -0.088, 0.014, boatFace)
	p.ellipse(0, -0.099, 0.017, 0.006, boatHat)
}
