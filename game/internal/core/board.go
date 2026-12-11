package core

import (
	"cmp"
	"maps"
	"slices"
)

// Board holds the tiles placed on the hex grid.
type Board struct {
	tiles map[Hex]TileType
	// order[h] is when the tile at h was first placed (0, 1, 2, ...), so
	// what a town builds can go to its oldest parts and stay put as it grows.
	order map[Hex]int
	// since[h] is when the tile at h became what it is: placed, or built
	// over by a city. clock is the time the next change happens at.
	since map[Hex]int
	clock int
	// work holds who works which land besides the homesteads' own tiles:
	// the croft each worked field or forest belongs to. It is kept up to
	// date as the board changes (see settleWork), so it stays put.
	work map[Hex]Hex
	// upgraded holds the tiles that have been upgraded: a field to a
	// windmill, a forest to a charcoal kiln, a city to a town centre.
	upgraded map[Hex]bool
	// homeUpgrades is set for games under the old rules, where a croft's
	// own tile was upgraded and became a windmill or kiln homestead. Under
	// the current rules an upgraded tile is always a workshop, worked by a
	// croft beside it, even when a city grows up next to it.
	homeUpgrades bool
	// oldPoints is set for games from before the rank ladder, where a city
	// tile scored 1 + its settlement's town centres, whatever its rank.
	oldPoints bool
	// noPlanks is set for games from before sawmills, whose towns need no
	// planks.
	noPlanks bool
	// sawmills are the forests upgraded to sawmills rather than kilns.
	sawmills map[Hex]bool
	// noIron is set for games from before iron (see iron.go), noWalls for
	// games from before walls (see walls.go).
	noIron, noWalls bool
	// noMineLand is set for games from before mines worked a second
	// mountain and dug stone too.
	noMineLand bool
	// ironworks are the kilns upgraded to ironworks, grown the crofts grown
	// into farmsteads and forestries.
	ironworks, grown map[Hex]bool
	// built[h] is when the tile at h was last upgraded (counted by
	// builds), so the workshop built last is known (see BuildOver).
	built  map[Hex]int
	builds int
	// noMovingCrofts is set for games from before a croft built over by a
	// city moved onto its land beside it.
	noMovingCrofts bool
	// canals are the tiles with a canal through them, laid where land
	// would have shut a harbour off from the sea (see harbour.go).
	canals map[Hex]CanalWay
	// roads are the main roads, laid as settlements appear (see roads.go),
	// and linked the city tiles they join into the network.
	roads  map[Hex]Way
	linked map[Hex]bool
	// cache holds what is worked out from the tiles (roads with paths,
	// homesteads, towns, the economy) until the board changes.
	cache *boardCache
}

type boardCache struct {
	tiles  []PlacedTile
	ways   map[Hex]Way
	homes  map[Hex]Homestead
	worked map[Hex]Hex
	towns  []Town
	econ   *Economy
	// sea is the water open to the sea, harbours each town centre's.
	sea      map[Hex]bool
	harbours map[Hex][]Hex
	ramparts map[Hex]Rampart
}

func (b *Board) cached() *boardCache {
	if b.cache == nil {
		b.cache = &boardCache{}
	}
	return b.cache
}

// NewBoard returns an empty board.
func NewBoard() *Board {
	return &Board{
		tiles:     make(map[Hex]TileType),
		order:     make(map[Hex]int),
		since:     make(map[Hex]int),
		work:      make(map[Hex]Hex),
		upgraded:  make(map[Hex]bool),
		sawmills:  make(map[Hex]bool),
		ironworks: make(map[Hex]bool),
		grown:     make(map[Hex]bool),
		built:     make(map[Hex]int),
		canals:    make(map[Hex]CanalWay),
		roads:     make(map[Hex]Way),
		linked:    make(map[Hex]bool),
	}
}

// Place puts a tile at h, with a canal through it if it would otherwise
// shut a harbour off from the sea. Replacing a tile already there (only
// done in tests) leaves the roads as they were; see BuildOver.
func (b *Board) Place(h Hex, t TileType) {
	_, built := b.tiles[h]
	if !built {
		b.order[h] = len(b.order)
		if t != Mountain && b.NeedsCanal(h) {
			b.canals[h] = b.canalWay(h)
		}
	}
	b.since[h] = b.clock
	b.clock++
	b.tiles[h] = t
	b.cache = nil
	if !built {
		b.rerouteCanals(h)
	}
	b.layRoads(h)
	b.settleWork()
}

// BuildOver replaces the tile at h with one of type t, as when a town
// grows over a field: it loses any upgrade, keeps its age, and the roads
// already laid stay (one through it now runs into the town). A croft there
// moves onto its land beside the town (see Moved).
func (b *Board) BuildOver(h Hex, t TileType) Moved {
	if _, ok := b.tiles[h]; !ok {
		return Moved{}
	}
	home, isHome := b.Homesteads()[h]
	moves := !b.noMovingCrofts && isHome && (home.Trade == Croft || home.Trade == Farmstead || home.Trade == Forestry)
	grown := b.grown[h]
	var land []Hex
	if moves {
		for x, by := range b.work {
			if by == h {
				land = append(land, x)
			}
		}
	}
	delete(b.upgraded, h)
	delete(b.sawmills, h)
	delete(b.ironworks, h)
	delete(b.grown, h)
	delete(b.built, h)
	b.Place(h, t)
	if !moves {
		return Moved{}
	}
	return b.moveCroft(h, home.Trade, grown, land)
}

// Moved is what became of a croft a city was built over. It moves onto
// land it worked that a city is now beside, the nearest such (the older on
// a tie), taking its farmstead or forestry with it. Should all that land
// be workshops, and the croft was grown or some of its land would go
// unworked, the workshop built last makes room: it moves onto the nearest
// of the croft's land that isn't a workshop, and the croft onto its tile.
// With no such land left the workshop is taken down instead, and what it
// cost is refunded. A farmstead or forestry with nowhere to go is given
// up, and refunded.
type Moved struct {
	// To is where the croft went, if Moved.
	To    Hex
	Moved bool
	// Shop is the workshop that moved to ShopTo to make room; NoTrade for
	// none.
	Shop   Trade
	ShopTo Hex
	// Lost is the workshop taken down, or the farmstead or forestry given
	// up, at LostAt; NoTrade for none. Refund is what it cost.
	Lost   Trade
	LostAt Hex
	Refund Goods
}

func (b *Board) moveCroft(from Hex, trade Trade, grown bool, land []Hex) Moved {
	homes, worked := b.Homesteads(), b.WorkedBy()
	var spots, shops []Hex
	unworked := false
	for _, x := range land {
		switch home, ok := homes[x]; {
		case ok && home.Trade == Croft:
			spots = append(spots, x)
		case ok:
			shops = append(shops, x)
		}
		if _, ok := worked[x]; !ok {
			unworked = true
		}
	}
	slices.SortFunc(spots, func(x, y Hex) int {
		return cmp.Or(cmp.Compare(from.Distance(x), from.Distance(y)), cmp.Compare(b.since[x], b.since[y]))
	})
	var m Moved
	switch {
	case len(spots) > 0:
		m.To, m.Moved = spots[0], true
	case len(shops) > 0 && (grown || unworked):
		x := slices.MaxFunc(shops, func(x, y Hex) int { return cmp.Compare(b.built[x], b.built[y]) })
		m = Moved{To: x, Moved: true}
		var room []Hex
		for _, y := range land {
			if _, isHome := homes[y]; !isHome && !b.upgraded[y] {
				room = append(room, y)
			}
		}
		if len(room) > 0 {
			y := slices.MinFunc(room, func(y, z Hex) int {
				return cmp.Or(cmp.Compare(x.Distance(y), x.Distance(z)), cmp.Compare(b.since[y], b.since[z]))
			})
			m.Shop, m.ShopTo = homes[x].Trade, y
			b.upgraded[y], b.built[y] = true, b.built[x]
			if b.sawmills[x] {
				b.sawmills[y] = true
			}
			if b.ironworks[x] {
				b.ironworks[y] = true
			}
		} else {
			m.Lost, m.LostAt, m.Refund = homes[x].Trade, x, b.workshopCost(x)
		}
		delete(b.upgraded, x)
		delete(b.sawmills, x)
		delete(b.ironworks, x)
		delete(b.built, x)
	case grown:
		return Moved{Lost: trade, LostAt: from, Refund: GrowCost}
	default:
		return Moved{}
	}
	if grown {
		b.grown[m.To] = true
	}
	b.cache = nil
	b.settleWork()
	return m
}

// workshopCost is what the workshop at h cost to build.
func (b *Board) workshopCost(h Hex) Goods {
	switch {
	case b.sawmills[h]:
		return SawmillCost
	case b.ironworks[h]:
		return UpgradeCost(Forest).Add(IronworksCost)
	}
	return UpgradeCost(b.tiles[h])
}

// At returns the tile at h and whether there is one.
func (b *Board) At(h Hex) (TileType, bool) {
	t, ok := b.tiles[h]
	return t, ok
}

// SameNeighbors reports, for each direction (East, NorthEast, ...), whether
// the neighbor there has the same tile type as the tile at h.
func (b *Board) SameNeighbors(h Hex) [6]bool {
	var out [6]bool
	t, ok := b.tiles[h]
	if !ok {
		return out
	}
	for i, n := range h.Neighbors() {
		nt, ok := b.tiles[n]
		out[i] = ok && nt == t
	}
	return out
}

// IsRinged reports whether the tile at h is a city with cities on all six
// sides: one that may be upgraded to a town centre.
func (b *Board) IsRinged(h Hex) bool {
	if t, ok := b.tiles[h]; !ok || t != City {
		return false
	}
	return b.SameNeighbors(h) == [6]bool{true, true, true, true, true, true}
}

// IsTown reports whether the tile at h is a town centre: a city ringed by
// cities (or a harbour town's, see CanBeCentre) that has been upgraded.
func (b *Board) IsTown(h Hex) bool { return b.upgraded[h] && b.CanBeCentre(h) }

// Upgrade marks the tile at h as upgraded (see Game.Place for the rules).
func (b *Board) Upgrade(h Hex) {
	if _, ok := b.tiles[h]; ok {
		b.upgraded[h] = true
		b.built[h] = b.builds
		b.builds++
		b.cache = nil
		b.settleWork()
	}
}

// BuildSawmill upgrades the forest at h to a sawmill (see
// Game.BuildSawmill for the rules).
func (b *Board) BuildSawmill(h Hex) {
	if t, ok := b.tiles[h]; ok && t == Forest {
		b.sawmills[h] = true
		b.Upgrade(h)
	}
}

// IsSawmill reports whether the forest at h has been upgraded to a
// sawmill.
func (b *Board) IsSawmill(h Hex) bool { return b.sawmills[h] }

// Upgraded reports whether the tile at h has been upgraded.
func (b *Board) Upgraded(h Hex) bool { return b.upgraded[h] }

// Len returns the number of placed tiles.
func (b *Board) Len() int { return len(b.tiles) }

// PlacedTile is a tile together with its position.
type PlacedTile struct {
	Hex  Hex
	Type TileType
}

// Tiles returns all placed tiles in a stable order (top to bottom, then left
// to right), which is also a correct back-to-front drawing order.
//
// The slice is shared: don't change it.
func (b *Board) Tiles() []PlacedTile {
	c := b.cached()
	if c.tiles == nil {
		c.tiles = b.sortedTiles()
	}
	return c.tiles
}

func (b *Board) sortedTiles() []PlacedTile {
	out := make([]PlacedTile, 0, len(b.tiles))
	for h, t := range b.tiles {
		out = append(out, PlacedTile{h, t})
	}
	slices.SortFunc(out, func(a, b PlacedTile) int { return compareHex(a.Hex, b.Hex) })
	return out
}

// compareHex orders hexes top to bottom, then left to right.
func compareHex(a, b Hex) int {
	return cmp.Or(cmp.Compare(a.R, b.R), cmp.Compare(a.Q, b.Q))
}

// Clone returns an independent copy of the board, for trying out a move
// (such as previewing a placement) without changing the real one.
func (b *Board) Clone() *Board {
	return &Board{
		tiles:          maps.Clone(b.tiles),
		order:          maps.Clone(b.order),
		since:          maps.Clone(b.since),
		clock:          b.clock,
		work:           maps.Clone(b.work),
		upgraded:       maps.Clone(b.upgraded),
		canals:         maps.Clone(b.canals),
		homeUpgrades:   b.homeUpgrades,
		oldPoints:      b.oldPoints,
		noPlanks:       b.noPlanks,
		sawmills:       maps.Clone(b.sawmills),
		noIron:         b.noIron,
		noWalls:        b.noWalls,
		noMineLand:     b.noMineLand,
		ironworks:      maps.Clone(b.ironworks),
		grown:          maps.Clone(b.grown),
		built:          maps.Clone(b.built),
		builds:         b.builds,
		noMovingCrofts: b.noMovingCrofts,
		roads:          maps.Clone(b.roads),
		linked:         maps.Clone(b.linked),
	}
}
