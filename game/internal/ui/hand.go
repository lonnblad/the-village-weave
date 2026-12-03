package ui

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

const (
	cardW, cardH = 124, 146
	cardGap      = 18
	cardRaise    = 16 // how far the selected card lifts
	cardMargin   = 16 // from the bottom of the screen
	cardArtSize  = 36 // tile radius on a card
)

// handView shows the player's cards along the bottom of the screen and
// tracks which one is selected. Cards are chosen by clicking or with the
// number keys; choosing the selected card again puts it back.
type handView struct {
	fonts    *fonts
	art      *tileRenderer
	cards    []core.TileType
	selected int // -1 when no card is selected
	hovered  int // -1 when the cursor isn't over a card
}

func newHandView(f *fonts, cards []core.TileType) *handView {
	return &handView{fonts: f, art: newTileRenderer(cardArtSize), cards: cards, selected: -1, hovered: -1}
}

// selectedType returns the selected card's tile type, if any.
func (hv *handView) selectedType() (core.TileType, bool) {
	if hv.selected < 0 {
		return 0, false
	}
	return hv.cards[hv.selected], true
}

func (hv *handView) deselect() { hv.selected = -1 }

func (hv *handView) toggle(i int) {
	if hv.selected == i {
		hv.selected = -1
	} else {
		hv.selected = i
	}
}

// cardRect returns card i's rectangle, lifted when selected.
func (hv *handView) cardRect(i int) image.Rectangle {
	total := len(hv.cards)*cardW + (len(hv.cards)-1)*cardGap
	x := (ScreenWidth-total)/2 + i*(cardW+cardGap)
	y := ScreenHeight - cardMargin - cardH
	if i == hv.selected {
		y -= cardRaise
	}
	return image.Rect(x, y, x+cardW, y+cardH)
}

// contains reports whether p is over the hand, so the board can ignore it.
func (hv *handView) contains(p image.Point) bool {
	for i := range hv.cards {
		if p.In(hv.cardRect(i).Inset(-cardGap / 2)) {
			return true
		}
	}
	return false
}

func (hv *handView) Update() {
	numberKeys := []ebiten.Key{ebiten.Key1, ebiten.Key2, ebiten.Key3, ebiten.Key4, ebiten.Key5, ebiten.Key6, ebiten.Key7, ebiten.Key8, ebiten.Key9}
	for i := range min(len(hv.cards), len(numberKeys)) {
		if inpututil.IsKeyJustPressed(numberKeys[i]) {
			hv.toggle(i)
		}
	}

	cursor := image.Pt(ebiten.CursorPosition())
	hv.hovered = -1
	for i := range hv.cards {
		if cursor.In(hv.cardRect(i)) {
			hv.hovered = i
		}
	}
	if hv.hovered >= 0 && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		hv.toggle(hv.hovered)
	}
}

func (hv *handView) Draw(screen *ebiten.Image) {
	for i, t := range hv.cards {
		r := hv.cardRect(i)
		x, y := float32(r.Min.X), float32(r.Min.Y)
		w, h := float32(r.Dx()), float32(r.Dy())

		vector.FillRect(screen, x+4, y+6, w, h, tileShade, true) // drop shadow
		fill := colorButton
		switch {
		case i == hv.selected:
			fill = colorButtonHover
		case i == hv.hovered:
			fill = colorBackground
		}
		vector.FillRect(screen, x, y, w, h, fill, true)
		edge, width := colorButtonEdge, float32(2)
		if i == hv.selected {
			edge, width = colorCardSelected, 4
		}
		vector.StrokeRect(screen, x, y, w, h, width, edge, true)

		cx := float64(r.Min.X + r.Dx()/2)
		hv.art.draw(screen, t, core.Hex{Q: i, R: 50}, [6]bool{}, cx, float64(r.Min.Y)+76, 1, 1)
		drawCentered(screen, t.String(), hv.fonts.small, cx, float64(r.Max.Y)-18, colorText)
		drawCentered(screen, fmt.Sprint(i+1), hv.fonts.small, float64(r.Min.X)+14, float64(r.Min.Y)+14, colorTextMuted)
	}
}
