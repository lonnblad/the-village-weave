package main

import (
	"cmp"
	"encoding/csv"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// writeData writes rounds.csv (a row for every round of every game) and
// games.csv (a row for every game) into dir, and each broken game as a
// save in dir/failures, to load in the game.
func writeData(dir string, results []result) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	res := core.Resources()
	var moveKinds []string
	for _, r := range results {
		for _, row := range r.rows {
			for k := range row.moves {
				if !slices.Contains(moveKinds, k) {
					moveKinds = append(moveKinds, k)
				}
			}
		}
	}
	slices.Sort(moveKinds)

	head := []string{"seed", "bot", "discard", "round", "score", "points", "settlements", "hungry",
		"city_tiles", "centres", "top_rank", "board_tiles", "played", "stuck", "discarded",
		"orders_delivered", "orders_lapsed", "quests_done", "quests_lapsed"}
	for _, r := range res {
		head = append(head, "store_"+r.String(), "balance_"+r.String(), "made_"+r.String(), "lacks_"+r.String())
	}
	for _, k := range moveKinds {
		head = append(head, "moves_"+strings.ReplaceAll(strings.ToLower(k), " ", "_"))
	}
	err := writeCSV(filepath.Join(dir, "rounds.csv"), head, func(w func([]string)) {
		for _, r := range results {
			for _, row := range r.rows {
				rec := []string{strconv.FormatUint(r.seed, 10), r.bot, string(r.discard),
					itoa(row.round), itoa(row.score), itoa(row.points), itoa(row.settlements), itoa(row.hungry),
					itoa(row.cityTiles), itoa(row.centres), row.topRank.String(), itoa(row.boardTiles),
					itoa(row.played), itoa(row.stuck), itoa(row.discarded),
					itoa(row.ordersDelivered), itoa(row.ordersLapsed), itoa(row.questsDone), itoa(row.questsLapsed)}
				for _, x := range res {
					rec = append(rec, itoa(row.store[x]), itoa(row.balance[x]), itoa(row.made[x]), itoa(row.lacks[x]))
				}
				for _, k := range moveKinds {
					rec = append(rec, itoa(row.moves[k]))
				}
				w(rec)
			}
		}
	})
	if err != nil {
		return err
	}

	head = []string{"seed", "bot", "discard", "rounds", "score", "top_rank", "broken", "seconds", "slowest_move_ms"}
	ranks := core.Ranks()
	for _, rk := range ranks {
		head = append(head, "reached_"+strings.ReplaceAll(strings.ToLower(rk.String()), " ", "_"))
	}
	err = writeCSV(filepath.Join(dir, "games.csv"), head, func(w func([]string)) {
		for _, r := range results {
			last := r.last()
			broken := ""
			if r.err != nil {
				broken = r.err.Error()
			}
			rec := []string{strconv.FormatUint(r.seed, 10), r.bot, string(r.discard), itoa(len(r.rows)),
				itoa(last.score), last.topRank.String(), broken,
				fmt.Sprintf("%.2f", r.took.Seconds()), itoa(int(r.slowest.Milliseconds()))}
			for _, rk := range ranks {
				at := ""
				if n, ok := r.reached[rk]; ok {
					at = itoa(n)
				}
				rec = append(rec, at)
			}
			w(rec)
		}
	})
	if err != nil {
		return err
	}

	for _, r := range results {
		if r.err == nil || r.save == nil {
			continue
		}
		fail := filepath.Join(dir, "failures")
		if err := os.MkdirAll(fail, 0o755); err != nil {
			return err
		}
		name := fmt.Sprintf("seed%d_%s_%s", r.seed, r.bot, r.discard)
		if err := os.WriteFile(filepath.Join(fail, name+".json"), r.save, 0o644); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(fail, name+".txt"), []byte(r.err.Error()+"\n"), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func writeCSV(path string, head []string, rows func(w func([]string))) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	w := csv.NewWriter(f)
	_ = w.Write(head)
	rows(func(rec []string) { _ = w.Write(rec) })
	w.Flush()
	return cmp.Or(w.Error(), f.Close())
}

func itoa(n int) string { return strconv.Itoa(n) }

func (r result) last() roundRow {
	if len(r.rows) == 0 {
		return roundRow{}
	}
	return r.rows[len(r.rows)-1]
}

// summarize writes a summary of the batch to w: for each bot and discard
// rule, the scores, how soon each rank is reached, how often settlements
// go hungry and for what, what piles up in the store, orders and quests,
// and the moves made; then the broken games.
func summarize(w io.Writer, results []result, rounds int) {
	type key struct {
		bot     string
		discard discardRule
	}
	groups := map[key][]result{}
	for _, r := range results {
		k := key{r.bot, r.discard}
		groups[k] = append(groups[k], r)
	}
	keys := slices.SortedFunc(maps.Keys(groups), func(a, b key) int {
		return cmp.Or(cmp.Compare(slices.Index(botKinds, a.bot), slices.Index(botKinds, b.bot)), cmp.Compare(a.discard, b.discard))
	})
	res := core.Resources()
	for _, k := range keys {
		g := groups[k]
		fmt.Fprintf(w, "\n== %s bot, discard %s: %d games of %d rounds ==\n", k.bot, k.discard, len(g), rounds)

		var scores, perRound []float64
		var hungry, short [16]float64
		var roundsN, stuck, discarded, hungryRounds float64
		var delivered, lapsed, qDone, qLapsed float64
		stores := map[core.Resource][]float64{}
		moves := map[string]float64{}
		for _, r := range g {
			last := r.last()
			scores = append(scores, float64(last.score))
			if n := len(r.rows); n >= 10 {
				perRound = append(perRound, float64(last.score-r.rows[n-10].score)/10)
			}
			for _, x := range res {
				stores[x] = append(stores[x], float64(last.store[x]))
			}
			delivered += float64(last.ordersDelivered)
			lapsed += float64(last.ordersLapsed)
			qDone += float64(last.questsDone)
			qLapsed += float64(last.questsLapsed)
			for _, row := range r.rows {
				roundsN++
				if row.stuck > 0 {
					stuck++
				}
				discarded += float64(row.discarded)
				if row.hungry > 0 {
					hungryRounds++
				}
				for _, x := range res {
					if row.lacks[x] > 0 {
						short[x]++
					}
					if row.balance[x] < 0 {
						hungry[x]++
					}
				}
				for m, n := range row.moves {
					moves[m] += float64(n)
				}
			}
		}
		fmt.Fprintf(w, "score at the end      %s\n", quartiles(scores))
		fmt.Fprintf(w, "points a round (last 10 rounds) %s\n", quartiles(perRound))

		fmt.Fprintf(w, "ranks reached (share of games, round: median [25%%–75%%]):\n")
		for _, rk := range core.Ranks()[1:] {
			var at []float64
			for _, r := range g {
				if n, ok := r.reached[rk]; ok {
					at = append(at, float64(n))
				}
			}
			if len(at) == 0 {
				fmt.Fprintf(w, "  %-11s never\n", rk)
				continue
			}
			fmt.Fprintf(w, "  %-11s %3.0f%%  round %s\n", rk, 100*float64(len(at))/float64(len(g)), quartiles(at))
		}

		fmt.Fprintf(w, "rounds with a hungry settlement %.0f%%; short of (share of rounds, after the store):", 100*hungryRounds/roundsN)
		for _, x := range res {
			if short[x] > 0 {
				fmt.Fprintf(w, " %s %.0f%%", x, 100*short[x]/roundsN)
			}
		}
		fmt.Fprintf(w, "\nrounds the land made too little (before the store):")
		for _, x := range res {
			if hungry[x] > 0 {
				fmt.Fprintf(w, " %s %.0f%%", x, 100*hungry[x]/roundsN)
			}
		}
		fmt.Fprintf(w, "\nstore at the end (median):")
		for _, x := range res {
			fmt.Fprintf(w, " %s %.0f", x, median(stores[x]))
		}
		n := float64(len(g))
		fmt.Fprintf(w, "\norders a game: %.1f delivered, %.1f lapsed; quests: %.1f done, %.1f lapsed\n",
			delivered/n, lapsed/n, qDone/n, qLapsed/n)
		fmt.Fprintf(w, "rounds with cards left over %.0f%%, cards discarded a round %.2f\n", 100*stuck/roundsN, discarded/roundsN)
		fmt.Fprintf(w, "moves a game:")
		for _, m := range slices.Sorted(maps.Keys(moves)) {
			fmt.Fprintf(w, " %s %.1f ·", m, moves[m]/n)
		}
		fmt.Fprintln(w)
	}

	var broken []result
	for _, r := range results {
		if r.err != nil {
			broken = append(broken, r)
		}
	}
	fmt.Fprintf(w, "\n%d of %d games broke a rule\n", len(broken), len(results))
	for _, r := range broken {
		fmt.Fprintf(w, "  %v, round %d: %v\n", r.spec, len(r.rows)+1, r.err)
	}
}

func median(xs []float64) float64 { return quantile(xs, 0.5) }

func quantile(xs []float64, q float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	s := slices.Sorted(slices.Values(xs))
	return s[int(q*float64(len(s)-1)+0.5)]
}

func quartiles(xs []float64) string {
	if len(xs) == 0 {
		return "–"
	}
	return fmt.Sprintf("%.0f [%.0f–%.0f]", median(xs), quantile(xs, 0.25), quantile(xs, 0.75))
}
