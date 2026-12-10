package ui

import (
	"math/rand/v2"
	"testing"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// randomTownBoard fills a radius-3 board with a random mix of mostly city
// and some grain tiles, so some cities are ringed by cities and become
// towns.
func randomTownBoard(rng *rand.Rand) *core.Board {
	b := core.NewBoard()
	for q := -3; q <= 3; q++ {
		for r := -3; r <= 3; r++ {
			h := core.Hex{Q: q, R: r}
			if h.Distance(core.Hex{}) > 3 {
				continue
			}
			typ := core.Grain
			if rng.Float64() < 0.85 {
				typ = core.City
			}
			b.Place(h, typ)
		}
	}
	for _, pt := range b.Tiles() {
		if b.IsRinged(pt.Hex) {
			b.Upgrade(pt.Hex)
		}
	}
	return b
}

// boardLot is a house plot in board-wide tile units.
type boardLot struct {
	tile core.Hex
	lot  townLot      // moved to board-wide coordinates
	pts  [][2]float64 // footprint
}

func townBoardLots(b *core.Board, seed uint64) []boardLot {
	var out []boardLot
	for _, pt := range b.Tiles() {
		if pt.Type != core.City {
			continue
		}
		c := newTileCtx(pt.Hex, linksFor(b, factsFor(b), pt.Hex))
		if !c.town {
			continue
		}
		for _, l := range townLots(c, rand.New(rand.NewPCG(seed, seedFor(pt.Hex)))) {
			bl := boardLot{tile: pt.Hex, lot: l}
			bl.lot.x += c.wx
			bl.lot.y += c.wy
			for _, p := range l.footprint() {
				bl.pts = append(bl.pts, [2]float64{p[0] + c.wx, p[1] + c.wy})
			}
			out = append(out, bl)
		}
	}
	return out
}

// Houses from neighboring town tiles must never be built on top of each
// other, and no house may spill onto a village or land that isn't town.
func TestTownLotsFitTogetherAcrossTiles(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	layout := hexLayout{size: 1, sy: 1}
	total := 0
	for trial := range 100 {
		b := randomTownBoard(rng)
		lots := townBoardLots(b, uint64(trial))
		total += len(lots)
		for i, a := range lots {
			for _, p := range a.pts {
				h := layout.hexAt(p[0], p[1])
				if !b.IsTown(h) {
					t.Fatalf("trial %d: house of town %v reaches into %v, which is no town", trial, a.tile, h)
				}
			}
			for _, o := range lots[i+1:] {
				if a.lot.overlaps(o.lot, 0) {
					t.Fatalf("trial %d: houses of %v and %v overlap", trial, a.tile, o.tile)
				}
			}
		}
	}
	if total == 0 {
		t.Fatal("no town got any houses")
	}
}

// A town ringed by villages keeps its square and the roads in from the
// villages clear of houses.
func TestTownKeepsSquareAndRoadsOpen(t *testing.T) {
	all := [6]bool{true, true, true, true, true, true}
	c := tileCtx{tileLinks: tileLinks{same: all, town: true}}
	if !c.hasSquare() {
		t.Fatal("a town ringed by villages has no square")
	}
	for seed := range uint64(50) {
		lots := townLots(c, rand.New(rand.NewPCG(seed, 0)))
		if len(lots) < 8 {
			t.Fatalf("seed %d: only %d houses", seed, len(lots))
		}
		for _, l := range lots {
			for _, p := range l.footprint() {
				if p[0]*p[0]+p[1]*p[1]/0.8 < townSquare*townSquare {
					t.Fatalf("seed %d: a house stands on the square at %v", seed, p)
				}
				for _, d := range []int{0, 2, 3, 5} {
					ex, ey := edgeDir(d)
					if distToSegment(p[0], p[1], 0, 0, ex*sqrt3/2, ey*sqrt3/2) < townRoad {
						t.Fatalf("seed %d: a house stands on the road to %d at %v", seed, d, p)
					}
				}
			}
		}
	}
}

// Deep inside a large town the houses carry on without a square.
func TestTownWithinTownHasNoSquare(t *testing.T) {
	all := [6]bool{true, true, true, true, true, true}
	c := tileCtx{tileLinks: tileLinks{same: all, town: true, townNear: all}}
	if c.hasSquare() {
		t.Error("a town ringed by towns has a square")
	}
}

// overlaps reports whether the houses on l and o come closer than gap
// side by side, or stand in the same row.
func (l townLot) overlaps(o townLot, gap float64) bool {
	ax0, ax1 := l.span()
	bx0, bx1 := o.span()
	ay0, ay1 := l.y-houseGroundDepth-0.03, l.y+0.03
	by0, by1 := o.y-houseGroundDepth-0.03, o.y+0.03
	return ax0 < bx1+gap && bx0 < ax1+gap && ay0 < by1 && by0 < ay1
}

// Every shop a centre holds gets its own house plot, and no house is built
// on the ground kept for the church or the town hall.
func TestLandmarksGetTheirPlots(t *testing.T) {
	all := [6]bool{true, true, true, true, true, true}
	for _, site := range []core.TownSite{
		{Hall: core.Church, Shops: [core.MaxShops]core.Landmark{core.Inn, core.Store}},
		{Hall: core.TownHall, Shops: [core.MaxShops]core.Landmark{core.Apothecary, core.School, core.Smithy}},
	} {
		for _, near := range [][6]bool{{}, all} {
			c := tileCtx{tileLinks: tileLinks{same: all, town: true, townNear: near, site: site}}
			for seed := range uint64(20) {
				lots := townLots(c, rand.New(rand.NewPCG(seed, 1)))
				shops := shopLots(c, lots)
				want := 0
				for _, s := range site.Shops {
					if s != core.NoLandmark {
						want++
					}
				}
				if len(shops) != want {
					t.Fatalf("%v: %d shops placed, want %d", site.Hall, len(shops), want)
				}
				for _, l := range lots {
					for _, pt := range l.footprint() {
						if c.hallZone(pt[0], pt[1]) {
							t.Fatalf("%v: a house stands on its ground at %v", site.Hall, pt)
						}
					}
				}
			}
		}
	}
}

// Nothing the countryside tiles grow may stand on a homestead's ground.
func TestHomesteadGroundStaysClear(t *testing.T) {
	for _, trade := range []core.Trade{core.Croft, core.Windmill, core.CharcoalKiln, core.Sawmill, core.Mine, core.Ironworks, core.Farmstead, core.Forestry, core.Quarry} {
		for d := range 6 {
			c := newTileCtx(core.Hex{}, tileLinks{home: core.Homestead{Trade: trade, Dir: d}})
			hx, hy := c.homeCenter()
			if !c.homeClear(hx, hy, 0) {
				t.Fatalf("%v dir %d: the yard isn't clear", trade, d)
			}
			// The yard stays well inside the tile.
			if n, _ := hexNorm(hx, hy); n+homeR/(sqrt3/2) > 0.9 {
				t.Errorf("%v dir %d: the homestead reaches the edge (%.2f)", trade, d, n+homeR/(sqrt3/2))
			}
		}
	}
}
