package ui

import (
	"testing"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

func TestHexAtRoundTripsCenters(t *testing.T) {
	l := hexLayout{size: 40, originX: 300, originY: 200}
	for q := -3; q <= 3; q++ {
		for r := -3; r <= 3; r++ {
			h := core.Hex{Q: q, R: r}
			x, y := l.center(h)
			if got := l.hexAt(x, y); got != h {
				t.Errorf("hexAt(center(%v)) = %v", h, got)
			}
			// A point well inside the hex, but off center, still maps back.
			if got := l.hexAt(x+l.size*0.6, y+l.size*0.3); got != h {
				t.Errorf("hexAt(near center(%v)) = %v", h, got)
			}
		}
	}
}

func TestNeighborCentersAreOneHexWidthApart(t *testing.T) {
	l := hexLayout{size: 50}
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
