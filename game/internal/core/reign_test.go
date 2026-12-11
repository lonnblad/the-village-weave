package core

import (
	"bytes"
	"strings"
	"testing"
)

// A reign saves its length and the carrying on, and loads back the same.
func TestAReignIsSavedAndLoaded(t *testing.T) {
	g := NewReign(3, 4)
	g.Place(Hex{}, g.Hand()[0])
	for !g.ReignOver() {
		g.EndRound()
	}
	if err := g.CarryOn(); err != nil {
		t.Fatal(err)
	}
	if g.CanUndo() {
		t.Error("carrying on can be undone")
	}
	g.EndRound()
	data, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"reign": 4`) || !strings.Contains(string(data), `"carry_on": true`) {
		t.Errorf("the save doesn't hold the reign:\n%s", data)
	}
	l, err := Load(data)
	if err != nil {
		t.Fatal(err)
	}
	fs, _ := g.FinalScore()
	lfs, ok := l.FinalScore()
	if l.Reign() != 4 || !l.CarriedOn() || !ok || lfs != fs || l.Round() != g.Round() || l.Score() != g.Score() {
		t.Errorf("loaded: reign %d carried on %v final %d round %d score %d", l.Reign(), l.CarriedOn(), lfs, l.Round(), l.Score())
	}
	again, _ := l.Save()
	if !bytes.Equal(again, data) {
		t.Error("the loaded reign saves differently")
	}
	if s, _ := ReadSummary(data); s.Reign != 4 {
		t.Errorf("the summary's reign is %d", s.Reign)
	}
}

// A game saved before reigns (with no reign in it) is endless.
func TestOldSavesAreEndless(t *testing.T) {
	g := NewSeeded(5)
	for range 3 {
		g.EndRound()
	}
	data, _ := g.Save()
	if strings.Contains(string(data), "reign") {
		t.Fatalf("an endless game saves a reign:\n%s", data)
	}
	l, err := Load(data)
	if err != nil {
		t.Fatal(err)
	}
	if l.Reign() != 0 || l.ReignOver() {
		t.Errorf("an old save has a reign of %d", l.Reign())
	}
}
