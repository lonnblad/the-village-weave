package core

import (
	"errors"
	"slices"
	"testing"
)

// playRounds plays n rounds of g: each card in hand at the first spot it
// may go, then ends the round.
func playRounds(t *testing.T, g *Game, n int) {
	t.Helper()
	for range n {
		for _, c := range g.Hand() {
			for _, h := range g.OpenSpots() {
				if g.CanPlay(h, c) == nil {
					if err := g.Place(h, c); err != nil {
						t.Fatal(err)
					}
					break
				}
			}
		}
		g.EndRound()
	}
}

func TestOrdersAndQuestsComeAlong(t *testing.T) {
	g := NewSeeded(7)
	playRounds(t, g, firstOrder-1)
	if _, ok := g.Order(); ok {
		t.Errorf("an order before the end of round %d", firstOrder)
	}
	playRounds(t, g, 1)
	o, ok := g.Order()
	if !ok {
		t.Fatalf("no order after round %d", firstOrder)
	}
	if o.Want.IsZero() || o.Pays.IsZero() || o.Points <= 0 || o.Due != g.Round()+orderDue-1 {
		t.Errorf("order %+v", o)
	}
	if len(g.Quests()) != 0 {
		t.Errorf("a quest before the end of round %d", firstQuest)
	}
	playRounds(t, g, firstQuest-firstOrder)
	if len(g.Quests()) == 0 {
		t.Fatalf("no quest after round %d", firstQuest)
	}
	playRounds(t, g, 1)
	if n := len(g.Quests()) + len(g.QuestsFinished()); n < 2 {
		t.Errorf("%d quests a round later, want a second", n)
	}
}

// Orders and quests have their own random numbers: the cards drawn are
// the same as in a game without them.
func TestQuestsDontChangeTheCards(t *testing.T) {
	with, without := NewSeeded(3), NewSeeded(3)
	without.setRules(rulesWorkedUpgrades)
	var a, b [][]TileType
	for range 8 {
		playRounds(t, with, 1)
		playRounds(t, without, 1)
		a, b = append(a, with.Hand()), append(b, without.Hand())
	}
	if !slices.EqualFunc(a, b, slices.Equal) {
		t.Errorf("the hands differ:\n%v\n%v", a, b)
	}
	if _, ok := without.Order(); ok || len(without.Quests()) > 0 {
		t.Error("a game under the old rules has orders or quests")
	}
}

func TestADeliveryIsSavedAndUndone(t *testing.T) {
	// Play games until one can deliver an order from its own store.
	var g *Game
	for seed := uint64(1); seed < 50 && g == nil; seed++ {
		c := NewSeeded(seed)
		for range 20 {
			if c.CanDeliver() == nil {
				g = c
				break
			}
			playRounds(t, c, 1)
		}
	}
	if g == nil {
		t.Fatal("no game could deliver an order")
	}
	o, _ := g.Order()
	before, score := g.Store(), g.Score()
	if err := g.Deliver(); err != nil {
		t.Fatal(err)
	}
	if got, want := g.Store(), before.Sub(o.Want).Add(o.Pays); got != want {
		t.Errorf("store after delivering: %v, want %v", got, want)
	}
	if got, want := g.Score(), score+o.Points; got != want {
		t.Errorf("score after delivering: %d, want %d", got, want)
	}
	if err := g.Deliver(); !errors.Is(err, ErrNoOrder) {
		t.Errorf("delivering twice: %v, want %v", err, ErrNoOrder)
	}
	data, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	r, err := Load(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := r.Order(); ok || r.Store() != g.Store() || r.Score() != g.Score() {
		t.Errorf("reloaded: store %v score %d, want %v and %d, and no order", r.Store(), r.Score(), g.Store(), g.Score())
	}
	if err := g.Undo(); err != nil {
		t.Fatal(err)
	}
	if got, ok := g.Order(); !ok || got != o || g.Store() != before {
		t.Error("undoing the delivery doesn't bring the order and the goods back")
	}
}

func TestOldSavesHaveNoQuests(t *testing.T) {
	g := NewSeeded(5)
	g.setRules(rulesWorkedUpgrades)
	playRounds(t, g, 6)
	data, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	if s, _ := readSave(data); s.Version != 3 {
		t.Errorf("saved as version %d, want 3", s.Version)
	}
	r, err := Load(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := r.Order(); ok || len(r.Quests()) > 0 || r.Score() != g.Score() {
		t.Errorf("reloaded: order or quests under the old rules, or score %d, want %d", r.Score(), g.Score())
	}
}

// An order asks for more of what the store holds plenty of.
func TestOrdersGrowWithTheStore(t *testing.T) {
	for _, c := range []struct{ yield, stored, want int }{
		{0, 0, 3},
		{2, 0, 6},
		{4, 0, 10},
		{6, 0, 15},
		{4, 146, 70}, // 10 + 58, rounded
	} {
		if got := orderSize(c.yield, c.stored); got != c.want {
			t.Errorf("yield %d, stored %d: an order for %d, want %d", c.yield, c.stored, got, c.want)
		}
	}
}

// Games saved before orders took in the store keep their old sizes, so
// their deliveries replay.
func TestOldOrdersComeFromTheYieldAlone(t *testing.T) {
	g := NewSeeded(7)
	g.setRules(rulesQuests)
	g.store = g.store.Add(Goods{ResGrain: 200, ResWood: 200, ResStone: 200, ResFlour: 200, ResCharcoal: 200})
	playRounds(t, g, firstOrder)
	o, ok := g.Order()
	if !ok {
		t.Fatal("no order to test with")
	}
	for _, r := range Resources() {
		if o.Want[r] > 12 {
			t.Errorf("an order for %v under the old rules, want at most 12", o.Want)
		}
	}
}

// A stand hemmed in on every side gets no quest to grow.
func TestNoQuestForLandWithNoRoom(t *testing.T) {
	g := NewSeeded(1)
	m := Hex{}
	g.board.Place(m, Mountain)
	for _, n := range m.Neighbors() {
		g.board.Place(n, Forest)
	}
	if r := g.room(m, Mountain); r != 0 {
		t.Fatalf("the mountain has room for %d, want none", r)
	}
	if r := g.room(m.Neighbors()[0], Forest); r < standGrows {
		t.Fatalf("the forest has room for %d, want at least %d", r, standGrows)
	}
	for range 50 {
		q, ok := g.newQuest()
		if !ok {
			t.Fatal("no quest at all")
		}
		if q.At == m {
			t.Fatal("a quest to grow the hemmed-in mountain")
		}
	}
}
