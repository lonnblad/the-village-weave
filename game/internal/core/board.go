package core

import (
	"cmp"
	"slices"
)

// Board holds the tiles placed on the hex grid.
type Board struct {
	tiles map[Hex]TileType
}

// NewBoard returns an empty board.
func NewBoard() *Board {
	return &Board{tiles: make(map[Hex]TileType)}
}

// NewStarterBoard returns a small settlement: a city surrounded by one ring
// of forest, grain and mountain tiles.
func NewStarterBoard() *Board {
	b := NewBoard()
	b.Place(Hex{0, 0}, City)
	ring := []TileType{Grain, Forest, Mountain, Grain, Forest, Mountain}
	for i, n := range (Hex{}).Neighbors() {
		b.Place(n, ring[i])
	}
	return b
}

// Place puts a tile at h, replacing anything already there.
func (b *Board) Place(h Hex, t TileType) { b.tiles[h] = t }

// At returns the tile at h and whether there is one.
func (b *Board) At(h Hex) (TileType, bool) {
	t, ok := b.tiles[h]
	return t, ok
}

// Len returns the number of placed tiles.
func (b *Board) Len() int { return len(b.tiles) }

// PlacedTile is a tile together with its position.
type PlacedTile struct {
	Hex  Hex
	Type TileType
}

// Tiles returns all placed tiles in a stable order (top to bottom, then left
// to right), which is also a correct back-to-front drawing order.
func (b *Board) Tiles() []PlacedTile {
	out := make([]PlacedTile, 0, len(b.tiles))
	for h, t := range b.tiles {
		out = append(out, PlacedTile{h, t})
	}
	slices.SortFunc(out, func(a, b PlacedTile) int {
		return cmp.Or(cmp.Compare(a.Hex.R, b.Hex.R), cmp.Compare(a.Hex.Q, b.Hex.Q))
	})
	return out
}
