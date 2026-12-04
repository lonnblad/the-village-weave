package core

import "testing"

func TestSameNeighbors(t *testing.T) {
	b := NewBoard()
	b.Place(Hex{0, 0}, City)
	b.Place(Hex{1, 0}, City)    // east
	b.Place(Hex{0, -1}, City)   // north-west
	b.Place(Hex{-1, 0}, Forest) // west, different type
	got := b.SameNeighbors(Hex{0, 0})
	want := [6]bool{East: true, NorthWest: true}
	if got != want {
		t.Errorf("SameNeighbors = %v, want %v", got, want)
	}
	if got := b.SameNeighbors(Hex{5, 5}); got != ([6]bool{}) {
		t.Errorf("SameNeighbors of empty hex = %v, want none", got)
	}
}

func TestIsTown(t *testing.T) {
	b := NewBoard()
	b.Place(Hex{0, 0}, City)
	for i, n := range (Hex{}).Neighbors() {
		if b.IsTown(Hex{}) {
			t.Fatalf("a city with %d city neighbors is a town", i)
		}
		b.Place(n, City)
	}
	if !b.IsRinged(Hex{}) || b.IsTown(Hex{}) {
		t.Error("a ringed city should be ready for a centre, but not yet a town")
	}
	b.Upgrade(Hex{})
	if !b.IsTown(Hex{}) {
		t.Error("an upgraded city ringed by cities is not a town")
	}
	if b.IsTown(Hex{1, 0}) {
		t.Error("a city on the edge of the ring is a town")
	}
	b.Place(Hex{0, 0}, Forest)
	if b.IsTown(Hex{}) {
		t.Error("a forest ringed by cities is a town")
	}
}

func TestPlaceReplaces(t *testing.T) {
	b := NewBoard()
	b.Place(Hex{1, 1}, Forest)
	b.Place(Hex{1, 1}, Grain)
	if got, ok := b.At(Hex{1, 1}); !ok || got != Grain {
		t.Fatalf("At = %v, %v; want Grain, true", got, ok)
	}
	if b.Len() != 1 {
		t.Fatalf("Len = %d, want 1", b.Len())
	}
}

func TestTilesOrderIsStable(t *testing.T) {
	b := NewBoard()
	for i, h := range (Hex{}).Neighbors() {
		b.Place(h, TileType(i%4))
	}
	first := b.Tiles()
	for range 10 {
		again := b.Tiles()
		for i := range first {
			if first[i] != again[i] {
				t.Fatalf("Tiles() order changed at %d: %v vs %v", i, first[i], again[i])
			}
		}
	}
}
