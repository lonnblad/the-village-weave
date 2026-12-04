package core

import (
	"cmp"
	"maps"
	"slices"
)

// Board holds the tiles placed on the hex grid.
type Board struct {
	tiles map[Hex]TileType
	// order[h] is when the tile at h was first placed (0, 1, 2, ...), so
	// what a town builds can go to its oldest parts and stay put as it grows.
	order map[Hex]int
}

// NewBoard returns an empty board.
func NewBoard() *Board {
	return &Board{tiles: make(map[Hex]TileType), order: make(map[Hex]int)}
}

// NewStarterBoard returns a small landscape of two rings around a village,
// with tiles of the same type grouped in different shapes: a straight
// mountain ridge, a triangle of villages, a diagonal run of fields, and
// smaller forest and mountain groups.
func NewStarterBoard() *Board {
	b := NewBoard()
	const (
		F = Forest
		G = Grain
		M = Mountain
		C = City
	)
	rows := []struct {
		r, q0 int
		tiles []TileType
	}{
		{-2, 0, []TileType{M, M, M}},
		{-1, -1, []TileType{F, F, G, F}},
		{0, -2, []TileType{F, G, C, C, G}},
		{1, -2, []TileType{M, G, C, F}},
		{2, -2, []TileType{M, G, F}},
	}
	for _, row := range rows {
		for i, t := range row.tiles {
			b.Place(Hex{Q: row.q0 + i, R: row.r}, t)
		}
	}
	return b
}

// Place puts a tile at h, replacing anything already there.
func (b *Board) Place(h Hex, t TileType) {
	if _, ok := b.tiles[h]; !ok {
		b.order[h] = len(b.order)
	}
	b.tiles[h] = t
}

// At returns the tile at h and whether there is one.
func (b *Board) At(h Hex) (TileType, bool) {
	t, ok := b.tiles[h]
	return t, ok
}

// SameNeighbors reports, for each direction (East, NorthEast, ...), whether
// the neighbor there has the same tile type as the tile at h.
func (b *Board) SameNeighbors(h Hex) [6]bool {
	var out [6]bool
	t, ok := b.tiles[h]
	if !ok {
		return out
	}
	for i, n := range h.Neighbors() {
		nt, ok := b.tiles[n]
		out[i] = ok && nt == t
	}
	return out
}

// IsTown reports whether the tile at h is a city with cities on all six
// sides. Such a city has grown from a village into a town.
func (b *Board) IsTown(h Hex) bool {
	if t, ok := b.tiles[h]; !ok || t != City {
		return false
	}
	return b.SameNeighbors(h) == [6]bool{true, true, true, true, true, true}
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
	slices.SortFunc(out, func(a, b PlacedTile) int { return compareHex(a.Hex, b.Hex) })
	return out
}

// compareHex orders hexes top to bottom, then left to right.
func compareHex(a, b Hex) int {
	return cmp.Or(cmp.Compare(a.R, b.R), cmp.Compare(a.Q, b.Q))
}

// Clone returns an independent copy of the board, for trying out a move
// (such as previewing a placement) without changing the real one.
func (b *Board) Clone() *Board {
	return &Board{tiles: maps.Clone(b.tiles), order: maps.Clone(b.order)}
}
