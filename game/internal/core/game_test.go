package core

import (
	"errors"
	"testing"
)

func TestNewGameHasStarterBoardAndHand(t *testing.T) {
	g := New()
	if got := g.Board().Len(); got != 19 {
		t.Fatalf("Board().Len() = %d, want 19", got)
	}
	want := []TileType{Forest, Grain, Mountain, City}
	got := g.Hand()
	if len(got) != len(want) {
		t.Fatalf("Hand() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Hand() = %v, want %v", got, want)
		}
	}
}

func TestPlace(t *testing.T) {
	g := New()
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
	if len(g.Hand()) != 4 {
		t.Errorf("hand has %d cards after placing, want 4 (it never runs out)", len(g.Hand()))
	}
}

func TestPlaceRejectsBadSpots(t *testing.T) {
	g := New()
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
	g := New()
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
	if err := g.Place(spots[0], City); err != nil {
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
