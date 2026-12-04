package core

import "testing"

// row places tiles along r = 0 from q = 0.
func row(b *Board, types ...TileType) {
	for q, t := range types {
		b.Place(Hex{Q: q}, t)
	}
}

func TestRoadJoinsTwoVillages(t *testing.T) {
	b := NewBoard()
	row(b, City, Forest, Grain, City)
	// A way round the forest through fields, which is longer.
	b.Place(Hex{Q: 1, R: -1}, Grain)
	b.Place(Hex{Q: 2, R: -1}, Grain)

	w := b.Ways()
	// Through the forest and a field costs 3 + 2; round it through three
	// fields 2 + 2 + 2. The road takes the cheaper way.
	for q := range 3 {
		if !w[Hex{Q: q}].Road[East] {
			t.Errorf("no road east from %d: %+v", q, w[Hex{Q: q}])
		}
	}
	if w[Hex{Q: 1, R: -1}].Road != [6]bool{} {
		t.Errorf("road on the detour too: %+v", w[Hex{Q: 1, R: -1}])
	}
}

func TestRoadAvoidsMountainsAndWater(t *testing.T) {
	b := NewBoard()
	row(b, City, Mountain)
	// Around the mountain through two fields below it.
	b.Place(Hex{Q: 0, R: 1}, Grain)
	b.Place(Hex{Q: 1, R: 1}, Grain)
	b.Place(Hex{Q: 2}, City)
	w := b.Ways()
	if w[Hex{Q: 1}].Road != [6]bool{} {
		t.Errorf("road over the mountain: %+v", w[Hex{Q: 1}])
	}
	if !w[Hex{Q: 0, R: 1}].Road[East] {
		t.Errorf("no road around the mountain: %+v", w)
	}

	// Separated by water: no road at all, until land joins them.
	b = NewBoard()
	b.Place(Hex{}, City)
	b.Place(Hex{Q: 3}, City)
	for h, way := range b.Ways() {
		if way.Road != [6]bool{} {
			t.Errorf("road at %v across water", h)
		}
	}
	b.Place(Hex{Q: 1}, Grain)
	b.Place(Hex{Q: 2}, Grain)
	if !b.Ways()[Hex{Q: 1}].Road[East] {
		t.Errorf("no road once land joins them: %+v", b.Ways())
	}
}

func TestRoadsStayWhereTheyWereLaid(t *testing.T) {
	b := NewBoard()
	row(b, City, Mountain, City) // the only way is over the mountain
	b.Place(Hex{Q: 0, R: 1}, Grain)
	b.Place(Hex{Q: 1, R: 1}, Grain)
	if !b.Ways()[Hex{Q: 1}].Road[East] {
		t.Errorf("the road over the mountain moved: %+v", b.Ways())
	}
}

func TestNewRoadBranchesOffOld(t *testing.T) {
	// Two villages joined along r = 0; a third below the middle of the
	// road should branch off it rather than run back to a village.
	b := NewBoard()
	row(b, City, Grain, Grain, Grain, City)
	b.Place(Hex{Q: 1, R: 1}, Grain)
	b.Place(Hex{Q: 1, R: 2}, City)
	w := b.Ways()
	// (1,1) touches the road at (1,0) and (2,0); the older one wins.
	if !w[Hex{Q: 1}].Road[SouthEast] || !w[Hex{Q: 1, R: 1}].Road[SouthEast] {
		t.Errorf("no branch from the road at (1,0): %+v %+v", w[Hex{Q: 1}], w[Hex{Q: 1, R: 1}])
	}
	// Every village is reached.
	for _, h := range []Hex{{}, {Q: 4}, {Q: 1, R: 2}} {
		if w[h].Road == [6]bool{} {
			t.Errorf("village %v has no road", h)
		}
	}
}

func TestHomesteadPaths(t *testing.T) {
	b := NewBoard()
	row(b, City, Grain, City)
	b.Place(Hex{Q: 0, R: -1}, Forest) // a croft beside the first village
	w := b.Ways()
	if !w[Hex{Q: 0, R: -1}].Path[SouthEast] || !w[Hex{}].Path[NorthWest] {
		t.Errorf("no path from the forest croft to its village: %+v %+v", w[Hex{Q: 0, R: -1}], w[Hex{}])
	}
	// The field between the villages has the road, so no separate path.
	if w[Hex{Q: 1}].Path != [6]bool{} {
		t.Errorf("path beside the road: %+v", w[Hex{Q: 1}])
	}
}
