package ui

import (
	"testing"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

func TestHexAtRoundTripsCenters(t *testing.T) {
	for _, sy := range []float64{1, 0.75} {
		l := hexLayout{size: 40, sy: sy, originX: 300, originY: 200}
		for q := -3; q <= 3; q++ {
			for r := -3; r <= 3; r++ {
				h := core.Hex{Q: q, R: r}
				x, y := l.center(h)
				if got := l.hexAt(x, y); got != h {
					t.Errorf("sy=%v: hexAt(center(%v)) = %v", sy, h, got)
				}
				// A point well inside the hex, but off center, still maps back.
				if got := l.hexAt(x+l.size*0.6, y+l.size*0.3*sy); got != h {
					t.Errorf("sy=%v: hexAt(near center(%v)) = %v", sy, h, got)
				}
			}
		}
	}
}

func TestNeighborCentersAreOneHexWidthApart(t *testing.T) {
	l := hexLayout{size: 50, sy: 1}
	h := core.Hex{}
	cx, cy := l.center(h)
	for _, n := range h.Neighbors() {
		nx, ny := l.center(n)
		dx, dy := nx-cx, ny-cy
		d2 := dx*dx + dy*dy
		want := 3 * l.size * l.size // (sqrt3 * size)^2
		if diff := d2 - want; diff > 1e-6 || diff < -1e-6 {
			t.Errorf("distance^2 to %v = %v, want %v", n, d2, want)
		}
	}
}

func TestInsideHex(t *testing.T) {
	tests := []struct {
		x, y float64
		want bool
	}{
		{0, 0, true},
		{0, 0.99, true},
		{0, 1.01, false},
		{0.86, 0, true},
		{0.87, 0, false},
		{0.8, 0.6, false},
	}
	for _, tt := range tests {
		if got := insideHex(tt.x, tt.y, 1); got != tt.want {
			t.Errorf("insideHex(%v, %v, 1) = %v, want %v", tt.x, tt.y, got, tt.want)
		}
	}
}

func TestALoadedBoardFitsTheScreen(t *testing.T) {
	g := core.New()
	g.Board().Place(core.Hex{}, core.City)
	v := newBoardView(nil, g)
	v.fitBoard()
	if v.zoom != startZoom {
		t.Errorf("a small board loads at zoom %v, want the starting zoom %v", v.zoom, startZoom)
	}
	// A long row of tiles going east: too wide to fit at the start zoom.
	for q := 1; q <= 30; q++ {
		g.Board().Place(core.Hex{Q: q}, core.Forest)
	}
	v.fitBoard()
	if v.zoom >= startZoom || v.zoom < minZoom {
		t.Fatalf("a 31-tile row loads at zoom %v", v.zoom)
	}
	l := v.layout()
	for _, h := range []core.Hex{{}, {Q: 30}} {
		x, y := l.center(h)
		if x < 0 || x > float64(disp.pw) || y < 0 || y > float64(disp.ph) {
			t.Errorf("tile %v is at (%.0f, %.0f), off screen", h, x, y)
		}
	}
}

func TestATurnedBoardStillFindsItsHexes(t *testing.T) {
	for rot := range 6 {
		l := hexLayout{size: 40, sy: 0.75, originX: 300, originY: 200, rot: rot}
		for q := -3; q <= 3; q++ {
			for r := -3; r <= 3; r++ {
				h := core.Hex{Q: q, R: r}
				if got := l.hexAt(l.center(h)); got != h {
					t.Errorf("rot %d: hexAt(center(%v)) = %v", rot, h, got)
				}
			}
		}
		// A sixth of a turn counter-clockwise takes east to north-east.
		east := rotateHex(core.Hex{Q: 1}, rot)
		if want := (core.Hex{}).Neighbors()[rot]; east != want {
			t.Errorf("rot %d turns east to %v, want %v", rot, east, want)
		}
	}
}

func TestTurningKeepsTheMiddleOfTheScreen(t *testing.T) {
	g := core.New()
	v := newBoardView(nil, g)
	v.panX, v.panY = 130, -70
	mid := func() core.Hex { return v.layout().hexAt(float64(disp.pw)/2, float64(disp.ph)/2) }
	before := mid()
	for _, k := range []int{1, 1, -1, 4, -5} {
		v.turn(k)
		if got := mid(); got != before {
			t.Fatalf("after turning %d (to %d) the middle shows %v, want %v", k, v.rot, got, before)
		}
	}
	v.turn(-v.rot)
	if v.rot != 0 {
		t.Errorf("back to north leaves rot %d", v.rot)
	}
}

func TestTurnedLinksFaceTheirNeighbors(t *testing.T) {
	var l tileLinks
	l.near[core.East] = core.Forest
	l.home.Dir = core.West
	r := l.rotated(1)
	if r.near[core.NorthEast] != core.Forest || r.near[core.East] != 0 || r.home.Dir != core.SouthWest || r.rot != 1 {
		t.Errorf("turned links: near %v, home dir %d, rot %d", r.near, r.home.Dir, r.rot)
	}
}
