package ui

import (
	"fmt"
	"image"
	"image/color"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// pauseMenu is the in-game menu, opened with the Menu button or Esc. It
// can resume the game, save it, end it, or quit. Ending the game shows the final
// score, with a choice of a new game or the main menu.
type pauseMenu struct {
	open     bool
	over     bool // the game has been ended
	selected int
}

type pauseItem struct {
	label  string
	action func(v *boardView) (sceneID, error)
}

func (pm *pauseMenu) items() []pauseItem {
	if pm.over {
		return []pauseItem{
			{"New game", func(*boardView) (sceneID, error) { return sceneBoard, nil }},
			{"Main menu", func(*boardView) (sceneID, error) { return sceneMenu, nil }},
		}
	}
	return []pauseItem{
		{"Resume", func(v *boardView) (sceneID, error) { v.pause.open = false; return stay, nil }},
		{"Save game", func(v *boardView) (sceneID, error) {
			path, err := saveGame(v.game, saveDir(), time.Now())
			if err != nil {
				v.say("Saving failed: " + err.Error())
			} else {
				v.say("Saved " + path)
			}
			v.pause.open = false
			return stay, nil
		}},
		{"End game", func(v *boardView) (sceneID, error) { v.pause.over, v.pause.selected = true, 0; return stay, nil }},
		{"Quit", func(*boardView) (sceneID, error) { return stay, ebiten.Termination }},
	}
}

// menuButton returns the Menu button, left of the camera button, in design
// units.
func menuButton() image.Rectangle {
	c := cameraButton()
	return image.Rect(c.Min.X-110, c.Min.Y, c.Min.X-10, c.Max.Y)
}

const pausePanelW, pauseItemH, pauseGap = 320, 56, 16

// itemRect returns item i of n, in design units.
func (pm *pauseMenu) itemRect(i, n int) image.Rectangle {
	x := int(disp.w-pausePanelW)/2 + 30
	top := int(disp.h/2) - (n*(pauseItemH+pauseGap))/2 + 40
	y := top + i*(pauseItemH+pauseGap)
	return image.Rect(x, y, x+pausePanelW-60, y+pauseItemH)
}

func (pm *pauseMenu) update(v *boardView) (sceneID, error) {
	items := pm.items()
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		if !pm.over {
			pm.open = false
			return stay, nil
		}
	case inpututil.IsKeyJustPressed(ebiten.KeyArrowDown), inpututil.IsKeyJustPressed(ebiten.KeyS):
		pm.selected = (pm.selected + 1) % len(items)
	case inpututil.IsKeyJustPressed(ebiten.KeyArrowUp), inpututil.IsKeyJustPressed(ebiten.KeyW):
		pm.selected = (pm.selected + len(items) - 1) % len(items)
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter), inpututil.IsKeyJustPressed(ebiten.KeySpace):
		return items[pm.selected].action(v)
	}
	cur := cursor()
	for i, it := range items {
		if !cur.In(pm.itemRect(i, len(items))) {
			continue
		}
		pm.selected = i
		if inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
			return it.action(v)
		}
	}
	return stay, nil
}

func (pm *pauseMenu) draw(screen *ebiten.Image, v *boardView) {
	fillRect(screen, 0, 0, disp.w, disp.h, color.NRGBA{0x1d, 0x2a, 0x2c, 0x80})
	items := pm.items()
	first := pm.itemRect(0, len(items))
	last := pm.itemRect(len(items)-1, len(items))
	x, w := (disp.w-pausePanelW)/2, float64(pausePanelW)
	y := float64(first.Min.Y) - 110
	h := float64(last.Max.Y) + 30 - y
	fillRect(screen, x+4, y+6, w, h, tileShade)
	fillRect(screen, x, y, w, h, colorBackground)
	strokeRect(screen, x, y, w, h, 3, colorButtonEdge)

	title, sub := "Paused", fmt.Sprintf("Round %d  ·  Score %d", v.game.Round(), v.game.Score())
	if pm.over {
		title = "Game over"
		sub = fmt.Sprintf("Final score %d after %s", v.game.Score(), plural(v.game.Round()-1, "round"))
	}
	drawCentered(screen, title, v.fonts.button, disp.w/2, y+38, colorText)
	drawCentered(screen, sub, v.fonts.small, disp.w/2, y+74, colorTextMuted)

	for i, it := range items {
		fill := colorButton
		if i == pm.selected {
			fill = colorButtonHover
		}
		bx, by, bw, bh := rectF(pm.itemRect(i, len(items)))
		fillRect(screen, bx, by, bw, bh, fill)
		strokeRect(screen, bx, by, bw, bh, 2, colorButtonEdge)
		drawCentered(screen, it.label, v.fonts.button, bx+bw/2, by+bh/2, colorText)
	}
}

func drawMenuButton(screen *ebiten.Image, f *fonts) {
	r := menuButton()
	x, y, w, h := rectF(r)
	fill := colorButton
	if cursor().In(r) {
		fill = colorButtonHover
	}
	fillRect(screen, x, y, w, h, fill)
	strokeRect(screen, x, y, w, h, 2, colorButtonEdge)
	drawCentered(screen, "Menu", f.small, x+w/2, y+h/2, colorText)
}
