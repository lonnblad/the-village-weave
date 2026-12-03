package core

import "testing"

func TestNeighborsAreAllAtDistanceOne(t *testing.T) {
	h := Hex{2, -1}
	seen := map[Hex]bool{}
	for _, n := range h.Neighbors() {
		if d := h.Distance(n); d != 1 {
			t.Errorf("Distance(%v, %v) = %d, want 1", h, n, d)
		}
		seen[n] = true
	}
	if len(seen) != 6 {
		t.Errorf("got %d distinct neighbors, want 6", len(seen))
	}
}

func TestDistance(t *testing.T) {
	tests := []struct {
		a, b Hex
		want int
	}{
		{Hex{0, 0}, Hex{0, 0}, 0},
		{Hex{0, 0}, Hex{3, 0}, 3},
		{Hex{0, 0}, Hex{2, -3}, 3},
		{Hex{-1, 2}, Hex{1, -1}, 3},
	}
	for _, tt := range tests {
		if got := tt.a.Distance(tt.b); got != tt.want {
			t.Errorf("Distance(%v, %v) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}
