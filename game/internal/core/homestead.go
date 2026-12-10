package core

import (
	"cmp"
	"slices"
)

// Settlements reach out into the land around them. Every farm, forest or
// mountain tile next to a city tile gets a homestead: the place where its
// work is done, never on its own but with a cottage for the people who do
// it and somewhere to store what they make.
//
//	farm or forest  croft (torp): a cottage and a barn, with a bit of the
//	                other kind of land – a field in the forest, a stand of
//	                trees by the field
//	mountain        quarry: the stonecutter's cottage and a tool shed
//
// The land a croft works can be upgraded (by playing a card of its kind on
// it): a field to a windmill with the miller's cottage and a grain store, a
// forest to a charcoal kiln (kolmila) with the collier's hut and a charcoal
// shed (see Workshops). Should no croft be left to work it, one beside a
// city becomes a homestead of its own, working only its own tile. In games
// under the old rules the croft's own tile was upgraded instead, and
// became the windmill or kiln.

// Trade is the work done at a homestead.
type Trade uint8

const (
	NoTrade      Trade = iota
	Croft              // torp
	Windmill           // väderkvarn
	CharcoalKiln       // kolmila
	Quarry             // stenbrott
	Sawmill            // sågverk
	Mine               // gruva
	Ironworks          // bruk
	Farmstead          // gård: a farm croft grown with tools
	Forestry           // skogsgård: a forest croft grown with tools
)

var tradeNames = [...]string{"", "Croft", "Windmill", "Charcoal kiln", "Quarry", "Sawmill", "Mine", "Ironworks", "Farmstead", "Forestry"}

func (t Trade) String() string { return tradeNames[t] }

// Homestead is the work buildings on a countryside tile.
type Homestead struct {
	Trade Trade
	// Dir is the direction of the settlement it belongs to; the homestead
	// stands on that side of its tile.
	Dir int
}

// Homesteads returns the homestead on every countryside tile that has one.
// The map is shared: don't change it.
func (b *Board) Homesteads() map[Hex]Homestead {
	c := b.cached()
	if c.homes == nil {
		c.homes = b.homesteads()
	}
	return c.homes
}

func (b *Board) homesteads() map[Hex]Homestead {
	// Number the settlements (groups of joined city tiles).
	group := map[Hex]int{}
	n := 0
	for _, pt := range b.Tiles() {
		if pt.Type != City {
			continue
		}
		if _, ok := group[pt.Hex]; ok {
			continue
		}
		for _, h := range b.Cluster(pt.Hex) {
			group[h] = n
		}
		n++
	}
	// Countryside tiles, oldest first.
	var land []Hex
	for _, pt := range b.Tiles() {
		if pt.Type != City {
			land = append(land, pt.Hex)
		}
	}
	slices.SortFunc(land, func(a, c Hex) int { return cmp.Compare(b.order[a], b.order[c]) })

	// toward returns the direction from h to its oldest city neighbor in
	// settlement g (any settlement for g < 0).
	toward := func(h Hex, g int) (int, bool) {
		dir, age := -1, 0
		for d, nb := range h.Neighbors() {
			ng, ok := group[nb]
			if !ok || (g >= 0 && ng != g) {
				continue
			}
			if dir < 0 || b.order[nb] < age {
				dir, age = d, b.order[nb]
			}
		}
		return dir, dir >= 0
	}

	out := map[Hex]Homestead{}
	for _, h := range land {
		d, ok := toward(h, -1)
		if !ok {
			continue
		}
		// Under the current rules a windmill or kiln is a workshop, worked
		// by a croft. Only when none works it does its miller or collier
		// move in beside the city, and it works itself.
		if _, byCroft := b.work[h]; b.upgraded[h] && !b.homeUpgrades && byCroft {
			continue
		}
		trade := Croft
		switch {
		case b.tiles[h] == Mountain && b.upgraded[h]:
			trade = Mine
		case b.tiles[h] == Mountain:
			trade = Quarry
		case b.grown[h] && b.tiles[h] == Grain:
			trade = Farmstead
		case b.grown[h] && b.tiles[h] == Forest:
			trade = Forestry
		case b.upgraded[h] && b.tiles[h] == Grain:
			trade = Windmill
		case b.upgraded[h] && b.sawmills[h]:
			trade = Sawmill
		case b.upgraded[h] && b.ironworks[h]:
			trade = Ironworks
		case b.upgraded[h] && b.tiles[h] == Forest:
			trade = CharcoalKiln
		}
		out[h] = Homestead{trade, d}
	}
	return out
}

// Workshops returns the windmills and charcoal kilns built on land a croft
// works (see Game.Place), each facing the croft: Dir is the way towards
// it. One whose land nobody works any more is left out.
func (b *Board) Workshops() map[Hex]Homestead {
	homes, worked := b.Homesteads(), b.WorkedBy()
	out := map[Hex]Homestead{}
	for h := range b.upgraded {
		if _, isHome := homes[h]; isHome {
			continue
		}
		trade := Windmill
		switch b.tiles[h] {
		case Grain:
		case Forest:
			trade = CharcoalKiln
			if b.sawmills[h] {
				trade = Sawmill
			}
			if b.ironworks[h] {
				trade = Ironworks
			}
		default:
			continue
		}
		by, ok := worked[h]
		if !ok {
			continue
		}
		dir := 0
		for d, n := range h.Neighbors() {
			if n.Distance(by) < h.Neighbors()[dir].Distance(by) {
				dir = d
			}
		}
		out[h] = Homestead{trade, dir}
	}
	return out
}
