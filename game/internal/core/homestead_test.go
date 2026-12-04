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

func TestTownGetsOneWindmillAndKiln(t *testing.T) {
	b := NewBoard()
	grow(b, Hex{})
	// Two fields and two forests around the town, the first of each oldest.
	ring := []Hex{{Q: 2, R: 0}, {Q: -2, R: 0}, {Q: 2, R: -1}, {Q: -2, R: 1}}
	types := []TileType{Grain, Forest, Grain, Forest}
	for i, h := range ring {
		b.Place(h, types[i])
	}
	got := b.Homesteads()
	if got[ring[0]].Trade != Windmill || got[ring[2]].Trade != Croft {
		t.Errorf("fields: %v, %v; want the oldest to be the windmill", got[ring[0]], got[ring[2]])
	}
	if got[ring[1]].Trade != CharcoalKiln || got[ring[3]].Trade != Croft {
		t.Errorf("forests: %v, %v; want the oldest to be the kiln", got[ring[1]], got[ring[3]])
	}

	// A village without a town only has crofts.
	b = NewBoard()
	b.Place(Hex{}, City)
	b.Place(Hex{Q: 1}, Grain)
	if got := b.Homesteads()[Hex{Q: 1}]; got.Trade != Croft {
		t.Errorf("village field: %v, want a croft", got)
	}
}
