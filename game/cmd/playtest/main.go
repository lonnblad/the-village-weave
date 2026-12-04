// Command playtest plays the game headless with a bot, to see how the
// rules hold up over a long game: whether the bot gets stuck, how the
// score grows, and why moves are refused. It prints a line every ten
// rounds (and for every round that left cards in the hand), and can save
// the game to load or replay in the game.
//
//	bazelisk run //game/cmd/playtest -- -seed 2 -rounds 100 -bot builder -save saves
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime/pprof"
	"slices"
	"time"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

func main() {
	seed := flag.Uint64("seed", 1, "the game's seed: the cards drawn")
	rounds := flag.Int("rounds", 100, "rounds to play")
	kind := flag.String("bot", "builder", "the bot: greedy or builder (see bot.go)")
	discard := flag.String("discard", string(discardStuck), "cards to discard each round: none, stuck or keep1")
	save := flag.String("save", "", "folder to save the finished game in (relative to the workspace under bazel run)")
	cpuprofile := flag.String("cpuprofile", "", "write a CPU profile to this file")
	flag.Parse()

	if *kind != "greedy" && *kind != "builder" {
		fail(fmt.Errorf("unknown bot %q: want greedy or builder", *kind))
	}
	rule := discardRule(*discard)
	if !slices.Contains([]discardRule{discardNone, discardStuck, discardKeep1}, rule) {
		fail(fmt.Errorf("unknown discard rule %q: want none, stuck or keep1", *discard))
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

	g := core.NewSeeded(*seed)
	bt := newBot(*kind == "builder", *seed)
	start, clogged := time.Now(), 0
	for range *rounds {
		r, err := bt.playRound(g, rule)
		if err != nil {
			fail(err)
		}
		if len(r.stuck) > 0 {
			clogged++
		}
		if r.round%10 == 0 || r.round <= 5 || len(r.stuck) > 0 {
			printRound(g, r)
		}
	}

	fmt.Printf("\nscore %d after %d rounds, %d rounds left cards in the hand, %v\n",
		g.Score(), *rounds, clogged, time.Since(start).Round(time.Millisecond))
	ringed := 0
	for _, pt := range g.Board().Tiles() {
		if g.Board().IsRinged(pt.Hex) {
			ringed++
		}
	}
	fmt.Printf("%d ringed city tiles, store %v\n", ringed, g.Store())
	printRejected(bt.rejected)

	if *save != "" {
		path, err := saveGame(g, *save, fmt.Sprintf("playtest_seed%d_%s_r%d.json", *seed, *kind, *rounds))
		if err != nil {
			fail(err)
		}
		fmt.Println("saved", path)
	}
}

func printRound(g *core.Game, r roundReport) {
	e := r.outcome
	hungry, centres, tiles := 0, 0, 0
	for _, s := range e.Settlements {
		if !s.Fed {
			hungry++
		}
		centres += s.Centres
		tiles += len(s.Tiles)
	}
	fmt.Printf("r%3d score %6d %+5d | %2d settlements (%d hungry) %3d city tiles %2d centres | board %3d | store %v | played %v | left %v\n",
		r.round, g.Score(), e.Points, len(e.Settlements), hungry, tiles, centres, g.Board().Len(), g.Store(), r.played, r.stuck)
}

// printRejected lists the commonest reasons moves were refused.
func printRejected(counts map[string]int) {
	reasons := make([]string, 0, len(counts))
	for k := range counts {
		reasons = append(reasons, k)
	}
	slices.SortFunc(reasons, func(a, b string) int { return counts[b] - counts[a] })
	for _, k := range reasons[:min(8, len(reasons))] {
		fmt.Printf("  refused %6d× %s\n", counts[k], k)
	}
}

// saveGame writes g into dir as name, and returns the file's path. Under
// bazel run, a relative dir is in the workspace.
func saveGame(g *core.Game, dir, name string) (string, error) {
	if ws := os.Getenv("BUILD_WORKSPACE_DIRECTORY"); ws != "" && !filepath.IsAbs(dir) {
		dir = filepath.Join(ws, dir)
	}
	data, err := g.Save()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, name)
	return path, os.WriteFile(path, data, 0o644)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "playtest:", err)
	os.Exit(1)
}
