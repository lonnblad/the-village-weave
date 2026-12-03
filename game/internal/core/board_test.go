package core

import "testing"

func TestStarterBoardLayout(t *testing.T) {
	b := NewStarterBoard()
	if b.Len() != 19 {
		t.Fatalf("Len = %d, want 19 (center plus two rings)", b.Len())
	}
	for _, pt := range b.Tiles() {
		if d := pt.Hex.Distance(Hex{}); d > 2 {
			t.Errorf("tile %v is %d steps from the center, want at most 2", pt.Hex, d)
		}
	}
	if got, _ := b.At(Hex{}); got != City {
		t.Errorf("center = %v, want City", got)
	}
}

func TestStarterBoardHasMountainRidge(t *testing.T) {
	b := NewStarterBoard()
	start := Hex{0, -2}
	for i := range 3 {
		h := Hex{start.Q + i, start.R}
		if got, _ := b.At(h); got != Mountain {
			t.Fatalf("ridge tile %v = %v, want Mountain", h, got)
		}
	}
}

func TestStarterBoardGroupsSameTypes(t *testing.T) {
	b := NewStarterBoard()
	// Every type should appear in at least one group of three connected tiles.
	for _, typ := range []TileType{Forest, Grain, Mountain, City} {
		best := 0
		for _, pt := range b.Tiles() {
			if pt.Type == typ {
				best = max(best, groupSize(b, pt.Hex))
			}
		}
		if best < 3 {
			t.Errorf("largest %v group = %d, want at least 3", typ, best)
		}
	}
}

// groupSize counts the tiles connected to h through same-type neighbors.
func groupSize(b *Board, h Hex) int {
	seen := map[Hex]bool{h: true}
	queue := []Hex{h}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		same := b.SameNeighbors(cur)
		for i, n := range cur.Neighbors() {
			if same[i] && !seen[n] {
				seen[n] = true
				queue = append(queue, n)
			}
		}
	}
	return len(seen)
}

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
	if !b.IsTown(Hex{}) {
		t.Error("a city ringed by cities is not a town")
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
	b := NewStarterBoard()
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
