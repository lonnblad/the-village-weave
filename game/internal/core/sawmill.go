package core

import (
	"errors"
	"slices"
)

// Sawmills (see game/rules/sawmill.feature): a forest a croft works can
// become a sawmill instead of a charcoal kiln. It saws planks, which town
// centres need, and sends a little wood on as it is.

// SawmillCost is what building a sawmill costs.
var SawmillCost = Goods{ResWood: 2, ResStone: 1}

// ErrNoSawmill is returned for a sawmill in a game from before them.
var ErrNoSawmill = errors.New("there are no sawmills in this game")

// CanBuildSawmill reports why a forest card can't build a sawmill at h, or
// nil: h must be a forest a croft works, not upgraded yet, and the store
// must pay for it.
func (g *Game) CanBuildSawmill(h Hex) error {
	at, ok := g.board.At(h)
	switch {
	case g.ReignOver():
		return ErrReignOver
	case g.rules < rulesSawmill:
		return ErrNoSawmill
	case !ok || at != Forest:
		return ErrOccupied
	case g.board.Upgraded(h):
		return ErrUpgraded
	case g.checkWorked(h) != nil:
		return g.checkWorked(h)
	case !g.store.Covers(SawmillCost):
		return ErrCantAfford
	}
	return nil
}

// BuildSawmill plays a forest card from the hand to build a sawmill at h
// (see CanBuildSawmill).
func (g *Game) BuildSawmill(h Hex) error {
	i := slices.Index(g.hand, Forest)
	if i < 0 {
		return ErrNotInHand
	}
	if err := g.CanBuildSawmill(h); err != nil {
		return err
	}
	g.store = g.store.Sub(SawmillCost)
	g.board.BuildSawmill(h)
	g.hand = slices.Delete(g.hand, i, i+1)
	g.log = append(g.log, Action{At: h, Tile: Forest, Sawmill: true})
	g.checkBoard()
	return nil
}

// PreviewSawmill works out the coming round with a sawmill built at h: the
// store once it is paid for, and the round on the new board.
func (g *Game) PreviewSawmill(h Hex) (Economy, Goods) {
	b := g.board.Clone()
	store := g.store.Sub(SawmillCost)
	b.BuildSawmill(h)
	e := b.Economy()
	e.FeedFrom(store)
	b.runWorks(&e, store)
	return e, store
}
