package ui

import (
	"fmt"
	"image"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// A forest a croft works can become a charcoal kiln or a sawmill (see
// core/sawmill.go). Clicking one with a forest card opens a small chooser
// beside it: a button for each, with what it costs and makes.

const (
	chooseW   = 250.0
	chooseH   = 96.0
	chooseGap = 12.0
)

// workshopChoice is the open chooser, if any.
type workshopChoice struct {
	open bool
	at   core.Hex
}

// choice is one of the chooser's buttons.
type choice struct {
	name, makes string
	cost        core.Goods
	err         error
}

func (v *boardView) choices() [2]choice {
	h := v.choose.at
	return [2]choice{
		{"Charcoal kiln", "Burns 3 charcoal a round", core.UpgradeCost(core.Forest), v.game.CanPlay(h, core.Forest)},
		{"Sawmill", "Saws 2 planks, sends on 1 wood", core.SawmillCost, v.game.CanBuildSawmill(h)},
	}
}

// offersChoice reports whether clicking the forest at h with a forest card
// opens the chooser: in games with sawmills, on land that could take a
// workshop if the store held enough.
func (v *boardView) offersChoice(h core.Hex, t core.TileType) bool {
	if t != core.Forest || !v.game.IsUpgrade(h, t) {
		return false
	}
	err := v.game.CanBuildSawmill(h)
	return err == nil || err == core.ErrCantAfford
}

// chooseButton returns button i of the chooser, in design units: side by
// side above the tile, kept on screen.
func (v *boardView) chooseButton(i int) image.Rectangle {
	l := v.layout()
	cx, cy := l.center(v.choose.at)
	x, y := cx/disp.s, (cy-l.size*1.1)/disp.s
	total := 2*chooseW + chooseGap
	left := min(max(x-total/2, 16), disp.w-16-total)
	top := min(max(y-chooseH, 16), disp.h-16-chooseH)
	x0 := left + float64(i)*(chooseW+chooseGap)
	return image.Rect(int(x0), int(top), int(x0+chooseW), int(top+chooseH))
}

// updateChoice handles the open chooser: a click on a button builds that
// workshop, anywhere else (or Escape, or a right click) closes it. It
// reports whether the chooser had the input.
func (v *boardView) updateChoice() bool {
	if !v.choose.open {
		return false
	}
	v.updateCamera()
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		v.choose.open = false
		return true
	}
	if !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return true
	}
	v.choose.open = false
	for i, c := range v.choices() {
		if !cursor().In(v.chooseButton(i)) {
			continue
		}
		if c.err != nil {
			why := v.whyNot(v.choose.at, core.Forest, c.err)
			if c.err == core.ErrCantAfford {
				why = fmt.Sprintf("A %s costs %s, and the store has %s", lower(c.name), c.cost, v.game.Store())
			}
			v.say(why)
			v.choose.open = true
			return true
		}
		finished, climbed := len(v.game.QuestsFinished()), len(v.game.Climbs())
		var err error
		if i == 0 {
			err = v.game.Place(v.choose.at, core.Forest)
		} else {
			err = v.game.BuildSawmill(v.choose.at)
		}
		if err != nil {
			v.say(v.whyNot(v.choose.at, core.Forest, err))
			return true
		}
		v.hand.played()
		v.changed()
		v.questNews(finished, climbed)
		v.hoverKind = hoverTile
	}
	return true
}

// drawChoice draws the open chooser.
func (v *boardView) drawChoice(screen *ebiten.Image) {
	if !v.choose.open {
		return
	}
	store := v.game.Store()
	for i, c := range v.choices() {
		r := v.chooseButton(i)
		x, y, w, h := rectF(r)
		fill := colorButton
		if c.err == nil && cursor().In(r) {
			fill = colorButtonHover
		}
		fillRect(screen, x+3, y+4, w, h, tileShade)
		fillRect(screen, x, y, w, h, fill)
		strokeRect(screen, x, y, w, h, 2, colorButtonEdge)
		clr := colorText
		if c.err != nil {
			clr = colorButtonEdge
		}
		drawCentered(screen, c.name, v.fonts.button, x+w/2, y+22, clr)
		drawCentered(screen, c.makes, v.fonts.small, x+w/2, y+50, colorTextMuted)
		costClr := colorText
		if !store.Covers(c.cost) {
			costClr = colorCantAfford
		}
		drawCostChips(screen, v.fonts.small, c.cost, x+w/2, y+76, costClr)
	}
}

// sawmillNote is the hover label's hint that a forest card offers a choice.
func sawmillNote() string {
	return fmt.Sprintf("Click to choose a charcoal kiln (%s) or a sawmill (%s)", core.UpgradeCost(core.Forest), core.SawmillCost)
}

func lower(s string) string { return strings.ToLower(s) }

// upgradeNote says what an upgrade of the iron chain does, after its cost.
func upgradeNote(g *core.Game, h core.Hex, t core.TileType) string {
	switch g.UpgradeNameAt(h, t) {
	case "Mine":
		return "  ·  digs 2 ore a round instead of stone"
	case "Ironworks":
		return fmt.Sprintf("  ·  smelts up to %d ore a round with as much charcoal into iron", core.SmeltPerIronworks)
	case "Farmstead", "Forestry":
		return fmt.Sprintf("  ·  works up to %d more tiles instead of %d", core.GrownHelpers, core.HelpersPerHomestead)
	}
	return ""
}
