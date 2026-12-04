package ui

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// replaySpeeds are the replay's speeds, as multiples of replayBaseRate.
var replaySpeeds = []int{1, 2, 4, 8, 16, 32, 64}

// replayBaseRate is how many moves a second the replay makes at ×1.
const replayBaseRate = 2.0

// replay plays a saved game's moves back on the board view, at a speed
// that can be changed or paused. Taking over (or reaching the end) hands
// the game to the player from where the replay stands.
type replay struct {
	actions []core.Action
	next    int // the next move to make
	speed   int // index into replaySpeeds
	paused  bool
	due     float64 // moves owed: grows each tick, one is made per whole move
	last    core.Hex
	placed  bool // last holds the latest card played
}

// startReplay sets v up to replay the game g from its start.
func (v *boardView) startReplay(g *core.Game) {
	v.game = g.Restart()
	v.replay = &replay{actions: g.Actions(), speed: 2}
	v.hand.setCards(v.game.Hand())
	v.changed()
}

// The replay controls, in design units: the speed bar above the Take over
// button, which stands where End round does.
func replaySlower() image.Rectangle { return replayBar(0, 40) }
func replaySpeedLabel() image.Rectangle {
	return replayBar(44, 102)
}
func replayFaster() image.Rectangle { return replayBar(106, 146) }
func replayPause() image.Rectangle  { return replayBar(150, 190) }

func replayBar(x0, x1 int) image.Rectangle {
	e := endRoundButton()
	y := e.Min.Y - 56
	return image.Rect(e.Min.X+x0, y, e.Min.X+x1, y+46)
}

func (rp *replay) setSpeed(i int) { rp.speed = max(0, min(len(replaySpeeds)-1, i)) }

// updateReplay handles the replay controls and makes the moves that are
// due. It reports whether the click was taken by a control.
func (v *boardView) updateReplay() bool {
	rp := v.replay
	click := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	took := false
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeySpace), click && cursor().In(replayPause()):
		rp.paused = !rp.paused
		took = click
	case inpututil.IsKeyJustPressed(ebiten.KeyEqual), inpututil.IsKeyJustPressed(ebiten.KeyKPAdd),
		click && cursor().In(replayFaster()):
		rp.setSpeed(rp.speed + 1)
		took = click
	case inpututil.IsKeyJustPressed(ebiten.KeyMinus), inpututil.IsKeyJustPressed(ebiten.KeyKPSubtract),
		click && cursor().In(replaySlower()):
		rp.setSpeed(rp.speed - 1)
		took = click
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter), click && cursor().In(endRoundButton()):
		v.endReplay(fmt.Sprintf("Taken over at round %d: play on from here", v.game.Round()))
		return click
	}
	if rp.paused {
		return took
	}
	rp.due += replayBaseRate * float64(replaySpeeds[rp.speed]) / float64(ebiten.TPS())
	for ; rp.due >= 1 && rp.next < len(rp.actions); rp.due-- {
		v.replayStep()
	}
	if rp.next == len(rp.actions) {
		v.endReplay(fmt.Sprintf("Replay finished at round %d, score %d: play on from here", v.game.Round(), v.game.Score()))
	}
	return took
}

// replayStep makes the replay's next move.
func (v *boardView) replayStep() {
	rp := v.replay
	a := rp.actions[rp.next]
	rp.next++
	e, err := v.game.Do(a)
	if err != nil {
		v.endReplay("The replay went wrong: " + err.Error())
		return
	}
	v.hand.setCards(v.game.Hand())
	v.changed()
	if a.End {
		v.say(roundMessage(v.game.Round()-1, e, len(a.Discard)))
		rp.placed = false
	} else {
		rp.last, rp.placed = a.At, true
	}
}

func (v *boardView) endReplay(msg string) {
	v.replay = nil
	v.hand.setCards(v.game.Hand())
	v.changed()
	v.say(msg)
}

// drawReplay draws the replay controls and progress, and marks the latest
// card played.
func (v *boardView) drawReplay(screen *ebiten.Image) {
	rp := v.replay
	if rp.placed {
		l := v.layout()
		cx, cy := l.center(rp.last)
		px := disp.s
		strokePath(screen, hexTopPath(cx, cy, l.size-2*px, tileSquash), float32(4*px), colorHighlight)
	}
	button := func(r image.Rectangle, label string, face *text.GoTextFace) {
		x, y, w, h := rectF(r)
		fill := colorButton
		if cursor().In(r) {
			fill = colorButtonHover
		}
		fillRect(screen, x+4, y+6, w, h, tileShade)
		fillRect(screen, x, y, w, h, fill)
		strokeRect(screen, x, y, w, h, 2, colorButtonEdge)
		drawCentered(screen, label, face, x+w/2, y+h/2, colorText)
	}
	button(replaySlower(), "−", v.fonts.button)
	button(replayFaster(), "+", v.fonts.button)
	pause := "II"
	if rp.paused {
		pause = "►"
	}
	button(replayPause(), pause, v.fonts.button)
	x, y, w, h := rectF(replaySpeedLabel())
	fillRect(screen, x, y, w, h, colorBackground)
	strokeRect(screen, x, y, w, h, 2, colorButtonEdge)
	drawCentered(screen, fmt.Sprintf("×%d", replaySpeeds[rp.speed]), v.fonts.small, x+w/2, y+h/2, colorText)

	// Progress, on a strip above the bar.
	e := endRoundButton()
	px, py, pw := float64(e.Min.X), float64(replaySlower().Min.Y)-40, float64(e.Dx())
	fillRect(screen, px, py, pw, 32, colorBackground)
	strokeRect(screen, px, py, pw, 32, 2, colorButtonEdge)
	drawCentered(screen, fmt.Sprintf("Replay  ·  %d / %d", rp.next, len(rp.actions)),
		v.fonts.small, px+pw/2, py+16, colorText)
	button(endRoundButton(), "Take over", v.fonts.button)
}
