package ui

import (
	"fmt"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

const (
	hexSize   = 100 // circumradius of a tile's top face at zoom 1, in pixels
	minZoom   = 0.45
	maxZoom   = 1.6
	panSpeed  = 10 // pixels per frame for keyboard panning
	startZoom = 0.85
)

type hoverKind int

const (
	hoverNone hoverKind = iota
	hoverTile           // over a placed tile
	hoverOpen           // over a free spot where a tile may go
)

// boardView shows the board on a lake, with the hand of cards below.
//
// Choose a card (click it or press its number), then click a free spot
// next to the land to place it. Hovering a free spot with a card chosen
// previews the result, including how neighboring tiles join up. Drag with
// the right or middle mouse button (or use WASD / arrow keys) to move
// around, and scroll to zoom. Esc puts the card back, or returns to the
// menu.
type boardView struct {
	fonts *fonts
	game  *core.Game
	tiles *tileRenderer
	lake  *lake
	hand  *handView

	zoom, panX, panY float64
	dragging         bool
	dragX, dragY     int

	open      []core.Hex // free spots, refreshed after each placement
	hovered   core.Hex
	hoverKind hoverKind

	// The board with the selected card placed at the hovered free spot.
	preview    *core.Board
	previewAt  core.Hex
	previewFor core.TileType
}

func newBoardView(f *fonts, g *core.Game) *boardView {
	return &boardView{
		fonts: f,
		game:  g,
		tiles: newTileRenderer(hexSize),
		lake:  &lake{},
		hand:  newHandView(f, g.Hand()),
		zoom:  startZoom,
		open:  g.OpenSpots(),
	}
}

func (v *boardView) layout() hexLayout {
	return hexLayout{
		size:    hexSize * v.scale(),
		sy:      tileSquash,
		originX: float64(disp.pw)/2 + v.panX,
		originY: float64(disp.ph)/2 - dp(55) + v.panY,
	}
}

// scale is the size of the board in pixels per tile pixel at zoom 1.
func (v *boardView) scale() float64 { return v.zoom * disp.s }

// boardCursor returns the mouse position in pixels.
func boardCursor() (x, y float64) {
	cx, cy := ebiten.CursorPosition()
	return float64(cx), float64(cy)
}

func (v *boardView) Update() (sceneID, error) {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if _, ok := v.hand.selectedType(); ok {
			v.hand.deselect()
		} else {
			return sceneMenu, nil
		}
	}

	v.hand.Update()
	v.updateCamera()

	v.hoverKind = hoverNone
	if !v.hand.contains(cursor()) && !v.dragging {
		v.hovered = v.layout().hexAt(boardCursor())
		switch {
		case v.boardHas(v.hovered):
			v.hoverKind = hoverTile
		case v.game.CanPlace(v.hovered):
			v.hoverKind = hoverOpen
		}
	}

	t, selected := v.hand.selectedType()
	if v.hoverKind == hoverOpen && selected {
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			if err := v.game.Place(v.hovered, t); err == nil {
				v.open = v.game.OpenSpots()
				v.preview = nil
				v.hoverKind = hoverTile
				return stay, nil
			}
		}
		if v.preview == nil || v.previewAt != v.hovered || v.previewFor != t {
			v.preview = v.game.Board().Clone()
			v.preview.Place(v.hovered, t)
			v.previewAt, v.previewFor = v.hovered, t
		}
	} else {
		v.preview = nil
	}
	return stay, nil
}

func (v *boardView) boardHas(h core.Hex) bool {
	_, ok := v.game.Board().At(h)
	return ok
}

// updateCamera handles panning (drag or keys) and zooming (scroll wheel,
// keeping the point under the cursor in place).
func (v *boardView) updateCamera() {
	x, y := ebiten.CursorPosition()
	dragButton := ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight) || ebiten.IsMouseButtonPressed(ebiten.MouseButtonMiddle)
	switch {
	case dragButton && v.dragging:
		v.panX += float64(x - v.dragX)
		v.panY += float64(y - v.dragY)
		v.dragX, v.dragY = x, y
	case dragButton:
		v.dragging, v.dragX, v.dragY = true, x, y
	default:
		v.dragging = false
	}

	speed := dp(panSpeed)
	if ebiten.IsKeyPressed(ebiten.KeyA) || ebiten.IsKeyPressed(ebiten.KeyArrowLeft) {
		v.panX += speed
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) || ebiten.IsKeyPressed(ebiten.KeyArrowRight) {
		v.panX -= speed
	}
	if ebiten.IsKeyPressed(ebiten.KeyW) || ebiten.IsKeyPressed(ebiten.KeyArrowUp) {
		v.panY += speed
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) || ebiten.IsKeyPressed(ebiten.KeyArrowDown) {
		v.panY -= speed
	}

	if _, wheel := ebiten.Wheel(); wheel != 0 {
		z := math.Max(minZoom, math.Min(maxZoom, v.zoom*math.Pow(1.1, wheel)))
		l := v.layout()
		k := z / v.zoom
		ox := float64(x) - (float64(x)-l.originX)*k
		oy := float64(y) - (float64(y)-l.originY)*k
		v.zoom = z
		v.panX += ox - l.originX
		v.panY += oy - l.originY
	}
}

func (v *boardView) Draw(screen *ebiten.Image) {
	v.tiles.newFrame()
	screen.DrawImage(v.lake.image(), nil)
	l := v.layout()
	px := disp.s // line widths scale with the display

	// Free spots, shown while a card is chosen.
	if _, ok := v.hand.selectedType(); ok {
		for _, h := range v.open {
			if v.preview != nil && h == v.previewAt {
				continue
			}
			cx, cy := l.center(h)
			fillPath(screen, hexTopPath(cx, cy, l.size*0.92, tileSquash), colorSpotFill)
			strokePath(screen, hexTopPath(cx, cy, l.size*0.92, tileSquash), float32(2*px), colorSpotEdge)
		}
	}

	board := v.game.Board()
	if v.preview != nil {
		board = v.preview
	}
	tiles := board.Tiles()
	facts := factsFor(board)
	for _, layer := range []tileLayer{layerBase, layerProps} {
		for _, pt := range tiles {
			cx, cy := l.center(pt.Hex)
			alpha := 1.0
			if v.preview != nil && pt.Hex == v.previewAt {
				alpha = 0.85
			}
			v.tiles.draw(screen, layer, pt.Type, pt.Hex, linksFor(board, facts, pt.Hex), cx, cy, v.scale(), alpha)
		}
	}

	label := ""
	switch v.hoverKind {
	case hoverTile:
		// The whole group of joined tiles lights up, and the label tells
		// what it amounts to.
		b := v.game.Board()
		group := b.Cluster(v.hovered)
		drawGroup(screen, l, group, px)
		label = groupLabel(b, v.hovered, len(group))
	case hoverOpen:
		cx, cy := l.center(v.hovered)
		if t, ok := v.hand.selectedType(); ok {
			strokePath(screen, hexTopPath(cx, cy, l.size-2*px, tileSquash), float32(4*px), colorHighlight)
			label = "Place " + t.String()
		} else {
			strokePath(screen, hexTopPath(cx, cy, l.size*0.92, tileSquash), float32(2*px), colorSpotEdge)
			label = "Choose a card to place here"
		}
	}

	drawCentered(screen,
		"Choose a card (click or 1–4), then click a free spot  ·  Right-drag or WASD: move  ·  Scroll: zoom  ·  Esc: back",
		v.fonts.small, disp.w/2, 22, colorText)
	if label != "" {
		drawLabel(screen, label, v.fonts.button, disp.w/2, 70)
	}
	v.hand.Draw(screen)
}

// drawGroup tints a group of tiles and outlines it as one shape.
func drawGroup(dst *ebiten.Image, l hexLayout, group []core.Hex, px float64) {
	in := make(map[core.Hex]bool, len(group))
	for _, h := range group {
		in[h] = true
	}
	flat := pen{dst: dst, u: 1, sy: 1}
	for _, h := range group {
		cx, cy := l.center(h)
		fillPath(dst, hexTopPath(cx, cy, l.size, tileSquash), colorGroupFill)
	}
	for _, h := range group {
		cx, cy := l.center(h)
		for d, n := range h.Neighbors() {
			if in[n] {
				continue
			}
			a, b := edgeCorners(d)
			ax, ay := corner(cx, cy, l.size, tileSquash, a)
			bx, by := corner(cx, cy, l.size, tileSquash, b)
			flat.line(ax, ay, bx, by, 4*px, colorHighlight)
			flat.circle(ax, ay, 2*px, colorHighlight)
		}
	}
}

// groupLabel describes the group of tiles that the tile at h belongs to:
// for a settlement how far it has grown, otherwise its size and the
// homestead on the tile, if any.
func groupLabel(b *core.Board, h core.Hex, tiles int) string {
	if s, ok := b.SettlementAt(h); ok {
		label := fmt.Sprintf("%s  ·  %s", s.Level, plural(s.Tiles, "city tile"))
		if s.Centres > 0 {
			label += "  ·  " + plural(s.Centres, "town centre")
		}
		return label
	}
	t, _ := b.At(h)
	label := fmt.Sprintf("%s  ·  %s", t, plural(tiles, "tile"))
	if home, ok := b.Homesteads()[h]; ok {
		label += "  ·  " + home.Trade.String()
	}
	return label
}

func plural(n int, what string) string {
	if n == 1 {
		return "1 " + what
	}
	return fmt.Sprintf("%d %ss", n, what)
}

// drawLabel draws text on a small parchment plate, in design units.
func drawLabel(dst *ebiten.Image, s string, face fontFace, x, y float64) {
	w := measure(s, face) + 40
	fillRect(dst, x-w/2, y-22, w, 44, colorButton)
	strokeRect(dst, x-w/2, y-22, w, 44, 2, colorButtonEdge)
	drawCentered(dst, s, face, x, y, colorText)
}

// lake is the calm water the board sits on, painted for the window's
// current size.
type lake struct {
	img    *ebiten.Image
	pw, ph int
}

func (l *lake) image() *ebiten.Image {
	if l.img != nil && l.pw == disp.pw && l.ph == disp.ph {
		return l.img
	}
	if l.img != nil {
		l.img.Deallocate()
	}
	l.pw, l.ph = disp.pw, disp.ph
	l.img = ebiten.NewImage(l.pw, l.ph)
	l.img.Fill(lakeBase)
	// Paint in design units; the pattern repeats to fill any shape.
	p := pen{dst: l.img, u: disp.s, sy: 1}
	rng := rand.New(rand.NewPCG(7, 7))
	for ty := 0.0; ty < disp.h; ty += ScreenHeight {
		for tx := 0.0; tx < disp.w; tx += ScreenWidth {
			for range 12 {
				x, y := tx+rng.Float64()*ScreenWidth, ty+rng.Float64()*ScreenHeight
				p.ellipse(x, y, 60+rng.Float64()*120, 20+rng.Float64()*40, lakeDeep)
			}
			for range 110 {
				x, y := tx+rng.Float64()*ScreenWidth, ty+rng.Float64()*ScreenHeight
				w := 10 + rng.Float64()*22
				p.polyline(2, lakeWave, x, y, x+w/2, y-3, x+w, y)
			}
		}
	}
	return l.img
}
