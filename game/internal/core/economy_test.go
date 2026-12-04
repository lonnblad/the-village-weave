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
	b.Place(Hex{Q: 1}, Forest)
	b.Place(Hex{Q: 2}, Grain) // two steps from both, not worked: 1 grain
	b.Place(Hex{Q: 3}, Forest)
	b.Place(Hex{Q: 4}, City)
	e := b.Economy()
	if got := e.Serves[Hex{Q: 2}]; len(got) != 2 {
		t.Fatalf("(2,0) serves %v, want both", got)
	}
	if e.Settlements[0].Got[ResGrain] != 1 || e.Settlements[1].Got[ResGrain] != 0 {
		t.Errorf("grain went %d to the oldest and %d to the newer, want 1 and 0",
			e.Settlements[0].Got[ResGrain], e.Settlements[1].Got[ResGrain])
	}
}
