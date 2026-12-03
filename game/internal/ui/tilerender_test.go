package ui

import (
	"math"
	"testing"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// Each direction's edge must face the neighbor in that direction.
func TestEdgeDirPointsAtNeighbor(t *testing.T) {
	l := hexLayout{size: 1, sy: 1}
	for d, n := range (core.Hex{}).Neighbors() {
		nx, ny := l.center(n)
		ex, ey := edgeDir(d)
		// The neighbor's center lies sqrt3 away along the edge direction.
		if math.Abs(nx-ex*sqrt3) > 1e-9 || math.Abs(ny-ey*sqrt3) > 1e-9 {
			t.Errorf("direction %d: edgeDir %v,%v but neighbor at %v,%v", d, ex, ey, nx, ny)
		}
	}
}

// The edge's corners must be the ones on either side of its direction.
func TestEdgeCornersSpanEdge(t *testing.T) {
	for d := range 6 {
		a, b := edgeCorners(d)
		ax, ay := cornerDir(a)
		bx, by := cornerDir(b)
		mx, my := (ax+bx)/2, (ay+by)/2
		ex, ey := edgeDir(d)
		if math.Abs(mx-ex*sqrt3/2) > 1e-9 || math.Abs(my-ey*sqrt3/2) > 1e-9 {
			t.Errorf("direction %d: corners %d,%d have midpoint %v,%v, want %v,%v",
				d, a, b, mx, my, ex*sqrt3/2, ey*sqrt3/2)
		}
	}
}

func TestHexNorm(t *testing.T) {
	for d := range 6 {
		ex, ey := edgeDir(d)
		n, got := hexNorm(ex*sqrt3/2, ey*sqrt3/2)
		if got != d || math.Abs(n-1) > 1e-9 {
			t.Errorf("edge midpoint %d: hexNorm = %v, %d; want 1, %d", d, n, got, d)
		}
	}
	if n, _ := hexNorm(0, 0); n != 0 {
		t.Errorf("hexNorm(center) = %v, want 0", n)
	}
}
