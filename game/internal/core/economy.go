package core

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// The economy runs in rounds. Each round every land tile yields its goods
// to the settlement closest to it (shared equally between settlements at
// the same distance). A settlement uses what it needs first; what it has
// left over goes on along the roads to the settlements joined to it,
// nearest first, to cover what they lack. Whatever no settlement needs
// goes into the player's store, which pays for the cards they play.
//
// A settlement whose needs are all met is fed: it scores points, and only
// a fed settlement can grow (take another city tile). Needs grow with the
// settlement (see needs).
//
// The numbers are a first guess, meant to be tuned.

// Resource is a kind of goods.
type Resource uint8

const (
	ResGrain Resource = iota
	ResWood
	ResStone
	ResFlour
	ResCharcoal
	ResPlanks
	ResOre
	ResIron
	ResTools
	numResources
)

var resourceNames = [...]string{"grain", "wood", "stone", "flour", "charcoal", "planks", "ore", "iron", "tools"}

func (r Resource) String() string { return resourceNames[r] }

// Resources lists every resource, in display order.
func Resources() []Resource {
	out := make([]Resource, numResources)
	for i := range out {
		out[i] = Resource(i)
	}
	return out
}

// Goods is an amount of each resource.
type Goods [numResources]int

// Add returns g plus o.
func (g Goods) Add(o Goods) Goods {
	for i := range g {
		g[i] += o[i]
	}
	return g
}

// Sub returns g minus o.
func (g Goods) Sub(o Goods) Goods {
	for i := range g {
		g[i] -= o[i]
	}
	return g
}

// Covers reports whether g holds at least o of every resource.
func (g Goods) Covers(o Goods) bool {
	for i := range g {
		if g[i] < o[i] {
			return false
		}
	}
	return true
}

// IsZero reports whether g holds nothing.
func (g Goods) IsZero() bool { return g == Goods{} }

// String lists the resources g holds, like "2 wood · 1 grain".
func (g Goods) String() string {
	var parts []string
	for _, r := range Resources() {
		if g[r] != 0 {
			parts = append(parts, fmt.Sprintf("%d %s", g[r], r))
		}
	}
	if len(parts) == 0 {
		return "nothing"
	}
	return strings.Join(parts, " · ")
}

func one(r Resource, n int) Goods {
	var g Goods
	g[r] = n
	return g
}

// HelpersPerHomestead is how many more tiles of its own kind a croft (or
// the windmill or kiln it became) works besides its own. A quarry works
// only its own mountain.
const HelpersPerHomestead = 2

// WorkedBy returns, for every worked land tile, the homestead that works
// it: its own tile, and for a croft up to HelpersPerHomestead more tiles of
// its kind joined to it. The split is kept as the board grows (see
// settleWork): a croft keeps the land it works, and new land goes to the
// nearest croft in its cluster with room. The map is shared: don't change
// it.
func (b *Board) WorkedBy() map[Hex]Hex {
	c := b.cached()
	if c.worked == nil {
		out := maps.Clone(b.work)
		for h := range b.Homesteads() {
			out[h] = h
		}
		c.worked = out
	}
	return c.worked
}

// settleWork brings the split of the land between the crofts up to date
// after the tile at changed was placed or built over:
//
//   - land that can't be worked by its croft any more is let go: it was
//     built over, became a homestead itself, its croft was built over, or
//     it was cut off from it;
//   - free land (new, or let go) goes to the nearest croft in its cluster
//     with room, and a croft with room (new, or one that lost land) takes
//     the nearest free land.
func (b *Board) settleWork() {
	homes := b.Homesteads()
	cluster := map[Hex]int{} // the land tiles, by cluster
	var members [][]Hex
	for h, t := range b.tiles {
		if _, ok := cluster[h]; ok || t == City {
			continue
		}
		c := b.Cluster(h)
		for _, x := range c {
			cluster[x] = len(members)
		}
		members = append(members, c)
	}
	// The homesteads that work more land than their own tile: crofts (and,
	// under the old rules, the windmills and kilns they became).
	croft := func(h Hex) bool {
		home, ok := homes[h]
		return ok && (home.Trade == Croft || home.Trade == Farmstead || home.Trade == Forestry ||
			(home.Trade == Mine && !b.noMineLand) || (b.homeUpgrades && home.Trade != Quarry))
	}
	for t, by := range b.work {
		_, isHome := homes[t]
		_, isLand := cluster[t]
		if isHome || !isLand || !croft(by) || cluster[t] != cluster[by] {
			delete(b.work, t)
		}
	}
	// A croft's land is joined to it: drop what a change cut off, such as
	// land beyond a tile that became a croft of its own. (Not under the
	// old rules, which games saved by them were played by.)
	reach := map[Hex]bool{}
	for t, by := range b.work {
		if reach[t] || b.homeUpgrades {
			continue
		}
		seen := map[Hex]bool{by: true}
		for q := []Hex{by}; len(q) > 0; q = q[1:] {
			for _, n := range q[0].Neighbors() {
				if w, ok := b.work[n]; ok && w == by && !seen[n] {
					seen[n] = true
					reach[n] = true
					q = append(q, n)
				}
			}
		}
		if !seen[t] {
			delete(b.work, t)
		}
	}
	helpers := map[Hex]int{}
	for _, by := range b.work {
		helpers[by]++
	}
	// touches reports whether t is next to croft c or to land c works.
	touches := func(c, t Hex) bool {
		if b.homeUpgrades {
			return true
		}
		for _, n := range t.Neighbors() {
			if w, ok := b.work[n]; n == c || (ok && w == c) {
				return true
			}
		}
		return false
	}
	// When each croft was founded: its tile and a city beside it there.
	born := func(h Hex) int {
		t := b.since[h]
		for _, n := range h.Neighbors() {
			if nt, ok := b.tiles[n]; ok && nt == City {
				t = max(t, b.since[n])
			}
		}
		return t
	}
	var crofts []Hex
	for h := range homes {
		if croft(h) {
			crofts = append(crofts, h)
		}
	}
	when := make(map[Hex]int, len(crofts))
	for _, c := range crofts {
		when[c] = born(c)
	}
	slices.SortFunc(crofts, func(x, y Hex) int {
		return cmp.Or(cmp.Compare(when[x], when[y]), cmp.Compare(b.since[x], b.since[y]))
	})
	free := func(t Hex) bool {
		_, isHome := homes[t]
		_, taken := b.work[t]
		_, isLand := cluster[t]
		return isLand && !isHome && !taken
	}
	// Pair free land with crofts that have room and that it touches,
	// nearest pairs first (the older croft, then the older land, on a tie),
	// so land goes to the croft nearest it and no croft reaches past a
	// nearer one.
	for {
		var bestC, bestT Hex
		found := false
		for _, c := range crofts {
			if helpers[c] >= b.helpersOf(c) {
				continue
			}
			for _, t := range members[cluster[c]] {
				if !free(t) || !touches(c, t) {
					continue
				}
				if !found || cmp.Or(cmp.Compare(c.Distance(t), bestC.Distance(bestT)), cmp.Compare(b.since[t], b.since[bestT])) < 0 {
					bestC, bestT, found = c, t, true
				}
			}
		}
		if !found {
			break
		}
		b.work[bestT] = bestC
		helpers[bestC]++
	}
	b.cache = nil
}

// yield returns what the land tile at h produces each round. Only worked
// land yields: a homestead's own tile 2, and the tiles it also works 1
// (forests one more, as wood both builds and keeps the houses). A windmill
// grinds its grain to flour and a charcoal kiln burns its wood to charcoal,
// and a sawmill saws planks and sends a little wood on as it is:
// on the croft's land, or (in games under the old rules) on its own tile.
func (b *Board) yield(h Hex, homes map[Hex]Homestead, worked map[Hex]Hex) Goods {
	t, ok := b.tiles[h]
	if !ok {
		return Goods{}
	}
	_, isHome := homes[h]
	_, isWorked := worked[h]
	n := 0
	switch {
	case isHome:
		n = 2
	case isWorked:
		n = 1
	default:
		return Goods{}
	}
	if b.upgraded[h] {
		switch {
		case t == Grain:
			return one(ResFlour, 3)
		case t == Forest && b.sawmills[h]:
			return Goods{ResPlanks: 2, ResWood: 1}
		case t == Forest:
			return one(ResCharcoal, 3)
		case t == Mountain && b.noMineLand:
			return one(ResOre, n) // a mine
		case t == Mountain:
			return Goods{ResOre: 2, ResStone: 1} // a mine
		}
	}
	switch t {
	case Grain:
		return one(ResGrain, n)
	case Forest:
		return one(ResWood, n+1)
	case Mountain:
		if isWorked && !isHome {
			return one(ResStone, 2) // dug by a mine
		}
		return one(ResStone, n)
	}
	return Goods{}
}

// needs returns what a settlement of the given size needs each round,
// in whole units: every house (city tile) needs a grain and a wood, and in
// a village a stone as well; every town centre needs a flour and a plank
// (not in games from before sawmills: planks is false), and once there are
// two or more, a charcoal too.
//
// From a city up, every centre needs a tool as well, and from a royal city
// up an iron (not in games from before iron: iron is false).
//
// A town keeps up its palisade with a wood per centre, and from a city up
// its stone wall with a stone per centre instead (not in games from before
// walls: walls is false).
func needs(tiles, centres int, rank Rank, planks, iron, walls bool) Goods {
	g := Goods{ResGrain: tiles, ResWood: tiles}
	if tiles >= 3 {
		g[ResStone] = tiles
	}
	g[ResFlour] = centres
	if planks {
		g[ResPlanks] = centres
	}
	if iron && rank >= RankCity {
		g[ResTools] = centres
	}
	if iron && rank >= RankRoyalCity {
		g[ResIron] = centres
	}
	switch {
	case walls && rank >= RankCity:
		g[ResStone] += centres
	case walls && rank >= RankTown:
		g[ResWood] += centres
	}
	if centres >= 2 {
		g[ResCharcoal] = centres
	}
	return g
}

// TilePoints is what each city tile of the settlement s scores a round
// when it is fed: its rank's points, and one more for every town centre in
// it, so every centre is worth building. (Before the ladder, every rank
// scored one.)
func (b *Board) TilePoints(s Settlement) int {
	if b.oldPoints {
		return 1 + s.Centres
	}
	return s.Rank.Points() + s.Centres
}

// SettlementEconomy is how one settlement fared in a round.
type SettlementEconomy struct {
	Settlement
	Tiles []Hex // its city tiles
	Need  Goods // what it needs
	// TilePoints is what each of its tiles scores when it is fed.
	TilePoints int
	Got        Goods // what it had to use: its own yield and what it was sent
	Fed        bool  // whether every need was met
	// FromStore is what it took from the store to make up what it lacked.
	FromStore Goods
	// Points is what it scores this round: nothing unless it is fed.
	Points int
}

// Lacks returns what the settlement is short of.
func (s SettlementEconomy) Lacks() Goods {
	var g Goods
	for i := range g {
		g[i] = max(0, s.Need[i]-s.Got[i])
	}
	return g
}

// Economy is the outcome of one round.
type Economy struct {
	// Settlements, oldest first.
	Settlements []SettlementEconomy
	// Yield is what each land tile produces, and Serves which settlements
	// (indexes into Settlements) it goes to.
	Yield  map[Hex]Goods
	Serves map[Hex][]int
	// Surplus is what no settlement needed: it goes to the store.
	Surplus Goods
	// Drawn is what hungry settlements took from the store.
	Drawn Goods
	// Made is what the ironworks and smithies turned what was left over
	// into: what they used, less, and what they made (see Board.runWorks).
	Made Goods
	// Balance is the surplus less everything the settlements lacked, before
	// any of it was made up from the store. Negative counts are shortages.
	Balance Goods
	// Points is the round's score.
	Points int
}

// SettlementOf returns the settlement the city tile at h belongs to.
func (e Economy) SettlementOf(h Hex) (SettlementEconomy, bool) {
	for _, s := range e.Settlements {
		if slices.Contains(s.Tiles, h) {
			return s, true
		}
	}
	return SettlementEconomy{}, false
}

// Economy works out a round's production and needs on the board as it is.
// Its maps are shared: don't change them.
func (b *Board) Economy() Economy {
	c := b.cached()
	if c.econ == nil {
		e := b.economy()
		c.econ = &e
	}
	e := *c.econ
	e.Settlements = slices.Clone(e.Settlements) // FeedFrom changes them
	return e
}

func (b *Board) economy() Economy {
	e := Economy{Yield: map[Hex]Goods{}, Serves: map[Hex][]int{}}

	// The settlements, oldest first.
	group := map[Hex]int{}
	seen := map[Hex]bool{}
	for _, pt := range b.Tiles() {
		if pt.Type != City || seen[pt.Hex] {
			continue
		}
		tiles := b.Cluster(pt.Hex)
		for _, h := range tiles {
			seen[h] = true
		}
		s, _ := b.SettlementAt(pt.Hex)
		e.Settlements = append(e.Settlements, SettlementEconomy{Settlement: s, Tiles: tiles})
	}
	age := func(s SettlementEconomy) int {
		oldest := b.order[s.Tiles[0]]
		for _, h := range s.Tiles {
			oldest = min(oldest, b.order[h])
		}
		return oldest
	}
	slices.SortFunc(e.Settlements, func(a, c SettlementEconomy) int { return cmp.Compare(age(a), age(c)) })
	for i, s := range e.Settlements {
		for _, h := range s.Tiles {
			group[h] = i
		}
		e.Settlements[i].Need = needs(len(s.Tiles), s.Centres, s.Rank, !b.noPlanks, !b.noIron, !b.noWalls)
		e.Settlements[i].TilePoints = b.TilePoints(s.Settlement)
	}

	// Each land tile's yield goes to the closest settlements.
	homes := b.Homesteads()
	worked := b.WorkedBy()
	for _, pt := range b.Tiles() {
		if pt.Type == City {
			continue
		}
		y := b.yield(pt.Hex, homes, worked)
		e.Yield[pt.Hex] = y
		var closest []int
		best := -1
		for i, s := range e.Settlements {
			d := -1
			for _, h := range s.Tiles {
				if hd := pt.Hex.Distance(h); d < 0 || hd < d {
					d = hd
				}
			}
			switch {
			case best < 0 || d < best:
				best, closest = d, []int{i}
			case d == best:
				closest = append(closest, i)
			}
		}
		if len(closest) == 0 {
			e.Surplus = e.Surplus.Add(y)
			continue
		}
		e.Serves[pt.Hex] = closest
		for _, r := range Resources() {
			share, rest := y[r]/len(closest), y[r]%len(closest)
			for k, i := range closest {
				n := share
				if k < rest {
					n++ // what doesn't split evenly goes to the oldest first
				}
				e.Settlements[i].Got[r] += n
			}
		}
	}

	// Left-overs travel along the roads to settlements that lack them.
	tilesOf := make([][]Hex, len(e.Settlements))
	for i, st := range e.Settlements {
		tilesOf[i] = st.Tiles
	}
	links := b.settlementLinks(group, tilesOf)
	for _, r := range Resources() {
		for i := range e.Settlements {
			spare := e.Settlements[i].Got[r] - e.Settlements[i].Need[r]
			for _, j := range links[i] {
				if spare <= 0 {
					break
				}
				lack := e.Settlements[j].Need[r] - e.Settlements[j].Got[r]
				if lack <= 0 {
					continue
				}
				n := min(spare, lack)
				spare -= n
				e.Settlements[i].Got[r] -= n
				e.Settlements[j].Got[r] += n
			}
		}
	}

	for i := range e.Settlements {
		s := &e.Settlements[i]
		for _, r := range Resources() {
			if spare := s.Got[r] - s.Need[r]; spare > 0 {
				e.Surplus[r] += spare
			}
		}
		e.Balance = e.Balance.Sub(s.Lacks())
		if s.Got.Covers(s.Need) {
			e.feed(s)
		}
	}
	e.Balance = e.Balance.Add(e.Surplus)
	return e
}

func (e *Economy) feed(s *SettlementEconomy) {
	s.Fed = true
	s.Points = len(s.Tiles) * s.TilePoints
	e.Points += s.Points
}

// FeedFrom makes up what hungry settlements lack from the store, oldest
// first, as far as the store and this round's surplus go. A settlement is
// fed only if all it lacks can be made up; otherwise it takes nothing. The
// store never goes below zero.
func (e *Economy) FeedFrom(store Goods) {
	pool := store.Add(e.Surplus)
	for i := range e.Settlements {
		s := &e.Settlements[i]
		if s.Fed {
			continue
		}
		lack := s.Lacks()
		if !pool.Covers(lack) {
			continue
		}
		pool = pool.Sub(lack)
		s.FromStore = lack
		e.Drawn = e.Drawn.Add(lack)
		e.feed(s)
	}
}

// settlementLinks returns, for each settlement, the other settlements it
// is joined to by main roads, nearest first.
func (b *Board) settlementLinks(group map[Hex]int, tilesOf [][]Hex) [][]int {
	ways := b.Ways()
	out := make([][]int, len(tilesOf))
	for i := range tilesOf {
		dist := map[Hex]int{}
		queue := slices.Clone(tilesOf[i])
		for _, h := range queue {
			dist[h] = 0
		}
		reached := map[int]int{}
		for len(queue) > 0 {
			h := queue[0]
			queue = queue[1:]
			for d, nb := range h.Neighbors() {
				if !ways[h].Road[d] {
					continue
				}
				if _, seen := dist[nb]; seen {
					continue
				}
				dist[nb] = dist[h] + 1
				if g, ok := group[nb]; ok && g != i {
					if _, ok := reached[g]; !ok {
						reached[g] = dist[nb]
					}
					// Carry on through it: its streets join its roads.
					for _, t := range tilesOf[g] {
						if _, seen := dist[t]; !seen {
							dist[t] = dist[nb]
							queue = append(queue, t)
						}
					}
					continue
				}
				queue = append(queue, nb)
			}
		}
		for g := range reached {
			out[i] = append(out[i], g)
		}
		slices.SortFunc(out[i], func(a, c int) int { return cmp.Or(cmp.Compare(reached[a], reached[c]), cmp.Compare(a, c)) })
	}
	return out
}
