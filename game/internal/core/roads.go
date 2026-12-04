package core

import (
	"cmp"
	"container/heap"
	"maps"
	"slices"
)

// Roads come in three kinds, each joining the next bigger one:
//
//   - Main roads (landsväg) join the settlements into one network. A road
//     is laid when a settlement first appears: the cheapest way over the
//     countryside from the network built so far (any settlement already
//     joined, or any road) to it. So a new road branches off an existing
//     one when that is shorter, and the roads grow into arteries with
//     branches. Once laid, a road stays where it is. Fields are cheap to
//     cross, forests dearer and mountains a last resort; roads never cross
//     water and never run through another settlement. A settlement that
//     can't be reached yet is tried again whenever a tile is placed.
//   - Village streets join the tiles of one settlement (drawn by the city
//     tiles themselves).
//   - Paths join each homestead to the road network: to a main road on its
//     own tile, or else to the settlement it belongs to.

// Way says which edges of a tile a main road or a homestead path crosses.
type Way struct {
	Road [6]bool
	Path [6]bool
}

// roadCost is what it costs a road to cross a tile of each type; 0 means
// it can't.
func roadCost(t TileType) int {
	switch t {
	case Grain:
		return 2
	case Forest:
		return 3
	case Mountain:
		return 9
	}
	return 0
}

// link joins h and its neighbor in direction d with a main road or a path.
func link(ways map[Hex]Way, h Hex, d int, path bool) {
	n := h.Neighbors()[d]
	w, v := ways[h], ways[n]
	if path {
		w.Path[d], v.Path[(d+3)%6] = true, true
	} else {
		w.Road[d], v.Road[(d+3)%6] = true, true
	}
	ways[h], ways[n] = w, v
}

// layRoads brings the road network up to date after a tile is placed at h:
// a city joins the network with its settlement, or as a new settlement
// gets a road of its own; and settlements not yet reached are tried again.
func (b *Board) layRoads(h Hex) {
	if b.tiles[h] == City {
		cluster := b.Cluster(h)
		first := len(b.linked) == 0
		joined := first
		for _, c := range cluster {
			joined = joined || b.linked[c]
		}
		if joined {
			for _, c := range cluster {
				b.linked[c] = true
			}
		}
	}
	// Settlements off the network, oldest first.
	var waiting [][]Hex
	seen := map[Hex]bool{}
	cities := map[Hex]int{}
	for _, pt := range b.Tiles() {
		if pt.Type != City {
			continue
		}
		cities[pt.Hex] = 0
		if b.linked[pt.Hex] || seen[pt.Hex] {
			continue
		}
		cl := b.Cluster(pt.Hex)
		for _, c := range cl {
			seen[c] = true
		}
		waiting = append(waiting, cl)
	}
	age := func(cl []Hex) int {
		a := b.order[cl[0]]
		for _, c := range cl {
			a = min(a, b.order[c])
		}
		return a
	}
	slices.SortFunc(waiting, func(x, y []Hex) int { return cmp.Compare(age(x), age(y)) })
	for _, cl := range waiting {
		in := map[Hex]bool{}
		for _, c := range cl {
			in[c] = true
		}
		var sources []Hex
		for c := range b.linked {
			sources = append(sources, c)
		}
		for r, w := range b.roads {
			if w.Road != [6]bool{} {
				if _, isCity := cities[r]; !isCity {
					sources = append(sources, r)
				}
			}
		}
		slices.SortFunc(sources, compareHex)
		path := b.cheapestRoad(sources, func(x Hex) bool { return in[x] }, cities)
		if path == nil {
			continue
		}
		for i := 0; i+1 < len(path); i++ {
			for d, n := range path[i].Neighbors() {
				if n == path[i+1] {
					link(b.roads, path[i], d, false)
				}
			}
		}
		for _, c := range cl {
			b.linked[c] = true
		}
	}
}

// Ways returns the main roads and homestead paths on every tile that has
// one. The map is shared: don't change it.
func (b *Board) Ways() map[Hex]Way {
	c := b.cached()
	if c.ways != nil {
		return c.ways
	}
	out := maps.Clone(b.roads)
	// Homestead paths: to the settlement, unless a main road crosses the
	// homestead's own tile.
	for h, home := range b.Homesteads() {
		if out[h].Road != [6]bool{} {
			continue
		}
		link(out, h, home.Dir, true)
	}
	c.ways = out
	return out
}

// cheapestRoad returns the cheapest way from any of the sources to a tile
// for which goal is true, running only over countryside tiles in between,
// or nil if there is none. Ties go to older tiles, so roads stay where they
// are as the board grows.
func (b *Board) cheapestRoad(sources []Hex, goal func(Hex) bool, cities map[Hex]int) []Hex {
	dist := map[Hex]int{}
	prev := map[Hex]Hex{}
	q := &roadQueue{order: b.order}
	for _, h := range sources {
		dist[h] = 0
		heap.Push(q, roadStep{h, 0})
	}
	done := map[Hex]bool{}
	for q.Len() > 0 {
		s := heap.Pop(q).(roadStep)
		if done[s.h] {
			continue
		}
		done[s.h] = true
		if goal(s.h) {
			path := []Hex{s.h}
			for {
				p, ok := prev[path[0]]
				if !ok {
					break
				}
				path = append([]Hex{p}, path...)
			}
			return path
		}
		// Only the sources and countryside tiles lead on.
		if _, isCity := cities[s.h]; isCity && s.cost > 0 {
			continue
		}
		for _, n := range s.h.Neighbors() {
			t, ok := b.tiles[n]
			if !ok || done[n] {
				continue
			}
			c := roadCost(t)
			if t == City {
				if !goal(n) {
					continue
				}
				c = 1
			}
			if c == 0 {
				continue
			}
			if old, seen := dist[n]; !seen || s.cost+c < old {
				dist[n] = s.cost + c
				prev[n] = s.h
				heap.Push(q, roadStep{n, s.cost + c})
			}
		}
	}
	return nil
}

type roadStep struct {
	h    Hex
	cost int
}

// roadQueue is a priority queue of steps, cheapest first, then oldest tile.
type roadQueue struct {
	steps []roadStep
	order map[Hex]int
}

func (q *roadQueue) Len() int { return len(q.steps) }
func (q *roadQueue) Less(i, j int) bool {
	a, c := q.steps[i], q.steps[j]
	if a.cost != c.cost {
		return a.cost < c.cost
	}
	return q.order[a.h] < q.order[c.h]
}
func (q *roadQueue) Swap(i, j int) { q.steps[i], q.steps[j] = q.steps[j], q.steps[i] }
func (q *roadQueue) Push(x any)    { q.steps = append(q.steps, x.(roadStep)) }
func (q *roadQueue) Pop() any {
	s := q.steps[len(q.steps)-1]
	q.steps = q.steps[:len(q.steps)-1]
	return s
}
