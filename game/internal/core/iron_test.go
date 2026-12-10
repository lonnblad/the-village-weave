package core

import "testing"

// A game that mines, smelts and grows its crofts is saved and replayed the
// same.
func TestTheIronChainIsSavedAndReplayed(t *testing.T) {
	g := NewSeeded(11)
	upgraded := 0
	for range 40 {
		// Upgrade whatever can be, then play the rest anywhere.
		for _, c := range g.Hand() {
			for _, pt := range g.Board().Tiles() {
				if pt.Type == c && g.IsUpgrade(pt.Hex, c) && g.CanPlay(pt.Hex, c) == nil {
					if err := g.Place(pt.Hex, c); err != nil {
						t.Fatal(err)
					}
					upgraded++
					break
				}
			}
		}
		playRounds(t, g, 1)
	}
	if upgraded == 0 {
		t.Fatal("nothing was upgraded")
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

// Under the rules before iron, smithies forge nothing.
func TestOldSmithiesForgeNothing(t *testing.T) {
	b := NewBoard()
	b.noIron = true
	b.ironworks[Hex{}] = true
	e := Economy{}
	b.runWorks(&e, Goods{ResIron: 5, ResOre: 5, ResCharcoal: 5})
	if !e.Made.IsZero() {
		t.Errorf("made %v under the old rules", e.Made)
	}
}
