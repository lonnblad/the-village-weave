package core

import "testing"

func TestStarterBoardLayout(t *testing.T) {
	b := NewStarterBoard()
	counts := map[TileType]int{}
	for _, pt := range b.Tiles() {
		if d := pt.Hex.Distance(Hex{}); d > 1 {
			t.Errorf("tile %v is %d steps from the center, want at most 1", pt.Hex, d)
		}
		counts[pt.Type]++
	}
	want := map[TileType]int{City: 1, Forest: 2, Grain: 2, Mountain: 2}
	for tt, n := range want {
		if counts[tt] != n {
			t.Errorf("%v count = %d, want %d", tt, counts[tt], n)
		}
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
