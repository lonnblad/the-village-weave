package core

import "slices"

// Harbours and canals. A town centre needs a ring of cities round it, but
// a town by the sea may leave up to two gaps in the ring (MaxHarbourGaps)
// if the water in them is open to the sea: water that reaches past the
// edge of the land, not a lake shut in by it. Upgrading such a centre
// builds a harbour on that water.
//
// Only a city may be built in a harbour's water. Land laid where it would
// shut a harbour off from the sea gets a canal through it, which keeps
// the way open, and costs CanalCost more (see Game.PlayCost).

// MaxHarbourGaps is how many of the six tiles round a town centre may be
// open water.
const MaxHarbourGaps = 2

// CanalCost is what a canal costs on top of the card.
var CanalCost = Goods{ResStone: 2}

// CanalWay is the way a canal runs through its tile: in across the edge
// facing direction In (from the water it keeps open) and out across Out
// (to the sea).
type CanalWay struct{ In, Out int }

// Canal reports whether the tile at h has a canal through it, and which
// way it runs.
func (b *Board) Canal(h Hex) (CanalWay, bool) {
	w, ok := b.canals[h]
	return w, ok
}

// passable reports whether a boat can pass h: open water, or a canal.
func (b *Board) passable(h Hex) bool {
	_, land := b.tiles[h]
	_, canal := b.canals[h]
	return !land || canal
}

// canalWay returns the way a canal at the free spot h should run: from
// water that land there would shut off, to the sea on the side most
// nearly opposite.
func (b *Board) canalWay(h Hex) CanalWay {
	sea := b.openSea(h, true)
	nb := h.Neighbors()
	in := -1
	harbour := false
	for d, n := range nb {
		if !b.passable(n) || sea[n] {
			continue
		}
		// Water shut off: harbour water first, as that is what it's for.
		if hw := b.IsHarbourWater(n); in < 0 || (hw && !harbour) {
			in, harbour = d, hw
		}
	}
	out, best := -1, 0
	for d, n := range nb {
		if !sea[n] {
			continue
		}
		turn := (d - in + 6) % 6 // 3 is straight across
		if score := 3 - abs(turn-3); out < 0 || score > best {
			out, best = d, score
		}
	}
	return CanalWay{In: max(in, 0), Out: max(out, 0)}
}

// rerouteCanals turns any canal that ran out across the spot h, where
// land has just been laid, to the nearest other water round its tile:
// open sea if there is any, else other water or a canal, as close round
// from where it ran as can be. A canal with no water left beside it but
// at its other end stays as it is, an inlet off that water.
func (b *Board) rerouteCanals(h Hex) {
	for _, n := range h.Neighbors() {
		way, ok := b.canals[n]
		if !ok {
			continue
		}
		nb := n.Neighbors()
		for _, end := range []*int{&way.In, &way.Out} {
			if nb[*end] != h {
				continue
			}
			other := way.In + way.Out - *end
			sea := b.OpenSea()
			best, bestScore := -1, 0
			for d, m := range nb {
				if d == other || !b.passable(m) {
					continue
				}
				// Open sea first, then the least turn from where it ran.
				score := 10 - min((d-*end+6)%6, (*end-d+6)%6)
				if sea[m] {
					score += 10
				}
				if best < 0 || score > bestScore {
					best, bestScore = d, score
				}
			}
			if best >= 0 {
				*end = best
			}
		}
		b.canals[n] = way
	}
}

// OpenSea returns the water (and canals) a boat can reach from beyond the
// edge of the land. The map is shared: don't change it.
func (b *Board) OpenSea() map[Hex]bool {
	c := b.cached()
	if c.sea == nil {
		c.sea = b.openSea(Hex{}, false)
	}
	return c.sea
}

// openSea finds the water reachable from beyond the land, with the spot
// block counted as land if blocked.
func (b *Board) openSea(block Hex, blocked bool) map[Hex]bool {
	sea := map[Hex]bool{}
	if len(b.tiles) == 0 {
		return sea
	}
	// A box one hex larger than the land all round: its rim is sea.
	first := true
	var q0, q1, r0, r1 int
	for h := range b.tiles {
		if first {
			q0, q1, r0, r1, first = h.Q, h.Q, h.R, h.R, false
		}
		q0, q1, r0, r1 = min(q0, h.Q), max(q1, h.Q), min(r0, h.R), max(r1, h.R)
	}
	q0, q1, r0, r1 = q0-1, q1+1, r0-1, r1+1
	inBox := func(h Hex) bool { return h.Q >= q0 && h.Q <= q1 && h.R >= r0 && h.R <= r1 }
	open := func(h Hex) bool { return b.passable(h) && !(blocked && h == block) }
	var queue []Hex
	for q := q0; q <= q1; q++ {
		for r := r0; r <= r1; r++ {
			h := Hex{Q: q, R: r}
			if (q == q0 || q == q1 || r == r0 || r == r1) && open(h) {
				sea[h] = true
				queue = append(queue, h)
			}
		}
	}
	for len(queue) > 0 {
		h := queue[0]
		queue = queue[1:]
		for _, n := range h.Neighbors() {
			if inBox(n) && !sea[n] && open(n) {
				sea[n] = true
				queue = append(queue, n)
			}
		}
	}
	return sea
}

// harbourGaps returns the gaps in the ring round the city at h, if it can
// be a town centre with a harbour: at least six less MaxHarbourGaps city
// tiles round it, and open sea in the rest. ok is false otherwise, and
// for a full ring (which needs no harbour).
func (b *Board) harbourGaps(h Hex, sea map[Hex]bool) (gaps []Hex, ok bool) {
	if t, ok := b.tiles[h]; !ok || t != City {
		return nil, false
	}
	for _, n := range h.Neighbors() {
		t, land := b.tiles[n]
		switch {
		case land && t == City:
		case !land && sea[n]:
			gaps = append(gaps, n)
		default:
			return nil, false
		}
	}
	return gaps, len(gaps) > 0 && len(gaps) <= MaxHarbourGaps
}

// CanBeCentre reports whether the city at h can be a town centre: ringed
// by cities, or by enough of them with open sea in the gaps.
func (b *Board) CanBeCentre(h Hex) bool {
	if b.IsRinged(h) {
		return true
	}
	_, ok := b.harbourGaps(h, b.OpenSea())
	return ok
}

// Harbours returns the harbour of every town centre that has one: the
// water in the gaps of its ring. The map is shared: don't change it.
func (b *Board) Harbours() map[Hex][]Hex {
	c := b.cached()
	if c.harbours == nil {
		c.harbours = map[Hex][]Hex{}
		sea := b.OpenSea()
		for h := range b.upgraded {
			if gaps, ok := b.harbourGaps(h, sea); ok {
				c.harbours[h] = gaps
			}
		}
	}
	return c.harbours
}

// IsHarbourWater reports whether h is water in a harbour, where only a
// city may be built.
func (b *Board) IsHarbourWater(h Hex) bool {
	for _, gaps := range b.Harbours() {
		if slices.Contains(gaps, h) {
			return true
		}
	}
	return false
}

// BlocksHarbour reports whether a tile of type t may not go at the free
// spot h because it would shut a harbour off from the sea: no canal can be
// cut through a mountain.
func (b *Board) BlocksHarbour(h Hex, t TileType) bool { return t == Mountain && b.NeedsCanal(h) }

// NeedsCanal reports whether land laid at the free spot h would shut a
// harbour off from the sea, so it needs a canal through it. A city filling
// a harbour's own water only shrinks that harbour.
func (b *Board) NeedsCanal(h Hex) bool {
	if _, ok := b.tiles[h]; ok || len(b.Harbours()) == 0 {
		return false
	}
	sea := b.openSea(h, true)
	for _, gaps := range b.Harbours() {
		for _, g := range gaps {
			if g != h && !sea[g] {
				return true
			}
		}
	}
	return false
}
