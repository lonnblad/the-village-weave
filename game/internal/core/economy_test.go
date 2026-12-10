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
	if got, want := needs(6, 0, RankVillage, true, true, true), (Goods{ResGrain: 6, ResWood: 6, ResStone: 6}); got != want {
		t.Errorf("a village of 6 needs %v, want %v", got, want)
	}
	if got, want := needs(10, 2, RankTown, true, true, true), (Goods{ResGrain: 10, ResWood: 12, ResStone: 10, ResFlour: 2, ResCharcoal: 2, ResPlanks: 2}); got != want {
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
	b := NewBoard()
	for _, c := range []struct {
		s         Settlement
		now, then int
	}{
		{Settlement{Rank: RankHamlet}, 1, 1},
		{Settlement{Rank: RankVillage}, 1, 1},
		{Settlement{Rank: RankMarketTown, Centres: 1}, 3, 2},
		{Settlement{Rank: RankTown, Centres: 3}, 6, 4},
		{Settlement{Rank: RankCity, Centres: 5}, 9, 6},
		{Settlement{Rank: RankRoyalCity, Centres: 7}, 13, 8},
	} {
		b.oldPoints = false
		if got := b.TilePoints(c.s); got != c.now {
			t.Errorf("%v: %d points per tile, want %d", c.s, got, c.now)
		}
		b.oldPoints = true
		if got := b.TilePoints(c.s); got != c.then {
			t.Errorf("%v, before the ladder: %d points per tile, want %d", c.s, got, c.then)
		}
	}
}

func TestNewLandGoesToTheCroftWithRoom(t *testing.T) {
	b := NewBoard()
	b.Place(Hex{}, City)
	b.Place(Hex{Q: 1}, Grain) // a croft, working the next two east
	b.Place(Hex{Q: 2}, Grain)
	b.Place(Hex{Q: 3}, Grain)
	b.Place(Hex{Q: 1, R: -1}, Grain) // a second croft, on its own
	full := map[Hex]Hex{{Q: 2}: {Q: 1}, {Q: 3}: {Q: 1}}
	for h, want := range full {
		if got := b.WorkedBy()[h]; got != want {
			t.Fatalf("%v is worked by %v, want %v", h, got, want)
		}
	}
	// Land beside both: the first is full, so it goes to the second, and
	// the first keeps what it works.
	b.Place(Hex{Q: 2, R: -1}, Grain)
	if got := b.WorkedBy()[Hex{Q: 2, R: -1}]; got != (Hex{Q: 1, R: -1}) {
		t.Errorf("the new field is worked by %v, want the croft with room", got)
	}
	for h, want := range full {
		if got := b.WorkedBy()[h]; got != want {
			t.Errorf("%v moved to %v, want it kept by %v", h, got, want)
		}
	}
}

func TestACroftFoundedOnWorkedLandFreesItsPlace(t *testing.T) {
	b := NewBoard()
	b.Place(Hex{}, City)
	b.Place(Hex{Q: 1}, Grain)      // a croft
	b.Place(Hex{Q: 2}, Grain)      // worked by it
	b.Place(Hex{Q: 3}, Grain)      // worked by it
	b.Place(Hex{Q: 4}, Grain)      // too far: no room
	b.Place(Hex{Q: 2, R: 1}, City) // a hamlet beside (2,0) and (3,0): crofts of their own now
	w := b.WorkedBy()
	for _, h := range []Hex{{Q: 2}, {Q: 3}} {
		if w[h] != h {
			t.Errorf("%v is worked by %v, want itself", h, w[h])
		}
	}
	// The first croft lost its land and looks for more; (4,0) is worked.
	if _, ok := w[Hex{Q: 4}]; !ok {
		t.Error("(4,0) is left unworked though crofts have room")
	}
}

func TestLandOfACroftBuiltOverGoesToTheNearestCroft(t *testing.T) {
	b := NewBoard()
	b.Place(Hex{}, City)
	b.Place(Hex{Q: 0, R: -1}, Grain)  // croft A
	b.Place(Hex{Q: -1, R: -1}, Grain) // worked by A
	b.Place(Hex{Q: -1, R: -2}, Grain) // worked by A
	b.Place(Hex{Q: -2, R: 0}, Grain)  // A is full: free for now
	b.Place(Hex{Q: -3, R: 0}, Grain)
	b.Place(Hex{Q: -4, R: 0}, City) // croft C at (-3,0), taking (-2,0), with room for one more
	if got := b.WorkedBy()[Hex{Q: -2, R: 0}]; got != (Hex{Q: -3, R: 0}) {
		t.Fatalf("(-2,0) is worked by %v", got)
	}
	// A city over croft A: (-1,-1) is a croft now and keeps the land beside
	// it, rather than the older croft C reaching over for it.
	b.BuildOver(Hex{Q: 0, R: -1}, City)
	w := b.WorkedBy()
	if w[Hex{Q: -1, R: -1}] != (Hex{Q: -1, R: -1}) || w[Hex{Q: -1, R: -2}] != (Hex{Q: -1, R: -1}) {
		t.Errorf("(-1,-1) worked by %v, (-1,-2) by %v; want the new croft at (-1,-1) for both", w[Hex{Q: -1, R: -1}], w[Hex{Q: -1, R: -2}])
	}
	if w[Hex{Q: -2, R: 0}] != (Hex{Q: -3, R: 0}) {
		t.Errorf("(-2,0) moved to %v", w[Hex{Q: -2, R: 0}])
	}
}
