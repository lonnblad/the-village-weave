// Command game is the Ebitengine front end. It turns input into core
// commands and draws core state; no game rules live here.
package main

import (
	"fmt"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

const (
	screenWidth  = 320
	screenHeight = 240
)

type app struct {
	game *core.Game
}

func (a *app) Update() error {
	a.game.Update()
	return nil
}

func (a *app) Draw(screen *ebiten.Image) {
	ebitenutil.DebugPrint(screen, fmt.Sprintf("%s\nticks: %d", a.game.Greeting(), a.game.Ticks()))
}

func (a *app) Layout(int, int) (int, int) { return screenWidth, screenHeight }

func main() {
	ebiten.SetWindowSize(screenWidth*2, screenHeight*2)
	ebiten.SetWindowTitle("The Village Weave")
	if err := ebiten.RunGame(&app{game: core.New()}); err != nil {
		log.Fatal(err)
	}
}
