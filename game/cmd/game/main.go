// Command game starts The Village Weave.
package main

import (
	"log"
	"os"
	"runtime/pprof"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/lonnblad/the-village-weave/game/internal/ui"
)

func main() {
	// VW_CPUPROFILE=file writes a CPU profile of the run, for chasing lag.
	if path := os.Getenv("VW_CPUPROFILE"); path != "" {
		f, err := os.Create(path)
		if err != nil {
			log.Fatal(err)
		}
		if err := pprof.StartCPUProfile(f); err != nil {
			log.Fatal(err)
		}
		defer pprof.StopCPUProfile()
	}
	app, err := ui.NewApp()
	if err != nil {
		log.Fatal(err)
	}
	ebiten.SetWindowSize(ui.ScreenWidth, ui.ScreenHeight)
	ebiten.SetWindowTitle("The Village Weave")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetFullscreen(true) // F11 switches to a window and back
	if err := ebiten.RunGame(app); err != nil {
		log.Fatal(err)
	}
}
