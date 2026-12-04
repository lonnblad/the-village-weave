package main

import (
	"math/rand/v2"
	"slices"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// A bot plays a game through the core API, one card at a time: it tries
// each card on a set of spots, previews what each move leads to, and makes
// the best one.
//
//	greedy   scores a move by the points and resource balance it leads to
//	builder  also values big settlements and town centres, tries city cards
//	         on every open spot and tile, and rewards packing city tiles so
//	         rings close (see packing)
type bot struct {
	builder bool
	rng     *rand.Rand // samples the open spots tried for land cards
	// rejected counts why candidate moves couldn't be played.
	rejected map[string]int
}

func newBot(builder bool, seed uint64) *bot {
	return &bot{builder: builder, rng: rand.New(rand.NewPCG(seed, 99)), rejected: map[string]int{}}
}

// landSample is how many open spots land cards are tried on.
const landSample = 40

// move is a card played at a spot.
type move struct {
	h core.Hex
	t core.TileType
}

// best returns the best move for the hand, or false if no card can be
// played.
func (bt *bot) best(g *core.Game) (move, bool) {
	open := g.OpenSpots()
	bt.rng.Shuffle(len(open), func(i, j int) { open[i], open[j] = open[j], open[i] })
	sample := open[:min(len(open), landSample)]

	best, bestV, found := move{}, 0.0, false
	for _, t := range slices.Compact(slices.Sorted(slices.Values(g.Hand()))) {
		spots := slices.Clone(sample)
		switch {
		case bt.builder && t == core.City:
			// Every open spot, so it can pack its towns, and every tile:
			// centres, and land to build over.
			spots = slices.Clone(open)
			for _, pt := range g.Board().Tiles() {
				spots = append(spots, pt.Hex)
			}
		case core.UpgradeName(t) != "":
			for _, pt := range g.Board().Tiles() {
				if pt.Type == t {
					spots = append(spots, pt.Hex)
				}
			}
		}
		for _, h := range spots {
			if err := g.CanPlay(h, t); err != nil {
				bt.reject(g, h, t, err)
				continue
			}
			e, store := g.Preview(h, t)
			v := bt.value(e, store)
			if bt.builder && t == core.City && !g.IsUpgrade(h, t) {
				v += packing(g.Board(), h)
			}
			if !found || v > bestV {
				best, bestV, found = move{h, t}, v, true
			}
		}
	}
	return best, found
}

// reject counts why a move couldn't be played: for tiles, only centres
// that couldn't be built, since most tiles just aren't upgradable.
func (bt *bot) reject(g *core.Game, h core.Hex, t core.TileType, err error) {
	if _, on := g.Board().At(h); on {
		if t == core.City && g.Board().IsRinged(h) {
			bt.rejected["centre: "+err.Error()]++
		}
		return
	}
	bt.rejected[t.String()+": "+err.Error()]++
}

// value scores a position: points first, then a healthy balance. The
// builder also values big settlements and town centres, to plan for them.
func (bt *bot) value(e core.Economy, store core.Goods) float64 {
	v := float64(e.Points) * 10
	if bt.builder {
		for _, s := range e.Settlements {
			n := float64(len(s.Tiles))
			v += n * n * 0.4
			v += float64(s.Centres) * 25
		}
	}
	for _, r := range core.Resources() {
		b := e.Balance[r]
		switch {
		case b < 0 && store[r]+b < 0:
			v += float64(b) * 4 // a shortage the store can't cover
		case b < 0:
			v += float64(b) // one it can, for a while
		default:
			v += float64(min(b, 6)) * 0.5
		}
		v += float64(min(store[r], 20)) * 0.05
	}
	return v
}

// packing rewards a new city tile at h for joining many city tiles, and
// most for closing the ring round a neighbor (so it can become a centre).
func packing(b *core.Board, h core.Hex) float64 {
	v := 0.0
	for _, n := range h.Neighbors() {
		if t, ok := b.At(n); !ok || t != core.City {
			continue
		}
		v += 2
		// How many of n's neighbors would be cities with h placed.
		ring := 0
		for _, m := range n.Neighbors() {
			if t, ok := b.At(m); (ok && t == core.City) || m == h {
				ring++
			}
		}
		v += float64(ring*ring) * 0.6
		if ring == 6 {
			v += 30
		}
	}
	return v
}

// discardRule says which cards the bot drops at the end of a round.
type discardRule string

const (
	discardNone  discardRule = "none"  // keep everything
	discardStuck discardRule = "stuck" // drop the cards it couldn't play
	discardKeep1 discardRule = "keep1" // drop them but one, for next round
)

func (d discardRule) pick(stuck []core.TileType) []core.TileType {
	switch d {
	case discardStuck:
		return stuck
	case discardKeep1:
		if len(stuck) > 1 {
			return stuck[1:]
		}
	}
	return nil
}

// roundReport is what happened in one round.
type roundReport struct {
	round   int
	played  map[string]int
	stuck   []core.TileType
	outcome core.Economy
}

// playRound plays the hand as far as it goes and ends the round.
func (bt *bot) playRound(g *core.Game, discard discardRule) (roundReport, error) {
	r := roundReport{round: g.Round(), played: map[string]int{}}
	for len(g.Hand()) > 0 {
		m, ok := bt.best(g)
		if !ok {
			break
		}
		kind := m.t.String()
		switch {
		case g.IsBuildOver(m.h, m.t):
			kind = "City over land"
		case g.IsUpgrade(m.h, m.t):
			kind = core.UpgradeName(m.t)
		}
		if err := g.Place(m.h, m.t); err != nil {
			return r, err
		}
		r.played[kind]++
	}
	r.stuck = g.Hand()
	r.outcome = g.EndRound(discard.pick(r.stuck)...)
	return r, nil
}
