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
	// row is the item's place in the column of buttons, when placed;
	// otherwise it is the item's index. part is the part of the row it
	// takes: all of it, or the wide left or narrow right part.
	placed bool
	row    int
	part   rowPart
}

type rowPart int

const (
	wholeRow rowPart = iota
	rowLeft
	rowRight
)

// startFunc hands the app the game for the next board scene: nil for a
// new one, and replay to play a loaded game back from its start.
type startFunc func(g *core.Game, replay bool)

// maxSavesListed is how many of the newest saved games the load menu lists.
const maxSavesListed = 7

// menu is the main menu (Continue, Play, Load game, Exit) or the list of saved games
// to load, usable with mouse or keyboard (arrow keys / W / S to move,
// Enter / Space to choose, Esc to go back).
type menu struct {
	fonts    *fonts
	lake     *lake
	tiles    *tileRenderer
	title    string
	note     string   // shown above the items, e.g. when there are none
	lines    []string // rows of text above the items (see bestReignsMenu)
	items    []menuItem
	compact  bool    // a long list of narrower, wider buttons
	back     sceneID // where Esc goes
	selected int
}

// newMenu returns the main menu. Loading a game hands it to start.
// Continue, shown when there is a saved game, opens the newest: the
// autosave of the game last played, unless a game saved since is newer.
func newMenu(f *fonts, start startFunc) *menu {
	m := &menu{fonts: f, lake: &lake{}, tiles: newTileRenderer(90), title: "The Village Weave", back: stay}
	if saves := listSaves(saveDir()); len(saves) > 0 {
		latest := saves[0]
		m.items = append(m.items, menuItem{label: "Continue", action: func() (sceneID, error) {
			g, err := latest.load()
			if err != nil {
				m.note = "Couldn't load " + latest.name + ": " + err.Error()
				return stay, nil
			}
			start(g, false)
			return sceneBoard, nil
		}})
	}
	m.items = append(m.items, []menuItem{
		{label: "Play", action: func() (sceneID, error) { return sceneNewGame, nil }},
		{label: "Load game", action: func() (sceneID, error) { return sceneLoad, nil }},
		{label: "Best reigns", action: func() (sceneID, error) { return sceneBest, nil }},
		{label: "Exit", action: func() (sceneID, error) { return stay, ebiten.Termination }},
	}...)
	return m
}

// newLoadMenu returns the list of saved games; choosing one hands it to
// start.
func newLoadMenu(f *fonts, start startFunc) *menu {
	m := &menu{fonts: f, lake: &lake{}, tiles: newTileRenderer(90), title: "Load game", compact: true, back: sceneMenu}
	saves := listSaves(saveDir())
	if len(saves) == 0 {
		m.note = "No saved games yet: save one from the game menu."
	}
	open := func(s savedGame, replay bool) func() (sceneID, error) {
		return func() (sceneID, error) {
			g, err := s.load()
			if err != nil {
				m.note = "Couldn't load " + s.name + ": " + err.Error()
				return stay, nil
			}
			start(g, replay)
			return sceneBoard, nil
		}
	}
	for i, s := range saves[:min(len(saves), maxSavesListed)] {
		m.items = append(m.items,
			menuItem{label: s.label(), action: open(s, false), placed: true, row: i, part: rowLeft},
			menuItem{label: "Replay", action: open(s, true), placed: true, row: i, part: rowRight},
		)
	}
	row := min(len(saves), maxSavesListed)
	m.items = append(m.items, menuItem{label: "Back", action: func() (sceneID, error) { return sceneMenu, nil }, placed: true, row: row})
	return m
}

// buttonRect returns item i's button, in design units.
func (m *menu) buttonRect(i int) image.Rectangle {
	it := m.items[i]
	if !it.placed {
		return m.itemRect(i)
	}
	r := m.itemRect(it.row)
	switch it.part {
	case rowLeft:
		r.Max.X -= 130
	case rowRight:
		r.Min.X = r.Max.X - 120
	}
	return r
}

// menuBanner is the title banner's height, and menuTitleGap how far the
// first button is below the title's middle.
const menuBanner, menuTitleGap = 96.0, 120

// titleY is where the main menu's title goes: the title and the buttons
// are centred on the screen together, however many buttons there are.
func (m *menu) titleY() float64 {
	n := len(m.items)
	block := menuBanner/2 + menuTitleGap + float64(n*(64+20)-20)
	return (disp.h-block)/2 + menuBanner/2
}

// itemRect returns the i-th place in the column of buttons, in design
// units.
func (m *menu) itemRect(i int) image.Rectangle {
	w, h, gap := 240, 64, 20
	if m.compact {
		w, h, gap = 640, 48, 10
	}
	x := (int(disp.w) - w) / 2
	top := int(m.titleY()) + menuTitleGap + i*(h+gap)
	if m.compact {
		top = int(disp.h/2) - 210 + i*(h+gap)
	}
	return image.Rect(x, top, x+w, top+h)
}

func (m *menu) Update() (sceneID, error) {
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape) && m.back != stay:
		return m.back, nil
	case inpututil.IsKeyJustPressed(ebiten.KeyArrowDown), inpututil.IsKeyJustPressed(ebiten.KeyS):
		m.selected = (m.selected + 1) % len(m.items)
	case inpututil.IsKeyJustPressed(ebiten.KeyArrowUp), inpututil.IsKeyJustPressed(ebiten.KeyW):
		m.selected = (m.selected + len(m.items) - 1) % len(m.items)
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter), inpututil.IsKeyJustPressed(ebiten.KeySpace):
		return m.items[m.selected].action()
	}

	cur := cursor()
	for i, it := range m.items {
		if !cur.In(m.buttonRect(i)) {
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
	m.lake.draw(screen, 0, 0)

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
	const bw, bh = 560.0, menuBanner
	ty := m.titleY()
	if m.compact {
		ty = disp.h/2 - 300
	}
	bx, by := (disp.w-bw)/2, ty-bh/2
	fillRect(screen, bx, by, bw, bh, colorBackground)
	strokeRect(screen, bx, by, bw, bh, 3, colorButtonEdge)
	drawCentered(screen, m.title, m.fonts.title, disp.w/2, ty, colorText)
	if m.note != "" {
		_, y, _, _ := rectF(m.itemRect(0))
		drawCentered(screen, m.note, m.fonts.small, disp.w/2, y-24, colorText)
	}

	for i, line := range m.lines {
		x, y, w, h := rectF(m.itemRect(i))
		strokeRect(screen, x, y, w, h, 1, colorButtonEdge)
		drawCentered(screen, line, m.fonts.small, x+w/2, y+h/2, colorText)
	}
	for i, it := range m.items {
		fill := colorButton
		if i == m.selected {
			fill = colorButtonHover
		}
		r := m.buttonRect(i)
		x, y, w, h := rectF(r)
		fillRect(screen, x, y, w, h, fill)
		strokeRect(screen, x, y, w, h, 2, colorButtonEdge)
		face := m.fonts.button
		if m.compact {
			face = m.fonts.small
		}
		drawCentered(screen, it.label, face, x+w/2, y+h/2, colorText)
	}
}
