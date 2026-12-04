package core

import (
	"errors"
	"slices"
	"testing"
)

func TestNewGameHasStarterBoardAndHand(t *testing.T) {
	g := NewSeeded(1)
	if got := g.Board().Len(); got != 19 {
		t.Fatalf("Board().Len() = %d, want 19", got)
	}
	want := []TileType{Grain, Grain, Forest, Forest, City}
	if got := g.Hand(); !slices.Equal(got, want) {
		t.Fatalf("Hand() = %v, want %v", got, want)
	}
	if g.Round() != 1 || g.Score() != 0 || !g.Store().Covers(Cost(City)) {
		t.Errorf("round %d, score %d, store %v", g.Round(), g.Score(), g.Store())
	}
}

func TestPlace(t *testing.T) {
	g := NewSeeded(1)
	spot := Hex{3, -1} // just east of the ring
	if !g.CanPlace(spot) {
		t.Fatalf("CanPlace(%v) = false, want true", spot)
	}
	if err := g.Place(spot, Forest); err != nil {
		t.Fatalf("Place: %v", err)
	}
	if got, ok := g.Board().At(spot); !ok || got != Forest {
		t.Fatalf("At(%v) = %v, %v; want Forest, true", spot, got, ok)
	}
	if want := []TileType{Grain, Grain, Forest, City}; !slices.Equal(g.Hand(), want) {
		t.Errorf("hand after placing = %v, want %v", g.Hand(), want)
	}
	if g.Store() != startingStore {
		t.Errorf("a land card cost %v", startingStore.Sub(g.Store()))
	}
}

func TestCityCostsAndRoundRefills(t *testing.T) {
	g := NewSeeded(1)
	if err := g.Place(Hex{3, -1}, City); err != nil {
		t.Fatalf("Place city: %v", err)
	}
	if want := startingStore.Sub(Cost(City)); g.Store() != want {
		t.Errorf("store = %v, want %v", g.Store(), want)
	}
	// Now there is nothing left to pay for another.
	g.hand = append(g.hand, City)
	if err := g.Place(Hex{3, -2}, City); !errors.Is(err, ErrCantAfford) {
		t.Errorf("second city: %v, want ErrCantAfford", err)
	}

	before := g.Store()
	e := g.EndRound()
	if g.Round() != 2 || len(g.Hand()) != HandSize {
		t.Errorf("round %d, hand %v", g.Round(), g.Hand())
	}
	if g.Store() != before.Add(e.Surplus) || g.Score() != e.Points || e.Points == 0 {
		t.Errorf("store %v, score %d after a round of %v and %d points", g.Store(), g.Score(), e.Surplus, e.Points)
	}
}

func TestHungrySettlementCantGrow(t *testing.T) {
	g := NewSeeded(1)
	b := NewBoard()
	b.Place(Hex{}, City)
	b.Place(Hex{Q: 1}, Mountain) // stone, but no grain or wood
	g.board = b
	if err := g.CanPlay(Hex{Q: -1}, City); !errors.Is(err, ErrNotFed) {
		t.Errorf("growing a hungry hamlet: %v, want ErrNotFed", err)
	}
	// A new hamlet of its own is fine.
	if err := g.CanPlay(Hex{Q: 2}, City); err != nil {
		t.Errorf("a new hamlet: %v", err)
	}
}

func TestPlaceRejectsBadSpots(t *testing.T) {
	g := NewSeeded(1)
	tests := []struct {
		name string
		h    Hex
		t    TileType
		want error
	}{
		{"occupied", Hex{0, 0}, Forest, ErrOccupied},
		{"floating", Hex{9, 9}, Forest, ErrNotAdjacent},
		{"not in hand", Hex{3, -1}, TileType(99), ErrNotInHand},
	}
	for _, tt := range tests {
		if err := g.Place(tt.h, tt.t); !errors.Is(err, tt.want) {
			t.Errorf("%s: Place(%v) = %v, want %v", tt.name, tt.h, err, tt.want)
		}
	}
	if g.Board().Len() != 19 {
		t.Errorf("board changed after rejected placements: %d tiles", g.Board().Len())
	}
}

func TestOpenSpots(t *testing.T) {
	g := NewSeeded(1)
	spots := g.OpenSpots()
	// Around a full two-ring hexagon lies the third ring: 18 hexes.
	if len(spots) != 18 {
		t.Fatalf("len(OpenSpots) = %d, want 18", len(spots))
	}
	for _, h := range spots {
		if d := h.Distance(Hex{}); d != 3 {
			t.Errorf("open spot %v at distance %d, want 3", h, d)
		}
	}
	if err := g.Place(spots[0], Forest); err != nil {
		t.Fatal(err)
	}
	for _, h := range g.OpenSpots() {
		if h == spots[0] {
			t.Errorf("OpenSpots still lists %v after placing there", h)
		}
	}
}

func TestBoardCloneIsIndependent(t *testing.T) {
	b := NewStarterBoard()
	c := b.Clone()
	c.Place(Hex{5, 5}, City)
	if _, ok := b.At(Hex{5, 5}); ok {
		t.Error("placing on the clone changed the original")
	}
	if c.Len() != b.Len()+1 {
		t.Errorf("clone Len = %d, want %d", c.Len(), b.Len()+1)
	}
}
