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
// A settlement that has grown into a town needs more than its crofts can
// give: its oldest farm neighbor becomes a windmill with the miller's
// cottage and a grain store, and its oldest forest neighbor a charcoal kiln
// (kolmila) with the collier's hut and a charcoal shed.

// Trade is the work done at a homestead.
type Trade uint8

const (
	NoTrade      Trade = iota
	Croft              // torp
	Windmill           // väderkvarn
	CharcoalKiln       // kolmila
	Quarry             // stenbrott
)

var tradeNames = [...]string{"", "Croft", "Windmill", "Charcoal kiln", "Quarry"}

func (t Trade) String() string { return tradeNames[t] }

// Homestead is the work buildings on a countryside tile.
type Homestead struct {
	Trade Trade
	// Dir is the direction of the settlement it belongs to; the homestead
	// stands on that side of its tile.
	Dir int
}

// Homesteads returns the homestead on every countryside tile that has one.
func (b *Board) Homesteads() map[Hex]Homestead {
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
	towns := make([]bool, n)
	for _, t := range b.Towns() {
		towns[group[t.Centres[0]]] = true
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
		trade := Croft
		if b.tiles[h] == Mountain {
			trade = Quarry
		}
		out[h] = Homestead{trade, d}
	}
	// Each town's windmill and charcoal kiln.
	for g, isTown := range towns {
		if !isTown {
			continue
		}
		for _, want := range []struct {
			land  TileType
			trade Trade
		}{{Grain, Windmill}, {Forest, CharcoalKiln}} {
			for _, h := range land {
				d, ok := toward(h, g)
				if !ok || b.tiles[h] != want.land || out[h].Trade != Croft {
					continue
				}
				out[h] = Homestead{want.trade, d}
				break
			}
		}
	}
	return out
}
