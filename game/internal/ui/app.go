// Package ui is the Ebitengine front end: it reads input, turns it into calls
// on the core game, and draws core state. Game rules don't belong here.
package ui

import (
	"math/rand/v2"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// Design screen size: the window's starting size, and the size menus and
// cards are laid out for (see display).
const (
	ScreenWidth  = 1280
	ScreenHeight = 800
)

// scene is one screen of the app (menu, board, ...).
type scene interface {
	Update() (next sceneID, err error)
	Draw(screen *ebiten.Image)
}

type sceneID int

const (
	stay sceneID = iota
	sceneMenu
	sceneBoard
	sceneLoad    // the list of saved games
	sceneNewGame // picking a reign's length
	sceneBest    // the best reigns
)

// App implements ebiten.Game and switches between scenes.
type App struct {
	fonts   *fonts
	current scene
	shots   screenshotter
	perf    perfOverlay
	start   *core.Game // the game the next board scene plays; nil for a new one
	replay  bool       // play start back from its beginning
}

// NewApp returns the app, starting on the main menu.
func NewApp() (*App, error) {
	f, err := loadFonts()
	if err != nil {
		return nil, err
	}
	a := &App{fonts: f}
	a.current = newMenu(f, a.startWith)
	return a, nil
}

func (a *App) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}
	a.perf.update()
	if a.shots.update() {
		return nil // the click was for the camera button, not the scene
	}
	next, err := a.current.Update()
	if err != nil {
		return err
	}
	switch next {
	case sceneMenu:
		a.current = newMenu(a.fonts, a.startWith)
	case sceneLoad:
		a.current = newLoadMenu(a.fonts, a.startWith)
	case sceneNewGame:
		a.current = newGameMenu(a.fonts, a.startWith)
	case sceneBest:
		a.current = bestReignsMenu(a.fonts)
	case sceneBoard:
		g := a.start
		if g == nil {
			g = core.NewReign(rand.Uint64(), 60)
		}
		v := newBoardView(a.fonts, g)
		switch {
		case a.replay:
			v.startReplay(g)
		case a.start != nil:
			v.fitBoard() // a loaded game
		}
		a.start, a.replay = nil, false
		a.current = v
	}
	return nil
}

// startWith makes g the game the next board scene plays (nil for a new
// one), played back from its start when replay.
func (a *App) startWith(g *core.Game, replay bool) { a.start, a.replay = g, replay }

func (a *App) Draw(screen *ebiten.Image) {
	start := time.Now()
	a.fonts.setScale(disp.s)
	screen.Fill(colorBackground)
	a.current.Draw(screen)
	a.perf.measure(time.Since(start))
	a.shots.capture(screen)
	a.shots.drawOverlay(screen, a.fonts)
	a.perf.draw(screen)
}

// Layout draws at the window's real pixel size (see display).
func (a *App) Layout(outW, outH int) (int, int) {
	pw, ph := disp.resize(outW, outH)
	a.fonts.setScale(disp.s)
	return pw, ph
}
