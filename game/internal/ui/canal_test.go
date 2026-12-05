package ui

import (
	"testing"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// A canal turns where land is laid across its end later, and its edges
// follow.
func TestCanalTurnsAtLand(t *testing.T) {
	b := core.NewBoard()
	// A harbour town at (1,1), with water at (0,2) shut off from the sea
	// by forests but for (0,3) (see core/harbour_test.go).
	for _, h := range []core.Hex{{Q: 1, R: 0}, {Q: 2, R: 0}, {Q: 0, R: 1}, {Q: 1, R: 1}, {Q: 1, R: 2}} {
		b.Place(h, core.City)
	}
	b.Upgrade(core.Hex{Q: 1, R: 1})
	b.Place(core.Hex{Q: -1, R: 2}, core.Forest)
	b.Place(core.Hex{Q: -1, R: 3}, core.Forest)
	h := core.Hex{Q: 0, R: 3}
	b.Place(h, core.Forest)
	way, ok := b.Canal(h)
	if !ok {
		t.Fatal("no canal to test with")
	}
	l := linksFor(b, factsFor(b), h)
	if !l.canal[way.In] || !l.canal[way.Out] {
		t.Fatalf("canal edges %v, want both %d and %d", l.canal, way.In, way.Out)
	}
	b.Place(h.Neighbors()[way.Out], core.Forest)
	turned, _ := b.Canal(h)
	if turned.Out == way.Out {
		t.Fatalf("the canal still runs out to %d, across land", way.Out)
	}
	l = linksFor(b, factsFor(b), h)
	var want [6]bool
	want[turned.In], want[turned.Out] = true, true
	if l.canal != want {
		t.Errorf("turned canal edges %v, want %v", l.canal, want)
	}
}
