package core

import "testing"

func TestLandFeedsTheClosestSettlementAndRoadsShareTheRest(t *testing.T) {
	b := NewBoard()
	b.Place(Hex{}, City)
	b.Place(Hex{Q: 1}, Forest) // worked from a homestead: 3 wood, to the first
	b.Place(Hex{Q: -1}, Grain) // 2 grain, to the first
	b.Place(Hex{Q: 2}, Forest) // 3 wood, to the second (one step away)
	b.Place(Hex{Q: 3}, City)
	e := b.Economy()
	if len(e.Settlements) != 2 {
		t.Fatalf("%d settlements", len(e.Settlements))
	}
	if got := e.Serves[Hex{Q: 2}]; len(got) != 1 || got[0] != 1 {
		t.Errorf("(2,0) serves %v, want the second hamlet", got)
	}
	first, second := e.Settlements[0], e.Settlements[1]
	// The first hamlet needs 1 grain; its spare grain goes down the road.
	if want := (Goods{ResGrain: 1, ResWood: 3}); first.Got != want {
		t.Errorf("first got %v, want %v", first.Got, want)
	}
	if want := (Goods{ResGrain: 1, ResWood: 3}); second.Got != want {
		t.Errorf("second got %v, want %v", second.Got, want)
	}
	if !first.Fed || !second.Fed || e.Points != 2 {
		t.Errorf("fed %v %v, points %d", first.Fed, second.Fed, e.Points)
	}
	if want := (Goods{ResWood: 4}); e.Surplus != want {
		t.Errorf("surplus %v, want %v", e.Surplus, want)
	}
}

func TestEqualDistanceSplitsTheYield(t *testing.T) {
	b := NewBoard()
	b.Place(Hex{}, City)
	b.Place(Hex{Q: 1}, Grain) // one step from both: 2 grain, 1 each
	b.Place(Hex{Q: 2}, City)
	e := b.Economy()
	if got := e.Serves[Hex{Q: 1}]; len(got) != 2 {
		t.Fatalf("(1,0) serves %v, want both", got)
	}
	for i, s := range e.Settlements {
		if s.Got[ResGrain] != 1 {
			t.Errorf("settlement %d got %v", i, s.Got)
		}
		if s.Fed {
			t.Errorf("settlement %d fed without wood", i)
		}
	}
	if e.Points != 0 {
		t.Errorf("points %d", e.Points)
	}
}

func TestNeedsGrowWithEveryHouse(t *testing.T) {
	if got, want := needs(6, 0), (Goods{ResGrain: 6, ResWood: 6, ResStone: 6}); got != want {
		t.Errorf("a village of 6 needs %v, want %v", got, want)
	}
	if got, want := needs(10, 2), (Goods{ResGrain: 10, ResWood: 10, ResStone: 10, ResFlour: 2, ResCharcoal: 2}); got != want {
		t.Errorf("a town of 10 with 2 centres needs %v, want %v", got, want)
	}
}

func TestOddUnitsGoToTheOldestSettlement(t *testing.T) {
	b := NewBoard()
	b.Place(Hex{}, City)
	b.Place(Hex{Q: 1}, Grain) // a croft field: 2 grain to the first
	b.Place(Hex{Q: 2}, Grain) // worked from it: 1 grain, two steps from both
	b.Place(Hex{Q: 4}, City)  // across water from it, so no road shares it on
	e := b.Economy()
	if got := e.Serves[Hex{Q: 2}]; len(got) != 2 {
		t.Fatalf("(2,0) serves %v, want both", got)
	}
	if e.Settlements[0].Got[ResGrain] != 3 || e.Settlements[1].Got[ResGrain] != 0 {
		t.Errorf("grain went %d to the oldest and %d to the newer, want 3 and 0",
			e.Settlements[0].Got[ResGrain], e.Settlements[1].Got[ResGrain])
	}
}

func TestAHomesteadWorksTwoMoreTiles(t *testing.T) {
	b := NewBoard()
	b.Place(Hex{}, City)
	// A row of five fields going east; only the first touches the hamlet.
	for q := 1; q <= 5; q++ {
		b.Place(Hex{Q: q}, Grain)
	}
	e := b.Economy()
	want := map[int]int{1: 2, 2: 1, 3: 1, 4: 0, 5: 0}
	for q, n := range want {
		if got := e.Yield[Hex{Q: q}][ResGrain]; got != n {
			t.Errorf("field %d yields %d grain, want %d", q, got, n)
		}
	}
	// A field on its own, far from any homestead, yields nothing.
	b.Place(Hex{Q: -1, R: 3}, Grain)
	b.Place(Hex{Q: 0, R: 1}, Mountain)
	b.Place(Hex{Q: -1, R: 2}, Mountain)
	if got := b.Economy().Yield[Hex{Q: -1, R: 3}]; !got.IsZero() {
		t.Errorf("an unworked field yields %v", got)
	}
}

func TestAQuarryWorksOnlyItsOwnMountain(t *testing.T) {
	b := NewBoard()
	b.Place(Hex{}, City)
	b.Place(Hex{Q: 1}, Mountain)
	b.Place(Hex{Q: 2}, Mountain)
	e := b.Economy()
	if e.Yield[Hex{Q: 1}] != (Goods{ResStone: 2}) || !e.Yield[Hex{Q: 2}].IsZero() {
		t.Errorf("quarry %v, mountain beyond %v", e.Yield[Hex{Q: 1}], e.Yield[Hex{Q: 2}])
	}
	if got := b.WorkedBy()[Hex{Q: 1}]; got != (Hex{Q: 1}) {
		t.Errorf("the quarry is worked by %v", got)
	}
}

func TestEveryCentreAddsAPointPerTile(t *testing.T) {
	for centres, want := range []int{1, 2, 3, 4, 5} {
		if got := levelPoints(centres); got != want {
			t.Errorf("%d centres: %d points per tile, want %d", centres, got, want)
		}
	}
}
