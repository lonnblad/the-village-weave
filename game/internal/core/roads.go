package core

import (
	"cmp"
	"container/heap"
	"slices"
)

// Roads come in three kinds, each joining the next bigger one:
//
//   - Main roads (landsväg) join the settlements into one network. They are
//     laid one at a time, oldest settlement first: each new road takes the
//     cheapest way over the countryside from the network built so far (any
//     settlement already joined, or any road) to the nearest settlement not
//     yet joined. So a new road branches off an existing one when that is
//     shorter, and the roads grow into arteries with branches. Fields are
//     cheap to cross, forests dearer and mountains a last resort; roads
//     never cross water and never run through another settlement.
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

// Ways returns the main roads and homestead paths on every tile that has
// one.
func (b *Board) Ways() map[Hex]Way {
	out := map[Hex]Way{}
	link := func(h Hex, d int, path bool) {
		n := h.Neighbors()[d]
		w, v := out[h], out[n]
		if path {
			w.Path[d], v.Path[(d+3)%6] = true, true
		} else {
			w.Road[d], v.Road[(d+3)%6] = true, true
		}
		out[h], out[n] = w, v
	}

	// The settlements, oldest first, each as its tiles.
	group := map[Hex]int{}
	var groups [][]Hex
	var age []int
	for _, pt := range b.Tiles() {
		if pt.Type != City {
			continue
		}
		if _, ok := group[pt.Hex]; ok {
			continue
		}
		tiles := b.Cluster(pt.Hex)
		oldest := b.order[tiles[0]]
		for _, h := range tiles {
			group[h] = len(groups)
			oldest = min(oldest, b.order[h])
		}
		groups = append(groups, tiles)
		age = append(age, oldest)
	}
	byAge := make([]int, len(groups))
	for i := range byAge {
		byAge[i] = i
	}
	slices.SortFunc(byAge, func(a, c int) int { return cmp.Compare(age[a], age[c]) })

	if len(groups) > 1 {
		joined := make([]bool, len(groups))
		joined[byAge[0]] = true
		onRoad := map[Hex]bool{}
		for range len(groups) - 1 {
			var sources []Hex
			for h, g := range group {
				if joined[g] {
					sources = append(sources, h)
				}
			}
			for h := range onRoad {
				sources = append(sources, h)
			}
			path := b.cheapestRoad(sources, func(h Hex) bool { g, ok := group[h]; return ok && !joined[g] }, group)
			if path == nil {
				// The rest can't be reached over land; join the oldest of
				// them as the start of a network of its own.
				for _, g := range byAge {
					if !joined[g] {
						joined[g] = true
						break
					}
				}
				continue
			}
			joined[group[path[len(path)-1]]] = true
			for i := 0; i+1 < len(path); i++ {
				for d, n := range path[i].Neighbors() {
					if n == path[i+1] {
						link(path[i], d, false)
					}
				}
				if _, isCity := group[path[i+1]]; !isCity {
					onRoad[path[i+1]] = true
				}
			}
		}
	}

	// Homestead paths: to the settlement, unless a main road crosses the
	// homestead's own tile.
	for h, home := range b.Homesteads() {
		if out[h].Road != [6]bool{} {
			continue
		}
		link(h, home.Dir, true)
	}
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
