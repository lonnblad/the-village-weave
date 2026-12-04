package ui

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Turning the board and undoing: Q and E (or the arrow buttons left of the
// Menu button) turn the board a sixth of a turn, and the compass between
// them, which points to where north is, turns it back. Ctrl+Z, or the Undo
// button above End round, takes back the last card played this round.

const turnButtonW, turnGap = 40, 6

// turnButton returns button i (0: left, 1: back to north, 2: right), in
// design units.
func turnButton(i int) image.Rectangle {
	m := menuButton()
	x := m.Min.X - 10 - 3*turnButtonW - 2*turnGap + i*(turnButtonW+turnGap)
	return image.Rect(x, m.Min.Y, x+turnButtonW, m.Max.Y)
}

// undoButton returns the Undo button, above End round (beside it, it
// would run into the hand), in design units.
func undoButton() image.Rectangle {
	e := endRoundButton()
	return image.Rect(e.Min.X, e.Min.Y-14-42, e.Max.X, e.Min.Y-14)
}

// overButtons reports whether the cursor is on one of the board's buttons,
// so it isn't pointing at the board.
func (v *boardView) overButtons() bool {
	c := cursor()
	if c.In(endRoundButton()) || c.In(menuButton()) || c.In(turnButton(0)) || c.In(turnButton(1)) || c.In(turnButton(2)) {
		return true
	}
	return v.replay == nil && c.In(undoButton())
}

// updateTurn turns the board on Q, E or a click on a turn button. It
// reports whether it used the click.
func (v *boardView) updateTurn() bool {
	click := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyQ), click && cursor().In(turnButton(0)):
		v.turn(1)
	case inpututil.IsKeyJustPressed(ebiten.KeyE), click && cursor().In(turnButton(2)):
		v.turn(-1)
	case click && cursor().In(turnButton(1)):
		v.turn(-v.rot)
	default:
		return false
	}
	return true
}

// turn turns the board k sixths of a turn counter-clockwise about the
// middle of the screen.
func (v *boardView) turn(k int) {
	l := v.layout()
	// The board point in the middle of the screen, in fractional axial
	// coordinates as laid out now.
	cx, cy := float64(disp.pw)/2, float64(disp.ph)/2
	x, y := cx-l.originX, (cy-l.originY)/l.sy
	q, r := (sqrt3/3*x-y/3)/l.size, (2.0/3*y)/l.size
	for range ((k % 6) + 6) % 6 {
		q, r = q+r, -q // as rotateHex
	}
	v.rot = ((v.rot+k)%6 + 6) % 6
	// Put it back in the middle.
	x, y = l.size*sqrt3*(q+r/2), l.size*1.5*r*l.sy
	v.panX = cx - x - float64(disp.pw)/2
	v.panY = cy - y - (float64(disp.ph)/2 - dp(55))
}

// updateUndo takes back the last card on Ctrl+Z or a click on Undo. It
// reports whether it used the click.
func (v *boardView) updateUndo() bool {
	ctrl := ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)
	click := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && cursor().In(undoButton())
	if !(ctrl && inpututil.IsKeyJustPressed(ebiten.KeyZ)) && !click {
		return false
	}
	if err := v.game.Undo(); err != nil {
		v.say("Nothing to undo: " + err.Error())
		return click
	}
	v.hand.setCards(v.game.Hand())
	v.changed()
	return true
}

func (v *boardView) drawTurnButtons(screen *ebiten.Image) {
	for i := range 3 {
		r := turnButton(i)
		x, y, w, h := rectF(r)
		fill := colorButton
		if cursor().In(r) {
			fill = colorButtonHover
		}
		fillRect(screen, x, y, w, h, fill)
		strokeRect(screen, x, y, w, h, 2, colorButtonEdge)
		cx, cy := dp(x+w/2), dp(y+h/2)
		switch i {
		case 0:
			turnArrow(screen, cx, cy, 1)
		case 2:
			turnArrow(screen, cx, cy, -1)
		case 1:
			compass(screen, cx, cy, float64(v.rot)*math.Pi/3)
		}
	}
}

// turnArrow draws a round arrow at (cx, cy), in pixels: turning
// counter-clockwise for dir 1, clockwise for -1.
func turnArrow(dst *ebiten.Image, cx, cy, dir float64) {
	r := dp(9)
	var path vector.Path
	// Most of a circle, open at the top, with the head at the end it turns
	// towards (on screen, y down: counter-clockwise is negative angles).
	a0, a1 := -math.Pi/2+0.5, -math.Pi/2+2*math.Pi-0.5
	path.Arc(float32(cx), float32(cy), float32(r), float32(a0), float32(a1), vector.Clockwise)
	strokePath(dst, &path, float32(dp(2.5)), colorText)
	end := a0 // counter-clockwise ends at the start of the clockwise arc
	if dir < 0 {
		end = a1
	}
	ex, ey := cx+r*math.Cos(end), cy+r*math.Sin(end)
	// The head points along the way of turning.
	tx, ty := -math.Sin(end)*dir*-1, math.Cos(end)*dir*-1
	nx, ny := -ty, tx
	s := dp(5)
	var head vector.Path
	head.MoveTo(float32(ex+tx*s), float32(ey+ty*s))
	head.LineTo(float32(ex+nx*s*0.9), float32(ey+ny*s*0.9))
	head.LineTo(float32(ex-nx*s*0.9), float32(ey-ny*s*0.9))
	head.Close()
	fillPath(dst, &head, colorText)
}

// compass draws a needle at (cx, cy), in pixels, pointing to where north
// (the top of the board unturned) is: a turned counter-clockwise by a.
func compass(dst *ebiten.Image, cx, cy, a float64) {
	r := dp(11)
	// Up, turned counter-clockwise on screen.
	ux, uy := -math.Sin(a), -math.Cos(a)
	nx, ny := -uy, ux
	w := dp(4)
	var north, south vector.Path
	north.MoveTo(float32(cx+ux*r), float32(cy+uy*r))
	north.LineTo(float32(cx+nx*w), float32(cy+ny*w))
	north.LineTo(float32(cx-nx*w), float32(cy-ny*w))
	north.Close()
	south.MoveTo(float32(cx-ux*r), float32(cy-uy*r))
	south.LineTo(float32(cx+nx*w), float32(cy+ny*w))
	south.LineTo(float32(cx-nx*w), float32(cy-ny*w))
	south.Close()
	fillPath(dst, &south, colorButtonEdge)
	fillPath(dst, &north, faluRed)
}

func (v *boardView) drawUndo(screen *ebiten.Image) {
	r := undoButton()
	x, y, w, h := rectF(r)
	can := v.game.CanUndo()
	fill := colorButton
	if can && cursor().In(r) {
		fill = colorButtonHover
	}
	fillRect(screen, x+4, y+6, w, h, tileShade)
	fillRect(screen, x, y, w, h, fill)
	strokeRect(screen, x, y, w, h, 2, colorButtonEdge)
	clr := colorText
	if !can {
		clr = colorButtonEdge
	}
	drawCentered(screen, "Undo", v.fonts.small, x+w/2, y+h/2, clr)
}
