package core

// Palisades and town walls (see game/rules/walls.feature): a town keeps up
// a palisade, a city and up a stone wall, as needs (see needs). The wall
// runs round the settlement's edges towards other land.

// Rampart is what a settlement has round it.
type Rampart uint8

const (
	NoRampart Rampart = iota
	Palisade
	StoneWall
)

var rampartNames = [...]string{"no wall", "palisade", "stone wall"}

func (r Rampart) String() string { return rampartNames[r] }

// RampartFor returns what a settlement of rank r has round it.
func RampartFor(r Rank) Rampart {
	switch {
	case r >= RankCity:
		return StoneWall
	case r >= RankTown:
		return Palisade
	}
	return NoRampart
}

// RampartAt returns what the settlement the city tile at h belongs to has
// round it (nothing in games from before walls).
func (b *Board) RampartAt(h Hex) Rampart {
	if b.noWalls {
		return NoRampart
	}
	c := b.cached()
	if c.ramparts == nil {
		c.ramparts = map[Hex]Rampart{}
		for _, s := range settlementsByAge(b) {
			if r := RampartFor(s.rank); r != NoRampart {
				for _, t := range s.tiles {
					c.ramparts[t] = r
				}
			}
		}
	}
	return c.ramparts[h]
}

// RankRampart returns what a settlement of rank r has round it under the
// board's rules.
func (b *Board) RankRampart(r Rank) Rampart {
	if b.noWalls {
		return NoRampart
	}
	return RampartFor(r)
}

// Upkeep returns what a rampart takes a round for each town centre.
func (r Rampart) Upkeep() Resource {
	if r == StoneWall {
		return ResStone
	}
	return ResWood
}
