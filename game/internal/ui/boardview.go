package ui

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

const hexSize = 80 // circumradius in pixels

// boardView shows the game board. Esc returns to the menu.
type boardView struct {
	fonts    *fonts
	game     *core.Game
	layout   hexLayout
	hovered  core.Hex
	hasHover bool
}

func newBoardView(f *fonts, g *core.Game) *boardView {
	return &boardView{
		fonts:  f,
		game:   g,
		layout: hexLayout{size: hexSize, originX: ScreenWidth / 2, originY: ScreenHeight/2 + 10},
	}
}

func (v *boardView) Update() (sceneID, error) {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return sceneMenu, nil
	}
	x, y := ebiten.CursorPosition()
	v.hovered = v.layout.hexAt(float64(x), float64(y))
	_, v.hasHover = v.game.Board().At(v.hovered)
	return stay, nil
}

func (v *boardView) Draw(screen *ebiten.Image) {
	for _, pt := range v.game.Board().Tiles() {
		cx, cy := v.layout.center(pt.Hex)
		drawTile(screen, pt.Type, cx, cy, hexSize-1)
	}

	if v.hasHover {
		cx, cy := v.layout.center(v.hovered)
		strokeHex(screen, cx, cy, hexSize-3, 4, colorHighlight)
		t, _ := v.game.Board().At(v.hovered)
		drawCentered(screen, t.String(), v.fonts.button, ScreenWidth/2, ScreenHeight-40, colorText)
	}

	drawCentered(screen, "Esc: back to menu", v.fonts.small, ScreenWidth/2, 28, colorTextMuted)
}
