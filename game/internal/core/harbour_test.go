package core

import (
	"errors"
	"testing"
)

// harbourGame returns a game with a harbour town at c (gaps x and y, see
// game/rules/harbours.feature) and land at a and b, so that a tile at d
// would shut y off from the sea.
func harbourGame() (g *Game, c, y, d Hex) {
	g = NewSeeded(1)
	for _, h := range []Hex{{1, 0}, {2, 0}, {0, 1}, {1, 1}, {1, 2}} {
		g.board.Place(h, City)
	}
	c, y, d = Hex{1, 1}, Hex{0, 2}, Hex{0, 3}
	g.board.Upgrade(c)
	g.board.Place(Hex{-1, 2}, Forest)
	g.board.Place(Hex{-1, 3}, Forest)
	return g, c, y, d
}

func TestACanalCostsTwoMoreStone(t *testing.T) {
	g, c, _, d := harbourGame()
	if !g.board.IsTown(c) {
		t.Fatal("no harbour town to test with")
	}
	if !g.NeedsCanal(d) {
		t.Fatal("a tile at d should need a canal")
	}
	if got, want := g.PlayCost(d, Forest), CanalCost; got != want {
		t.Errorf("a forest with a canal costs %v, want %v", got, want)
	}
	if got, want := g.PlayCost(d, City), Cost(City).Add(CanalCost); got != want {
		t.Errorf("a city with a canal costs %v, want %v", got, want)
	}
	g.store = Goods{ResStone: 1}
	if err := g.CanPlay(d, Forest); !errors.Is(err, ErrCantAfford) {
		t.Errorf("a canal with 1 stone in store: %v, want %v", err, ErrCantAfford)
	}
}

func TestOnlyACityGoesInAHarbour(t *testing.T) {
	g, _, y, _ := harbourGame()
	g.store = Goods{ResGrain: 20, ResWood: 20, ResStone: 20, ResFlour: 20}
	if err := g.CanPlay(y, Forest); !errors.Is(err, ErrHarbour) {
		t.Errorf("a forest in the harbour: %v, want %v", err, ErrHarbour)
	}
}

func TestNoMountainShutsAHarbour(t *testing.T) {
	g, _, _, d := harbourGame()
	g.store = Goods{ResGrain: 20, ResWood: 20, ResStone: 20, ResFlour: 20}
	if err := g.CanPlay(d, Mountain); !errors.Is(err, ErrShutsHarbour) {
		t.Errorf("a mountain shutting the harbour: %v, want %v", err, ErrShutsHarbour)
	}
	if err := g.CanPlay(d, Forest); err != nil {
		t.Errorf("a forest with a canal: %v, want it allowed", err)
	}
}
