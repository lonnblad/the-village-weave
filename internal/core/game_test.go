package core

import "testing"

func TestUpdateAdvancesTicks(t *testing.T) {
	g := New()
	for range 3 {
		g.Update()
	}
	if got := g.Ticks(); got != 3 {
		t.Fatalf("Ticks() = %d, want 3", got)
	}
}
