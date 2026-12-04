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

func TestSteppedRenderSizesOnlyScaleDown(t *testing.T) {
	tr := newSteppedTileRenderer(hexSize)
	anchor := stepAnchor * disp.s
	if got := tr.renderSize(anchor); math.Abs(got-anchor) > 1e-9 {
		t.Errorf("the starting zoom renders at %v, want itself (%v)", got, anchor)
	}
	seen := map[float64]bool{}
	for z := minZoom; z <= maxZoom; z *= 1.1 {
		scale := z * disp.s
		got := tr.renderSize(scale)
		if got < scale-1e-9 || got > scale*sizeStep+1e-9 {
			t.Errorf("scale %.3f renders at %.3f, want between it and %.1f× it", scale, got, sizeStep)
		}
		if tr.lodFor(scale) != lodMap {
			seen[got] = true
		}
	}
	if len(seen) > 5 {
		t.Errorf("zooming through the detailed art renders it at %d sizes, want few", len(seen))
	}
	if plain := newTileRenderer(hexSize); plain.renderSize(0.93) != 0.93 {
		t.Error("an unstepped renderer should render at the scale itself")
	}
}

func TestZoomingOutLeavesOutDetailThenDrawsAMap(t *testing.T) {
	tr := newSteppedTileRenderer(hexSize)
	for _, c := range []struct {
		zoom float64
		want lod
	}{{startZoom, lodDetail}, {0.55, lodSimple}, {0.3, lodMap}} {
		if got := tr.lodFor(c.zoom * disp.s); got != c.want {
			t.Errorf("zoom %v draws at level %d, want %d", c.zoom, got, c.want)
		}
	}
	if got := newTileRenderer(hexSize).lodFor(0.3 * disp.s); got != lodDetail {
		t.Error("an unstepped renderer (cards, menu) should always draw in detail")
	}
}
