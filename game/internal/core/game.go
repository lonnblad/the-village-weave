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
)

// HandSize is how many cards the hand is filled up to at the end of a
// round.
const HandSize = 5

// startingHand is the first hand of every game.
var startingHand = []TileType{Grain, Grain, Forest, Forest, City}

// startingStore is what the player starts with.
var startingStore = Goods{ResGrain: 3, ResWood: 3}

// deck says how often each card is drawn. The deck never runs out.
var deck = []struct {
	t      TileType
	weight int
}{{Forest, 30}, {Grain, 30}, {Mountain, 15}, {City, 25}}

// Cost returns what playing a card of type t costs. Land is always free, so
// the player can never get stuck.
func Cost(t TileType) Goods {
	if t == City {
		return Goods{ResGrain: 3, ResWood: 3}
	}
	return Goods{}
}

// Game is the pure game state.
type Game struct {
	board *Board
	hand  []TileType
	store Goods
	score int
	round int
	rng   *rand.Rand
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
		rng:   rand.New(rand.NewPCG(seed, 0x9e3779b97f4a7c15)),
	}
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
// can: the spot must be free and touch the land, the store must pay for
// it, and a city tile can only join settlements that are fed.
func (g *Game) CanPlay(h Hex, t TileType) error {
	if err := g.checkSpot(h); err != nil {
		return err
	}
	if !g.store.Covers(Cost(t)) {
		return ErrCantAfford
	}
	if t == City {
		// The card is paid for first, so what it costs can't feed anyone.
		e := g.board.Economy()
		e.FeedFrom(g.store.Sub(Cost(t)))
		for _, n := range h.Neighbors() {
			if s, ok := e.SettlementOf(n); ok && !s.Fed {
				return ErrNotFed
			}
		}
	}
	return nil
}

// Place plays a card of type t from the hand at h, paying its cost.
func (g *Game) Place(h Hex, t TileType) error {
	i := slices.Index(g.hand, t)
	if i < 0 {
		return ErrNotInHand
	}
	if err := g.CanPlay(h, t); err != nil {
		return err
	}
	g.store = g.store.Sub(Cost(t))
	g.board.Place(h, t)
	g.hand = slices.Delete(g.hand, i, i+1)
	return nil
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
	b.Place(h, t)
	store := g.store.Sub(Cost(t))
	e := b.Economy()
	e.FeedFrom(store)
	return e, store
}

// EndRound ends the round: the land yields, the settlements take what they
// need (from the store too, if their land falls short), fed settlements
// score, what is left over goes into the store, and the hand is filled up
// to HandSize again. It returns the round's outcome.
func (g *Game) EndRound() Economy {
	e := g.Economy()
	g.store = g.store.Add(e.Surplus).Sub(e.Drawn)
	g.score += e.Points
	g.round++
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
