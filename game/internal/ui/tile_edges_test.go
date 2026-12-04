package ui

import (
	"math"
	"slices"
	"testing"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// The patches along a shared edge must land in the same places on the
// board whichever of the two tiles draws them, or the seam would show.
func TestSeamSpotsMatchFromBothSides(t *testing.T) {
	for _, h := range []core.Hex{{Q: 0, R: 0}, {Q: 3, R: -2}, {Q: -4, R: 5}} {
		a := newTileCtx(h, tileLinks{})
		for d, n := range h.Neighbors() {
			b := newTileCtx(n, tileLinks{})
			sa := a.seamSpots(d, 8, 0.07, 1)
			sb := b.seamSpots((d+3)%6, 8, 0.07, 1)
			for i := range sa {
				ax, ay := sa[i].x+a.wx, sa[i].y+a.wy
				bx, by := sb[i].x+b.wx, sb[i].y+b.wy
				if math.Hypot(ax-bx, ay-by) > 1e-9 {
					t.Fatalf("hex %v dir %d spot %d: (%.3f,%.3f) vs (%.3f,%.3f)", h, d, i, ax, ay, bx, by)
				}
				// And they stay close to the edge.
				ex, ey := edgeDir(d)
				if dist := math.Abs(sa[i].x*ex + sa[i].y*ey - sqrt3/2); dist > 0.07+1e-9 {
					t.Fatalf("hex %v dir %d spot %d is %.3f from the edge", h, d, i, dist)
				}
			}
		}
	}
}

func TestLoneVillageTracksLeadToLand(t *testing.T) {
	var c tileCtx
	c.near = [6]core.TileType{core.Forest, 0, core.Mountain, 0, core.Grain, core.Forest}
	got := villageRoads(c)
	if want := []int{4, 0}; !slices.Equal(got, want) {
		t.Errorf("roads = %v, want %v (fields first, then forest)", got, want)
	}

	// With nothing but water around, the old tracks remain.
	if got := villageRoads(tileCtx{}); !slices.Equal(got, []int{4, 0}) {
		t.Errorf("roads with only water = %v", got)
	}

	// A village with village neighbors only has roads to them.
	c.same[1], c.near[1] = true, core.City
	if got := villageRoads(c); !slices.Equal(got, []int{1}) {
		t.Errorf("roads = %v, want [1]", got)
	}
}

func TestLinksForKnowsNeighborTypes(t *testing.T) {
	b := core.NewBoard()
	h := core.Hex{}
	b.Place(h, core.City)
	n := h.Neighbors()
	b.Place(n[0], core.Grain)
	b.Place(n[3], core.City)
	l := linksFor(b, boardFacts{}, h)
	want := [6]core.TileType{core.Grain, 0, 0, core.City, 0, 0}
	if l.near != want {
		t.Errorf("near = %v, want %v", l.near, want)
	}
	c := tileCtx{tileLinks: l}
	for d := range 6 {
		if got := c.landSeam(d); got != (d == 0) {
			t.Errorf("landSeam(%d) = %v", d, got)
		}
	}
}

// A main road crosses each of its edges at the edge's middle, so it meets
// the road on the next tile; and a homestead never stands on the road.
func TestRoadsMeetAtEdgeMiddles(t *testing.T) {
	for a := range 6 {
		for b := a + 1; b < 6; b++ {
			var c tileCtx
			c.way.Road[a], c.way.Road[b] = true, true
			for _, e := range []int{a, b} {
				ex, ey := edgeDir(e)
				if d, _, _ := c.roadDist(ex*sqrt3/2, ey*sqrt3/2); d > 1e-9 {
					t.Errorf("road %d-%d misses the middle of edge %d by %.3f", a, b, e, d)
				}
			}
			c.home = core.Homestead{Trade: core.Croft, Dir: (a + 1) % 6}
			hx, hy := c.homeCenter()
			if d, _, _ := c.roadDist(hx, hy); d < homeR {
				t.Errorf("road %d-%d: homestead %.2f from the road", a, b, d)
			}
		}
	}
}

func TestEachHomesteadWallsItsOwnLand(t *testing.T) {
	b := core.NewBoard()
	b.Place(core.Hex{}, core.City)
	a, c := core.Hex{Q: 1}, core.Hex{R: 1} // two fields by the hamlet, side by side
	b.Place(a, core.Grain)
	b.Place(c, core.Grain)
	far := core.Hex{Q: 2} // a field beyond a, worked by a's croft
	b.Place(far, core.Grain)
	f := factsFor(b)
	if f.worked[a] == f.worked[c] {
		t.Fatal("the two fields should have a croft each")
	}
	wallBetween := func(x, y core.Hex) int {
		n := 0
		for d, nb := range x.Neighbors() {
			if nb == y {
				if linksFor(b, f, x).wall[d] {
					n++
				}
				if linksFor(b, f, y).wall[(d+3)%6] {
					n++
				}
			}
		}
		return n
	}
	if got := wallBetween(a, c); got != 1 {
		t.Errorf("between two crofts' fields: %d walls, want 1", got)
	}
	if got := wallBetween(a, far); got != 0 {
		t.Errorf("inside one croft's land: %d walls, want 0", got)
	}
}
