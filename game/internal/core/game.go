// Package core holds the game rules and state. It must not import Ebitengine
// or any other rendering, I/O or networking package.
package core

import (
	"errors"
	"slices"
)

// Errors returned by Game.Place.
var (
	ErrOccupied    = errors.New("there is already a tile there")
	ErrNotAdjacent = errors.New("a tile must touch the existing land")
	ErrNotInHand   = errors.New("that tile is not in the hand")
)

// Game is the pure game state.
type Game struct {
	board *Board
	hand  []TileType
}

// New returns a fresh game on the starter board with one card of each tile
// type in hand.
func New() *Game {
	return &Game{
		board: NewStarterBoard(),
		hand:  []TileType{Forest, Grain, Mountain, City},
	}
}

// Board returns the game board.
func (g *Game) Board() *Board { return g.board }

// Hand returns the cards the player can place. For now the hand never runs
// out: placing a tile doesn't use up its card.
func (g *Game) Hand() []TileType { return slices.Clone(g.hand) }

// CanPlace reports whether a tile may be placed at h: the hex must be free
// and touch at least one placed tile.
func (g *Game) CanPlace(h Hex) bool { return g.checkSpot(h) == nil }

func (g *Game) checkSpot(h Hex) error {
	if _, ok := g.board.At(h); ok {
		return ErrOccupied
	}
	for _, n := range h.Neighbors() {
		if _, ok := g.board.At(n); ok {
			return nil
		}
	}
	return ErrNotAdjacent
}

// Place puts a tile of type t from the hand at h.
func (g *Game) Place(h Hex, t TileType) error {
	if !slices.Contains(g.hand, t) {
		return ErrNotInHand
	}
	if err := g.checkSpot(h); err != nil {
		return err
	}
	g.board.Place(h, t)
	return nil
}

// OpenSpots returns every hex where a tile may be placed, in the same
// order as Board.Tiles.
func (g *Game) OpenSpots() []Hex {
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
