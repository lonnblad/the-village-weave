// Package core holds the game rules and state. It must not import Ebitengine
// or any other rendering, I/O or networking package.
package core

import (
	"errors"
	"math/rand/v2"
	"slices"
)

// Errors returned by Game.Place.
var (
	ErrOccupied    = errors.New("there is already a tile there")
	ErrNotAdjacent = errors.New("a tile must touch the existing land")
	ErrNotCentre   = errors.New("the first tile goes in the middle")
	ErrNotInHand   = errors.New("that tile is not in the hand")
	ErrCantAfford  = errors.New("the store doesn't hold enough to pay for it")
	ErrNotFed      = errors.New("a settlement only grows when its needs are met")
	ErrUpgraded    = errors.New("that tile is already upgraded")
	ErrNoUpgrade   = errors.New("a mountain has no upgrade")
	ErrNotWorked   = errors.New("only land next to a settlement can be upgraded")
	ErrNotRinged   = errors.New("a town centre needs city tiles on all six sides")
)

// HandSize is how many cards the hand is filled up to at the end of a
// round.
const HandSize = 5

// startingHand is the first hand of every game.
var startingHand = []TileType{Grain, Grain, Forest, Forest, City}

// startingStore is what the player starts with.
var startingStore = Goods{ResGrain: 2, ResWood: 2, ResStone: 1} // one city

// deck says how often each card is drawn. The deck never runs out.
var deck = []struct {
	t      TileType
	weight int
}{{Forest, 30}, {Grain, 30}, {Mountain, 15}, {City, 25}}

// Cost returns what playing a card of type t costs. Land is always free, so
// the player can never get stuck.
func Cost(t TileType) Goods {
	if t == City {
		return Goods{ResGrain: 2, ResWood: 2, ResStone: 1}
	}
	return Goods{}
}

// UpgradeName names what a card of type t upgrades its own kind of tile
// to, or "" if it can't.
func UpgradeName(t TileType) string {
	switch t {
	case Grain:
		return "Windmill"
	case Forest:
		return "Charcoal kiln"
	case City:
		return "Town centre"
	}
	return ""
}

// UpgradeCost returns what upgrading a tile of type t costs.
func UpgradeCost(t TileType) Goods {
	switch t {
	case Grain:
		return Goods{ResWood: 2, ResStone: 1}
	case Forest:
		return Goods{ResStone: 2}
	case City:
		return Goods{ResStone: 3, ResFlour: 2}
	}
	return Goods{}
}

// IsUpgrade reports whether playing a card at h would upgrade the tile
// there rather than place a new one.
func (g *Game) IsUpgrade(h Hex) bool {
	_, ok := g.board.At(h)
	return ok
}

// PlayCost returns what playing a card of type t at h costs: an upgrade's
// cost on a placed tile, otherwise the card's.
func (g *Game) PlayCost(h Hex, t TileType) Goods {
	if g.IsUpgrade(h) {
		return UpgradeCost(t)
	}
	return Cost(t)
}

// Game is the pure game state.
type Game struct {
	board *Board
	hand  []TileType
	store Goods
	score int
	round int
	seed  uint64 // where the card draws start, so the game can be replayed
	rng   *rand.Rand
	log   []Action // everything played so far, in order
}

// Action is one move in a game: a card played, or the end of a round.
type Action struct {
	End     bool       // the round was ended, discarding Discard
	Discard []TileType // the cards discarded, when End
	At      Hex        // where the card went, when not End
	Tile    TileType   // the card played, when not End
}

// New returns a fresh game on an empty board, drawing cards at random.
func New() *Game { return NewSeeded(rand.Uint64()) }

// NewSeeded returns a fresh game whose cards are drawn from the given seed.
func NewSeeded(seed uint64) *Game {
	return &Game{
		board: NewBoard(),
		hand:  slices.Clone(startingHand),
		store: startingStore,
		round: 1,
		seed:  seed,
		rng:   rand.New(rand.NewPCG(seed, 0x9e3779b97f4a7c15)),
	}
}

// Restart returns the game as it began: same seed, nothing played, so
// doing its Actions one by one replays it.
func (g *Game) Restart() *Game { return NewSeeded(g.seed) }

// Actions returns everything played so far, in order.
func (g *Game) Actions() []Action { return slices.Clone(g.log) }

// Do plays a: a card (see Place) or the end of the round (see EndRound,
// whose outcome it returns).
func (g *Game) Do(a Action) (Economy, error) {
	if a.End {
		return g.EndRound(a.Discard...), nil
	}
	return Economy{}, g.Place(a.At, a.Tile)
}

// Board returns the game board.
func (g *Game) Board() *Board { return g.board }

// Hand returns the cards the player can place.
func (g *Game) Hand() []TileType { return slices.Clone(g.hand) }

// Store returns the goods the player has saved.
func (g *Game) Store() Goods { return g.store }

// Score returns the points scored so far.
func (g *Game) Score() int { return g.score }

// Round returns the current round, from 1.
func (g *Game) Round() int { return g.round }

// CanPlace reports whether a tile may be placed at h: the hex must be free
// and touch at least one placed tile. The first tile goes in the middle.
func (g *Game) CanPlace(h Hex) bool { return g.checkSpot(h) == nil }

func (g *Game) checkSpot(h Hex) error {
	if _, ok := g.board.At(h); ok {
		return ErrOccupied
	}
	if g.board.Len() == 0 {
		if h != (Hex{}) {
			return ErrNotCentre
		}
		return nil
	}
	for _, n := range h.Neighbors() {
		if _, ok := g.board.At(n); ok {
			return nil
		}
	}
	return ErrNotAdjacent
}

// CanPlay reports why a card of type t can't be played at h, or nil if it
// can.
//
// On a free spot the card places a new tile: the spot must touch the land,
// the store must pay for it, and a city tile can only join settlements
// that are fed.
//
// On a tile of its own kind the card upgrades it: a field next to a
// settlement to a windmill, a forest next to one to a charcoal kiln, and a
// city ringed by cities to a town centre (only while its settlement is
// fed). Each tile is upgraded once, and the store must pay for it.
func (g *Game) CanPlay(h Hex, t TileType) error {
	if g.IsUpgrade(h) {
		return g.checkUpgrade(h, t)
	}
	if err := g.checkSpot(h); err != nil {
		return err
	}
	if !g.store.Covers(Cost(t)) {
		return ErrCantAfford
	}
	if t == City {
		nb := h.Neighbors()
		return g.checkFed(Cost(t), nb[:]...)
	}
	return nil
}

func (g *Game) checkUpgrade(h Hex, t TileType) error {
	at, _ := g.board.At(h)
	switch {
	case at != t:
		return ErrOccupied
	case UpgradeName(t) == "":
		return ErrNoUpgrade
	case g.board.Upgraded(h):
		return ErrUpgraded
	case t == City && !g.board.IsRinged(h):
		return ErrNotRinged
	case t != City && g.board.Homesteads()[h].Trade != Croft:
		return ErrNotWorked
	case !g.store.Covers(UpgradeCost(t)):
		return ErrCantAfford
	case t == City:
		return g.checkFed(UpgradeCost(t), h)
	}
	return nil
}

// checkFed returns ErrNotFed if any settlement at the given hexes would go
// hungry once cost is paid: what the card costs can't feed anyone.
func (g *Game) checkFed(cost Goods, at ...Hex) error {
	e := g.board.Economy()
	e.FeedFrom(g.store.Sub(cost))
	for _, h := range at {
		if s, ok := e.SettlementOf(h); ok && !s.Fed {
			return ErrNotFed
		}
	}
	return nil
}

// Place plays a card of type t from the hand at h, paying its cost: it
// places a new tile on a free spot, or upgrades a tile of its own kind
// (see CanPlay).
func (g *Game) Place(h Hex, t TileType) error {
	i := slices.Index(g.hand, t)
	if i < 0 {
		return ErrNotInHand
	}
	if err := g.CanPlay(h, t); err != nil {
		return err
	}
	g.store = g.store.Sub(g.PlayCost(h, t))
	g.play(g.board, h, t)
	g.hand = slices.Delete(g.hand, i, i+1)
	g.log = append(g.log, Action{At: h, Tile: t})
	return nil
}

// play puts a card of type t at h on b: a new tile, or an upgrade.
func (g *Game) play(b *Board, h Hex, t TileType) {
	if _, ok := b.At(h); ok {
		b.Upgrade(h)
	} else {
		b.Place(h, t)
	}
}

// Economy works out the coming round as the board and store stand: hungry
// settlements make up what they lack from the store if it holds enough.
func (g *Game) Economy() Economy {
	e := g.board.Economy()
	e.FeedFrom(g.store)
	return e
}

// Preview works out what playing a card of type t at h would lead to: the
// store once the card is paid for, and the coming round on the new board.
func (g *Game) Preview(h Hex, t TileType) (Economy, Goods) {
	b := g.board.Clone()
	store := g.store.Sub(g.PlayCost(h, t))
	g.play(b, h, t)
	e := b.Economy()
	e.FeedFrom(store)
	return e, store
}

// EndRound ends the round: the land yields, the settlements take what they
// need (from the store too, if their land falls short), fed settlements
// score, what is left over goes into the store, the cards to discard leave
// the hand (one for each type given; types not in the hand are ignored),
// and the hand is filled up to HandSize again. It returns the round's
// outcome.
func (g *Game) EndRound(discard ...TileType) Economy {
	e := g.Economy()
	g.store = g.store.Add(e.Surplus).Sub(e.Drawn)
	g.score += e.Points
	g.round++
	var dropped []TileType
	for _, t := range discard {
		if i := slices.Index(g.hand, t); i >= 0 {
			g.hand = slices.Delete(g.hand, i, i+1)
			dropped = append(dropped, t)
		}
	}
	g.log = append(g.log, Action{End: true, Discard: dropped})
	for len(g.hand) < HandSize {
		g.hand = append(g.hand, g.draw())
	}
	return e
}

func (g *Game) draw() TileType {
	total := 0
	for _, c := range deck {
		total += c.weight
	}
	n := g.rng.IntN(total)
	for _, c := range deck {
		if n < c.weight {
			return c.t
		}
		n -= c.weight
	}
	return deck[0].t
}

// OpenSpots returns every hex where a tile may be placed, in the same
// order as Board.Tiles.
func (g *Game) OpenSpots() []Hex {
	if g.board.Len() == 0 {
		return []Hex{{}}
	}
	seen := map[Hex]bool{}
	var out []Hex
	for _, pt := range g.board.Tiles() {
		for _, n := range pt.Hex.Neighbors() {
			if !seen[n] && g.CanPlace(n) {
				seen[n] = true
				out = append(out, n)
			}
		}
	}
	slices.SortFunc(out, compareHex)
	return out
}
