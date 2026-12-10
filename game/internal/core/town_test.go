package core

import "testing"

// grow places the given town centres in order, each with the cities around
// it, and upgrades them, so they become town centres in that order of age.
func grow(b *Board, centres ...Hex) {
	for _, c := range centres {
		if _, ok := b.At(c); !ok {
			b.Place(c, City)
		}
		for _, n := range c.Neighbors() {
			if _, ok := b.At(n); !ok {
				b.Place(n, City)
			}
		}
		b.Upgrade(c)
	}
}

func count(t Town, l Landmark) int {
	k := 0
	for _, s := range t.Sites {
		if s.Hall == l {
			k++
		}
		for _, x := range s.Shops {
			if x == l {
				k++
			}
		}
	}
	return k
}

func onlyTown(t *testing.T, b *Board) Town {
	t.Helper()
	towns := b.Towns()
	if len(towns) != 1 {
		t.Fatalf("got %d towns, want 1", len(towns))
	}
	return towns[0]
}

func TestMarketTown(t *testing.T) {
	b := NewBoard()
	grow(b, Hex{})
	town := onlyTown(t, b)
	if town.Title() != "Market town" {
		t.Errorf("title = %q", town.Title())
	}
	s := town.Sites[Hex{}]
	if s.Hall != Church || !s.Has(Inn) || !s.Has(Store) {
		t.Errorf("site = %+v, want a church, an inn and a store", s)
	}
}

func TestTownLandmarksStayWithTheOldestCentres(t *testing.T) {
	first, second := Hex{Q: 2, R: 0}, Hex{Q: 1, R: 0}
	b := NewBoard()
	grow(b, first, second)
	town := onlyTown(t, b)
	if town.Title() != "Town" || len(town.Centres) != 2 || town.Centres[0] != first {
		t.Fatalf("town = %+v", town)
	}
	if town.Sites[first].Hall != Church {
		t.Errorf("church should stay on the first centre: %+v", town.Sites)
	}
	if s := town.Sites[second]; !s.Has(Bakery) || !s.Has(Smithy) {
		t.Errorf("second centre = %+v, want a bakery and a smithy", s)
	}

	// Growing further never moves them.
	grow(b, Hex{Q: 0, R: 0}, Hex{Q: 1, R: 1})
	town = onlyTown(t, b)
	if town.Sites[first].Hall != Church || !town.Sites[second].Has(Bakery) {
		t.Errorf("landmarks moved: %+v", town.Sites)
	}
}

func TestCityGetsOneTownHallAtItsHeart(t *testing.T) {
	b := NewBoard()
	// A rhombus of four centres; the two in the middle meet three others.
	grow(b, Hex{Q: 0, R: 0}, Hex{Q: 1, R: 0}, Hex{Q: 0, R: 1}, Hex{Q: 1, R: 1})
	town := onlyTown(t, b)
	if town.Title() != "City" {
		t.Errorf("title = %q", town.Title())
	}
	for _, l := range []Landmark{Church, TownHall, Inn, Store, Bakery, Smithy, Apothecary, School} {
		if got := count(town, l); got != 1 {
			t.Errorf("%v: %d, want 1", l, got)
		}
	}
	for h, s := range town.Sites {
		if s.Hall == TownHall && h != (Hex{Q: 1, R: 0}) && h != (Hex{Q: 0, R: 1}) {
			t.Errorf("town hall at %v, want one of the two middle centres", h)
		}
	}
}

func TestLargeTownBuildsAnotherChurchFarAway(t *testing.T) {
	b := NewBoard()
	var centres []Hex
	for q := -1; q <= 1; q++ {
		for r := -1; r <= 1; r++ {
			if h := (Hex{Q: q, R: r}); h.Distance(Hex{}) <= 1 {
				centres = append(centres, h)
			}
		}
	}
	grow(b, centres...)
	town := onlyTown(t, b)
	if len(town.Centres) != 7 || town.Title() != "Royal city" {
		t.Fatalf("centres = %d, title = %q", len(town.Centres), town.Title())
	}
	var churches []Hex
	for h, s := range town.Sites {
		if s.Hall == Church {
			churches = append(churches, h)
		}
	}
	if len(churches) != 2 || churches[0].Distance(churches[1]) < 2 {
		t.Errorf("churches = %v, want two far apart", churches)
	}
}

func TestSeparateTownsEachGetAChurch(t *testing.T) {
	b := NewBoard()
	grow(b, Hex{}, Hex{Q: 5, R: 0})
	if towns := b.Towns(); len(towns) != 2 {
		t.Fatalf("got %d towns", len(towns))
	}
	sites := b.TownSites()
	if sites[Hex{}].Hall != Church || sites[Hex{Q: 5}].Hall != Church {
		t.Errorf("sites = %+v", sites)
	}
}

func TestSettlementLevels(t *testing.T) {
	b := NewBoard()
	b.Place(Hex{}, City)
	b.Place(Hex{Q: 1}, City)
	b.Place(Hex{Q: 5}, Forest)
	if s, _ := b.SettlementAt(Hex{}); s.Level != "Hamlet" || s.Tiles != 2 {
		t.Errorf("two cities = %+v", s)
	}
	b.Place(Hex{Q: 2}, City)
	if s, _ := b.SettlementAt(Hex{Q: 2}); s.Level != "Village" || s.Tiles != 3 {
		t.Errorf("three cities = %+v", s)
	}
	if _, ok := b.SettlementAt(Hex{Q: 5}); ok {
		t.Error("a forest is not a settlement")
	}
	b = NewBoard()
	grow(b, Hex{}, Hex{Q: 1})
	s, _ := b.SettlementAt(Hex{Q: -1}) // a hamlet in the ring
	if s.Level != "Town" || s.Centres != 2 || s.Tiles != 10 {
		t.Errorf("town = %+v", s)
	}
	if got := len(b.Cluster(Hex{Q: 2, R: -1})); got != 10 {
		t.Errorf("cluster has %d tiles, want 10", got)
	}
}
