package core

import (
	"errors"
	"slices"
	"testing"
)

// playSome plays the first card that fits each round, for n rounds.
func playSome(g *Game, n int) {
	for range n {
		for _, t := range g.Hand() {
			for _, h := range g.OpenSpots() {
				if g.CanPlay(h, t) == nil {
					_ = g.Place(h, t)
					break
				}
			}
		}
		g.EndRound()
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	g := NewSeeded(7)
	playSome(g, 15)
	data, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	l, err := Load(data)
	if err != nil {
		t.Fatal(err)
	}
	if l.Round() != g.Round() || l.Score() != g.Score() || l.Store() != g.Store() {
		t.Fatalf("got round %d score %d store %v, want %d %d %v",
			l.Round(), l.Score(), l.Store(), g.Round(), g.Score(), g.Store())
	}
	if !slices.Equal(l.Hand(), g.Hand()) {
		t.Fatalf("hand %v, want %v", l.Hand(), g.Hand())
	}
	if !slices.Equal(l.Board().Tiles(), g.Board().Tiles()) {
		t.Fatal("tiles differ")
	}
	for _, pt := range g.Board().Tiles() {
		h := pt.Hex
		if l.Board().Upgraded(h) != g.Board().Upgraded(h) {
			t.Fatalf("upgrade at %v differs", h)
		}
	}
	if l.Board().Ways()[Hex{}] != g.Board().Ways()[Hex{}] || len(l.Board().roads) != len(g.Board().roads) {
		t.Fatal("roads differ")
	}
	for h, w := range g.Board().roads {
		if l.Board().roads[h] != w {
			t.Fatalf("road at %v differs", h)
		}
	}
	if !slices.EqualFunc(l.Actions(), g.Actions(), func(a, b Action) bool {
		return a.End == b.End && a.At == b.At && a.Tile == b.Tile && slices.Equal(a.Discard, b.Discard)
	}) {
		t.Fatal("actions differ")
	}
	// Both carry on drawing the same cards.
	playSome(g, 5)
	playSome(l, 5)
	if !slices.Equal(l.Hand(), g.Hand()) || l.Score() != g.Score() {
		t.Fatal("games drift apart after loading")
	}
}

func TestReplay(t *testing.T) {
	g := NewSeeded(3)
	playSome(g, 10)
	g.EndRound(g.Hand()[0])
	r := g.Restart()
	for _, a := range g.Actions() {
		if _, err := r.Do(a); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(r.Hand(), g.Hand()) || r.Score() != g.Score() || r.Store() != g.Store() {
		t.Fatal("replay differs")
	}
}

func TestLoadBadSave(t *testing.T) {
	for _, data := range []string{`nope`, `{"version":99}`, `{"version":2,"seed":"1","actions":[{"play":"Dragon"}]}`, `{"version":2,"seed":"1","actions":[{"play":"City","q":5}]}`} {
		if _, err := Load([]byte(data)); !errors.Is(err, ErrBadSave) {
			t.Errorf("Load(%s) = %v, want ErrBadSave", data, err)
		}
	}
}

func TestOldSavesLoadUnderTheirRules(t *testing.T) {
	// A game under the old rules, upgrading crofts whenever it can.
	g := NewSeeded(5)
	g.setRules(rulesHomeUpgrades)
	upgraded := 0
	for range 40 {
		for _, c := range g.Hand() {
			spots := g.OpenSpots()
			for _, pt := range g.Board().Tiles() {
				spots = append([]Hex{pt.Hex}, spots...)
			}
			for _, h := range spots {
				if g.CanPlay(h, c) == nil {
					if g.IsUpgrade(h, c) && c != City {
						upgraded++
					}
					_ = g.Place(h, c)
					break
				}
			}
		}
		g.EndRound()
	}
	if upgraded == 0 {
		t.Fatal("the game upgraded no croft")
	}
	data, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	if s, _ := readSave(data); s.Version != 2 {
		t.Errorf("saved as version %d, want 2", s.Version)
	}
	loaded, err := Load(data)
	if err != nil {
		t.Fatalf("loading it: %v", err)
	}
	if loaded.Score() != g.Score() || loaded.Board().Len() != g.Board().Len() {
		t.Errorf("loaded score %d, %d tiles; want %d, %d", loaded.Score(), loaded.Board().Len(), g.Score(), g.Board().Len())
	}
}
