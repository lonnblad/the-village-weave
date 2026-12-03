package ui

import (
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

const hexSize = 100 // circumradius of a tile's top face, in pixels

// boardView shows the game board on a lake. Esc returns to the menu.
type boardView struct {
	fonts    *fonts
	game     *core.Game
	layout   hexLayout
	tiles    *tileRenderer
	lake     *ebiten.Image
	hovered  core.Hex
	hasHover bool
}

func newBoardView(f *fonts, g *core.Game) *boardView {
	return &boardView{
		fonts:  f,
		game:   g,
		layout: hexLayout{size: hexSize, sy: tileSquash, originX: ScreenWidth / 2, originY: ScreenHeight/2 + 40},
		tiles:  newTileRenderer(hexSize),
		lake:   newLake(),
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
	screen.DrawImage(v.lake, nil)

	board := v.game.Board()
	for _, pt := range board.Tiles() {
		cx, cy := v.layout.center(pt.Hex)
		v.tiles.draw(screen, pt.Type, pt.Hex, board.SameNeighbors(pt.Hex), cx, cy)
	}

	if v.hasHover {
		cx, cy := v.layout.center(v.hovered)
		strokePath(screen, hexTopPath(cx, cy, hexSize-2, tileSquash), 4, colorHighlight)
		t, _ := v.game.Board().At(v.hovered)
		drawLabel(screen, t.String(), v.fonts.button, ScreenWidth/2, ScreenHeight-36)
	}

	drawCentered(screen, "Esc: back to menu", v.fonts.small, ScreenWidth/2, 22, colorText)
}

// drawLabel draws text on a small parchment plate.
func drawLabel(dst *ebiten.Image, s string, face fontFace, x, y float64) {
	w := measure(s, face) + 40
	vector.FillRect(dst, float32(x-w/2), float32(y-22), float32(w), 44, colorButton, true)
	vector.StrokeRect(dst, float32(x-w/2), float32(y-22), float32(w), 44, 2, colorButtonEdge, true)
	drawCentered(dst, s, face, x, y, colorText)
}

// newLake paints the calm water the board sits on.
func newLake() *ebiten.Image {
	img := ebiten.NewImage(ScreenWidth, ScreenHeight)
	img.Fill(lakeBase)
	p := pen{dst: img, u: 1, sy: 1}
	rng := rand.New(rand.NewPCG(7, 7))
	for range 12 {
		x, y := rng.Float64()*ScreenWidth, rng.Float64()*ScreenHeight
		p.ellipse(x, y, 60+rng.Float64()*120, 20+rng.Float64()*40, lakeDeep)
	}
	for range 110 {
		x, y := rng.Float64()*ScreenWidth, rng.Float64()*ScreenHeight
		l := 10 + rng.Float64()*22
		p.polyline(2, lakeWave, x, y, x+l/2, y-3, x+l, y)
	}
	return img
}
