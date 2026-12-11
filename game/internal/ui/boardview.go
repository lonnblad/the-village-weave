package ui

import (
	"cmp"
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

const (
	hexSize   = 100  // circumradius of a tile's top face at zoom 1, in pixels
	minZoom   = 0.15 // below mapBelow the board is drawn as a map
	maxZoom   = 1.6
	panSpeed  = 10 // pixels per frame for keyboard panning
	startZoom = 0.85
)

type hoverKind int

const (
	hoverNone      hoverKind = iota
	hoverTile                // over a placed tile
	hoverOpen                // over a free spot where a tile may go
	hoverUpgrade             // over a tile of the chosen card's kind, to upgrade it
	hoverBuildOver           // over land, with a city card, to build over it
)

// boardView shows the board on a lake, with the hand of cards below.
//
// Choose a card (click it or press its number), then click a free spot
// next to the land to place it. Hovering a free spot with a card chosen
// previews the result, including how neighboring tiles join up. Drag with
// the right or middle mouse button (or use WASD / arrow keys) to move
// around, and scroll to zoom. Esc puts the card back, or opens the game
// menu (also the Menu button), where the game can be ended.
//
// The round panel in the top-left corner shows the round, the score and
// the store. End the round with the button in the bottom-right corner (or
// Enter): the land yields, fed settlements score, and the hand is filled
// up again. Hovering a tile tells what a settlement needs and gets, or
// what a piece of land yields and to whom.
type boardView struct {
	// questHover is the row of the orders and quests panel the cursor is
	// on, or -1; roundBottom is where the round panel ends, for the panel
	// under it.
	questHover  int
	roundBottom float64
	fonts       *fonts
	game        *core.Game
	tiles       *tileRenderer
	lake        *lake
	hand        *handView
	pause       pauseMenu
	reignLines  []string // the summary of the reign, once it is over
	// replay plays a saved game back, while it lasts (see replay.go).
	replay *replay

	zoom, panX, panY float64
	rot              int // how far the board is turned (see turn.go)
	dragging         bool
	dragX, dragY     int
	// dragFar is how far the mouse has moved since the drag button went
	// down: a right press that barely moves is a click, which puts the
	// selected card back.
	dragFar int
	// autosaved is how many moves the game had when it was last
	// autosaved (see autosave).
	autosaved int

	open      []core.Hex   // free spots, refreshed after each placement
	econ      core.Economy // the round as the board stands, likewise
	toast     string       // a passing message: a round's outcome, or why a card can't go somewhere
	toastLeft int          // frames left to show it
	hovered   core.Hex
	hoverKind hoverKind

	// The board with the selected card placed at the hovered free spot.
	preview    *core.Board
	previewSet bool // preview, previewAt and previewFor are up to date
	// choose is the kiln-or-sawmill chooser, when open.
	choose workshopChoice
	// previewClimbs are the ranks the previewed card would pay for.
	previewClimbs []core.Climb
	// previewMove is what would become of the croft a city is built over.
	previewMove core.Moved
	previewAt   core.Hex
	previewFor  core.TileType
	playErr     error // why the selected card can't go at the hovered spot
	// What placing it would lead to, when it can go there.
	previewEcon  *core.Economy
	previewStore core.Goods

	// The tiles the chosen card can upgrade right now, worked out when the
	// choice or the game changes.
	upgradable    []core.Hex
	upgradableFor core.TileType
	upgradableOK  bool
}

func newBoardView(f *fonts, g *core.Game) *boardView {
	return &boardView{questHover: -1,
		fonts: f,
		game:  g,
		tiles: newSteppedTileRenderer(hexSize),
		lake:  &lake{},
		hand:  newHandView(f, g.Hand()),
		zoom:  startZoom,
		open:  g.OpenSpots(),
		econ:  g.Economy(),

		autosaved: len(g.Actions()),
	}
}

// fitBoard zooms and pans so the whole board fits on screen, between the
// round panel and the hand: a loaded game starts with an overview of a
// big board (as a map) and close up on a small one. It never zooms in
// past the starting zoom.
func (v *boardView) fitBoard() {
	unit := hexLayout{size: 1, sy: tileSquash, rot: v.rot}
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, pt := range v.game.Board().Tiles() {
		x, y := unit.center(pt.Hex)
		x0, x1 = math.Min(x0, x-sqrt3/2), math.Max(x1, x+sqrt3/2)
		// The top face, with some room for roofs and trees above it and
		// the tile's side below.
		y0, y1 = math.Min(y0, y-tileSquash-0.6), math.Max(y1, y+tileSquash+tileDepth)
	}
	if math.IsInf(x0, 1) {
		return
	}
	// Where the board may go, in design units.
	left, top := 20.0, 80.0
	right, bottom := disp.w-20, disp.h-cardMargin-cardH*0.6
	v.zoom = math.Max(minZoom, math.Min(startZoom, math.Min(
		(right-left)/((x1-x0)*hexSize), (bottom-top)/((y1-y0)*hexSize))))
	size := hexSize * v.scale()
	v.panX = dp((left+right)/2) - (x0+x1)/2*size - float64(disp.pw)/2
	v.panY = dp((top+bottom)/2) - (y0+y1)/2*size - float64(disp.ph)/2 + dp(55)
}

// changed brings the view up to date after the game has moved on.
func (v *boardView) changed() {
	v.open = v.game.OpenSpots()
	v.econ = v.game.Economy()
	v.preview, v.previewEcon, v.previewSet = nil, nil, false
	v.upgradableOK = false
}

// updateUpgradable finds the tiles the chosen card can upgrade.
func (v *boardView) updateUpgradable(t core.TileType, selected bool) {
	if !selected {
		v.upgradable, v.upgradableOK = nil, false
		return
	}
	if v.upgradableOK && v.upgradableFor == t {
		return
	}
	v.upgradable, v.upgradableFor, v.upgradableOK = nil, t, true
	for _, pt := range v.game.Board().Tiles() {
		if pt.Type == t && v.game.CanPlay(pt.Hex, t) == nil {
			v.upgradable = append(v.upgradable, pt.Hex)
		}
	}
}

func (v *boardView) say(s string) { v.toast, v.toastLeft = s, 240 }

// endRoundButton returns the End round button, in design units.
func endRoundButton() image.Rectangle {
	const w, h = 190, 56
	x, y := int(disp.w)-w-20, int(disp.h)-h-cardMargin
	return image.Rect(x, y, x+w, y+h)
}

func (v *boardView) endRound() {
	discards := v.hand.discards()
	before, hadOrder := v.game.Order()
	quests := len(v.game.Quests())
	e := v.game.EndRound(discards...)
	v.hand.setCards(v.game.Hand())
	v.changed()
	msg := roundMessage(v.game.Round()-1, e, len(discards))
	switch after, ok := v.game.Order(); {
	case ok && (!hadOrder || after != before):
		msg += "  ·  a new order"
	case hadOrder && !ok:
		msg += "  ·  the order lapsed"
	}
	if len(v.game.Quests()) > quests {
		msg += "  ·  a new quest"
	}
	v.say(msg)
}

// roundMessage tells how round n went.
func roundMessage(n int, e core.Economy, discarded int) string {
	msg := fmt.Sprintf("Round %d: +%d points", n, e.Points)
	if discarded > 0 {
		msg += "  ·  " + plural(discarded, "card") + " discarded"
	}
	if d := e.Surplus.Sub(e.Drawn); !d.IsZero() {
		msg += "  ·  store " + signedGoods(d)
	}
	hungry := 0
	for _, s := range e.Settlements {
		if !s.Fed {
			hungry++
		}
	}
	if hungry > 0 {
		msg += "  ·  " + plural(hungry, "settlement") + " went hungry"
	}
	return msg
}

// landName names a piece of land.
func landName(t core.TileType) string {
	switch t {
	case core.Grain:
		return "field"
	case core.Forest:
		return "forest"
	}
	return strings.ToLower(t.String())
}

// whyNot explains why a card of type t can't be played at h.
func (v *boardView) whyNot(h core.Hex, t core.TileType, err error) string {
	switch {
	case errors.Is(err, core.ErrCantAfford):
		what := t.String()
		if v.game.IsUpgrade(h, t) {
			what = "A " + strings.ToLower(v.game.UpgradeNameAt(h, t))
		}
		return fmt.Sprintf("%s costs %s, and the store has %s", what, v.game.PlayCost(h, t), v.game.Store())
	case errors.Is(err, core.ErrNotFed):
		nb := h.Neighbors()
		for _, n := range append([]core.Hex{h}, nb[:]...) {
			if s, ok := v.econ.SettlementOf(n); ok && !s.Fed {
				return fmt.Sprintf("The %s must be fed to grow: it lacks %s", strings.ToLower(s.Level), s.Lacks())
			}
		}
	}
	return err.Error()
}

func (v *boardView) layout() hexLayout {
	return hexLayout{
		size:    hexSize * v.scale(),
		sy:      tileSquash,
		originX: float64(disp.pw)/2 + v.panX,
		originY: float64(disp.ph)/2 - dp(55) + v.panY,
		rot:     v.rot,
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
	next, err := v.update()
	v.autosave()
	return next, err
}

// autosave keeps the game in play in the autosave file after every move
// (an undo counts), so Continue can pick it up should the game be closed
// or killed. A game being replayed isn't saved until it is taken over, and
// an ended one is removed.
func (v *boardView) autosave() {
	switch n := len(v.game.Actions()); {
	case v.pause.over:
		if v.autosaved >= 0 {
			dropAutosave(saveDir())
			v.autosaved = -1
		}
	case v.replay == nil && n != v.autosaved:
		if err := autosave(v.game, saveDir()); err != nil {
			v.say("Autosave failed: " + err.Error())
		}
		v.autosaved = n
	}
}

func (v *boardView) update() (sceneID, error) {
	if v.game.ReignOver() && !v.pause.reign && v.replay == nil {
		// The reign has just ended (or a game loaded at its end).
		v.reignLines = reignSummary(v.game)
		if err := recordReign(v.game, saveDir()); err != nil {
			v.say("Keeping the reign's result failed: " + err.Error())
		}
		v.pause.open, v.pause.reign, v.pause.selected = true, true, 0
	}
	if v.pause.open {
		return v.pause.update(v)
	}
	if v.updateChoice() {
		return stay, nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if _, ok := v.hand.selectedType(); ok {
			v.hand.deselect()
		} else {
			v.pause.open, v.pause.selected = true, 0
			return stay, nil
		}
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && cursor().In(menuButton()) {
		v.pause.open, v.pause.selected = true, 0
		return stay, nil
	}

	if v.toastLeft > 0 {
		v.toastLeft--
	}
	if v.updateTurn() {
		return stay, nil
	}
	if v.replay != nil {
		took := v.updateReplay()
		v.updateCamera()
		v.preview, v.previewEcon, v.previewSet = nil, nil, false
		v.hoverKind = hoverNone
		if !took && !v.dragging {
			v.hovered = v.layout().hexAt(boardCursor())
			if v.boardHas(v.hovered) {
				v.hoverKind = hoverTile
			}
		}
		return stay, nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) ||
		(inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && cursor().In(endRoundButton())) {
		v.endRound()
		return stay, nil
	}
	if v.updateUndo() || v.updateDiscardAll() {
		return stay, nil
	}
	if v.updateQuests() {
		return stay, nil
	}

	v.hand.Update()
	v.updateCamera()

	v.hoverKind = hoverNone
	if !v.hand.contains(cursor()) && !v.overButtons() && !v.dragging {
		v.hovered = v.layout().hexAt(boardCursor())
		switch {
		case v.boardHas(v.hovered):
			v.hoverKind = hoverTile
		case v.game.CanPlace(v.hovered):
			v.hoverKind = hoverOpen
		}
	}

	t, selected := v.hand.selectedType()
	v.updateUpgradable(t, selected)
	if at, ok := v.game.Board().At(v.hovered); v.hoverKind == hoverTile && selected && ok {
		switch {
		case v.game.IsBuildOver(v.hovered, t):
			v.hoverKind = hoverBuildOver
		case at == t && v.game.UpgradeNameAt(v.hovered, t) != "":
			v.hoverKind = hoverUpgrade
		}
	}
	if (v.hoverKind == hoverOpen || v.hoverKind == hoverUpgrade || v.hoverKind == hoverBuildOver) && selected {
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && v.hoverKind == hoverUpgrade && v.offersChoice(v.hovered, t) {
			v.choose = workshopChoice{open: true, at: v.hovered}
			return stay, nil
		}
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			finished, climbed := len(v.game.QuestsFinished()), len(v.game.Climbs())
			if err := v.game.Place(v.hovered, t); err != nil {
				v.say(v.whyNot(v.hovered, t, err))
			} else {
				v.hand.played()
				v.changed()
				v.questNews(finished, climbed)
				v.hoverKind = hoverTile
				return stay, nil
			}
		}
		if v.previewAt != v.hovered || v.previewFor != t || !v.previewSet {
			v.previewAt, v.previewFor, v.previewSet = v.hovered, t, true
			v.playErr = v.game.CanPlay(v.hovered, t)
			v.previewClimbs, v.previewMove = nil, core.Moved{}
			if v.hoverKind == hoverBuildOver {
				v.previewMove = v.game.BuildOverMoves(v.hovered)
			}
			if v.playErr == nil {
				v.previewClimbs = v.game.ClimbsIf(v.hovered, t)
			}
			v.preview, v.previewEcon = nil, nil
			// Show the change only if the card can make it: it may just
			// lack the goods, or a settlement may need feeding first, but
			// a city never stands on a mountain.
			if v.playErr == nil || errors.Is(v.playErr, core.ErrCantAfford) || errors.Is(v.playErr, core.ErrNotFed) {
				v.preview = v.game.PreviewBoard(v.hovered, t)
			}
			if v.playErr == nil {
				e, store := v.game.Preview(v.hovered, t)
				v.previewEcon, v.previewStore = &e, store
			}
		}
	} else {
		v.preview, v.previewEcon, v.previewSet = nil, nil, false
	}
	return stay, nil
}

// tileOnScreen reports whether a tile of radius r (in pixels) with its top
// face's centre at (cx, cy) shows on screen: its image reaches a radius to
// the sides, its headroom (trees, roofs, peaks) above and its sides and
// shadow below.
func tileOnScreen(cx, cy, r float64) bool {
	return cx+1.2*r >= 0 && cx-1.2*r <= float64(disp.pw) &&
		cy+1.3*r >= 0 && cy-(tileHeadroom+0.8)*r <= float64(disp.ph)
}

// tileNearScreen reports whether a tile centred at (cx, cy) is within a
// screen's width or height of the screen.
func tileNearScreen(cx, cy float64) bool {
	w, h := float64(disp.pw), float64(disp.ph)
	return cx > -w && cx < 2*w && cy > -h && cy < 2*h
}

func (v *boardView) boardHas(h core.Hex) bool {
	_, ok := v.game.Board().At(h)
	return ok
}

// clickSlop is how far (in design units) the mouse may move during a
// right click before it counts as a drag.
const clickSlop = 6

// updateCamera handles panning (drag or keys) and zooming (scroll wheel,
// keeping the point under the cursor in place).
func (v *boardView) updateCamera() {
	x, y := ebiten.CursorPosition()
	dragButton := ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight) || ebiten.IsMouseButtonPressed(ebiten.MouseButtonMiddle)
	switch {
	case dragButton && v.dragging:
		v.panX += float64(x - v.dragX)
		v.panY += float64(y - v.dragY)
		v.dragFar += abs(x-v.dragX) + abs(y-v.dragY)
		v.dragX, v.dragY = x, y
	case dragButton:
		v.dragging, v.dragX, v.dragY, v.dragFar = true, x, y, 0
	default:
		v.dragging = false
	}
	if inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonRight) && v.dragFar < int(dp(clickSlop)) {
		v.hand.deselect()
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
	v.lake.draw(screen, v.panX, v.panY)
	l := v.layout()
	px := disp.s // line widths scale with the display
	skip := core.Hex{Q: math.MaxInt32}
	if v.preview != nil {
		skip = v.previewAt
	}
	drawBoats(screen, l, v.open, skip, v.game.Board(), float64(v.lake.frame)/60)

	// Free spots, shown while a card is chosen, and the middle of an empty
	// board, so it is clear where to start.
	if _, ok := v.hand.selectedType(); ok || v.game.Board().Len() == 0 {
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
	// Only the tiles on screen: off it, they cost drawing and rendering.
	type shown struct {
		pt     core.PlacedTile
		cx, cy float64
		links  tileLinks
	}
	var visible []shown
	var near []core.PlacedTile // off screen, but within a screen of it
	for _, pt := range tiles {
		cx, cy := l.center(pt.Hex)
		switch {
		case tileOnScreen(cx, cy, l.size):
			visible = append(visible, shown{pt, cx, cy, linksFor(board, facts, pt.Hex).rotated(v.rot)})
		case tileNearScreen(cx, cy):
			near = append(near, pt)
		}
	}
	// Back to front as they stand on screen, which the board's own order
	// is only while it isn't turned.
	slices.SortStableFunc(visible, func(a, b shown) int { return cmp.Or(cmp.Compare(a.cy, b.cy), cmp.Compare(a.cx, b.cx)) })
	// Harbour wharves and ships go in among the props, in order of depth.
	sights := harbourSights(l, board, float64(v.lake.frame)/60)
	for _, layer := range []tileLayer{layerBase, layerProps} {
		for _, s := range visible {
			for layer == layerProps && len(sights) > 0 && sights[0].y <= s.cy {
				sights[0].draw(screen)
				sights = sights[1:]
			}
			alpha := 1.0
			if v.preview != nil && s.pt.Hex == v.previewAt && v.hoverKind == hoverOpen {
				alpha = 0.85
			}
			v.tiles.draw(screen, layer, s.pt.Type, s.pt.Hex, s.links, s.cx, s.cy, v.scale(), alpha)
		}
	}
	for _, s := range sights {
		s.draw(screen)
	}

	// With time to spare, render the tiles just off screen, nearest
	// first, so panning to them finds them ready.
	if v.tiles.canRender(v.tiles.lodFor(v.scale()), false) {
		mx, my := float64(disp.pw)/2, float64(disp.ph)/2
		dist := func(h core.Hex) float64 {
			x, y := l.center(h)
			return math.Hypot(x-mx, y-my)
		}
		slices.SortFunc(near, func(a, b core.PlacedTile) int { return cmp.Compare(dist(a.Hex), dist(b.Hex)) })
		for _, pt := range near {
			if !v.tiles.prefetch(pt.Type, pt.Hex, linksFor(board, facts, pt.Hex).rotated(v.rot), v.scale()) {
				break
			}
		}
	}

	v.drawQuestMarks(screen, l, px)

	// Tiles the chosen card can upgrade.
	for _, h := range v.upgradable {
		cx, cy := l.center(h)
		strokePath(screen, hexTopPath(cx, cy, l.size*0.9, tileSquash), float32(3*px), colorUpgradeEdge)
	}

	label, detail := "", ""
	switch v.hoverKind {
	case hoverTile:
		// The whole group of joined tiles lights up, and the label tells
		// what it amounts to.
		// Land is outlined by homestead: each with the tiles it works.
		b := v.game.Board()
		group := b.Cluster(v.hovered)
		if at, _ := b.At(v.hovered); at == core.City {
			drawGroup(screen, l, group, px)
		} else {
			tintGroup(screen, l, group)
			outlineHomesteads(screen, l, b, v.hovered, px)
		}
		label, detail = v.groupLabel(b, v.hovered, group)
	case hoverOpen:
		cx, cy := l.center(v.hovered)
		if t, ok := v.hand.selectedType(); ok {
			// How the land would be split between the homesteads; a spot
			// that joins one is marked by its outline alone.
			if !(t != core.City && v.preview != nil && outlineHomesteads(screen, l, v.preview, v.hovered, px)) {
				strokePath(screen, hexTopPath(cx, cy, l.size-2*px, tileSquash), float32(4*px), colorHighlight)
			}
			label = "Place " + t.String()
			if t == core.City && v.game.FoundsSettlement(v.hovered) {
				label = "Found a new hamlet"
			}
			if v.game.NeedsCanal(v.hovered) {
				label += ", with a canal to keep the harbour open"
			}
			if c := v.game.PlayCost(v.hovered, t); !c.IsZero() {
				detail = "Costs " + c.String()
			}
			detail = withClimbs(detail, v.previewClimbs)
			if v.playErr != nil {
				label, detail = "Can't place "+t.String()+" here", v.whyNot(v.hovered, t, v.playErr)
			}
		} else {
			strokePath(screen, hexTopPath(cx, cy, l.size*0.92, tileSquash), float32(2*px), colorSpotEdge)
			label = "Choose a card to place here"
		}
	case hoverUpgrade:
		cx, cy := l.center(v.hovered)
		t, _ := v.hand.selectedType()
		b := v.game.Board()
		if v.preview != nil {
			b = v.preview
		}
		if !(t != core.City && outlineHomesteads(screen, l, b, v.hovered, px)) {
			strokePath(screen, hexTopPath(cx, cy, l.size-2*px, tileSquash), float32(4*px), colorHighlight)
		}
		name := strings.ToLower(v.game.UpgradeNameAt(v.hovered, t))
		label, detail = "Upgrade to "+name, withClimbs("Costs "+v.game.UpgradeCostAt(v.hovered, t).String()+upgradeNote(v.game, v.hovered, t), v.previewClimbs)
		switch {
		case v.offersChoice(v.hovered, t):
			label, detail = "Build a workshop", sawmillNote()
		case v.playErr != nil:
			label, detail = "Can't upgrade to "+name+" here", v.whyNot(v.hovered, t, v.playErr)
		}
	case hoverBuildOver:
		cx, cy := l.center(v.hovered)
		strokePath(screen, hexTopPath(cx, cy, l.size-2*px, tileSquash), float32(4*px), colorHighlight)
		at, _ := v.game.Board().At(v.hovered)
		land := landName(at)
		label, detail = "Build the town over this "+land, "Costs "+core.Cost(core.City).String()
		if home, ok := workAt(v.game.Board(), v.hovered); ok {
			detail += "  ·  " + movedNote(home.Trade, v.hovered, v.previewMove)
		}
		detail = withClimbs(detail, v.previewClimbs)
		if v.playErr != nil {
			label, detail = "Can't build over this "+land, v.whyNot(v.hovered, core.City, v.playErr)
		}
	}

	help := "Pick a card (1–5), then where to play it  ·  Enter: end round  ·  Ctrl+Z: undo  ·  Right-drag, WASD, scroll, Q/E: view"
	if v.replay != nil {
		help = "Replay  ·  Space: pause  ·  +/−: speed  ·  Enter: take over  ·  Right-drag, WASD, scroll, Q/E: view"
	}
	drawCentered(screen, help, v.fonts.small, float64(turnButton(0).Min.X-10)/2, 22, colorText) // left of the buttons
	if label != "" {
		v.drawLabel(screen, label, detail, disp.w/2, 70)
	}
	if v.toastLeft > 0 {
		v.drawLabel(screen, v.toast, "", disp.w/2, disp.h-cardMargin-cardH-cardRaise-44)
	}
	v.drawRoundPanel(screen)
	v.drawQuestPanel(screen)
	v.drawChoice(screen)
	if v.replay != nil {
		v.drawReplay(screen)
	} else {
		v.drawEndRound(screen)
		v.drawUndo(screen)
		v.drawDiscardAll(screen)
	}
	v.drawTurnButtons(screen)
	v.hand.Draw(screen, v.game.Store())
	drawMenuButton(screen, v.fonts)
	if v.pause.open {
		v.pause.draw(screen, v)
	}
}

// drawRoundPanel shows the round, the score, and the store with what the
// round adds to it or lacks. While a card is about to be placed it shows
// how that would leave things, with what changes tinted green or red.
func (v *boardView) drawRoundPanel(screen *ebiten.Image) {
	store, econ := v.game.Store(), v.econ
	if v.previewEcon != nil {
		store, econ = v.previewStore, *v.previewEcon
	}
	tint := func(now, then int, normal color.Color) color.Color {
		switch {
		case then > now:
			return colorBetter
		case then < now:
			return colorCantAfford
		}
		return normal
	}
	type row struct {
		s   string
		clr color.Color
	}
	var rows []row
	for _, r := range core.Resources() {
		if r <= core.ResStone || store[r] > 0 || econ.Balance[r] != 0 || v.game.Store()[r] > 0 {
			// What the store holds, and what the round adds or lacks.
			// Tinted by how it leaves the store after the round.
			clr := tint(v.game.Store()[r]+v.econ.Balance[r], store[r]+econ.Balance[r], colorTextMuted)
			rows = append(rows, row{fmt.Sprintf("%s  %d (%+d)", r, store[r], econ.Balance[r]), clr})
		}
	}
	score := fmt.Sprintf("Score %d  ·  %+d a round", v.game.Score(), econ.Points)
	const x, y = 16.0, 46.0
	w := 200.0 // wider when the score's line needs it
	for _, s := range append([]string{score}, func() (out []string) {
		for _, r := range rows {
			out = append(out, r.s)
		}
		return out
	}()...) {
		w = max(w, measure(s, v.fonts.small)+28)
	}
	h := 86 + 26*float64(len(rows))
	v.roundBottom = y + h
	fillRect(screen, x, y, w, h, colorButton)
	strokeRect(screen, x, y, w, h, 2, colorButtonEdge)
	drawCentered(screen, roundTitle(v.game), v.fonts.button, x+w/2, y+24, colorText)
	drawCentered(screen, score, v.fonts.small, x+w/2, y+54,
		tint(v.econ.Points, econ.Points, colorText))
	for i, r := range rows {
		drawCentered(screen, r.s, v.fonts.small, x+w/2, y+86+26*float64(i), r.clr)
	}
}

func (v *boardView) drawEndRound(screen *ebiten.Image) {
	r := endRoundButton()
	x, y, w, h := rectF(r)
	fill := colorButton
	if cursor().In(r) {
		fill = colorButtonHover
	}
	fillRect(screen, x+4, y+6, w, h, tileShade)
	fillRect(screen, x, y, w, h, fill)
	strokeRect(screen, x, y, w, h, 2, colorButtonEdge)
	drawCentered(screen, "End round", v.fonts.button, x+w/2, y+h/2, colorText)
}

// drawGroup tints a group of tiles and outlines it as one shape.
func drawGroup(dst *ebiten.Image, l hexLayout, group []core.Hex, px float64) {
	tintGroup(dst, l, group)
	outlineGroup(dst, l, group, px)
}

func tintGroup(dst *ebiten.Image, l hexLayout, group []core.Hex) {
	for _, h := range group {
		cx, cy := l.center(h)
		fillPath(dst, hexTopPath(cx, cy, l.size, tileSquash), colorGroupFill)
	}
}

// outlineGroup draws a white line round a group of tiles.
func outlineGroup(dst *ebiten.Image, l hexLayout, group []core.Hex, px float64) {
	in := make(map[core.Hex]bool, len(group))
	for _, h := range group {
		in[h] = true
	}
	flat := pen{dst: dst, u: 1, sy: 1}
	for _, h := range group {
		cx, cy := l.center(h)
		for d, n := range h.Neighbors() {
			if in[n] {
				continue
			}
			a, b := edgeCorners((d + l.rot) % 6) // as it shows, turned
			ax, ay := corner(cx, cy, l.size, tileSquash, a)
			bx, by := corner(cx, cy, l.size, tileSquash, b)
			flat.line(ax, ay, bx, by, 4*px, colorHighlight)
			flat.circle(ax, ay, 2*px, colorHighlight)
		}
	}
}

// outlineHomesteads draws a white line round each homestead in the
// cluster of land at h on board b, with the tiles it works: how the land
// is split between the crofts and quarries working it. It reports whether
// h itself is in one of those outlines.
func outlineHomesteads(dst *ebiten.Image, l hexLayout, b *core.Board, h core.Hex, px float64) bool {
	worked := b.WorkedBy()
	by := map[core.Hex][]core.Hex{}
	var homes []core.Hex
	for _, c := range b.Cluster(h) {
		home, ok := worked[c]
		if !ok {
			continue
		}
		if by[home] == nil {
			homes = append(homes, home)
		}
		by[home] = append(by[home], c)
	}
	for _, home := range homes {
		outlineGroup(dst, l, by[home], px)
	}
	_, ok := worked[h]
	return ok
}

// groupLabel describes the group of tiles that the tile at h belongs to:
// for a settlement how far it has grown and how it is fed, otherwise its
// size, the homestead on the tile, if any, and what the whole group yields
// and to whom.
func (v *boardView) groupLabel(b *core.Board, h core.Hex, group []core.Hex) (label, detail string) {
	if s, ok := v.econ.SettlementOf(h); ok {
		label = fmt.Sprintf("%s  ·  %s", s.Level, plural(s.Settlement.Tiles, "city tile"))
		if s.Centres > 0 {
			label += "  ·  " + plural(s.Centres, "town centre")
		}
		var needs []string
		for _, r := range core.Resources() {
			if s.Need[r] > 0 {
				needs = append(needs, fmt.Sprintf("%s %d/%d", r, s.Got[r], s.Need[r]))
			}
		}
		detail = "Needs " + strings.Join(needs, " · ")
		switch {
		case s.Fed && !s.FromStore.IsZero():
			detail += fmt.Sprintf("  —  fed from the store (%s), scores %d a round", s.FromStore, s.Points)
		case s.Fed:
			detail += fmt.Sprintf("  —  fed, scores %d a round", s.Points)
		default:
			detail += "  —  hungry: lacks " + s.Lacks().String()
		}
		if w := b.RankRampart(s.Rank); w != core.NoRampart {
			label += "  ·  " + w.String()
		}
		label += "  ·  " + plural(s.TilePoints, "point") + " a tile"
		if next, ok := s.Rank.Next(); ok {
			detail += "\nNext: " + strings.ToLower(next.String()) + ", with " + next.Reach()
			if needs := b.RankNeeds(next); len(needs) > 0 {
				var names []string
				for _, r := range needs {
					names = append(names, r.String())
				}
				detail += ", which also needs " + strings.Join(names, " and ")
			}
			if w := b.RankRampart(next); w != b.RankRampart(s.Rank) {
				detail += fmt.Sprintf(", and a %s kept up with %s", w, w.Upkeep())
			}
		}
		return label, detail
	}
	t, _ := b.At(h)
	label = fmt.Sprintf("%s  ·  %s", t, plural(len(group), "tile"))
	if home, ok := workAt(b, h); ok {
		label += "  ·  " + home.Trade.String()
	}
	var y core.Goods
	var serves []int
	worked := 0
	for _, g := range group {
		if !v.econ.Yield[g].IsZero() {
			worked++
		}
		y = y.Add(v.econ.Yield[g])
		for _, i := range v.econ.Serves[g] {
			if !slices.Contains(serves, i) {
				serves = append(serves, i)
			}
		}
	}
	switch {
	case worked == 0:
		detail = "Yields nothing: no homestead works it yet"
	case len(serves) == 0:
		detail = "Yields " + y.String() + ", straight to the store"
	case len(serves) == 1:
		detail = fmt.Sprintf("Yields %s to the %s", y, strings.ToLower(v.econ.Settlements[serves[0]].Level))
	default:
		detail = fmt.Sprintf("Yields %s, to %d settlements", y, len(serves))
	}
	if worked > 0 && worked < len(group) {
		detail += fmt.Sprintf("  ·  %d of %d tiles worked", worked, len(group))
	}
	return label, detail
}

func plural(n int, what string) string {
	if n == 1 {
		return "1 " + what
	}
	return fmt.Sprintf("%d %ss", n, what)
}

// drawLabel draws text on a small parchment plate, with a line of detail
// under it if there is one, in design units.
func (v *boardView) drawLabel(dst *ebiten.Image, s, detail string, x, y float64) {
	var lines []string
	if detail != "" {
		lines = strings.Split(detail, "\n")
	}
	w := measure(s, v.fonts.button)
	for _, line := range lines {
		w = max(w, measure(line, v.fonts.small))
	}
	w += 40
	h := 44.0
	if len(lines) > 0 {
		h = 44 + 28 + 24*float64(len(lines)-1)
	}
	fillRect(dst, x-w/2, y-22, w, h, colorButton)
	strokeRect(dst, x-w/2, y-22, w, h, 2, colorButtonEdge)
	drawCentered(dst, s, v.fonts.button, x, y, colorText)
	for i, line := range lines {
		drawCentered(dst, line, v.fonts.small, x, y+30+24*float64(i), colorTextMuted)
	}
}

// signedGoods writes a change in goods, like "+2 wood · -1 grain".
func signedGoods(g core.Goods) string {
	var parts []string
	for _, r := range core.Resources() {
		if g[r] != 0 {
			parts = append(parts, fmt.Sprintf("%+d %s", g[r], r))
		}
	}
	return strings.Join(parts, " · ")
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// movedNote says what becomes of the homestead of the given trade at h when
// a city is built over it (see core.Moved).
func movedNote(trade core.Trade, h core.Hex, m core.Moved) string {
	name := strings.ToLower(trade.String())
	switch {
	case m.Lost != core.NoTrade && m.LostAt == h:
		return "the " + name + " here is given up, paying back " + m.Refund.String()
	case m.Lost != core.NoTrade:
		return "the " + name + " moves onto the " + strings.ToLower(m.Lost.String()) + ", taken down and paying back " + m.Refund.String()
	case m.Shop != core.NoTrade:
		return "the " + name + " moves beside the town, and its " + strings.ToLower(m.Shop.String()) + " moves to make room"
	case m.Moved:
		return "the " + name + " moves beside the town"
	}
	return "the " + name + " here goes"
}

// roundTitle heads the round panel: the round, and in a reign how many
// there are.
func roundTitle(g *core.Game) string {
	switch {
	case g.ReignOver():
		return "The reign is over"
	case g.Reign() > 0 && !g.CarriedOn():
		return fmt.Sprintf("Round %d of %d", g.Round(), g.Reign())
	}
	return fmt.Sprintf("Round %d", g.Round())
}
