package main

import (
	"fmt"
	"math/rand/v2"
	"slices"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// A bot plays a game through the core API, one move at a time.
//
//	greedy   tries each card on a sample of spots and on the tiles it could
//	         upgrade, previews what each move leads to, and makes the one
//	         scoring best on points and resource balance
//	builder  also values big settlements and town centres, tries city cards
//	         on every open spot and tile, and rewards packing city tiles so
//	         rings close (see packing)
//	random   plays odd moves: a random card at a random spot or tile, to
//	         find the corners the sensible bots never reach
//
// The sensible bots also build sawmills, mines, ironworks and farmsteads
// when the preview says it pays, and deliver an order when the store can
// spare it.
type bot struct {
	kind string
	rng  *rand.Rand
	// rejected counts why candidate moves couldn't be played.
	rejected map[string]int
}

var botKinds = []string{"greedy", "builder", "random"}

func newBot(kind string, seed uint64) *bot {
	return &bot{kind: kind, rng: rand.New(rand.NewPCG(seed, 99)), rejected: map[string]int{}}
}

// landSample is how many open spots land cards are tried on.
const landSample = 40

// move is a card played at a spot, a sawmill built, or an order delivered.
type move struct {
	h       core.Hex
	t       core.TileType
	sawmill bool
	deliver bool
}

func (m move) action() core.Action {
	return core.Action{At: m.h, Tile: m.t, Sawmill: m.sawmill, Deliver: m.deliver}
}

// kindOf names what a move does, for the report.
func kindOf(g *core.Game, m move) string {
	switch {
	case m.deliver:
		return "Deliver"
	case m.sawmill:
		return "Sawmill"
	case g.IsBuildOver(m.h, m.t):
		return "City over land"
	case g.IsUpgrade(m.h, m.t):
		return g.UpgradeNameAt(m.h, m.t)
	}
	return m.t.String()
}

// next returns the bot's next move, or false to end the round.
func (bt *bot) next(g *core.Game) (move, bool) {
	if bt.kind == "random" {
		return bt.random(g)
	}
	if bt.shouldDeliver(g) {
		return move{deliver: true}, true
	}
	return bt.best(g)
}

// shouldDeliver: deliver the open order if the store holds it and, once
// it is paid, still covers this round's shortages.
func (bt *bot) shouldDeliver(g *core.Game) bool {
	o, ok := g.Order()
	if !ok || g.CanDeliver() != nil {
		return false
	}
	after := g.Store().Sub(o.Want).Add(o.Pays)
	bal := g.Economy().Balance
	for _, r := range core.Resources() {
		if bal[r] < 0 && after[r]+bal[r] < 0 && g.Store()[r]+bal[r] >= 0 {
			return false // it would leave a settlement hungry
		}
	}
	return true
}

// best returns the best move for the hand, or false if no card can be
// played.
func (bt *bot) best(g *core.Game) (move, bool) {
	open := g.OpenSpots()
	bt.rng.Shuffle(len(open), func(i, j int) { open[i], open[j] = open[j], open[i] })
	sample := open[:min(len(open), landSample)]
	b := g.Board()

	best, bestV, found := move{}, 0.0, false
	try := func(m move, e core.Economy, store core.Goods) {
		v := bt.value(e, store)
		if bt.kind == "builder" && m.t == core.City && !m.sawmill && !g.IsUpgrade(m.h, m.t) {
			v += packing(b, m.h)
		}
		if !found || v > bestV {
			best, bestV, found = m, v, true
		}
	}
	for _, t := range slices.Compact(slices.Sorted(slices.Values(g.Hand()))) {
		spots := slices.Clone(sample)
		if bt.kind == "builder" && t == core.City {
			spots = slices.Clone(open) // every open spot, so it can pack its towns
		}
		// The tiles a card may upgrade (or a city build over).
		for _, pt := range b.Tiles() {
			if pt.Type == t || (bt.kind == "builder" && t == core.City) {
				spots = append(spots, pt.Hex)
			}
		}
		for _, h := range spots {
			if err := g.CanPlay(h, t); err != nil {
				bt.reject(g, h, t, err)
				continue
			}
			e, store := g.Preview(h, t)
			try(move{h: h, t: t}, e, store)
		}
		if t == core.Forest {
			for _, pt := range b.Tiles() {
				if pt.Type == core.Forest && g.CanBuildSawmill(pt.Hex) == nil {
					e, store := g.PreviewSawmill(pt.Hex)
					try(move{h: pt.Hex, t: t, sawmill: true}, e, store)
				}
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
	if bt.kind == "builder" {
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

// randomTries is how many odd moves the random bot tries before it ends
// the round.
const randomTries = 12

// random returns a random move: a card from the hand at an open spot or on
// a tile, a sawmill, or a delivery. It may well be refused: the caller
// checks that a refused move changes nothing.
func (bt *bot) random(g *core.Game) (move, bool) {
	hand := g.Hand()
	if len(hand) == 0 || bt.rng.IntN(8) == 0 {
		return move{}, false
	}
	switch bt.rng.IntN(20) {
	case 0:
		return move{deliver: true}, true
	case 1:
		if tiles := g.Board().Tiles(); len(tiles) > 0 {
			return move{h: tiles[bt.rng.IntN(len(tiles))].Hex, t: core.Forest, sawmill: true}, true
		}
	}
	t := hand[bt.rng.IntN(len(hand))]
	var spots []core.Hex
	if bt.rng.IntN(3) == 0 {
		for _, pt := range g.Board().Tiles() {
			spots = append(spots, pt.Hex)
		}
	} else {
		spots = g.OpenSpots()
	}
	if len(spots) == 0 || bt.rng.IntN(15) == 0 {
		// Somewhere off the board entirely.
		return move{h: core.Hex{Q: bt.rng.IntN(41) - 20, R: bt.rng.IntN(41) - 20}, t: t}, true
	}
	return move{h: spots[bt.rng.IntN(len(spots))], t: t}, true
}

// discardRule says which cards the bot drops at the end of a round.
type discardRule string

const (
	discardNone  discardRule = "none"  // keep everything
	discardStuck discardRule = "stuck" // drop the cards it couldn't play
	discardKeep1 discardRule = "keep1" // drop them but one, for next round
)

var discardRules = []discardRule{discardNone, discardStuck, discardKeep1}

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
	round     int
	played    map[string]int
	stuck     []core.TileType
	discarded int
	outcome   core.Economy
}

// playRound plays moves until the bot is done, checking the game after
// every one (see checker), and ends the round.
func (bt *bot) playRound(g *core.Game, discard discardRule, ck *checker) (roundReport, error) {
	r := roundReport{round: g.Round(), played: map[string]int{}}
	refused := 0
	for moves := 0; ; moves++ {
		if moves > 200 {
			return r, fmt.Errorf("round %d: the bot made %d moves without ending the round", r.round, moves)
		}
		m, ok := bt.next(g)
		if !ok {
			break
		}
		kind := kindOf(g, m)
		_, err := ck.do(g, m.action())
		switch {
		case isBroken(err):
			return r, err
		case err != nil && bt.kind != "random":
			return r, fmt.Errorf("round %d: %s at %v refused: %w", r.round, kind, m.h, err)
		case err != nil:
			bt.rejected[kind+": "+err.Error()]++
			if refused++; refused >= randomTries {
				goto end
			}
			continue
		}
		r.played[kind]++
	}
end:
	r.stuck = g.Hand()
	drop := discard.pick(r.stuck)
	if bt.kind == "random" {
		drop = nil
		for _, t := range r.stuck {
			if bt.rng.IntN(2) == 0 {
				drop = append(drop, t)
			}
		}
	}
	r.discarded = len(drop)
	e, err := ck.do(g, core.Action{End: true, Discard: drop})
	if err != nil {
		return r, err
	}
	r.outcome = e
	return r, nil
}
