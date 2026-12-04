package main

import (
	"testing"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// Both bots get through a short game, scoring, without a refused move.
func TestBotsPlayAShortGame(t *testing.T) {
	for _, builder := range []bool{false, true} {
		g := core.NewSeeded(1)
		bt := newBot(builder, 1)
		for range 8 {
			if _, err := bt.playRound(g, discardStuck); err != nil {
				t.Fatalf("builder %v: %v", builder, err)
			}
		}
		if g.Score() == 0 || g.Board().Len() < 10 {
			t.Errorf("builder %v: score %d with %d tiles after 8 rounds", builder, g.Score(), g.Board().Len())
		}
		if _, err := core.Load(must(g.Save())); err != nil {
			t.Errorf("builder %v: the game doesn't load: %v", builder, err)
		}
	}
}

func must(b []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return b
}
