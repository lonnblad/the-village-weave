package main

import (
	"fmt"
	"math/rand/v2"
	"runtime"
	"sync"
	"time"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// spec is one game of a batch.
type spec struct {
	seed    uint64
	bot     string
	discard discardRule
}

func (s spec) String() string {
	return fmt.Sprintf("seed %d, %s bot, discard %s", s.seed, s.bot, s.discard)
}

// roundRow is one round of one game, as written to rounds.csv.
type roundRow struct {
	round                int
	score, points        int
	store, balance, made core.Goods
	lacks                core.Goods // what hungry settlements were short of, after the store
	settlements, hungry  int
	cityTiles, centres   int
	topRank              core.Rank
	boardTiles           int
	played, discarded    int
	stuck                int
	moves                map[string]int
	// Orders and quests so far.
	ordersDelivered, ordersLapsed int
	questsDone, questsLapsed      int
}

// result is one finished (or failed) game.
type result struct {
	spec
	rows []roundRow
	// reached is the round each rank was first reached in.
	reached map[core.Rank]int
	err     error  // the first broken rule, if any
	save    []byte // the game as it was when it broke
	took    time.Duration
	slowest time.Duration
	refused map[string]int
}

// play plays one game for rounds rounds, checking a deep share of its
// moves (see checker).
func play(s spec, rounds int, deep float64) (res result) {
	res = result{spec: s, reached: map[core.Rank]int{}}
	start := time.Now()
	g := core.NewSeeded(s.seed)
	bt := newBot(s.bot, s.seed)
	ck := &checker{deep: deep, slow: slowMove, rng: rand.New(rand.NewPCG(s.seed, 7))}
	defer func() {
		if p := recover(); p != nil {
			res.err = fmt.Errorf("the bot panicked: %v", p)
		}
		if res.err != nil {
			res.save, _ = g.Save()
		}
		res.took, res.slowest, res.refused = time.Since(start), ck.slowest, bt.rejected
	}()

	var t tally
	for range rounds {
		t.before(g)
		r, err := bt.playRound(g, s.discard, ck)
		if err != nil {
			res.err = err
			return res
		}
		row := t.after(g, r)
		for rank := core.RankHamlet; rank <= row.topRank; rank++ {
			if _, ok := res.reached[rank]; !ok {
				res.reached[rank] = row.round
			}
		}
		res.rows = append(res.rows, row)
	}
	return res
}

// tally keeps count of orders and quests across a game.
type tally struct {
	order                         *core.Order
	quests                        map[core.Quest]bool
	ordersDelivered, ordersLapsed int
	questsLapsed                  int
}

// before notes the open order and quests as the round starts.
func (t *tally) before(g *core.Game) {
	t.order = nil
	if o, ok := g.Order(); ok {
		t.order = &o
	}
	if t.quests == nil {
		t.quests = map[core.Quest]bool{}
	}
	for _, q := range g.Quests() {
		t.quests[q] = true
	}
}

// after sums up the round just ended.
func (t *tally) after(g *core.Game, r roundReport) roundRow {
	e := r.outcome
	row := roundRow{
		round: r.round, score: g.Score(), points: e.Points,
		store: g.Store(), balance: e.Balance, made: e.Made,
		settlements: len(e.Settlements), boardTiles: g.Board().Len(),
		discarded: r.discarded, stuck: len(r.stuck), moves: r.played,
	}
	for _, n := range r.played {
		row.played += n
	}
	for _, s := range e.Settlements {
		row.cityTiles += len(s.Tiles)
		row.centres += s.Centres
		row.topRank = max(row.topRank, s.Rank)
		if !s.Fed {
			row.hungry++
			row.lacks = row.lacks.Add(s.Lacks())
		}
	}
	// The order: delivered this round, or lapsed at its end.
	if r.played["Deliver"] > 0 {
		t.ordersDelivered++
	} else if t.order != nil && t.order.Due < g.Round() {
		t.ordersLapsed++
	}
	finished := map[core.Quest]bool{}
	for _, q := range g.QuestsFinished() {
		finished[q] = true
	}
	for q := range t.quests {
		if !finished[q] && q.Due < g.Round() {
			t.questsLapsed++
			delete(t.quests, q)
		}
	}
	row.ordersDelivered, row.ordersLapsed = t.ordersDelivered, t.ordersLapsed
	row.questsDone, row.questsLapsed = len(finished), t.questsLapsed
	return row
}

// runBatch plays every spec on workers goroutines, calling done as each
// game finishes, and returns the results in the specs' order.
func runBatch(specs []spec, rounds int, deep float64, workers int, done func(result)) []result {
	if workers <= 0 {
		workers = runtime.NumCPU()
	}
	out := make([]result, len(specs))
	jobs := make(chan int)
	var mu sync.Mutex
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for i := range jobs {
				r := play(specs[i], rounds, deep)
				mu.Lock()
				out[i] = r
				if done != nil {
					done(r)
				}
				mu.Unlock()
			}
		})
	}
	for i := range specs {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return out
}
