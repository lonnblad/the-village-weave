package core

import "testing"

func TestCroftsFaceTheirVillage(t *testing.T) {
	b := NewBoard()
	v := Hex{}
	b.Place(v, City)
	n := v.Neighbors()
	b.Place(n[East], Grain)
	b.Place(n[West], Forest)
	b.Place(n[SouthEast], Mountain)
	far := n[East].Neighbors()[East]
	b.Place(far, Grain)

	got := b.Homesteads()
	want := map[Hex]Homestead{
		n[East]:      {Croft, West},
		n[West]:      {Croft, East},
		n[SouthEast]: {Quarry, (SouthEast + 3) % 6},
	}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for h, w := range want {
		if got[h] != w {
			t.Errorf("at %v: got %v, want %v", h, got[h], w)
		}
	}
}

func TestUpgradedCroftsBecomeWindmillsAndKilns(t *testing.T) {
	b := NewBoard()
	b.homeUpgrades = true // the old rules
	b.Place(Hex{}, City)
	field, forest, hill := Hex{Q: 1}, Hex{Q: -1}, Hex{R: 1}
	b.Place(field, Grain)
	b.Place(forest, Forest)
	b.Place(hill, Mountain)
	got := b.Homesteads()
	if got[field].Trade != Croft || got[forest].Trade != Croft || got[hill].Trade != Quarry {
		t.Fatalf("before upgrading: %v %v %v", got[field], got[forest], got[hill])
	}
	b.Upgrade(field)
	b.Upgrade(forest)
	got = b.Homesteads()
	if got[field].Trade != Windmill || got[forest].Trade != CharcoalKiln {
		t.Errorf("after upgrading: %v %v", got[field], got[forest])
	}
}

func TestAnUpgradedTileBesideACityStaysAWorkshop(t *testing.T) {
	b := NewBoard()
	b.Place(Hex{}, City)
	croft, kiln := Hex{Q: -1}, Hex{Q: 1}
	b.Place(croft, Forest)
	b.Place(Hex{Q: -1, R: 1}, Forest)
	b.Place(Hex{R: 1}, Forest) // joins the two, beside the city
	b.Place(kiln, Forest)
	b.Upgrade(kiln)
	if _, home := b.Homesteads()[kiln]; home {
		t.Fatalf("the kiln is a homestead of its own")
	}
	by, ok := b.WorkedBy()[kiln]
	if !ok {
		t.Fatalf("nobody works the kiln")
	}
	if shop := b.Workshops()[kiln]; shop.Trade != CharcoalKiln {
		t.Errorf("the kiln's workshop is %v (worked by %v)", shop, by)
	}
}
