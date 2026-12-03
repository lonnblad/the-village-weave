package ui

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// randomTownBoard fills a radius-3 board with a random mix of city and
// grain tiles.
func randomTownBoard(rng *rand.Rand) *core.Board {
	b := core.NewBoard()
	for q := -3; q <= 3; q++ {
		for r := -3; r <= 3; r++ {
			h := core.Hex{Q: q, R: r}
			if h.Distance(core.Hex{}) > 3 {
				continue
			}
			typ := core.Grain
			if rng.Float64() < 0.65 {
				typ = core.City
			}
			b.Place(h, typ)
		}
	}
	return b
}

// boardLot is a house plot in board-wide tile units.
type boardLot struct {
	tile   core.Hex
	row    float64      // board-wide y of the front wall
	x0, x1 float64      // board-wide reach to the left and right
	pts    [][2]float64 // footprint
}

func townBoardLots(b *core.Board, seed uint64) []boardLot {
	var out []boardLot
	for _, pt := range b.Tiles() {
		if pt.Type != core.City {
			continue
		}
		c := newTileCtx(pt.Hex, b.SameNeighbors(pt.Hex))
		if !c.isTown() {
			continue
		}
		for _, l := range townLots(c, rand.New(rand.NewPCG(seed, seedFor(pt.Hex)))) {
			x0, x1 := l.span()
			bl := boardLot{tile: pt.Hex, row: l.y + c.wy, x0: x0 + c.wx, x1: x1 + c.wx}
			for _, p := range l.footprint() {
				bl.pts = append(bl.pts, [2]float64{p[0] + c.wx, p[1] + c.wy})
			}
			out = append(out, bl)
		}
	}
	return out
}

// Houses from neighboring town tiles must never be built on top of each
// other, and no house may spill onto land that isn't town.
func TestTownLotsFitTogetherAcrossTiles(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	layout := hexLayout{size: 1, sy: 1}
	for trial := range 100 {
		b := randomTownBoard(rng)
		lots := townBoardLots(b, uint64(trial))
		if len(lots) == 0 {
			t.Fatalf("trial %d: no houses at all", trial)
		}
		for i, a := range lots {
			for _, p := range a.pts {
				h := layout.hexAt(p[0], p[1])
				if typ, ok := b.At(h); !ok || typ != core.City {
					t.Fatalf("trial %d: house of tile %v reaches into %v (%v)", trial, a.tile, h, typ)
				}
			}
			for _, o := range lots[i+1:] {
				// Rows are far enough apart that only houses in the same
				// row could collide.
				if math.Abs(a.row-o.row) < 1e-6 && a.x0 < o.x1 && o.x0 < a.x1 {
					t.Fatalf("trial %d: houses of %v and %v overlap", trial, a.tile, o.tile)
				}
			}
		}
	}
}

// A lone city tile stays a village; only joined city tiles become a town.
func TestTownNeedsNeighbors(t *testing.T) {
	if (tileCtx{}).isTown() {
		t.Error("a lone city tile became a town")
	}
	if !(tileCtx{same: [6]bool{core.East: true}}).isTown() {
		t.Error("a city tile with a city neighbor stayed a village")
	}
}

// The middle of a large town opens into a market square.
func TestTownSquareKeepsMiddleOpen(t *testing.T) {
	c := tileCtx{same: [6]bool{true, true, true, true, true, true}}
	for seed := range uint64(50) {
		for _, l := range townLots(c, rand.New(rand.NewPCG(seed, 0))) {
			for _, p := range l.footprint() {
				if p[0]*p[0]+p[1]*p[1]/0.8 < townSquare*townSquare {
					t.Fatalf("seed %d: a house stands on the square at %v", seed, p)
				}
			}
		}
	}
}
