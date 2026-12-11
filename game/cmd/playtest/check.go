package main

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// A checker makes the bot's moves and checks the game after each one:
//
//   - the game's own rules hold (see core.Game.Check): the store never
//     goes below zero, worked land, homesteads, canals and harbours follow
//     their rules;
//   - a refused move changes nothing;
//   - saving and loading the game gives the same game (loading replays
//     every move, so this checks replaying too);
//   - undoing a card gives the game back exactly as it was before it;
//   - no move panics or takes longer than slowMove.
//
// Saving, loading and undoing replay the whole game, so they are checked
// after a share of the moves only (deep).
type checker struct {
	deep float64       // the share of moves checked by saving, loading and undoing
	slow time.Duration // how long a move may take before it counts as broken
	rng  *rand.Rand
	// slowest is the slowest move so far.
	slowest time.Duration
}

// slowMove is how long a move may take before it counts as a bug, when
// playtest runs on its own.
var slowMove = 2 * time.Second

// broken is a broken rule found by the checker, as against a move the
// game refused.
type broken struct{ err error }

func (b broken) Error() string { return b.err.Error() }
func (b broken) Unwrap() error { return b.err }

func isBroken(err error) bool {
	var b broken
	return errors.As(err, &b)
}

func brokenf(format string, args ...any) error { return broken{fmt.Errorf(format, args...)} }

// do makes the move a on g and checks the game after it. It returns the
// round's outcome for the end of a round, the game's refusal for a refused
// move, and a broken error for a broken rule.
func (ck *checker) do(g *core.Game, a core.Action) (e core.Economy, err error) {
	before := fingerprint(g)
	defer func() {
		if p := recover(); p != nil {
			err = brokenf("%s panicked: %v", describe(a), p)
		}
	}()
	start := time.Now()
	e, err = g.Do(a)
	took := time.Since(start)
	ck.slowest = max(ck.slowest, took)
	if took > ck.slow {
		return e, brokenf("%s took %v", describe(a), took.Round(time.Millisecond))
	}
	if err != nil {
		if after := fingerprint(g); after != before {
			return e, brokenf("%s was refused (%v) but changed the game:\n%s", describe(a), err, diff(before, after))
		}
		return e, err
	}
	if err := g.Check(); err != nil {
		return e, brokenf("after %s: %v", describe(a), err)
	}
	if ck.rng.Float64() >= ck.deep {
		return e, nil
	}
	after := fingerprint(g)
	data, err := g.Save()
	if err != nil {
		return e, brokenf("after %s the game doesn't save: %v", describe(a), err)
	}
	loaded, err := core.Load(data)
	if err != nil {
		return e, brokenf("after %s the saved game doesn't load: %v", describe(a), err)
	}
	if got := fingerprint(loaded); got != after {
		return e, brokenf("after %s the loaded game differs:\n%s", describe(a), diff(after, got))
	}
	if g.CanUndo() {
		undone := loaded // a copy to undo on
		if err := undone.Undo(); err != nil {
			return e, brokenf("%s can't be undone: %v", describe(a), err)
		}
		if got := fingerprint(undone); got != before {
			return e, brokenf("undoing %s doesn't give the game back:\n%s", describe(a), diff(before, got))
		}
	}
	return e, nil
}

func describe(a core.Action) string {
	switch {
	case a.End:
		return fmt.Sprintf("ending the round (discarding %v)", a.Discard)
	case a.Deliver:
		return "delivering the order"
	case a.Sawmill:
		return fmt.Sprintf("a sawmill at %v", a.At)
	}
	return fmt.Sprintf("a %v at %v", a.Tile, a.At)
}

// fingerprint describes everything about a game a player could see, one
// fact a line, so two games can be compared.
func fingerprint(g *core.Game) string {
	var sb strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&sb, format+"\n", args...) }
	line("round %d score %d", g.Round(), g.Score())
	line("store %v", g.Store())
	line("hand %v", g.Hand())
	if o, ok := g.Order(); ok {
		line("order %+v", o)
	}
	for _, q := range g.Quests() {
		line("quest %+v", q)
	}
	line("finished %d quests, %d climbs", len(g.QuestsFinished()), len(g.Climbs()))
	b := g.Board()
	homes, worked, ways := b.Homesteads(), b.WorkedBy(), b.Ways()
	for _, pt := range b.Tiles() {
		h := pt.Hex
		line("%v %v up=%v saw=%v iron=%v home=%+v by=%v way=%+v", h, pt.Type,
			b.Upgraded(h), b.IsSawmill(h), b.IsIronworks(h), homes[h], worked[h], ways[h])
		if w, ok := b.Canal(h); ok {
			line("%v canal %+v", h, w)
		}
	}
	e := g.Economy()
	line("points %d balance %v", e.Points, e.Balance)
	for _, s := range e.Settlements {
		line("settlement %v: %d tiles %d centres %v fed=%v need %v", s.Tiles[0], len(s.Tiles), s.Centres, s.Rank, s.Fed, s.Need)
	}
	return sb.String()
}

// diff returns the lines that differ between two fingerprints.
func diff(a, b string) string {
	al, bl := strings.Split(a, "\n"), strings.Split(b, "\n")
	in := func(l []string) map[string]bool {
		m := map[string]bool{}
		for _, s := range l {
			m[s] = true
		}
		return m
	}
	am, bm := in(al), in(bl)
	var out []string
	for _, s := range al {
		if !bm[s] {
			out = append(out, "  - "+s)
		}
	}
	for _, s := range bl {
		if !am[s] {
			out = append(out, "  + "+s)
		}
	}
	out = slices.Compact(out)
	if len(out) > 20 {
		out = append(out[:20], fmt.Sprintf("  … and %d more", len(out)-20))
	}
	return strings.Join(out, "\n")
}
