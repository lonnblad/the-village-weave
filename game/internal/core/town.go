package core

import (
	"cmp"
	"maps"
	"slices"
)

// Towns grow in milestones. A city ringed by cities on all six sides can
// be upgraded to a town centre (see IsTown), and neighboring centres make
// up one town. The
// more centres a town has, the more it builds:
//
//	1 centre     market town (köping): a church, an inn and a general store
//	2–3 centres  town (stad): a bakery and a smithy
//	4–6 centres  city: a town hall on a large square, an apothecary, a school
//	7+ centres   large town: another church for every six centres
//
// Landmarks go to the town's oldest centres first, so a building stays
// where it was built as the town grows. Only the town hall looks for the
// town's heart: the centre with the most town neighbors.

// Landmark is a building that marks how far a town has grown.
type Landmark uint8

const (
	NoLandmark Landmark = iota
	Church              // kyrka
	Inn                 // gästgiveri
	Store               // handelsbod
	Bakery              // bageri
	Smithy              // smedja
	TownHall            // rådhus, on the large square (stortorg)
	Apothecary          // apotek
	School              // skola
)

var landmarkNames = [...]string{"", "Church", "Inn", "General store", "Bakery", "Smithy", "Town hall", "Apothecary", "School"}

func (l Landmark) String() string { return landmarkNames[l] }

// MaxShops is how many shops a town centre can hold.
const MaxShops = 3

// TownSite is what a town centre holds besides ordinary houses: at most one
// large landmark standing on its own ground (a church, or the town hall on
// its square) and a few shops in ordinary house plots.
type TownSite struct {
	Hall  Landmark
	Shops [MaxShops]Landmark
}

// Has reports whether the site holds l.
func (s TownSite) Has(l Landmark) bool {
	return s.Hall == l || slices.Contains(s.Shops[:], l)
}

func (s *TownSite) addShop(l Landmark) bool {
	for i, x := range s.Shops {
		if x == NoLandmark {
			s.Shops[i] = l
			return true
		}
	}
	return false
}

// Town is a group of neighboring town centres.
type Town struct {
	// Centres are the town's centres, oldest first.
	Centres []Hex
	// Sites says what each centre holds.
	Sites map[Hex]TownSite
}

// Rank is how far the town has grown (see ladder.go).
func (t Town) Rank() Rank { return townRank(len(t.Centres)) }

// Title names how far the town has grown.
func (t Town) Title() string { return t.Rank().String() }

// Towns returns the board's towns, each with its landmarks placed. They
// are shared: don't change them.
func (b *Board) Towns() []Town {
	c := b.cached()
	if c.towns == nil {
		c.towns = b.towns()
		if c.towns == nil {
			c.towns = []Town{}
		}
	}
	return c.towns
}

func (b *Board) towns() []Town {
	seen := map[Hex]bool{}
	var towns []Town
	for _, pt := range b.Tiles() {
		if seen[pt.Hex] || !b.IsTown(pt.Hex) {
			continue
		}
		// Gather the centres joined to this one.
		var centres []Hex
		queue := []Hex{pt.Hex}
		seen[pt.Hex] = true
		for len(queue) > 0 {
			h := queue[0]
			queue = queue[1:]
			centres = append(centres, h)
			for _, n := range h.Neighbors() {
				if !seen[n] && b.IsTown(n) {
					seen[n] = true
					queue = append(queue, n)
				}
			}
		}
		slices.SortFunc(centres, func(a, c Hex) int { return cmp.Compare(b.order[a], b.order[c]) })
		towns = append(towns, b.plan(centres))
	}
	return towns
}

// TownAt returns the town that the centre at h belongs to.
func (b *Board) TownAt(h Hex) (Town, bool) {
	for _, t := range b.Towns() {
		if _, ok := t.Sites[h]; ok {
			return t, true
		}
	}
	return Town{}, false
}

// TownSites returns what every town centre on the board holds.
func (b *Board) TownSites() map[Hex]TownSite {
	out := map[Hex]TownSite{}
	for _, t := range b.Towns() {
		for h, s := range t.Sites {
			out[h] = s
		}
	}
	return out
}

// plan places a town's landmarks on its centres (given oldest first).
func (b *Board) plan(centres []Hex) Town {
	t := Town{Centres: centres, Sites: map[Hex]TownSite{}}
	for _, h := range centres {
		t.Sites[h] = TownSite{}
	}
	n := len(centres)
	// shop puts a shop on the first centre from start (in age order) that
	// has room for it.
	shop := func(l Landmark, start int) {
		for i := range n {
			h := centres[(start+i)%n]
			s := t.Sites[h]
			if s.addShop(l) {
				t.Sites[h] = s
				return
			}
		}
	}
	hall := func(h Hex, l Landmark) {
		s := t.Sites[h]
		s.Hall = l
		t.Sites[h] = s
	}

	// Market town: the church, inn and store on the first centre.
	hall(centres[0], Church)
	shop(Inn, 0)
	shop(Store, 0)
	if n >= 2 {
		shop(Bakery, 1)
		shop(Smithy, 1)
	}
	if n >= 4 {
		// The town hall at the town's heart, where the most centres meet.
		heart := -1
		best := -1
		for i, h := range centres {
			if t.Sites[h].Hall != NoLandmark {
				continue
			}
			k := 0
			for _, nb := range h.Neighbors() {
				if _, ok := t.Sites[nb]; ok {
					k++
				}
			}
			if k > best {
				heart, best = i, k
			}
		}
		hall(centres[heart], TownHall)
		shop(Apothecary, heart)
		shop(School, heart)
	}
	// Another church for every six centres beyond the first, as far as
	// possible from the churches already built.
	for churches := 1; churches < 1+(n-1)/6; churches++ {
		far, farDist := -1, -1
		for i, h := range centres {
			if t.Sites[h].Hall != NoLandmark {
				continue
			}
			d := n
			for _, o := range centres {
				if t.Sites[o].Hall == Church {
					d = min(d, h.Distance(o))
				}
			}
			if d > farDist {
				far, farDist = i, d
			}
		}
		if far < 0 {
			break
		}
		hall(centres[far], Church)
	}
	return t
}

// Cluster returns the tiles joined to the one at h by tiles of the same
// type, h's included, in drawing order.
func (b *Board) Cluster(h Hex) []Hex {
	t, ok := b.tiles[h]
	if !ok {
		return nil
	}
	seen := map[Hex]bool{h: true}
	queue := []Hex{h}
	for len(queue) > 0 {
		x := queue[0]
		queue = queue[1:]
		for _, n := range x.Neighbors() {
			if nt, ok := b.tiles[n]; ok && nt == t && !seen[n] {
				seen[n] = true
				queue = append(queue, n)
			}
		}
	}
	out := slices.Collect(maps.Keys(seen))
	slices.SortFunc(out, compareHex)
	return out
}

// Settlement describes a group of joined city tiles.
type Settlement struct {
	Rank    Rank
	Level   string // its rank's name: Hamlet, Village, Market town, Town, City or Royal city
	Tiles   int    // city tiles in the group
	Centres int    // town centres among them
}

// SettlementAt describes the settlement that the city tile at h is part of.
// One or two city tiles make a hamlet, three or more a village; once it has
// a town centre, its largest town sets its rank (see ladder.go).
func (b *Board) SettlementAt(h Hex) (Settlement, bool) {
	if t, ok := b.tiles[h]; !ok || t != City {
		return Settlement{}, false
	}
	tiles := b.Cluster(h)
	s := Settlement{Rank: RankVillage, Tiles: len(tiles)}
	if len(tiles) <= 2 {
		s.Rank = RankHamlet
	}
	in := map[Hex]bool{}
	for _, x := range tiles {
		in[x] = true
	}
	largest := 0
	for _, town := range b.Towns() {
		if !in[town.Centres[0]] {
			continue
		}
		s.Centres += len(town.Centres)
		if len(town.Centres) > largest {
			largest = len(town.Centres)
			s.Rank = town.Rank()
		}
	}
	s.Level = s.Rank.String()
	return s, true
}
