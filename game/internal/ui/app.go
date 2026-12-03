// Package ui is the Ebitengine front end: it reads input, turns it into calls
// on the core game, and draws core state. Game rules don't belong here.
package ui

import (
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// Logical screen size; Ebitengine scales it to the window.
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
)

// App implements ebiten.Game and switches between scenes.
type App struct {
	fonts   *fonts
	current scene
	shots   screenshotter
}

// NewApp returns the app, starting on the main menu.
func NewApp() (*App, error) {
	f, err := loadFonts()
	if err != nil {
		return nil, err
	}
	a := &App{fonts: f}
	a.current = newMenu(f)
	return a, nil
}

func (a *App) Update() error {
	if a.shots.update() {
		return nil // the click was for the camera button, not the scene
	}
	next, err := a.current.Update()
	if err != nil {
		return err
	}
	switch next {
	case sceneMenu:
		a.current = newMenu(a.fonts)
	case sceneBoard:
		a.current = newBoardView(a.fonts, core.New())
	}
	return nil
}

func (a *App) Draw(screen *ebiten.Image) {
	screen.Fill(colorBackground)
	a.current.Draw(screen)
	a.shots.capture(screen)
	a.shots.drawOverlay(screen, a.fonts)
}

func (a *App) Layout(int, int) (int, int) { return ScreenWidth, ScreenHeight }
