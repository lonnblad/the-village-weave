package core

import "testing"

// A sawmill is saved and replayed, and saws planks.
func TestASawmillIsSavedAndReplayed(t *testing.T) {
	g := NewSeeded(3)
	built := false
	for range 30 {
		if !built {
			for _, pt := range g.Board().Tiles() {
				if g.CanBuildSawmill(pt.Hex) == nil && g.BuildSawmill(pt.Hex) == nil {
					built = true
					break
				}
			}
		}
		playRounds(t, g, 1)
	}
	if !built {
		t.Fatal("no sawmill could be built in 30 rounds")
	}
	if g.Store()[ResPlanks] == 0 && g.Economy().Balance[ResPlanks] == 0 {
		t.Error("the sawmill made no planks")
	}
	data, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	r, err := Load(data)
	if err != nil {
		t.Fatal(err)
	}
	if r.Score() != g.Score() || r.Store() != g.Store() {
		t.Errorf("reloaded: score %d, store %v; want %d, %v", r.Score(), r.Store(), g.Score(), g.Store())
	}
}

// Games from before sawmills can't build one.
func TestNoSawmillsUnderTheOldRules(t *testing.T) {
	g := NewSeeded(3)
	g.setRules(rulesLadder)
	playRounds(t, g, 10)
	for _, pt := range g.Board().Tiles() {
		if err := g.CanBuildSawmill(pt.Hex); err != ErrNoSawmill {
			t.Fatalf("a sawmill at %v under the old rules: %v", pt.Hex, err)
		}
	}
}
