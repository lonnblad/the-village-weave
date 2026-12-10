package core

import "testing"

// A game played by the ladder pays for the ranks it climbs, and loading it
// replays the same rewards.
func TestRanksPayAndReplay(t *testing.T) {
	var g *Game
	for seed := range uint64(50) {
		g = NewSeeded(seed)
		playRounds(t, g, 20)
		if len(g.Climbs()) > 0 {
			break
		}
	}
	if len(g.Climbs()) == 0 {
		t.Fatal("no game reached a rank in 20 rounds")
	}
	data, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	if s, _ := readSave(data); s.Version != saveVersion {
		t.Errorf("saved as version %d, want %d", s.Version, saveVersion)
	}
	r, err := Load(data)
	if err != nil {
		t.Fatal(err)
	}
	if r.Score() != g.Score() || r.Store() != g.Store() || len(r.Climbs()) != len(g.Climbs()) {
		t.Errorf("reloaded: score %d, store %v, %d climbs; want %d, %v, %d",
			r.Score(), r.Store(), len(r.Climbs()), g.Score(), g.Store(), len(g.Climbs()))
	}
}

// Games from before the ladder keep their points and pay no rewards.
func TestOldSavesHaveNoLadder(t *testing.T) {
	g := NewSeeded(7)
	g.setRules(rulesStoreOrders)
	playRounds(t, g, 12)
	if len(g.Climbs()) > 0 {
		t.Errorf("%d rank rewards under the old rules", len(g.Climbs()))
	}
	data, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	if s, _ := readSave(data); s.Version != 5 {
		t.Errorf("saved as version %d, want 5", s.Version)
	}
	r, err := Load(data)
	if err != nil {
		t.Fatal(err)
	}
	if !r.board.oldPoints || r.Score() != g.Score() {
		t.Errorf("reloaded: old points %v, score %d, want %d", r.board.oldPoints, r.Score(), g.Score())
	}
}
