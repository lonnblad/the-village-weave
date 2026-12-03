package ui

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// Two neighboring mountain tiles must agree on the terrain height all along
// their shared edge, whatever the surrounding tiles are, or the ridge would
// show steps and cracks between tiles.
func TestMountainHeightsMatchAcrossSharedEdges(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for trial := range 200 {
		b := core.NewBoard()
		for q := -3; q <= 3; q++ {
			for r := -3; r <= 3; r++ {
				h := core.Hex{Q: q, R: r}
				if h.Distance(core.Hex{}) > 3 {
					continue
				}
				typ := core.Forest
				if rng.Float64() < 0.6 {
					typ = core.Mountain
				}
				b.Place(h, typ)
			}
		}
		shape := func(h core.Hex) mountainShape {
			return newMountainShape(tileCtx{tileLinks: tileLinks{same: b.SameNeighbors(h)}}, rand.New(rand.NewPCG(uint64(trial), seedFor(h))))
		}
		for _, pt := range b.Tiles() {
			if pt.Type != core.Mountain {
				continue
			}
			a := shape(pt.Hex)
			for d, n := range pt.Hex.Neighbors() {
				if !a.same[d] {
					continue
				}
				other := shape(n)
				ex, ey := edgeDir(d)
				for i := 0; i <= 10; i++ {
					// A point on the shared edge, in each tile's own coordinates.
					x, y := alongEdge(d, float64(i)/10, 1)
					ha := a.height(x, y)
					hb := other.height(x-ex*sqrt3, y-ey*sqrt3)
					if math.Abs(ha-hb) > 1e-9 {
						t.Fatalf("trial %d: %v and its neighbor %v disagree at edge point %d: %.4f vs %.4f",
							trial, pt.Hex, n, i, ha, hb)
					}
				}
			}
		}
	}
}

func TestLoneMountainIsARoundedHill(t *testing.T) {
	m := newMountainShape(tileCtx{}, rand.New(rand.NewPCG(3, 4)))
	if h := m.height(m.summitX, m.summitY); h < 0.4 || h > 0.7 {
		t.Errorf("summit height = %.2f, want a modest hill between 0.4 and 0.7", h)
	}
	for d := range 6 {
		x, y := alongEdge(d, 0.5, 1)
		if h := m.height(x, y); h != 0 {
			t.Errorf("height at edge %d = %.3f, want 0 (slopes down to the heath)", d, h)
		}
	}
}
