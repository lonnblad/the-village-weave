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
