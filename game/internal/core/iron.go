package core

import "errors"

// Iron and tools (see game/rules/iron.feature): a quarry can become a mine
// that digs ore, a charcoal kiln an ironworks that smelts the ore with
// charcoal into iron, every town's smithy forges iron into tools, and
// tools grow a croft into a farmstead or forestry that works more land.

// The costs of the iron chain's upgrades.
var (
	MineCost      = Goods{ResWood: 2, ResStone: 2}
	IronworksCost = Goods{ResStone: 3, ResPlanks: 2}
	GrowCost      = Goods{ResTools: 2, ResWood: 2}
)

// What the ironworks and smithies turn out a round, at most.
const (
	SmeltPerIronworks = 3 // ore, with as much charcoal, into as much iron
	ForgePerSmithy    = 2 // iron into as many tools
)

// GrownHelpers is how many more tiles of its kind a farmstead or forestry
// works besides its own.
const GrownHelpers = 2 * HelpersPerHomestead

// MineHelpers is how many more mountains a mine works besides its own.
const MineHelpers = 1

// ErrNotQuarry is returned for a mine anywhere but on a quarry.
var ErrNotQuarry = errors.New("only a quarry can become a mine")

// upgrade is what playing a card on a tile of its own kind makes of it.
type upgrade int

const (
	upPlain     upgrade = iota // a windmill, kiln or town centre
	upMine                     // a quarry into a mine
	upIronworks                // a kiln into an ironworks
	upGrow                     // a croft into a farmstead or forestry
)

// upgradeKind returns what a card of type t played on its own kind of
// tile at h makes of it.
func (g *Game) upgradeKind(h Hex, t TileType) upgrade {
	if g.rules < rulesIron {
		return upPlain
	}
	b := g.board
	switch {
	case t == Mountain:
		return upMine
	case t == Forest && b.Upgraded(h) && !b.sawmills[h] && !b.ironworks[h]:
		return upIronworks
	case t == Grain || t == Forest:
		switch b.Homesteads()[h].Trade {
		case Croft, Farmstead, Forestry:
			return upGrow
		}
	}
	return upPlain
}

// UpgradeNameAt names what a card of type t played on its own kind of
// tile at h makes of it.
func (g *Game) UpgradeNameAt(h Hex, t TileType) string {
	switch g.upgradeKind(h, t) {
	case upMine:
		return "Mine"
	case upIronworks:
		return "Ironworks"
	case upGrow:
		if t == Grain {
			return "Farmstead"
		}
		return "Forestry"
	}
	return UpgradeName(t)
}

// UpgradeCostAt returns what a card of type t played on its own kind of
// tile at h costs.
func (g *Game) UpgradeCostAt(h Hex, t TileType) Goods {
	switch g.upgradeKind(h, t) {
	case upMine:
		return MineCost
	case upIronworks:
		return IronworksCost
	case upGrow:
		return GrowCost
	}
	return UpgradeCost(t)
}

// checkIronUpgrade checks a card of type t played on its own kind of tile
// at h for the iron chain's upgrades. ok is false for the other upgrades.
func (g *Game) checkIronUpgrade(h Hex, t TileType) (err error, ok bool) {
	b := g.board
	kind := g.upgradeKind(h, t)
	switch {
	case kind == upPlain:
		return nil, false
	case kind == upMine && b.Upgraded(h):
		return ErrUpgraded, true
	case kind == upMine && b.Homesteads()[h].Trade != Quarry:
		return ErrNotQuarry, true
	case kind == upGrow && b.grown[h]:
		return ErrUpgraded, true
	case !g.store.Covers(g.UpgradeCostAt(h, t)):
		return ErrCantAfford, true
	}
	return nil, true
}

// hasResource reports whether r is a resource in g's rules.
func (g *Game) hasResource(r Resource) bool {
	switch r {
	case ResPlanks:
		return g.rules >= rulesSawmill
	case ResOre, ResIron, ResTools:
		return g.rules >= rulesIron
	}
	return true
}

// BuildIronworks upgrades the kiln at h to an ironworks.
func (b *Board) BuildIronworks(h Hex) {
	if t, ok := b.tiles[h]; ok && t == Forest && b.upgraded[h] {
		b.ironworks[h] = true
		b.built[h] = b.builds
		b.builds++
		b.cache = nil
	}
}

// GrowHome grows the croft at h into a farmstead or forestry.
func (b *Board) GrowHome(h Hex) {
	if _, ok := b.tiles[h]; ok {
		b.grown[h] = true
		b.cache = nil
		b.settleWork()
	}
}

// IsIronworks reports whether the kiln at h has become an ironworks.
func (b *Board) IsIronworks(h Hex) bool { return b.ironworks[h] }

// helpersOf returns how many more tiles the croft at c may work.
func (b *Board) helpersOf(c Hex) int {
	if b.grown[c] {
		return GrownHelpers
	}
	if b.tiles[c] == Mountain {
		return MineHelpers
	}
	return HelpersPerHomestead
}

// Forge returns how much iron the board's smithies forge into tools a
// round at most: a tool per centre of each town with one (at least
// ForgePerSmithy). In games from before walls every smithy forged
// ForgePerSmithy.
func (b *Board) Forge() int {
	n := 0
	for _, t := range b.Towns() {
		for _, s := range t.Sites {
			if !s.Has(Smithy) {
				continue
			}
			if b.noWalls {
				n += ForgePerSmithy
			} else {
				n += max(ForgePerSmithy, len(t.Centres))
			}
		}
	}
	return n
}

// runWorks runs the ironworks and smithies on what is left over once the
// settlements are fed: the store and the round's surplus, less what was
// drawn. The ironworks smelt first, so the smithies can forge the iron
// they make. What they use and make goes into e.Made and e.Balance.
func (b *Board) runWorks(e *Economy, store Goods) {
	if b.noIron {
		return
	}
	pool := store.Add(e.Surplus).Sub(e.Drawn)
	var made Goods
	for h := range b.ironworks {
		if !b.upgraded[h] {
			continue
		}
		n := min(SmeltPerIronworks, pool[ResOre], pool[ResCharcoal])
		pool[ResOre] -= n
		pool[ResCharcoal] -= n
		pool[ResIron] += n
		made[ResOre] -= n
		made[ResCharcoal] -= n
		made[ResIron] += n
	}
	if forge := b.Forge(); forge > 0 {
		n := min(forge, pool[ResIron])
		pool[ResIron] -= n
		pool[ResTools] += n
		made[ResIron] -= n
		made[ResTools] += n
	}
	e.Made = made
	e.Balance = e.Balance.Add(made)
}
