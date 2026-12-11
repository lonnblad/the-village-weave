// Package core holds the game rules and state. It must not import Ebitengine
// or any other rendering, I/O or networking package.
package core

import (
	"errors"
	"math/rand/v2"
	"slices"
)

// Errors returned by Game.Place.
var (
	ErrOccupied     = errors.New("there is already a tile there")
	ErrNotAdjacent  = errors.New("a tile must touch the existing land")
	ErrNotCentre    = errors.New("the first tile goes in the middle")
	ErrNotInHand    = errors.New("that tile is not in the hand")
	ErrCantAfford   = errors.New("the store doesn't hold enough to pay for it")
	ErrNotFed       = errors.New("a settlement only grows when its needs are met")
	ErrUpgraded     = errors.New("that tile is already upgraded")
	ErrNoUpgrade    = errors.New("a mountain has no upgrade")
	ErrNotWorked    = errors.New("only land a croft works can be upgraded")
	ErrIsHomestead  = errors.New("upgrade the land the croft works, not the croft itself")
	ErrCantUndo     = errors.New("only a card played this round can be undone")
	ErrNotRinged    = errors.New("a town centre needs city tiles on all six sides, or on four with open sea in the gaps")
	ErrHarbour      = errors.New("only a city can be built in a harbour")
	ErrShutsHarbour = errors.New("a mountain here would shut a harbour off from the sea, and no canal can be cut through rock")
	ErrNotBeside    = errors.New("a city can only build over land next to a settlement")
	ErrMountain     = errors.New("a city can't be built over a mountain")
)

// HandSize is how many cards the hand is filled up to at the end of a
// round.
const HandSize = 5

// startingHand is the first hand of every game.
var startingHand = []TileType{Grain, Grain, Forest, Forest, City}

// startingStore is what the player starts with.
var startingStore = Goods{ResGrain: 2, ResWood: 2, ResStone: 1} // one city

// deck says how often each card is drawn. The deck never runs out.
var deck = []struct {
	t      TileType
	weight int
}{{Forest, 30}, {Grain, 30}, {Mountain, 15}, {City, 25}}

// Cost returns what playing a card of type t costs. Land is always free, so
// the player can never get stuck.
func Cost(t TileType) Goods {
	if t == City {
		return Goods{ResGrain: 2, ResWood: 2, ResStone: 1}
	}
	return Goods{}
}

// HamletCost is what a city card costs when it founds a new settlement,
// away from any other: no stone, so a town short of stone can always found
// a hamlet by some mountains to quarry them.
var HamletCost = Goods{ResGrain: 2, ResWood: 2}

// FoundsSettlement reports whether a city placed at the free spot h would
// start a new settlement: no city tile touches it.
func (g *Game) FoundsSettlement(h Hex) bool {
	if _, ok := g.board.At(h); ok {
		return false
	}
	for _, n := range h.Neighbors() {
		if t, ok := g.board.At(n); ok && t == City {
			return false
		}
	}
	return true
}

// UpgradeName names what a card of type t upgrades its own kind of tile
// to, or "" if it can't.
func UpgradeName(t TileType) string {
	switch t {
	case Grain:
		return "Windmill"
	case Forest:
		return "Charcoal kiln"
	case City:
		return "Town centre"
	}
	return ""
}

// UpgradeCost returns what upgrading a tile of type t costs.
func UpgradeCost(t TileType) Goods {
	switch t {
	case Grain:
		return Goods{ResWood: 2, ResStone: 1}
	case Forest:
		return Goods{ResStone: 2}
	case City:
		return Goods{ResStone: 3, ResFlour: 2}
	}
	return Goods{}
}

// IsUpgrade reports whether playing a card of type t at h would upgrade
// the tile there (see CanPlay).
func (g *Game) IsUpgrade(h Hex, t TileType) bool {
	_, ok := g.board.At(h)
	return ok && !g.IsBuildOver(h, t)
}

// IsBuildOver reports whether playing a card of type t at h would build a
// city over the land there (see CanPlay).
func (g *Game) IsBuildOver(h Hex, t TileType) bool {
	at, ok := g.board.At(h)
	return ok && t == City && at != City
}

// PlayCost returns what playing a card of type t at h costs: an upgrade's
// cost on a tile of its kind, a hamlet's for a city starting a new
// settlement, otherwise the card's; and a canal's on top where a new tile
// would shut a harbour off from the sea (see harbour.go).
func (g *Game) PlayCost(h Hex, t TileType) Goods {
	var cost Goods
	switch {
	case g.IsUpgrade(h, t):
		return g.UpgradeCostAt(h, t)
	case t == City && g.FoundsSettlement(h):
		cost = HamletCost
	default:
		cost = Cost(t)
	}
	if g.board.NeedsCanal(h) {
		cost = cost.Add(CanalCost)
	}
	return cost
}

// NeedsCanal reports whether a new tile at h needs a canal (see
// CanalCost).
func (g *Game) NeedsCanal(h Hex) bool { return g.board.NeedsCanal(h) }

// Game is the pure game state.
type Game struct {
	board *Board
	hand  []TileType
	store Goods
	score int
	round int
	seed  uint64 // where the card draws start, so the game can be replayed
	rng   *rand.Rand
	log   []Action // everything played so far, in order
	// qs is the open order and land quests, offered from qrng: random
	// numbers of their own, so the cards drawn don't depend on them.
	qs   questState
	qrng *rand.Rand
	// paid is the highest rank each settlement has been paid a reward
	// for, by its oldest city tile, and climbs the rewards paid so far.
	paid   map[Hex]Rank
	climbs []Climb
	// rules is the version of the rules the game is played by: games saved
	// before a rule changed keep the old one, so they still load.
	rules int
	// reign is how many rounds the game's reign lasts (0: endless),
	// finalScore its score when it ended, and carriedOn whether the player
	// carried on past it (see reign.go).
	reign, finalScore int
	carriedOn         bool
}

// Rule versions (see Game.rules).
const (
	// rulesHomeUpgrades: a windmill or kiln is built on the croft's own
	// tile, replacing the croft.
	rulesHomeUpgrades = 1
	// rulesWorkedUpgrades: it is built on land the croft works, never on
	// the croft itself, which stays.
	rulesWorkedUpgrades = 2
	// rulesQuests: orders and land quests come along (see quests.go).
	rulesQuests = 3
	// rulesStoreOrders: an order's size also takes in what the store holds.
	rulesStoreOrders = 4
	// rulesLadder: a settlement's rank sets its points, and climbing a rank
	// pays a reward (see ladder.go).
	rulesLadder = 5
	// rulesSawmill: a worked forest can become a sawmill, and town centres
	// need planks (see sawmill.go).
	rulesSawmill = 6
	// rulesIron: mines, ironworks, smithies and tools (see iron.go).
	rulesIron = 7
	// rulesWalls: towns keep up palisades and stone walls (see walls.go),
	// and a smithy forges a tool per town centre (see Board.Forge).
	rulesWalls = 8
	// rulesMineLand: a mine digs stone too, and works a second mountain
	// (see iron.go).
	rulesMineLand = 9
	// rulesMovingCrofts: a croft built over by a city moves onto its land
	// beside it (see Board.BuildOver).
	rulesMovingCrofts = 10
	currentRules      = rulesMovingCrofts
)

// Action is one move in a game: a card played, or the end of a round.
type Action struct {
	End     bool       // the round was ended, discarding Discard
	Discard []TileType // the cards discarded, when End
	Deliver bool       // the open order was delivered
	Sawmill bool       // the forest card built a sawmill at At
	CarryOn bool       // the game carried on past the end of its reign
	At      Hex        // where the card went, otherwise
	Tile    TileType   // the card played, otherwise
}

// New returns a fresh game on an empty board, drawing cards at random.
func New() *Game { return NewSeeded(rand.Uint64()) }

// NewSeeded returns a fresh game whose cards are drawn from the given seed.
func NewSeeded(seed uint64) *Game {
	return &Game{
		board: NewBoard(),
		hand:  slices.Clone(startingHand),
		store: startingStore,
		round: 1,
		seed:  seed,
		rng:   rand.New(rand.NewPCG(seed, 0x9e3779b97f4a7c15)),
		qs:    questState{nextOrder: firstOrder, nextQuest: firstQuest},
		qrng:  rand.New(rand.NewPCG(seed, 0x51ed270b27a1f3c5)),
		rules: currentRules,
		paid:  map[Hex]Rank{},
	}
}

// Restart returns the game as it began: same seed, nothing played, so
// doing its Actions one by one replays it.
func (g *Game) Restart() *Game {
	r := NewReign(g.seed, g.reign)
	r.setRules(g.rules)
	return r
}

// setRules sets the rules a game is played by, on a fresh board.
func (g *Game) setRules(rules int) {
	g.rules = rules
	g.board.setRules(rules)
}

// setRules sets the flags for the rules a board is played by.
func (b *Board) setRules(rules int) {
	b.homeUpgrades = rules == rulesHomeUpgrades
	b.oldPoints = rules < rulesLadder
	b.noPlanks = rules < rulesSawmill
	b.noIron = rules < rulesIron
	b.noWalls = rules < rulesWalls
	b.noMineLand = rules < rulesMineLand
	b.noMovingCrofts = rules < rulesMovingCrofts
}

// CanUndo reports whether there is a move to undo: a card played this
// round. Ending a round can't be undone, as the new cards have been seen,
// nor carrying on past the end of a reign.
func (g *Game) CanUndo() bool {
	n := len(g.log)
	return n > 0 && !g.log[n-1].End && !g.log[n-1].CarryOn
}

// Undo takes back the last card played (see CanUndo), by replaying the
// game up to it.
func (g *Game) Undo() error {
	if !g.CanUndo() {
		return ErrCantUndo
	}
	r := g.Restart()
	for _, a := range g.log[:len(g.log)-1] {
		if _, err := r.Do(a); err != nil {
			return err
		}
	}
	*g = *r
	return nil
}

// Actions returns everything played so far, in order.
func (g *Game) Actions() []Action { return slices.Clone(g.log) }

// Do plays a: a card (see Place), a delivery (see Deliver) or the end of
// the round (see EndRound, whose outcome it returns).
func (g *Game) Do(a Action) (Economy, error) {
	if a.CarryOn {
		return Economy{}, g.CarryOn()
	}
	if g.ReignOver() {
		return Economy{}, ErrReignOver
	}
	if a.End {
		return g.EndRound(a.Discard...), nil
	}
	if a.Deliver {
		return Economy{}, g.Deliver()
	}
	if a.Sawmill {
		return Economy{}, g.BuildSawmill(a.At)
	}
	return Economy{}, g.Place(a.At, a.Tile)
}

// Board returns the game board.
func (g *Game) Board() *Board { return g.board }

// Hand returns the cards the player can place.
func (g *Game) Hand() []TileType { return slices.Clone(g.hand) }

// Store returns the goods the player has saved.
func (g *Game) Store() Goods { return g.store }

// Score returns the points scored so far.
func (g *Game) Score() int { return g.score }

// Round returns the current round, from 1.
func (g *Game) Round() int { return g.round }

// CanPlace reports whether a tile may be placed at h: the hex must be free
// and touch at least one placed tile. The first tile goes in the middle.
func (g *Game) CanPlace(h Hex) bool { return g.checkSpot(h) == nil }

func (g *Game) checkSpot(h Hex) error {
	if _, ok := g.board.At(h); ok {
		return ErrOccupied
	}
	if g.board.Len() == 0 {
		if h != (Hex{}) {
			return ErrNotCentre
		}
		return nil
	}
	for _, n := range h.Neighbors() {
		if _, ok := g.board.At(n); ok {
			return nil
		}
	}
	return ErrNotAdjacent
}

// CanPlay reports why a card of type t can't be played at h, or nil if it
// can.
//
// On a free spot the card places a new tile: the spot must touch the land,
// the store must pay for it, and a city tile can only join settlements
// that are fed.
//
// On a tile of its own kind the card upgrades it: a field next to a
// settlement to a windmill, a forest next to one to a charcoal kiln, and a
// city ringed by cities to a town centre (only while its settlement is
// fed). Each tile is upgraded once, and the store must pay for it.
//
// A city card can also build over fields and forests next to a
// settlement, homestead and all, for a city's cost, while the settlements
// it touches are fed: the town grows into the countryside. Mountains stay.
//
// A city away from any other founds a hamlet, which costs no stone (see
// HamletCost).
func (g *Game) CanPlay(h Hex, t TileType) error {
	if g.ReignOver() {
		return ErrReignOver
	}
	if g.IsBuildOver(h, t) {
		return g.checkBuildOver(h)
	}
	if g.IsUpgrade(h, t) {
		return g.checkUpgrade(h, t)
	}
	if err := g.checkSpot(h); err != nil {
		return err
	}
	if t != City && g.board.IsHarbourWater(h) {
		return ErrHarbour
	}
	if g.board.BlocksHarbour(h, t) {
		return ErrShutsHarbour
	}
	cost := g.PlayCost(h, t)
	if !g.store.Covers(cost) {
		return ErrCantAfford
	}
	if t == City {
		nb := h.Neighbors()
		return g.checkFed(cost, nb[:]...)
	}
	return nil
}

func (g *Game) checkUpgrade(h Hex, t TileType) error {
	at, _ := g.board.At(h)
	if at == t {
		if err, ok := g.checkIronUpgrade(h, t); ok {
			return err
		}
	}
	switch {
	case at != t:
		return ErrOccupied
	case UpgradeName(t) == "":
		return ErrNoUpgrade
	case g.board.Upgraded(h):
		return ErrUpgraded
	case t == City && !g.board.CanBeCentre(h):
		return ErrNotRinged
	case t != City && g.rules == rulesHomeUpgrades && g.board.Homesteads()[h].Trade != Croft:
		return ErrNotWorked
	case t != City && g.rules != rulesHomeUpgrades && g.checkWorked(h) != nil:
		return g.checkWorked(h)
	case !g.store.Covers(UpgradeCost(t)):
		return ErrCantAfford
	case t == City:
		return g.checkFed(UpgradeCost(t), h)
	}
	return nil
}

// checkWorked returns why the land at h can't take a windmill or kiln,
// if it can't: it must be worked by a croft, and not be the croft's own
// tile.
func (g *Game) checkWorked(h Hex) error {
	if _, ok := g.board.Homesteads()[h]; ok {
		return ErrIsHomestead
	}
	if _, ok := g.board.WorkedBy()[h]; !ok {
		return ErrNotWorked
	}
	return nil
}

func (g *Game) checkBuildOver(h Hex) error {
	if at, _ := g.board.At(h); at == Mountain {
		return ErrMountain
	}
	nb := h.Neighbors()
	beside := false
	for _, n := range nb {
		if t, ok := g.board.At(n); ok && t == City {
			beside = true
		}
	}
	switch {
	case !beside:
		return ErrNotBeside
	case !g.store.Covers(Cost(City)):
		return ErrCantAfford
	}
	return g.checkFed(Cost(City), nb[:]...)
}

// checkFed returns ErrNotFed if any settlement at the given hexes would go
// hungry once cost is paid: what the card costs can't feed anyone.
func (g *Game) checkFed(cost Goods, at ...Hex) error {
	e := g.board.Economy()
	e.FeedFrom(g.store.Sub(cost))
	for _, h := range at {
		if s, ok := e.SettlementOf(h); ok && !s.Fed {
			return ErrNotFed
		}
	}
	return nil
}

// Place plays a card of type t from the hand at h, paying its cost: it
// places a new tile on a free spot, or upgrades a tile of its own kind
// (see CanPlay).
func (g *Game) Place(h Hex, t TileType) error {
	i := slices.Index(g.hand, t)
	if i < 0 {
		return ErrNotInHand
	}
	if err := g.CanPlay(h, t); err != nil {
		return err
	}
	g.store = g.store.Sub(g.PlayCost(h, t)).Add(g.play(g.board, h, t))
	g.hand = slices.Delete(g.hand, i, i+1)
	g.log = append(g.log, Action{At: h, Tile: t})
	g.checkBoard()
	return nil
}

// play puts a card of type t at h on b: a new tile, a city over land, or
// an upgrade. It returns what goes back to the store: what a workshop
// taken down for a croft built over cost (see Board.BuildOver).
func (g *Game) play(b *Board, h Hex, t TileType) Goods {
	at, ok := b.At(h)
	switch {
	case !ok:
		b.Place(h, t)
	case t == City && at != City:
		return b.BuildOver(h, City).Refund
	default:
		switch g.upgradeKind(h, t) {
		case upIronworks:
			b.BuildIronworks(h)
		case upGrow:
			b.GrowHome(h)
		default:
			b.Upgrade(h) // and a mine
		}
	}
	return Goods{}
}

// BuildOverMoves returns what would become of the croft at h, were a city
// built over it.
func (g *Game) BuildOverMoves(h Hex) Moved {
	return g.board.Clone().BuildOver(h, City)
}

// PreviewBoard returns the board as it would be with a card of type t
// played at h.
func (g *Game) PreviewBoard(h Hex, t TileType) *Board {
	b := g.board.Clone()
	g.play(b, h, t)
	return b
}

// Economy works out the coming round as the board and store stand: hungry
// settlements make up what they lack from the store if it holds enough.
func (g *Game) Economy() Economy {
	e := g.board.Economy()
	e.FeedFrom(g.store)
	g.board.runWorks(&e, g.store)
	return e
}

// Preview works out what playing a card of type t at h would lead to: the
// store once the card is paid for, and the coming round on the new board.
func (g *Game) Preview(h Hex, t TileType) (Economy, Goods) {
	b := g.board.Clone()
	store := g.store.Sub(g.PlayCost(h, t))
	store = store.Add(g.play(b, h, t))
	e := b.Economy()
	e.FeedFrom(store)
	b.runWorks(&e, store)
	return e, store
}

// EndRound ends the round: the land yields, the settlements take what they
// need (from the store too, if their land falls short), fed settlements
// score, what is left over goes into the store, the cards to discard leave
// the hand (one for each type given; types not in the hand are ignored),
// and the hand is filled up to HandSize again. It returns the round's
// outcome.
//
// Once the reign is over (see ReignOver), it does nothing.
func (g *Game) EndRound(discard ...TileType) Economy {
	if g.ReignOver() {
		return Economy{}
	}
	e := g.Economy()
	g.store = g.store.Add(e.Surplus).Sub(e.Drawn).Add(e.Made)
	g.score += e.Points
	g.round++
	if g.reign > 0 && g.round == g.reign+1 {
		g.finalScore = g.score
	}
	if g.rules >= rulesQuests {
		g.lapse()
		g.offer(g.round - 1)
	}
	var dropped []TileType
	for _, t := range discard {
		if i := slices.Index(g.hand, t); i >= 0 {
			g.hand = slices.Delete(g.hand, i, i+1)
			dropped = append(dropped, t)
		}
	}
	g.log = append(g.log, Action{End: true, Discard: dropped})
	for len(g.hand) < HandSize {
		g.hand = append(g.hand, g.draw())
	}
	return e
}

func (g *Game) draw() TileType {
	total := 0
	for _, c := range deck {
		total += c.weight
	}
	n := g.rng.IntN(total)
	for _, c := range deck {
		if n < c.weight {
			return c.t
		}
		n -= c.weight
	}
	return deck[0].t
}

// OpenSpots returns every hex where a tile may be placed, in the same
// order as Board.Tiles.
func (g *Game) OpenSpots() []Hex {
	if g.board.Len() == 0 {
		return []Hex{{}}
	}
	seen := map[Hex]bool{}
	var out []Hex
	for _, pt := range g.board.Tiles() {
		for _, n := range pt.Hex.Neighbors() {
			if !seen[n] && g.CanPlace(n) {
				seen[n] = true
				out = append(out, n)
			}
		}
	}
	slices.SortFunc(out, compareHex)
	return out
}
