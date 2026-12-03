package ui

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

type menuItem struct {
	label  string
	action func() (sceneID, error)
	rect   image.Rectangle
}

// menu is the main menu: Play and Exit, usable with mouse or keyboard
// (arrow keys / W / S to move, Enter / Space to choose).
type menu struct {
	fonts    *fonts
	lake     *ebiten.Image
	tiles    *tileRenderer
	items    []menuItem
	selected int
}

func newMenu(f *fonts) *menu {
	m := &menu{fonts: f, lake: newLake(), tiles: newTileRenderer(90)}
	m.items = []menuItem{
		{label: "Play", action: func() (sceneID, error) { return sceneBoard, nil }},
		{label: "Exit", action: func() (sceneID, error) { return stay, ebiten.Termination }},
	}
	const w, h, gap = 240, 64, 20
	x := (ScreenWidth - w) / 2
	y := ScreenHeight/2 - 10
	for i := range m.items {
		top := y + i*(h+gap)
		m.items[i].rect = image.Rect(x, top, x+w, top+h)
	}
	return m
}

func (m *menu) Update() (sceneID, error) {
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyArrowDown), inpututil.IsKeyJustPressed(ebiten.KeyS):
		m.selected = (m.selected + 1) % len(m.items)
	case inpututil.IsKeyJustPressed(ebiten.KeyArrowUp), inpututil.IsKeyJustPressed(ebiten.KeyW):
		m.selected = (m.selected + len(m.items) - 1) % len(m.items)
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter), inpututil.IsKeyJustPressed(ebiten.KeySpace):
		return m.items[m.selected].action()
	}

	cursor := image.Pt(ebiten.CursorPosition())
	for i, it := range m.items {
		if !cursor.In(it.rect) {
			continue
		}
		m.selected = i
		if inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
			return it.action()
		}
	}
	return stay, nil
}

func (m *menu) Draw(screen *ebiten.Image) {
	screen.DrawImage(m.lake, nil)

	// A few tiles floating on the lake, to set the scene.
	deco := []struct {
		t    core.TileType
		x, y float64
	}{
		{core.Forest, ScreenWidth/2 - 400, 400}, {core.Mountain, ScreenWidth/2 - 270, 610},
		{core.City, ScreenWidth/2 + 400, 400}, {core.Grain, ScreenWidth/2 + 270, 610},
	}
	for i, d := range deco {
		m.tiles.draw(screen, d.t, core.Hex{Q: i, R: 7}, [6]bool{}, d.x, d.y, 1, 1)
	}

	// Title on a parchment banner.
	const bw, bh = 560.0, 96.0
	bx, by := float32((ScreenWidth-bw)/2), float32(ScreenHeight/2-130-bh/2)
	vector.FillRect(screen, bx, by, bw, bh, colorBackground, true)
	vector.StrokeRect(screen, bx, by, bw, bh, 3, colorButtonEdge, true)
	drawCentered(screen, "The Village Weave", m.fonts.title, ScreenWidth/2, ScreenHeight/2-130, colorText)

	for i, it := range m.items {
		fill := colorButton
		if i == m.selected {
			fill = colorButtonHover
		}
		r := it.rect
		x, y := float32(r.Min.X), float32(r.Min.Y)
		w, h := float32(r.Dx()), float32(r.Dy())
		vector.FillRect(screen, x, y, w, h, fill, true)
		vector.StrokeRect(screen, x, y, w, h, 2, colorButtonEdge, true)
		cx, cy := float64(r.Min.X+r.Dx()/2), float64(r.Min.Y+r.Dy()/2)
		drawCentered(screen, it.label, m.fonts.button, cx, cy, colorText)
	}
}
