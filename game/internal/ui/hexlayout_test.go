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
