package ui

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

type menuItem struct {
	label  string
	action func() (sceneID, error)
}

// menu is the main menu: Play and Exit, usable with mouse or keyboard
// (arrow keys / W / S to move, Enter / Space to choose).
type menu struct {
	fonts    *fonts
	lake     *lake
	tiles    *tileRenderer
	items    []menuItem
	selected int
}

func newMenu(f *fonts) *menu {
	m := &menu{fonts: f, lake: &lake{}, tiles: newTileRenderer(90)}
	m.items = []menuItem{
		{label: "Play", action: func() (sceneID, error) { return sceneBoard, nil }},
		{label: "Exit", action: func() (sceneID, error) { return stay, ebiten.Termination }},
	}
	return m
}

// itemRect returns item i's button, in design units.
func (m *menu) itemRect(i int) image.Rectangle {
	const w, h, gap = 240, 64, 20
	x := int(disp.w-w) / 2
	top := int(disp.h/2) - 10 + i*(h+gap)
	return image.Rect(x, top, x+w, top+h)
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

	cur := cursor()
	for i, it := range m.items {
		if !cur.In(m.itemRect(i)) {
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
	m.tiles.newFrame()
	screen.DrawImage(m.lake.image(), nil)

	// A few tiles floating on the lake, to set the scene.
	mid, top := disp.w/2, disp.h/2-400
	deco := []struct {
		t    core.TileType
		x, y float64
	}{
		{core.Forest, mid - 400, top + 400}, {core.Mountain, mid - 270, top + 610},
		{core.City, mid + 400, top + 400}, {core.Grain, mid + 270, top + 610},
	}
	for i, d := range deco {
		m.tiles.drawWhole(screen, d.t, core.Hex{Q: i, R: 7}, dp(d.x), dp(d.y), disp.s)
	}

	// Title on a parchment banner.
	const bw, bh = 560.0, 96.0
	bx, by := (disp.w-bw)/2, disp.h/2-130-bh/2
	fillRect(screen, bx, by, bw, bh, colorBackground)
	strokeRect(screen, bx, by, bw, bh, 3, colorButtonEdge)
	drawCentered(screen, "The Village Weave", m.fonts.title, disp.w/2, disp.h/2-130, colorText)

	for i, it := range m.items {
		fill := colorButton
		if i == m.selected {
			fill = colorButtonHover
		}
		r := m.itemRect(i)
		x, y, w, h := rectF(r)
		fillRect(screen, x, y, w, h, fill)
		strokeRect(screen, x, y, w, h, 2, colorButtonEdge)
		drawCentered(screen, it.label, m.fonts.button, x+w/2, y+h/2, colorText)
	}
}
