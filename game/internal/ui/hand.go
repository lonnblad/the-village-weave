package ui

import (
	"fmt"
	"image"
	"image/color"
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
//
// The × in a card's corner (or X for the selected card) marks it to be
// discarded when the round ends; marking it again keeps it.
type handView struct {
	fonts    *fonts
	art      *tileRenderer
	cards    []core.TileType
	marked   []bool // cards to discard at the end of the round
	selected int    // -1 when no card is selected
	hovered  int    // -1 when the cursor isn't over a card
	hoverX   int    // the card whose × the cursor is over, or -1
}

func newHandView(f *fonts, cards []core.TileType) *handView {
	return &handView{fonts: f, art: newTileRenderer(cardArtSize), cards: cards, marked: make([]bool, len(cards)), selected: -1, hovered: -1, hoverX: -1}
}

// selectedType returns the selected card's tile type, if any.
func (hv *handView) selectedType() (core.TileType, bool) {
	if hv.selected < 0 {
		return 0, false
	}
	return hv.cards[hv.selected], true
}

func (hv *handView) deselect() { hv.selected = -1 }

// setCards shows a new hand, with no card marked, keeping a card of the
// same type chosen if there still is one.
func (hv *handView) setCards(cards []core.TileType) {
	t, ok := hv.selectedType()
	hv.cards, hv.marked, hv.selected, hv.hovered = cards, make([]bool, len(cards)), -1, -1
	if ok {
		hv.selected = slices.Index(cards, t)
	}
}

// played takes the selected card out of the hand once it has been played,
// keeping the other cards' marks, and chooses another card of the same
// type (an unmarked one first) so several can be placed in a row.
func (hv *handView) played() {
	i := hv.selected
	if i < 0 {
		return
	}
	t := hv.cards[i]
	hv.cards = slices.Delete(slices.Clone(hv.cards), i, i+1)
	hv.marked = slices.Delete(hv.marked, i, i+1)
	hv.selected, hv.hovered = -1, -1
	for k, c := range hv.cards {
		if c == t && (hv.selected < 0 || hv.marked[hv.selected] && !hv.marked[k]) {
			hv.selected = k
		}
	}
}

// discards returns the cards marked to be discarded.
func (hv *handView) discards() []core.TileType {
	var out []core.TileType
	for i, m := range hv.marked {
		if m {
			out = append(out, hv.cards[i])
		}
	}
	return out
}

// allMarked reports whether every card is marked to be discarded (and
// there is at least one).
func (hv *handView) allMarked() bool {
	return len(hv.marked) > 0 && !slices.Contains(hv.marked, false)
}

// markAll marks every card to be discarded, or keeps them all.
func (hv *handView) markAll(discard bool) {
	for i := range hv.marked {
		hv.marked[i] = discard
	}
}

// markRect returns the × in the corner of card i.
func (hv *handView) markRect(i int) image.Rectangle {
	r := hv.cardRect(i)
	return image.Rect(r.Max.X-30, r.Min.Y+4, r.Max.X-4, r.Min.Y+30)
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

	if hv.selected >= 0 && inpututil.IsKeyJustPressed(ebiten.KeyX) {
		hv.marked[hv.selected] = !hv.marked[hv.selected]
	}

	cur := cursor()
	hv.hovered, hv.hoverX = -1, -1
	for i := range hv.cards {
		if cur.In(hv.cardRect(i)) {
			hv.hovered = i
		}
		if cur.In(hv.markRect(i)) {
			hv.hoverX = i
		}
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		switch {
		case hv.hoverX >= 0:
			hv.marked[hv.hoverX] = !hv.marked[hv.hoverX]
		case hv.hovered >= 0:
			hv.toggle(hv.hovered)
		}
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
		hv.drawMark(screen, i)
		if hv.marked[i] {
			fillRect(screen, x, y, w, h, colorCardFaded)
			drawCentered(screen, t.String(), hv.fonts.small, cx, y+h-40, colorTextMuted)
			drawCentered(screen, "Discard", hv.fonts.small, cx, y+h-16, colorCantAfford)
			hv.drawMark(screen, i)
			continue
		}
		if c := core.Cost(t); c.IsZero() {
			drawCentered(screen, "free", hv.fonts.small, cx, y+h-16, colorTextMuted)
		} else {
			clr := colorText
			if !store.Covers(c) {
				clr = colorCantAfford
			}
			drawCostChips(screen, hv.fonts.small, c, cx, y+h-16, clr)
		}
		drawCentered(screen, fmt.Sprint(i+1), hv.fonts.small, x+14, y+14, colorTextMuted)
	}
}

// resourceColors are the chip colors of each resource, as on the rules
// sheet.
var resourceColors = [...]color.RGBA{
	core.ResGrain:    {0xe1, 0xbf, 0x5e, 0xff},
	core.ResWood:     {0x7a, 0xa0, 0x57, 0xff},
	core.ResStone:    {0xb5, 0xac, 0xa2, 0xff},
	core.ResFlour:    {0xf6, 0xf1, 0xe4, 0xff},
	core.ResCharcoal: {0x3b, 0x32, 0x28, 0xff},
	core.ResPlanks:   {0xc8, 0x8f, 0x52, 0xff},
	core.ResOre:      {0x9a, 0x5a, 0x45, 0xff},
	core.ResIron:     {0x5c, 0x66, 0x70, 0xff},
	core.ResTools:    {0x3f, 0x5f, 0x86, 0xff},
}

// drawCostChips draws a cost as a row of resource chips, each a colored
// dot and a count, centered on (x, y) in design units.
func drawCostChips(dst *ebiten.Image, face fontFace, g core.Goods, x, y float64, clr color.Color) {
	const dot, gap = 7.0, 10.0
	type chip struct {
		r core.Resource
		n string
		w float64
	}
	var chips []chip
	total := 0.0
	for _, r := range core.Resources() {
		if g[r] > 0 {
			n := fmt.Sprint(g[r])
			c := chip{r, n, 2*dot + 4 + measure(n, face)}
			chips = append(chips, c)
			total += c.w
		}
	}
	total += gap * float64(len(chips)-1)
	flat := pen{dst: dst, u: 1, sy: 1}
	cx := x - total/2
	for _, c := range chips {
		flat.circle(dp(cx+dot), dp(y), dp(dot+1), colorButtonEdge)
		flat.circle(dp(cx+dot), dp(y), dp(dot), resourceColors[c.r])
		drawCentered(dst, c.n, face, cx+2*dot+4+measure(c.n, face)/2, y, clr)
		cx += c.w + gap
	}
}

// drawMark draws the × that marks card i to be discarded.
func (hv *handView) drawMark(dst *ebiten.Image, i int) {
	x, y, w, h := rectF(hv.markRect(i))
	cx, cy, r := x+w/2, y+h/2, w/2-2
	flat := pen{dst: dst, u: 1, sy: 1}
	bg, fg := colorButton, colorTextMuted
	switch {
	case hv.marked[i]:
		bg, fg = colorCantAfford, colorButton
	case i == hv.hoverX:
		bg, fg = colorBackground, colorCantAfford
	}
	flat.circle(dp(cx), dp(cy), dp(r+1.5), colorButtonEdge)
	flat.circle(dp(cx), dp(cy), dp(r), bg)
	const a = 4.5
	flat.line(dp(cx-a), dp(cy-a), dp(cx+a), dp(cy+a), dp(2), fg)
	flat.line(dp(cx-a), dp(cy+a), dp(cx+a), dp(cy-a), dp(2), fg)
}
