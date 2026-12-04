package ui

import (
	"fmt"
	"image"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

const (
	cardW, cardH = 124, 166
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

// setCards shows a new hand, keeping a card of the same type chosen if
// there still is one, so several of a kind can be placed in a row.
func (hv *handView) setCards(cards []core.TileType) {
	t, ok := hv.selectedType()
	hv.cards, hv.selected, hv.hovered = cards, -1, -1
	if ok {
		hv.selected = slices.Index(cards, t)
	}
}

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
	x := (int(disp.w)-total)/2 + i*(cardW+cardGap)
	y := int(disp.h) - cardMargin - cardH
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

	cur := cursor()
	hv.hovered = -1
	for i := range hv.cards {
		if cur.In(hv.cardRect(i)) {
			hv.hovered = i
		}
	}
	if hv.hovered >= 0 && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		hv.toggle(hv.hovered)
	}
}

// Draw draws the hand; a card the store can't pay for is shown faded.
func (hv *handView) Draw(screen *ebiten.Image, store core.Goods) {
	hv.art.newFrame()
	for i, t := range hv.cards {
		r := hv.cardRect(i)
		x, y, w, h := rectF(r)

		fillRect(screen, x+4, y+6, w, h, tileShade) // drop shadow
		fill := colorButton
		switch {
		case i == hv.selected:
			fill = colorButtonHover
		case i == hv.hovered:
			fill = colorBackground
		}
		fillRect(screen, x, y, w, h, fill)
		edge, width := colorButtonEdge, 2.0
		if i == hv.selected {
			edge, width = colorCardSelected, 4
		}
		strokeRect(screen, x, y, w, h, width, edge)

		cx := x + w/2
		hv.art.drawWhole(screen, t, core.Hex{Q: i, R: 50}, dp(cx), dp(y+76), disp.s)
		drawCentered(screen, t.String(), hv.fonts.small, cx, y+h-40, colorText)
		cost, clr := "free", colorTextMuted
		if c := core.Cost(t); !c.IsZero() {
			cost, clr = shortGoods(c), colorText
			if !store.Covers(c) {
				clr = colorCantAfford
			}
		}
		drawCentered(screen, cost, hv.fonts.small, cx, y+h-16, clr)
		drawCentered(screen, fmt.Sprint(i+1), hv.fonts.small, x+14, y+14, colorTextMuted)
	}
}

// shortGoods writes goods compactly, like "3 grain 3 wood".
func shortGoods(g core.Goods) string {
	s := ""
	for _, r := range core.Resources() {
		if g[r] > 0 {
			if s != "" {
				s += " "
			}
			s += fmt.Sprintf("%d %s", g[r], r)
		}
	}
	return s
}
