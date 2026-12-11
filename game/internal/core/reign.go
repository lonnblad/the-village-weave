package core

import "errors"

// A reign (see game/rules/reign.feature): a game of a set number of
// rounds. When its last round ends the reign is over and nothing more can
// be played, until the player carries on, endless; the reign's final
// score stays as it was.

// ReignLengths are the lengths of reign a new game can have, in rounds.
var ReignLengths = []int{30, 60, 90}

// ErrReignOver is returned for a move after the reign is over.
var ErrReignOver = errors.New("the reign is over")

// NewReign returns a fresh game that is a reign of the given number of
// rounds (0 for an endless game), drawing cards from the given seed.
func NewReign(seed uint64, rounds int) *Game {
	g := NewSeeded(seed)
	g.reign = rounds
	return g
}

// Reign returns how many rounds the game's reign lasts, or 0 for an
// endless game.
func (g *Game) Reign() int { return g.reign }

// RoundsLeft returns how many rounds of the reign are left, counting the
// one being played (0 once it is over, or in an endless game).
func (g *Game) RoundsLeft() int {
	if g.reign == 0 {
		return 0
	}
	return max(0, g.reign-g.round+1)
}

// ReignOver reports whether the reign's last round has ended and the
// player hasn't carried on.
func (g *Game) ReignOver() bool { return g.reign > 0 && !g.carriedOn && g.round > g.reign }

// FinalScore returns the reign's final score, once its last round has
// ended (also after carrying on).
func (g *Game) FinalScore() (int, bool) {
	if g.reign == 0 || g.round <= g.reign {
		return 0, false
	}
	return g.finalScore, true
}

// Seed returns the seed the game's cards are drawn from.
func (g *Game) Seed() uint64 { return g.seed }

// CarriedOn reports whether the player carried on past the reign's end.
func (g *Game) CarriedOn() bool { return g.carriedOn }

// CarryOn carries the game on past the end of its reign, endless.
func (g *Game) CarryOn() error {
	if !g.ReignOver() {
		return errors.New("the reign isn't over")
	}
	g.carriedOn = true
	g.log = append(g.log, Action{CarryOn: true})
	return nil
}
