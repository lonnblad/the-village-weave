package ui

import (
	"image"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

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
	lake  *ebiten.Image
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
		lake:  newLake(),
		hand:  newHandView(f, g.Hand()),
		zoom:  startZoom,
		open:  g.OpenSpots(),
	}
}

func (v *boardView) layout() hexLayout {
	return hexLayout{
		size:    hexSize * v.zoom,
		sy:      tileSquash,
		originX: ScreenWidth/2 + v.panX,
		originY: ScreenHeight/2 - 55 + v.panY,
	}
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

	cursor := image.Pt(ebiten.CursorPosition())
	v.hoverKind = hoverNone
	if !v.hand.contains(cursor) && !v.dragging {
		v.hovered = v.layout().hexAt(float64(cursor.X), float64(cursor.Y))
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

	if ebiten.IsKeyPressed(ebiten.KeyA) || ebiten.IsKeyPressed(ebiten.KeyArrowLeft) {
		v.panX += panSpeed
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) || ebiten.IsKeyPressed(ebiten.KeyArrowRight) {
		v.panX -= panSpeed
	}
	if ebiten.IsKeyPressed(ebiten.KeyW) || ebiten.IsKeyPressed(ebiten.KeyArrowUp) {
		v.panY += panSpeed
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) || ebiten.IsKeyPressed(ebiten.KeyArrowDown) {
		v.panY -= panSpeed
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
	screen.DrawImage(v.lake, nil)
	l := v.layout()

	// Free spots, shown while a card is chosen.
	if _, ok := v.hand.selectedType(); ok {
		for _, h := range v.open {
			if v.preview != nil && h == v.previewAt {
				continue
			}
			cx, cy := l.center(h)
			fillPath(screen, hexTopPath(cx, cy, l.size*0.92, tileSquash), colorSpotFill)
			strokePath(screen, hexTopPath(cx, cy, l.size*0.92, tileSquash), 2, colorSpotEdge)
		}
	}

	board := v.game.Board()
	if v.preview != nil {
		board = v.preview
	}
	tiles := board.Tiles()
	for _, layer := range []tileLayer{layerBase, layerProps} {
		for _, pt := range tiles {
			cx, cy := l.center(pt.Hex)
			alpha := 1.0
			if v.preview != nil && pt.Hex == v.previewAt {
				alpha = 0.85
			}
			v.tiles.draw(screen, layer, pt.Type, pt.Hex, board.SameNeighbors(pt.Hex), cx, cy, v.zoom, alpha)
		}
	}

	label := ""
	switch v.hoverKind {
	case hoverTile:
		cx, cy := l.center(v.hovered)
		strokePath(screen, hexTopPath(cx, cy, l.size-2, tileSquash), 4, colorHighlight)
		t, _ := v.game.Board().At(v.hovered)
		label = t.String()
	case hoverOpen:
		cx, cy := l.center(v.hovered)
		if t, ok := v.hand.selectedType(); ok {
			strokePath(screen, hexTopPath(cx, cy, l.size-2, tileSquash), 4, colorHighlight)
			label = "Place " + t.String()
		} else {
			strokePath(screen, hexTopPath(cx, cy, l.size*0.92, tileSquash), 2, colorSpotEdge)
			label = "Choose a card to place here"
		}
	}

	drawCentered(screen,
		"Choose a card (click or 1–4), then click a free spot  ·  Right-drag or WASD: move  ·  Scroll: zoom  ·  Esc: back",
		v.fonts.small, ScreenWidth/2, 22, colorText)
	if label != "" {
		drawLabel(screen, label, v.fonts.button, ScreenWidth/2, 70)
	}
	v.hand.Draw(screen)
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
