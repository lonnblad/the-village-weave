package core

import "slices"

// The rank ladder (see game/rules/ladder.feature): every settlement climbs
// it on its own. Its size sets its rank, each rank brings a new need (see
// needs), a fed settlement's tiles score more the higher it climbs, and
// reaching a rank for the first time pays a reward once.
//
// The numbers are a first guess, meant to be tuned.

// Rank is how far a settlement has grown.
type Rank uint8

const (
	RankHamlet     Rank = iota // one or two city tiles
	RankVillage                // three or more
	RankMarketTown             // a town centre
	RankTown                   // a town of two centres
	RankCity                   // a town of four
	RankRoyalCity              // a town of seven
	numRanks
)

var rankNames = [...]string{"Hamlet", "Village", "Market town", "Town", "City", "Royal city"}

func (r Rank) String() string { return rankNames[r] }

// Ranks lists the ranks, from the bottom of the ladder.
func Ranks() []Rank {
	out := make([]Rank, numRanks)
	for i := range out {
		out[i] = Rank(i)
	}
	return out
}

// villageTiles is how many city tiles make a village.
const villageTiles = 3

// townRank returns the rank a town of n centres gives its settlement.
func townRank(n int) Rank {
	switch {
	case n >= 7:
		return RankRoyalCity
	case n >= 4:
		return RankCity
	case n >= 2:
		return RankTown
	}
	return RankMarketTown
}

// rankInfo is what each rank asks for and gives.
var rankInfo = [numRanks]struct {
	reach  string // how a settlement reaches it
	need   []Resource
	points int // a fed tile's points, before its town centres
	pays   Goods
	reward int // points paid on reaching it
}{
	RankHamlet:     {"one city tile", []Resource{ResGrain, ResWood}, 1, Goods{}, 0},
	RankVillage:    {"three city tiles", []Resource{ResStone}, 1, one(ResStone, 3), 10},
	RankMarketTown: {"a town centre", []Resource{ResFlour, ResPlanks}, 2, Goods{ResFlour: 3, ResPlanks: 3}, 20},
	RankTown:       {"a town of two centres", []Resource{ResCharcoal}, 3, one(ResCharcoal, 4), 30},
	RankCity:       {"a town of four centres", []Resource{ResTools}, 4, Goods{ResFlour: 6, ResTools: 3}, 50},
	RankRoyalCity:  {"a town of seven centres", []Resource{ResIron}, 6, Goods{ResCharcoal: 8, ResIron: 3}, 80},
}

// Points is what each city tile of a fed settlement of rank r scores a
// round, before its town centres add theirs.
func (r Rank) Points() int { return rankInfo[r].points }

// Reach says how a settlement reaches rank r, like "a town of two centres".
func (r Rank) Reach() string { return rankInfo[r].reach }

// NewNeeds lists what a settlement needs from rank r on that it didn't
// before.
func (r Rank) NewNeeds() []Resource { return slices.Clone(rankInfo[r].need) }

// Reward is what reaching rank r pays, once: points and goods.
func (r Rank) Reward() (Goods, int) { return rankInfo[r].pays, rankInfo[r].reward }

// Next returns the rank above r, if there is one.
func (r Rank) Next() (Rank, bool) {
	if r+1 < numRanks {
		return r + 1, true
	}
	return r, false
}

// Climb is a settlement reaching a rank it had never been paid for.
type Climb struct {
	At     Hex // its oldest city tile
	Rank   Rank
	Pays   Goods
	Points int
}

// Climbs returns the rank rewards paid so far, in order.
func (g *Game) Climbs() []Climb { return slices.Clone(g.climbs) }

// checkBoard pays out what the board now shows done: ranks reached and land
// quests finished.
func (g *Game) checkBoard() {
	if g.rules >= rulesLadder {
		g.checkRanks()
	}
	if g.rules >= rulesQuests {
		g.checkQuests()
	}
}

// checkRanks pays the reward of every rank a settlement has reached and
// not been paid for (see climbsOn).
func (g *Game) checkRanks() {
	climbs, paid := g.climbsOn(g.board)
	for _, c := range climbs {
		g.store = g.store.Add(c.Pays)
		g.score += c.Points
	}
	g.climbs = append(g.climbs, climbs...)
	g.paid = paid
}

// ClimbsIf returns the ranks that playing a card of type t at h would pay
// for, if any.
func (g *Game) ClimbsIf(h Hex, t TileType) []Climb {
	if g.rules < rulesLadder {
		return nil
	}
	climbs, _ := g.climbsOn(g.PreviewBoard(h, t))
	return climbs
}

// climbsOn returns the ranks the settlements on b have reached and not
// been paid for, and what each has been paid for once they are. A
// settlement goes by its oldest city tile; when settlements grow together,
// the joined one keeps the highest rank any of them was paid for, so no
// rank pays twice.
func (g *Game) climbsOn(b *Board) ([]Climb, map[Hex]Rank) {
	var climbs []Climb
	out := map[Hex]Rank{}
	for _, s := range settlementsByAge(b) {
		paid := RankHamlet
		for _, h := range s.tiles {
			paid = max(paid, g.paid[h])
		}
		for r := paid + 1; r <= s.rank; r++ {
			goods, points := g.rankReward(r)
			climbs = append(climbs, Climb{At: s.tiles[0], Rank: r, Pays: goods, Points: points})
		}
		if r := max(paid, s.rank); r > RankHamlet {
			out[s.tiles[0]] = r
		}
	}
	return climbs, out
}

// notePaid marks every settlement on the board as paid for the rank it
// has, as for a game set up on a board already built.
func (g *Game) notePaid() {
	for _, s := range settlementsByAge(g.board) {
		if s.rank > RankHamlet {
			g.paid[s.tiles[0]] = s.rank
		}
	}
}

type agedSettlement struct {
	tiles []Hex // oldest first
	rank  Rank
}

// settlementsByAge returns b's settlements, each with its tiles oldest
// first.
func settlementsByAge(b *Board) []agedSettlement {
	var out []agedSettlement
	seen := map[Hex]bool{}
	for _, pt := range b.Tiles() {
		if pt.Type != City || seen[pt.Hex] {
			continue
		}
		tiles := b.Cluster(pt.Hex)
		for _, h := range tiles {
			seen[h] = true
		}
		slices.SortFunc(tiles, func(x, y Hex) int { return b.order[x] - b.order[y] })
		s, _ := b.SettlementAt(pt.Hex)
		out = append(out, agedSettlement{tiles, s.Rank})
	}
	return out
}

// rankReward is what reaching rank r pays in g: the rank's reward, without
// the planks in games from before sawmills.
func (g *Game) rankReward(r Rank) (Goods, int) {
	goods, points := r.Reward()
	for _, res := range Resources() {
		if !g.hasResource(res) {
			goods[res] = 0
		}
	}
	return goods, points
}

// RankNeeds lists what a settlement on b needs from rank r on that it
// didn't before.
func (b *Board) RankNeeds(r Rank) []Resource {
	need := r.NewNeeds()
	return slices.DeleteFunc(need, func(x Resource) bool {
		return (b.noPlanks && x == ResPlanks) || (b.noIron && (x == ResTools || x == ResIron))
	})
}
