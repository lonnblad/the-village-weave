package core

import (
	"errors"
	"slices"
)

// Orders and land quests: small goals that come and go during a game (see
// game/rules/orders.feature and quests.feature).
//
// An order is a settlement asking for goods within a few rounds. The
// player delivers it from the store when they choose, and it pays points
// and goods in return. A land quest marks a tile and asks for it to grow:
// into a larger stand of its kind, or a settlement to its next level. It
// pays as soon as the board shows it done. Either just lapses if not done
// in time.
//
// They are offered from their own random numbers, so the cards drawn are
// the same as without them. Games saved before them are played without.
//
// The numbers are a first guess, meant to be tuned.

const (
	firstOrder = 2 // the round at whose end the first order comes
	firstQuest = 3 // and the first land quest
	// orderGap and questGap are how many rounds after one is done or
	// lapses the next may come.
	orderGap = 2
	questGap = 2
	// MaxQuests is how many land quests may be open at once.
	MaxQuests  = 2
	orderDue   = 3 // rounds an order is open
	standDue   = 5 // rounds a stand quest is open
	growDue    = 6 // rounds a settlement quest is open
	standGrows = 2 // how many tiles larger a stand quest asks the stand to grow
)

var (
	ErrNoOrder     = errors.New("there is no order to deliver")
	ErrCantDeliver = errors.New("the store doesn't hold what the order asks for")
)

// Order is a settlement's order for goods.
type Order struct {
	From   Hex   // a city tile of the settlement asking
	Want   Goods // what it asks for
	Pays   Goods // what it gives in return
	Points int   // and what delivering it scores
	Due    int   // the last round it may be delivered in
}

// QuestKind is what a land quest asks for.
type QuestKind int

const (
	// QuestStand asks for the tile At to be part of a stand of Size tiles
	// of its kind.
	QuestStand QuestKind = iota + 1
	// QuestGrow asks for the settlement At belongs to to grow to at least
	// Tiles city tiles and Centres town centres: its next level.
	QuestGrow
)

// Quest is a land quest.
type Quest struct {
	Kind QuestKind
	At   Hex      // the tile it marks
	Land TileType // a stand quest's kind of land
	Size int      // a stand quest's size
	// Tiles and Centres are what a settlement quest's settlement must reach.
	Tiles, Centres int
	Pays           Goods
	Points         int
	Due            int // the last round it may be finished in
}

// Progress returns how far along the quest is on b, and what it needs:
// tiles in the stand, city tiles or town centres in the settlement.
func (q Quest) Progress(b *Board) (have, want int) {
	switch q.Kind {
	case QuestStand:
		if t, ok := b.At(q.At); ok && t == q.Land {
			return len(b.Cluster(q.At)), q.Size
		}
		return 0, q.Size
	case QuestGrow:
		s, _ := b.SettlementAt(q.At)
		if q.Centres > 0 {
			return s.Centres, q.Centres
		}
		return s.Tiles, q.Tiles
	}
	return 0, 0
}

// done reports whether the quest is finished on b.
func (q Quest) done(b *Board) bool {
	have, want := q.Progress(b)
	return have >= want
}

// lost reports whether the quest's land is gone: built over by a city.
func (q Quest) lost(b *Board) bool {
	t, ok := b.At(q.At)
	return q.Kind == QuestStand && (!ok || t != q.Land)
}

// questState is a game's orders and quests.
type questState struct {
	order     *Order
	quests    []Quest
	nextOrder int     // the round from whose end a new order may come
	nextQuest int     // and a new quest
	finished  []Quest // the quests finished so far, in order
}

// Order returns the open order, if there is one.
func (g *Game) Order() (Order, bool) {
	if g.qs.order == nil {
		return Order{}, false
	}
	return *g.qs.order, true
}

// Quests returns the open land quests.
func (g *Game) Quests() []Quest { return slices.Clone(g.qs.quests) }

// QuestsFinished returns the land quests finished so far, in order.
func (g *Game) QuestsFinished() []Quest { return slices.Clone(g.qs.finished) }

// CanDeliver reports why the open order can't be delivered, or nil.
func (g *Game) CanDeliver() error {
	switch {
	case g.ReignOver():
		return ErrReignOver
	case g.qs.order == nil:
		return ErrNoOrder
	case !g.store.Covers(g.qs.order.Want):
		return ErrCantDeliver
	}
	return nil
}

// Deliver hands the open order its goods from the store, for what it pays.
func (g *Game) Deliver() error {
	if err := g.CanDeliver(); err != nil {
		return err
	}
	o := g.qs.order
	g.store = g.store.Sub(o.Want).Add(o.Pays)
	g.score += o.Points
	g.qs.order = nil
	g.qs.nextOrder = g.round + orderGap
	g.log = append(g.log, Action{Deliver: true})
	return nil
}

// checkQuests pays out the quests the board shows done, and drops those
// whose land is gone.
func (g *Game) checkQuests() {
	g.qs.quests = slices.DeleteFunc(g.qs.quests, func(q Quest) bool {
		switch {
		case q.lost(g.board):
		case q.done(g.board):
			g.store = g.store.Add(q.Pays)
			g.score += q.Points
			g.qs.finished = append(g.qs.finished, q)
		default:
			return false
		}
		g.qs.nextQuest = g.round + questGap
		return true
	})
}

// lapse drops the order and quests past their last round. It is called
// once the round has moved on.
func (g *Game) lapse() {
	if o := g.qs.order; o != nil && o.Due < g.round {
		g.qs.order = nil
		g.qs.nextOrder = o.Due + orderGap
	}
	g.qs.quests = slices.DeleteFunc(g.qs.quests, func(q Quest) bool {
		if q.Due < g.round {
			g.qs.nextQuest = max(g.qs.nextQuest, q.Due+questGap)
			return true
		}
		return false
	})
}

// offer brings a new order and a new quest, when it's time for them, at
// the end of round ended.
func (g *Game) offer(ended int) {
	if g.qs.order == nil && ended >= g.qs.nextOrder {
		if o, ok := g.newOrder(); ok {
			g.qs.order = &o
		}
	}
	if len(g.qs.quests) < MaxQuests && ended >= g.qs.nextQuest {
		if q, ok := g.newQuest(); ok {
			g.qs.quests = append(g.qs.quests, q)
			g.qs.nextQuest = ended + 1 // the next slot fills a round later
		}
	}
}

// newOrder makes up an order from one of the settlements, for goods the
// land yields, paying in what the store holds least of.
func (g *Game) newOrder() (Order, bool) {
	e := g.board.Economy()
	if len(e.Settlements) == 0 {
		return Order{}, false
	}
	var yield Goods
	for _, y := range e.Yield {
		yield = yield.Add(y)
	}
	var made []Resource
	for _, r := range Resources() {
		if yield[r] > 0 {
			made = append(made, r)
		}
	}
	if len(made) == 0 {
		return Order{}, false
	}
	s := e.Settlements[g.qrng.IntN(len(e.Settlements))]
	want := made[g.qrng.IntN(len(made))]
	n := orderSize(yield[want], g.store[want])
	if g.rules < rulesStoreOrders {
		n = max(3, min(12, 2*yield[want]+2)) // from the yield alone
	}
	pay := Resource(0)
	first := true
	for _, r := range Resources() {
		if !g.hasResource(r) {
			continue // not a resource then
		}
		if r != want && (first || g.store[r] < g.store[pay]) {
			pay, first = r, false
		}
	}
	return Order{
		From:   s.Tiles[0],
		Want:   one(want, n),
		Pays:   one(pay, max(2, n/2)),
		Points: 3 * n,
		Due:    g.round + orderDue - 1,
	}, true
}

// room returns how many spots the tiles joined to h (all of type t) could
// grow into: free spots beside them where a tile of type t may go, and for
// a settlement also the fields and forests beside it a city could be
// built over.
func (g *Game) room(h Hex, t TileType) int {
	spots := map[Hex]bool{}
	for _, c := range g.board.Cluster(h) {
		for _, n := range c.Neighbors() {
			at, built := g.board.At(n)
			switch {
			case spots[n]:
			case !built && g.CanPlace(n) && (t == City || !g.board.IsHarbourWater(n)) && !g.board.BlocksHarbour(n, t):
				spots[n] = true
			case built && t == City && (at == Grain || at == Forest):
				spots[n] = true
			}
		}
	}
	return len(spots)
}

// orderShare is how much of what the store holds of a resource an order
// for it asks for, on top of what the land yields: enough that handing it
// over is a real choice, however much has been saved up.
const orderShare = 0.4

// orderSize returns how much an order asks for of a resource the land
// yields a round of, with stored in the store: two rounds of it and a
// little more, and orderShare of the store; above ten, a round number.
func orderSize(yield, stored int) int {
	n := 2*yield + 2 + int(orderShare*float64(stored))
	if n > 10 {
		n = (n + 2) / 5 * 5
	}
	return max(3, n)
}

// newQuest makes up a land quest on a tile no other quest marks: a stand
// to grow, or a settlement, with room for it to grow (see room).
func (g *Game) newQuest() (Quest, bool) {
	taken := map[Hex]bool{}
	for _, q := range g.qs.quests {
		for _, h := range g.board.Cluster(q.At) {
			taken[h] = true
		}
	}
	var land, cities []Hex
	seen := map[Hex]bool{}
	for _, pt := range g.board.Tiles() {
		if taken[pt.Hex] || seen[pt.Hex] {
			continue
		}
		for _, h := range g.board.Cluster(pt.Hex) {
			seen[h] = true
		}
		need := standGrows // a stand needs room to grow by that much
		if pt.Type == City {
			need = 1 // a settlement, room to start growing
		}
		switch {
		case g.rules >= rulesStoreOrders && g.room(pt.Hex, pt.Type) < need:
			// Nowhere for it to grow.
		case pt.Type == City:
			cities = append(cities, pt.Hex)
		default:
			land = append(land, pt.Hex)
		}
	}
	grow := len(cities) > 0 && (len(land) == 0 || g.qrng.IntN(2) == 0)
	switch {
	case grow:
		h := cities[g.qrng.IntN(len(cities))]
		s, _ := g.board.SettlementAt(h)
		q := Quest{Kind: QuestGrow, At: h, Pays: one(ResStone, 3), Due: g.round + growDue - 1}
		switch {
		case s.Level == "Hamlet":
			q.Tiles, q.Points = 3, 20
		default:
			q.Centres, q.Points = s.Centres+1, 30+10*s.Centres
		}
		return q, true
	case len(land) > 0:
		h := land[g.qrng.IntN(len(land))]
		t, _ := g.board.At(h)
		size := len(g.board.Cluster(h)) + standGrows
		return Quest{
			Kind: QuestStand, At: h, Land: t, Size: size,
			Pays: one(ResStone, 2), Points: 10 + 2*size,
			Due: g.round + standDue - 1,
		}, true
	}
	return Quest{}, false
}
