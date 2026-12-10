// Command playtest plays many games headless with bots, to find bugs in
// the rules and to collect data for balancing the numbers.
//
// It plays every seed with every bot and discard rule, in parallel,
// checking the game after every move (see checker), and writes into the
// out folder:
//
//	rounds.csv    a row for every round of every game: score, store,
//	              balance, what was made and lacked, settlements, ranks,
//	              orders, quests and moves
//	games.csv     a row for every game, with the round each rank was
//	              reached in
//	summary.txt   the summary it prints: scores, how soon ranks come,
//	              shortages, what piles up, orders and quests
//	failures/     each game that broke a rule, saved as it was when it
//	              broke (load it in the game), with what broke
//
//	bazelisk run //game/cmd/playtest -- -seeds 20 -rounds 80
//	bazelisk run //game/cmd/playtest -- -seeds 5 -bots builder -discard stuck -deep 1
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/pprof"
	"slices"
	"strings"
	"time"
)

func main() {
	seeds := flag.Int("seeds", 10, "how many seeds to play, from -seed on")
	first := flag.Uint64("seed", 1, "the first seed")
	rounds := flag.Int("rounds", 60, "rounds to play in each game")
	bots := flag.String("bots", strings.Join(botKinds, ","), "the bots to play, comma-separated (see bot.go)")
	discards := flag.String("discard", "stuck", "discard rules, comma-separated: none, stuck, keep1")
	deep := flag.Float64("deep", 0.05, "the share of moves checked by saving, loading and undoing (slow)")
	workers := flag.Int("workers", 0, "games played at once (0: one per CPU)")
	out := flag.String("out", "playtest-out", "folder to write the data into (relative to the workspace under bazel run)")
	cpuprofile := flag.String("cpuprofile", "", "write a CPU profile to this file")
	flag.Parse()

	var specs []spec
	for _, b := range strings.Split(*bots, ",") {
		if !slices.Contains(botKinds, b) {
			fail(fmt.Errorf("unknown bot %q: want one of %v", b, botKinds))
		}
		for _, d := range strings.Split(*discards, ",") {
			if !slices.Contains(discardRules, discardRule(d)) {
				fail(fmt.Errorf("unknown discard rule %q: want one of %v", d, discardRules))
			}
			for i := range uint64(*seeds) {
				specs = append(specs, spec{seed: *first + i, bot: b, discard: discardRule(d)})
			}
		}
	}
	if *cpuprofile != "" {
		f, err := os.Create(*cpuprofile)
		if err != nil {
			fail(err)
		}
		if err := pprof.StartCPUProfile(f); err != nil {
			fail(err)
		}
		defer pprof.StopCPUProfile()
	}

	start, n := time.Now(), 0
	results := runBatch(specs, *rounds, *deep, *workers, func(r result) {
		n++
		status := fmt.Sprintf("score %d", r.last().score)
		if r.err != nil {
			status = "BROKE: " + firstLine(r.err.Error())
		}
		fmt.Fprintf(os.Stderr, "[%d/%d] %v: %s (%v)\n", n, len(specs), r.spec, status, r.took.Round(time.Millisecond))
	})

	dir := *out
	if ws := os.Getenv("BUILD_WORKSPACE_DIRECTORY"); ws != "" && !filepath.IsAbs(dir) {
		dir = filepath.Join(ws, dir)
	}
	if err := writeData(dir, results); err != nil {
		fail(err)
	}
	var sum bytes.Buffer
	summarize(&sum, results, *rounds)
	fmt.Fprintf(&sum, "\n%d games in %v; data in %s\n", len(results), time.Since(start).Round(time.Millisecond), dir)
	if err := os.WriteFile(filepath.Join(dir, "summary.txt"), sum.Bytes(), 0o644); err != nil {
		fail(err)
	}
	_, _ = io.Copy(os.Stdout, &sum)
	for _, r := range results {
		if r.err != nil {
			os.Exit(2)
		}
	}
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "playtest:", err)
	os.Exit(1)
}
