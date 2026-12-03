// Package core holds the game rules and state. It must not import Ebitengine
// or any other rendering, I/O or networking package.
package core

// Game is the pure game state.
type Game struct {
	board *Board
}

// New returns a fresh game on the starter board.
func New() *Game { return &Game{board: NewStarterBoard()} }

// Board returns the game board.
func (g *Game) Board() *Board { return g.board }
