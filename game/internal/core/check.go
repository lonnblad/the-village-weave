package core

import (
	"errors"
	"fmt"
)

// Check reports the first broken rule of the game's state, or nil: what
// must always hold, whatever was played. The play-test bot calls it after
// every move (see game/cmd/playtest).
func (g *Game) Check() error {
	for _, r := range Resources() {
		if g.store[r] < 0 {
			return fmt.Errorf("the store holds %d %s", g.store[r], r)
		}
	}
	if n := len(g.hand); n > HandSize {
		return fmt.Errorf("the hand holds %d cards", n)
	}
	if o, ok := g.Order(); ok && o.Due < g.round {
		return fmt.Errorf("an order due in round %d is still open in round %d", o.Due, g.round)
	}
	for _, q := range g.qs.quests {
		if q.Due < g.round {
			return fmt.Errorf("a quest at %v due in round %d is still open in round %d", q.At, q.Due, g.round)
		}
	}
	return g.board.Check()
}

// Check reports the first broken rule of the board, or nil.
func (b *Board) Check() error {
	return errors.Join(b.checkUpgrades(), b.checkWork(), b.checkWater())
}

// checkUpgrades: what was upgraded or built is on the right kind of tile.
func (b *Board) checkUpgrades() error {
	for h := range b.upgraded {
		t, ok := b.tiles[h]
		switch {
		case !ok:
			return fmt.Errorf("%v is upgraded but empty", h)
		case t == City && !b.homeUpgrades && !b.CanBeCentre(h):
			return fmt.Errorf("the town centre at %v has neither a ring nor a harbour", h)
		}
	}
	for h := range b.sawmills {
		if t := b.tiles[h]; t != Forest || !b.upgraded[h] {
			return fmt.Errorf("the sawmill at %v is on a %v that isn't upgraded", h, t)
		}
		if b.ironworks[h] {
			return fmt.Errorf("%v is both a sawmill and an ironworks", h)
		}
	}
	for h := range b.ironworks {
		if t := b.tiles[h]; t != Forest || !b.upgraded[h] {
			return fmt.Errorf("the ironworks at %v is on a %v that isn't a kiln", h, t)
		}
	}
	homes := b.Homesteads()
	for h := range b.grown {
		if tr := homes[h].Trade; tr != Farmstead && tr != Forestry {
			return fmt.Errorf("%v is grown but is a %q", h, tr)
		}
	}
	for h, home := range homes {
		if t := b.tiles[h]; t == City {
			return fmt.Errorf("a %v homestead stands on the city at %v", home.Trade, h)
		}
		if n := h.Neighbors()[home.Dir]; b.tiles[n] != City {
			return fmt.Errorf("the %v at %v faces %v, which isn't a city", home.Trade, h, n)
		}
	}
	return nil
}

// checkWork: every worked tile is worked by a homestead of its own kind,
// joined to it through its land (not under the old rules, where a croft's
// own tile was upgraded), and none works more than it may.
func (b *Board) checkWork() error {
	homes := b.Homesteads()
	helpers := map[Hex]int{}
	for h, by := range b.WorkedBy() {
		if h == by {
			continue
		}
		helpers[by]++
		if _, ok := homes[by]; !ok {
			return fmt.Errorf("%v is worked from %v, which is no homestead", h, by)
		}
		if t, bt := b.tiles[h], b.tiles[by]; t != bt {
			return fmt.Errorf("the %v at %v is worked from the %v at %v", t, h, bt, by)
		}
		if !b.homeUpgrades && !b.joinedThrough(h, by) { // not under the old rules
			return fmt.Errorf("%v is cut off from the croft at %v that works it", h, by)
		}
	}
	for by, n := range helpers {
		if n > b.helpersOf(by) {
			return fmt.Errorf("the %v at %v works %d tiles besides its own, more than %d", homes[by].Trade, by, n, b.helpersOf(by))
		}
	}
	return nil
}

// joinedThrough reports whether h joins the homestead at by through land
// by works.
func (b *Board) joinedThrough(h, by Hex) bool {
	worked := b.WorkedBy()
	seen, todo := map[Hex]bool{h: true}, []Hex{h}
	for len(todo) > 0 {
		c := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if c == by {
			return true
		}
		for _, n := range c.Neighbors() {
			if w, ok := worked[n]; ok && w == by && !seen[n] {
				seen[n] = true
				todo = append(todo, n)
			}
		}
	}
	return false
}

// checkWater: canals are cut through land a boat can pass, and a
// harbour's water stays open.
func (b *Board) checkWater() error {
	for h, w := range b.canals {
		t, ok := b.tiles[h]
		if !ok || t == Mountain {
			return fmt.Errorf("a canal runs through %v, which is no land it can be cut in", h)
		}
		nb := h.Neighbors()
		for _, d := range []int{w.In, w.Out} {
			if !b.passable(nb[d]) {
				return fmt.Errorf("the canal at %v runs into land at %v", h, nb[d])
			}
		}
	}
	for c, gaps := range b.Harbours() {
		for _, h := range gaps {
			if _, land := b.tiles[h]; land {
				return fmt.Errorf("the harbour of %v has land at %v", c, h)
			}
		}
	}
	return nil
}
