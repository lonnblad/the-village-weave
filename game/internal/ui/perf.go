package ui

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// The performance overlay: F3 shows frame rate, how long drawing takes
// and how many tile images were rendered, to tell where lag comes from.
// VW_PERFLOG=file also appends the numbers to a file once a second.

// tileRenders counts tile images rendered, by every renderer, and
// tileRenderTime the time spent on them.
var (
	tileRenders    int
	tileRenderTime time.Duration
)

type perfOverlay struct {
	on bool
	// Averages over the last second, and the running sums behind them.
	since                     time.Time
	frames, renders           int
	drawSum, drawMax          time.Duration
	shown                     string
	lastRenders               int
	renderSum, lastRenderTime time.Duration
}

func (p *perfOverlay) update() {
	if inpututil.IsKeyJustPressed(ebiten.KeyF3) {
		p.on = !p.on
	}
}

// measure records one frame's draw time.
func (p *perfOverlay) measure(d time.Duration) {
	p.frames++
	p.drawSum += d
	p.drawMax = max(p.drawMax, d)
	p.renders += tileRenders - p.lastRenders
	p.lastRenders = tileRenders
	p.renderSum += tileRenderTime - p.lastRenderTime
	p.lastRenderTime = tileRenderTime
	if time.Since(p.since) < time.Second {
		return
	}
	var info ebiten.DebugInfo
	ebiten.ReadDebugInfo(&info)
	p.shown = fmt.Sprintf("%.0f fps  %.0f tps\ndraw %.1f ms avg, %.1f max\n%d tile renders/s, %.1f ms each\n%dx%d px, scale %.2f, %v",
		ebiten.ActualFPS(), ebiten.ActualTPS(),
		float64(p.drawSum.Microseconds())/1000/float64(p.frames), float64(p.drawMax.Microseconds())/1000,
		p.renders, float64(p.renderSum.Microseconds())/1000/float64(max(p.renders, 1)), disp.pw, disp.ph, disp.s, info.GraphicsLibrary)
	if path := os.Getenv("VW_PERFLOG"); path != "" {
		if f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
			fmt.Fprintf(f, "%s %s\n", time.Now().Format("15:04:05"), strings.ReplaceAll(p.shown, "\n", " | "))
			f.Close()
		}
	}
	p.since, p.frames, p.renders, p.drawSum, p.drawMax, p.renderSum = time.Now(), 0, 0, 0, 0, 0
}

func (p *perfOverlay) draw(screen *ebiten.Image) {
	if p.on {
		ebitenutil.DebugPrintAt(screen, p.shown, 8, 8)
	}
}
