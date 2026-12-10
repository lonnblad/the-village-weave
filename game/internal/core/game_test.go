package core

import (
	"errors"
	"slices"
	"testing"
)

// startedGame returns a game with a hamlet and some land around it.
func startedGame() *Game {
	g := NewSeeded(1)
	g.board.Place(Hex{}, City)
	g.board.Place(Hex{Q: 1}, Grain)
	g.board.Place(Hex{Q: -1}, Forest)
	return g
}

func TestNewGameStartsEmpty(t *testing.T) {
	g := NewSeeded(1)
	if got := g.Board().Len(); got != 0 {
		t.Fatalf("Board().Len() = %d, want 0", got)
	}
	want := []TileType{Grain, Grain, Forest, Forest, City}
	if got := g.Hand(); !slices.Equal(got, want) {
		t.Fatalf("Hand() = %v, want %v", got, want)
	}
	if g.Round() != 1 || g.Score() != 0 || !g.Store().Covers(Cost(City)) {
		t.Errorf("round %d, score %d, store %v", g.Round(), g.Score(), g.Store())
	}
	if got := g.OpenSpots(); !slices.Equal(got, []Hex{{}}) {
		t.Errorf("OpenSpots = %v, want just the middle", got)
	}
	if err := g.Place(Hex{Q: 1}, Forest); !errors.Is(err, ErrNotCentre) {
		t.Errorf("first tile off the middle: %v, want ErrNotCentre", err)
	}
	if err := g.Place(Hex{}, Forest); err != nil {
		t.Errorf("first tile in the middle: %v", err)
	}
	if got := len(g.OpenSpots()); got != 6 {
		t.Errorf("%d open spots around the first tile, want 6", got)
	}
}

func TestPlace(t *testing.T) {
	g := startedGame()
	spot := Hex{Q: 2}
	if !g.CanPlace(spot) {
		t.Fatalf("CanPlace(%v) = false, want true", spot)
	}
	if err := g.Place(spot, Forest); err != nil {
		t.Fatalf("Place: %v", err)
	}
	if got, ok := g.Board().At(spot); !ok || got != Forest {
		t.Fatalf("At(%v) = %v, %v; want Forest, true", spot, got, ok)
	}
	if want := []TileType{Grain, Grain, Forest, City}; !slices.Equal(g.Hand(), want) {
		t.Errorf("hand after placing = %v, want %v", g.Hand(), want)
	}
	if g.Store() != startingStore {
		t.Errorf("a land card cost %v", startingStore.Sub(g.Store()))
	}
}

func TestCityCostsAndRoundRefills(t *testing.T) {
	g := startedGame()
	if err := g.Place(Hex{R: 1}, City); err != nil {
		t.Fatalf("Place city: %v", err)
	}
	if want := startingStore.Sub(Cost(City)); g.Store() != want {
		t.Errorf("store = %v, want %v", g.Store(), want)
	}
	// Now there is nothing left to pay for another.
	g.hand = append(g.hand, City)
	if err := g.Place(Hex{R: -1}, City); !errors.Is(err, ErrCantAfford) {
		t.Errorf("second city: %v, want ErrCantAfford", err)
	}

	before := g.Store()
	e := g.EndRound()
	if g.Round() != 2 || len(g.Hand()) != HandSize {
		t.Errorf("round %d, hand %v", g.Round(), g.Hand())
	}
	if g.Store() != before.Add(e.Surplus) || g.Score() != e.Points || e.Points == 0 {
		t.Errorf("store %v, score %d after a round of %v and %d points", g.Store(), g.Score(), e.Surplus, e.Points)
	}
}

func TestHungrySettlementCantGrow(t *testing.T) {
	g := NewSeeded(1)
	b := NewBoard()
	b.Place(Hex{}, City)
	b.Place(Hex{Q: 1}, Mountain) // stone, but no grain or wood
	g.board = b
	g.store = Cost(City) // and nothing saved beyond the card's cost
	if err := g.CanPlay(Hex{Q: -1}, City); !errors.Is(err, ErrNotFed) {
		t.Errorf("growing a hungry hamlet: %v, want ErrNotFed", err)
	}
	// A new hamlet of its own is fine.
	if err := g.CanPlay(Hex{Q: 2}, City); err != nil {
		t.Errorf("a new hamlet: %v", err)
	}
}

func TestPlaceRejectsBadSpots(t *testing.T) {
	g := startedGame()
	tests := []struct {
		name string
		h    Hex
		t    TileType
		want error
	}{
		{"occupied", Hex{0, 0}, Forest, ErrOccupied},
		{"floating", Hex{9, 9}, Forest, ErrNotAdjacent},
		{"not in hand", Hex{Q: 2}, TileType(99), ErrNotInHand},
	}
	for _, tt := range tests {
		if err := g.Place(tt.h, tt.t); !errors.Is(err, tt.want) {
			t.Errorf("%s: Place(%v) = %v, want %v", tt.name, tt.h, err, tt.want)
		}
	}
	if g.Board().Len() != 3 {
		t.Errorf("board changed after rejected placements: %d tiles", g.Board().Len())
	}
}

func TestOpenSpots(t *testing.T) {
	g := NewSeeded(1)
	g.board.Place(Hex{}, City)
	spots := g.OpenSpots()
	if len(spots) != 6 {
		t.Fatalf("len(OpenSpots) = %d, want 6", len(spots))
	}
	for _, h := range spots {
		if d := h.Distance(Hex{}); d != 1 {
			t.Errorf("open spot %v at distance %d, want 1", h, d)
		}
	}
	if err := g.Place(spots[0], Forest); err != nil {
		t.Fatal(err)
	}
	for _, h := range g.OpenSpots() {
		if h == spots[0] {
			t.Errorf("OpenSpots still lists %v after placing there", h)
		}
	}
}

func TestBoardCloneIsIndependent(t *testing.T) {
	b := NewBoard()
	b.Place(Hex{}, City)
	c := b.Clone()
	c.Place(Hex{5, 5}, City)
	if _, ok := b.At(Hex{5, 5}); ok {
		t.Error("placing on the clone changed the original")
	}
	if c.Len() != b.Len()+1 {
		t.Errorf("clone Len = %d, want %d", c.Len(), b.Len()+1)
	}
}

func TestTheStoreFeedsAHungrySettlement(t *testing.T) {
	g := NewSeeded(1)
	g.board.Place(Hex{}, City)
	g.board.Place(Hex{Q: 1}, Grain) // 2 grain, but no wood
	g.store = Goods{ResWood: 1}

	e := g.Economy()
	if want := (Goods{ResGrain: 1, ResWood: -1}); e.Balance != want {
		t.Errorf("balance %v, want %v", e.Balance, want)
	}
	if s := e.Settlements[0]; !s.Fed || s.FromStore != (Goods{ResWood: 1}) {
		t.Errorf("fed %v from the store %v", s.Fed, s.FromStore)
	}
	g.EndRound()
	if want := (Goods{ResGrain: 1}); g.Store() != want || g.Score() != 1 {
		t.Errorf("store %v, score %d after a round", g.Store(), g.Score())
	}

	// Now the store is out of wood: hungry, and nothing is taken.
	e = g.EndRound()
	if e.Settlements[0].Fed || !e.Drawn.IsZero() || g.Store() != (Goods{ResGrain: 2}) {
		t.Errorf("fed %v, drew %v, store %v", e.Settlements[0].Fed, e.Drawn, g.Store())
	}
}

func TestPreviewPaysAndRecounts(t *testing.T) {
	g := startedGame()
	before := g.Store()
	e, store := g.Preview(Hex{R: 1}, City)
	if want := before.Sub(Cost(City)); store != want {
		t.Errorf("preview store %v, want %v", store, want)
	}
	if len(e.Settlements) != 1 || len(e.Settlements[0].Tiles) != 2 {
		t.Errorf("preview settlements %+v", e.Settlements)
	}
	if g.Store() != before || g.Board().Len() != 3 {
		t.Error("previewing changed the game")
	}
}

// The windmill and kiln upgrades, under the rules before iron (whose own
// upgrades of crofts and quarries are in game/rules/iron.feature).
func TestUpgrades(t *testing.T) {
	g := startedGame() // a hamlet at the middle, a croft field east, a croft forest west
	g.setRules(rulesSawmill)
	for q := 2; q <= 4; q++ {
		g.board.Place(Hex{Q: q}, Grain) // the croft works 2 and 3; 4 is too far
	}
	g.board.Place(Hex{Q: -2}, Forest) // worked by the forest croft
	g.board.Place(Hex{R: 1}, Mountain)
	g.store = Goods{ResWood: 5, ResStone: 3}
	g.hand = []TileType{Grain, Grain, Forest, Mountain, Grain}

	tests := []struct {
		name string
		h    Hex
		t    TileType
		want error
	}{
		{"wrong kind", Hex{Q: 2}, Forest, ErrOccupied},
		{"far from the croft", Hex{Q: 4}, Grain, ErrNotWorked},
		{"the croft itself", Hex{Q: 1}, Grain, ErrIsHomestead},
		{"a mountain", Hex{R: 1}, Mountain, ErrNoUpgrade},
		{"a hamlet with no ring", Hex{}, City, ErrNotRinged},
	}
	poor := *g
	poor.store = Goods{}
	if err := poor.CanPlay(Hex{Q: 2}, Grain); !errors.Is(err, ErrCantAfford) {
		t.Errorf("a windmill with an empty store: %v, want ErrCantAfford", err)
	}
	for _, tt := range tests {
		if err := g.CanPlay(tt.h, tt.t); !errors.Is(err, tt.want) {
			t.Errorf("%s: %v, want %v", tt.name, err, tt.want)
		}
	}

	if err := g.Place(Hex{Q: 2}, Grain); err != nil {
		t.Fatalf("windmill: %v", err)
	}
	if home := g.Board().Homesteads()[Hex{Q: 1}]; home.Trade != Croft {
		t.Errorf("the croft became %v", home)
	}
	if mill := g.Board().Workshops()[Hex{Q: 2}]; mill != (Homestead{Windmill, West}) {
		t.Errorf("the worked field became %+v, want a windmill facing west, to its croft", mill)
	}
	if want := (Goods{ResWood: 3, ResStone: 2}); g.Store() != want {
		t.Errorf("store %v, want %v", g.Store(), want)
	}
	if err := g.CanPlay(Hex{Q: 2}, Grain); !errors.Is(err, ErrUpgraded) {
		t.Errorf("upgrading twice: %v", err)
	}
	if err := g.Place(Hex{Q: -2}, Forest); err != nil {
		t.Fatalf("kiln: %v", err)
	}
	e := g.Board().Economy()
	if e.Yield[Hex{Q: -2}] != (Goods{ResCharcoal: 3}) || e.Yield[Hex{Q: 2}] != (Goods{ResFlour: 3}) {
		t.Errorf("the kiln yields %v, the windmill %v", e.Yield[Hex{Q: -2}], e.Yield[Hex{Q: 2}])
	}
	// The windmill keeps its croft when nearer land is laid.
	g.board.Place(Hex{Q: 1, R: -1}, Grain)
	if by := g.Board().WorkedBy()[Hex{Q: 2}]; by != (Hex{Q: 1}) {
		t.Errorf("the windmill is worked by %v", by)
	}
}

func TestGamesUnderTheOldRulesUpgradeTheCroft(t *testing.T) {
	g := startedGame()
	g.setRules(rulesHomeUpgrades)
	g.store = Goods{ResWood: 5, ResStone: 3}
	g.hand = []TileType{Grain}
	if err := g.Place(Hex{Q: 1}, Grain); err != nil {
		t.Fatalf("windmill on the croft: %v", err)
	}
	if home := g.Board().Homesteads()[Hex{Q: 1}]; home.Trade != Windmill {
		t.Errorf("the croft became %v", home)
	}
	if got := g.Board().Economy().Yield[Hex{Q: 1}]; got != (Goods{ResFlour: 3}) {
		t.Errorf("the windmill yields %v", got)
	}
}

func TestUndoTakesBackTheLastCard(t *testing.T) {
	g := NewSeeded(3)
	if g.CanUndo() {
		t.Error("a new game can undo")
	}
	playSome(g, 2)
	g.Place(Hex{}, City) // whatever fits, or nothing
	for _, h := range g.OpenSpots() {
		if g.CanPlay(h, g.Hand()[0]) == nil {
			if err := g.Place(h, g.Hand()[0]); err != nil {
				t.Fatal(err)
			}
			break
		}
	}
	if !g.CanUndo() {
		t.Fatal("can't undo a card played this round")
	}
	before := g.Actions()
	want := g.Restart()
	for _, a := range before[:len(before)-1] {
		want.Do(a)
	}
	if err := g.Undo(); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(g.Hand(), want.Hand()) || g.Store() != want.Store() || g.Board().Len() != want.Board().Len() || len(g.Actions()) != len(before)-1 {
		t.Errorf("after undo: hand %v store %v, want hand %v store %v", g.Hand(), g.Store(), want.Hand(), want.Store())
	}
	g.EndRound()
	if g.CanUndo() || !errors.Is(g.Undo(), ErrCantUndo) {
		t.Error("ending a round can be undone")
	}
}

func TestTownCentreNeedsTheRingAndAFedSettlement(t *testing.T) {
	g := NewSeeded(1)
	g.board.Place(Hex{}, City)
	for _, n := range (Hex{}).Neighbors() {
		g.board.Place(n, City)
	}
	g.hand = []TileType{City}
	g.store = UpgradeCost(City) // nothing beyond it, and no land: hungry
	if err := g.CanPlay(Hex{}, City); !errors.Is(err, ErrNotFed) {
		t.Errorf("a hungry village: %v, want ErrNotFed", err)
	}
	g.store = g.store.Add(Goods{ResGrain: 7, ResWood: 7, ResStone: 7})
	if err := g.Place(Hex{}, City); err != nil {
		t.Fatalf("centre: %v", err)
	}
	if !g.Board().IsTown(Hex{}) {
		t.Error("no town after upgrading the centre")
	}
}

func TestEndRoundDiscards(t *testing.T) {
	g := NewSeeded(1)
	g.hand = []TileType{City, City, Grain, City}
	g.EndRound(City, City, Mountain) // no mountain in hand: ignored
	h := g.Hand()
	if len(h) != HandSize || !slices.Equal(h[:2], []TileType{Grain, City}) {
		t.Errorf("hand after discarding two cities = %v", h)
	}
}

func TestACityBuildsOverLand(t *testing.T) {
	g := NewSeeded(1)
	g.board.Place(Hex{}, City)
	for q := 1; q <= 4; q++ { // a row of fields going east
		g.board.Place(Hex{Q: q}, Grain)
	}
	g.board.Upgrade(Hex{Q: 1}) // a windmill
	g.board.Place(Hex{Q: 6}, Grain)
	g.board.Place(Hex{Q: 5}, Mountain)
	g.hand = []TileType{City, City}
	g.store = Goods{ResGrain: 20, ResWood: 20, ResStone: 20}

	if !g.IsBuildOver(Hex{Q: 1}, City) || g.IsUpgrade(Hex{Q: 1}, City) {
		t.Fatal("a city card on a field should build over it")
	}
	if err := g.CanPlay(Hex{Q: 6}, City); !errors.Is(err, ErrNotBeside) {
		t.Errorf("a field away from the town: %v, want ErrNotBeside", err)
	}
	if got := g.PlayCost(Hex{Q: 1}, City); got != Cost(City) {
		t.Errorf("building over costs %v, want %v", got, Cost(City))
	}
	if err := g.Place(Hex{Q: 1}, City); err != nil {
		t.Fatal(err)
	}
	b := g.Board()
	if at, _ := b.At(Hex{Q: 1}); at != City || b.Upgraded(Hex{Q: 1}) {
		t.Fatalf("the windmill's tile is %v (upgraded %v), want a plain city", at, b.Upgraded(Hex{Q: 1}))
	}
	if n := len(b.Cluster(Hex{})); n != 2 {
		t.Errorf("the hamlet has %d tiles, want 2", n)
	}
	// The next field gets the croft, which now works the rest of the row.
	if home := b.Homesteads()[Hex{Q: 2}]; home.Trade != Croft {
		t.Errorf("the next field has %v, want a croft", home.Trade)
	}
	e := b.Economy()
	for q, n := range map[int]int{2: 2, 3: 1, 4: 1} {
		if got := e.Yield[Hex{Q: q}][ResGrain]; got != n {
			t.Errorf("field %d yields %d grain, want %d", q, got, n)
		}
	}
	g.store = Goods{}
	if err := g.CanPlay(Hex{Q: 2}, City); !errors.Is(err, ErrCantAfford) {
		t.Errorf("with an empty store: %v, want ErrCantAfford", err)
	}
}

func TestAHamletCostsNoStoneAndMountainsStay(t *testing.T) {
	g := startedGame() // a hamlet at the middle, a field east, a forest west
	g.board.Place(Hex{R: 1}, Mountain)
	g.hand = []TileType{City, City}
	g.store = HamletCost // no stone at all
	far := Hex{Q: 2, R: -2}
	if !g.FoundsSettlement(far) || g.PlayCost(far, City) != HamletCost {
		t.Fatalf("a city away from the hamlet costs %v, want %v", g.PlayCost(far, City), HamletCost)
	}
	if err := g.CanPlay(Hex{R: -1}, City); !errors.Is(err, ErrCantAfford) {
		t.Errorf("growing the hamlet with no stone: %v, want ErrCantAfford", err)
	}
	if err := g.CanPlay(Hex{R: 1}, City); !errors.Is(err, ErrMountain) {
		t.Errorf("building over a mountain: %v, want ErrMountain", err)
	}
	if err := g.Place(Hex{Q: 2, R: -1}, City); err != nil {
		t.Fatalf("founding a hamlet with no stone: %v", err)
	}
	if !g.Store().IsZero() {
		t.Errorf("store %v after paying for the hamlet", g.Store())
	}
}
