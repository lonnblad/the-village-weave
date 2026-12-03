package core

import "testing"

func TestNewGameHasStarterBoard(t *testing.T) {
	g := New()
	if got := g.Board().Len(); got != 19 {
		t.Fatalf("Board().Len() = %d, want 19", got)
	}
	if got, _ := g.Board().At(Hex{}); got != City {
		t.Fatalf("center tile = %v, want City", got)
	}
}
