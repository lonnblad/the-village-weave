package core

import "testing"

func TestNewGameHasStarterBoard(t *testing.T) {
	g := New()
	if got := g.Board().Len(); got != 7 {
		t.Fatalf("Board().Len() = %d, want 7", got)
	}
	if got, _ := g.Board().At(Hex{}); got != City {
		t.Fatalf("center tile = %v, want City", got)
	}
}
