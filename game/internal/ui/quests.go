package ui

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// The orders and land quests (see core/quests.go): a panel under the round
// panel lists them, each with what it asks for, what it pays and how long
// it has left, and the order with a Deliver button. A small flag on the
// board marks the tile each one is about; pointing at a row lights up the
// land or settlement it means.

const (
	questPanelW   = 430.0
	questHeader   = 34.0
	questRowH     = 56.0
	questPanelGap = 12.0
)

// questRow is one line of the panel: the order, or a land quest.
type questRow struct {
	title, detail string
	at            core.Hex
	order         bool
	quest         bool // a land quest, not the order
}

// questRows returns the panel's rows: the order first, then the quests.
func (v *boardView) questRows() []questRow {
	g, b := v.game, v.game.Board()
	var rows []questRow
	left := func(due int) string {
		if n := due - g.Round() + 1; n > 1 {
			return fmt.Sprintf("%d rounds left", n)
		}
		return "last round"
	}
	pays := func(goods core.Goods, points int) string {
		return fmt.Sprintf("Pays %s, %d points", goods, points)
	}
	if o, ok := g.Order(); ok {
		who := "A settlement"
		if s, ok := b.SettlementAt(o.From); ok {
			who = "The " + strings.ToLower(s.Level)
		}
		rows = append(rows, questRow{
			title:  fmt.Sprintf("%s asks for %s", who, o.Want),
			detail: pays(o.Pays, o.Points) + "  ·  " + left(o.Due),
			at:     o.From, order: true,
		})
	}
	for _, q := range g.Quests() {
		have, want := q.Progress(b)
		var title string
		switch {
		case q.Kind == core.QuestStand:
			title = fmt.Sprintf("Grow this %s to %d tiles (%d/%d)", landName(q.Land), want, have, want)
		case q.Centres == 1:
			title = "Grow this village into a town"
		case q.Centres > 1:
			title = fmt.Sprintf("Give this town a %s town centre (%d/%d)", ordinal(q.Centres), have, want)
		default:
			title = fmt.Sprintf("Grow this hamlet into a village (%d/%d)", have, want)
		}
		rows = append(rows, questRow{title: title, detail: pays(q.Pays, q.Points) + "  ·  " + left(q.Due), at: q.At, quest: true})
	}
	return rows
}

func ordinal(n int) string {
	switch n {
	case 2:
		return "second"
	case 3:
		return "third"
	}
	return fmt.Sprintf("%dth", n)
}

// questPanel returns the panel's top left and size, in design units, for
// n rows, below the round panel.
func (v *boardView) questPanel(n int) (x, y, w, h float64) {
	return 16, v.roundBottom + questPanelGap, questPanelW, questHeader + questRowH*float64(n) + 6
}

// questRowRect returns row i of the panel, in design units.
func (v *boardView) questRowRect(i, n int) image.Rectangle {
	x, y, w, _ := v.questPanel(n)
	top := y + questHeader + questRowH*float64(i)
	return image.Rect(int(x), int(top), int(x+w), int(top+questRowH))
}

// deliverButton returns the Deliver button in the order's row (row 0).
func (v *boardView) deliverButton(n int) image.Rectangle {
	r := v.questRowRect(0, n)
	const w, h = 86, 30
	return image.Rect(r.Max.X-w-10, r.Min.Y+(questRowH-h)/2-2, r.Max.X-10, r.Min.Y+(questRowH+h)/2-2)
}

// overQuests reports whether the cursor is on the panel.
func (v *boardView) overQuests() bool {
	rows := v.questRows()
	if len(rows) == 0 {
		return false
	}
	x, y, w, h := v.questPanel(len(rows))
	return cursor().In(image.Rect(int(x), int(y), int(x+w), int(y+h)))
}

// updateQuests delivers the order on a click on Deliver, and notes which
// row the cursor is on. It reports whether it used the click.
func (v *boardView) updateQuests() bool {
	rows := v.questRows()
	v.questHover = -1
	for i := range rows {
		if cursor().In(v.questRowRect(i, len(rows))) {
			v.questHover = i
		}
	}
	if len(rows) == 0 || !rows[0].order || !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) ||
		!cursor().In(v.deliverButton(len(rows))) {
		return false
	}
	o, _ := v.game.Order()
	if err := v.game.Deliver(); err != nil {
		v.say(fmt.Sprintf("The order asks for %s, and the store has %s", o.Want, v.game.Store()))
		return true
	}
	v.say(fmt.Sprintf("Order delivered: +%d points  ·  +%s", o.Points, o.Pays))
	v.changed()
	return true
}

// questNews tells what the last card paid for: ranks climbed and a quest
// finished, since there were finishedBefore quests done and climbedBefore
// climbs.
func (v *boardView) questNews(finishedBefore, climbedBefore int) {
	var news []string
	for _, c := range v.game.Climbs()[climbedBefore:] {
		news = append(news, fmt.Sprintf("Now a %s: +%d points  ·  +%s", strings.ToLower(c.Rank.String()), c.Points, c.Pays))
	}
	done := v.game.QuestsFinished()
	if len(done) > finishedBefore {
		q := done[len(done)-1]
		news = append(news, fmt.Sprintf("Quest done: +%d points  ·  +%s", q.Points, q.Pays))
	}
	if len(news) > 0 {
		v.say(strings.Join(news, "   —   "))
	}
}

// withClimbs adds to detail, on a line of its own, the ranks a card would
// pay for.
func withClimbs(detail string, climbs []core.Climb) string {
	for _, c := range climbs {
		detail += fmt.Sprintf("\nMakes it a %s: +%d points  ·  +%s", strings.ToLower(c.Rank.String()), c.Points, c.Pays)
	}
	return detail
}

// drawQuestMarks marks each tile an order or quest is about with a small
// flag, and lights up the land or settlement of the row pointed at.
func (v *boardView) drawQuestMarks(screen *ebiten.Image, l hexLayout, px float64) {
	b := v.game.Board()
	rows := v.questRows()
	if v.questHover >= 0 && v.questHover < len(rows) {
		drawGroup(screen, l, b.Cluster(rows[v.questHover].at), px)
	}
	for i, r := range rows {
		cx, cy := l.center(r.at)
		if !tileOnScreen(cx, cy, l.size) {
			continue
		}
		// The order's flag is red, a quest's green; one tile may have both,
		// side by side.
		clr, dx := color.Color(colorBetter), 0.18
		if r.order {
			clr, dx = colorCantAfford, -0.18
		}
		k := max(0.6*px, l.size*0.4/34) * (1 + 0.2*b2f(i == v.questHover))
		questFlag(screen, cx+dx*l.size, cy-l.size*0.2, k, clr)
	}
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// questFlag draws a pennant on a pole standing at (x, y), k times its
// size, in pixels.
func questFlag(dst *ebiten.Image, x, y, k float64, clr color.Color) {
	p := pen{dst: dst, ox: x, oy: y, u: k, sy: 1}
	p.ellipse(0, 0, 7, 3, tileShade)
	p.line(0, 0, 0, -34, 2.5, colorText)
	p.poly(colorHighlight, 0, -35, 23, -27.5, 0, -20) // a light edge, to stand out
	p.poly(clr, 1.5, -33.5, 20, -27.5, 1.5, -21.5)
	p.circle(0, -35, 2.2, colorText)
}

// drawQuestPanel draws the orders and quests under the round panel.
func (v *boardView) drawQuestPanel(screen *ebiten.Image) {
	rows := v.questRows()
	if len(rows) == 0 {
		return
	}
	x, y, w, h := v.questPanel(len(rows))
	fillRect(screen, x, y, w, h, colorButton)
	strokeRect(screen, x, y, w, h, 2, colorButtonEdge)
	drawCentered(screen, "Orders and quests", v.fonts.small, x+w/2, y+questHeader/2+2, colorText)
	for i, r := range rows {
		rr := v.questRowRect(i, len(rows))
		rx, ry, rw, _ := rectF(rr)
		if i == v.questHover {
			fillRect(screen, rx+4, ry+2, rw-8, questRowH-4, colorButtonHover)
		}
		textW := rw - 24
		if r.order {
			textW -= 96
		}
		drawLeft(screen, clip(r.title, v.fonts.small, textW), v.fonts.small, rx+14, ry+18, colorText)
		drawLeft(screen, clip(r.detail, v.fonts.small, textW), v.fonts.small, rx+14, ry+40, colorTextMuted)
		if r.order {
			v.drawDeliver(screen, v.deliverButton(len(rows)))
		}
	}
}

func (v *boardView) drawDeliver(screen *ebiten.Image, r image.Rectangle) {
	x, y, w, h := rectF(r)
	can := v.game.CanDeliver() == nil
	fill := colorButton
	if can && cursor().In(r) {
		fill = colorButtonHover
	}
	fillRect(screen, x+3, y+4, w, h, tileShade)
	fillRect(screen, x, y, w, h, fill)
	strokeRect(screen, x, y, w, h, 2, colorButtonEdge)
	clr := colorText
	if !can {
		clr = colorButtonEdge
	}
	drawCentered(screen, "Deliver", v.fonts.small, x+w/2, y+h/2, clr)
}

// drawLeft draws s from x, centred on y, in design units.
func drawLeft(dst *ebiten.Image, s string, face fontFace, x, y float64, clr color.Color) {
	drawCentered(dst, s, face, x+measure(s, face)/2, y, clr)
}

// clip shortens s with an ellipsis until it is at most w wide.
func clip(s string, face fontFace, w float64) string {
	if measure(s, face) <= w {
		return s
	}
	r := []rune(s)
	for len(r) > 1 && measure(string(r)+"…", face) > w {
		r = r[:len(r)-1]
	}
	return strings.TrimRight(string(r), " ·") + "…"
}
