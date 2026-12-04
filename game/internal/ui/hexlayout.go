package ui

import (
	"math"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

var sqrt3 = math.Sqrt(3)

// hexLayout converts between hex coordinates and screen pixels for
// pointy-top hexes of circumradius size, centered on origin. sy squashes the
// grid vertically to give the board a tilted, three-quarter view, and rot
// turns the board rot sixths of a turn counter-clockwise.
type hexLayout struct {
	size             float64
	sy               float64
	originX, originY float64
	rot              int
}

// rotateHex turns h k sixths of a turn counter-clockwise about the middle
// of the board.
func rotateHex(h core.Hex, k int) core.Hex {
	for range ((k % 6) + 6) % 6 {
		h = core.Hex{Q: h.Q + h.R, R: -h.Q}
	}
	return h
}

// center returns the pixel center of h's top face.
func (l hexLayout) center(h core.Hex) (x, y float64) {
	h = rotateHex(h, l.rot)
	x = l.size * sqrt3 * (float64(h.Q) + float64(h.R)/2)
	y = l.size * 1.5 * float64(h.R) * l.sy
	return x + l.originX, y + l.originY
}

// corner returns the i-th corner (0..5, clockwise from upper right) of a
// pointy-top hex of radius r centered on (cx, cy), squashed vertically by sy.
func corner(cx, cy, r, sy float64, i int) (x, y float64) {
	a := math.Pi / 180 * float64(60*i-30)
	return cx + r*math.Cos(a), cy + r*math.Sin(a)*sy
}

// hexAt returns the hex whose top face contains pixel (x, y).
func (l hexLayout) hexAt(x, y float64) core.Hex {
	x, y = x-l.originX, (y-l.originY)/l.sy
	q := (sqrt3/3*x - y/3) / l.size
	r := (2.0 / 3 * y) / l.size
	return rotateHex(roundHex(q, r), -l.rot)
}

// roundHex rounds fractional axial coordinates to the nearest hex.
func roundHex(q, r float64) core.Hex {
	s := -q - r
	rq, rr, rs := math.Round(q), math.Round(r), math.Round(s)
	dq, dr, ds := math.Abs(rq-q), math.Abs(rr-r), math.Abs(rs-s)
	switch {
	case dq > dr && dq > ds:
		rq = -rr - rs
	case dr > ds:
		rr = -rq - rs
	}
	return core.Hex{Q: int(rq), R: int(rr)}
}
