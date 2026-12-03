// Package core holds the game rules and state. It must not import Ebitengine
// or any other rendering, I/O or networking package.
package core

// Game is the pure game state, advanced one tick at a time.
type Game struct {
	ticks int
}

// New returns a fresh game.
func New() *Game { return &Game{} }

// Update advances the game by one tick.
func (g *Game) Update() { g.ticks++ }

// Ticks returns how many ticks have elapsed.
func (g *Game) Ticks() int { return g.ticks }

// Greeting is the text the UI shows.
func (g *Game) Greeting() string { return "Hello, Village Weave!" }
