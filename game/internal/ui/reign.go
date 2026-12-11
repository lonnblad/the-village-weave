package ui

import (
	"cmp"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// Reigns: a new game is a reign of 30, 60 or 90 rounds, or endless (see
// core/reign.go). When a reign ends, its summary shows and its result is
// kept in reigns.json in the save folder; the best show on the new game
// menu and the Best reigns screen.

// reignResult is a finished reign, as kept in reigns.json.
type reignResult struct {
	Score   int       `json:"score"`
	Rounds  int       `json:"rounds"`
	TopRank string    `json:"top_rank"`
	Tiles   int       `json:"tiles"` // city tiles in its largest settlement
	Seed    string    `json:"seed"`
	Date    time.Time `json:"date"`
}

const reignsFile = "reigns.json"

// reignLabel names a reign of n rounds.
func reignLabel(n int) string {
	switch n {
	case 0:
		return "Endless"
	case 30:
		return "Short reign"
	case 60:
		return "Reign"
	case 90:
		return "Long reign"
	}
	return fmt.Sprintf("Reign of %d rounds", n)
}

// loadReigns reads the finished reigns kept in dir, best first.
func loadReigns(dir string) []reignResult {
	data, err := os.ReadFile(filepath.Join(dir, reignsFile))
	if err != nil {
		return nil
	}
	var out []reignResult
	if json.Unmarshal(data, &out) != nil {
		return nil
	}
	sortReigns(out)
	return out
}

func sortReigns(rs []reignResult) {
	slices.SortStableFunc(rs, func(a, b reignResult) int {
		return cmp.Or(cmp.Compare(a.Rounds, b.Rounds), cmp.Compare(b.Score, a.Score), b.Date.Compare(a.Date))
	})
}

// bestReign returns the best result for reigns of n rounds.
func bestReign(rs []reignResult, n int) (reignResult, bool) {
	for _, r := range rs { // best first within each length
		if r.Rounds == n {
			return r, true
		}
	}
	return reignResult{}, false
}

// recordReign keeps the result of g's finished reign in dir, unless it is
// kept already (the same seed and length: a reign loaded again).
func recordReign(g *core.Game, dir string) error {
	score, ok := g.FinalScore()
	if !ok {
		return nil
	}
	seed := strconv.FormatUint(g.Seed(), 10)
	rs := loadReigns(dir)
	for _, r := range rs {
		if r.Seed == seed && r.Rounds == g.Reign() {
			return nil
		}
	}
	res := reignResult{Score: score, Rounds: g.Reign(), Seed: seed, Date: time.Now()}
	if s, ok := largestSettlement(g); ok {
		res.TopRank, res.Tiles = s.Rank.String(), len(s.Tiles)
	}
	rs = append(rs, res)
	sortReigns(rs)
	data, err := json.MarshalIndent(rs, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, reignsFile), data, 0o644)
}

// largestSettlement returns g's highest-ranked settlement, the largest
// on a tie.
func largestSettlement(g *core.Game) (core.SettlementEconomy, bool) {
	ss := settlementsByRank(g)
	if len(ss) == 0 {
		return core.SettlementEconomy{}, false
	}
	return ss[0], true
}

// settlementsByRank returns g's settlements, highest rank and largest
// first.
func settlementsByRank(g *core.Game) []core.SettlementEconomy {
	ss := slices.Clone(g.Economy().Settlements)
	slices.SortStableFunc(ss, func(a, b core.SettlementEconomy) int {
		return cmp.Or(cmp.Compare(b.Rank, a.Rank), cmp.Compare(len(b.Tiles), len(a.Tiles)))
	})
	return ss
}

// reignSummary is the lines the end of a reign shows under its title.
func reignSummary(g *core.Game) []string {
	score, _ := g.FinalScore()
	lines := []string{fmt.Sprintf("Final score %d after %d rounds", score, g.Reign())}
	ss := settlementsByRank(g)
	const shown = 4
	for _, s := range ss[:min(len(ss), shown)] {
		lines = append(lines, fmt.Sprintf("%s  ·  %s", s.Rank, plural(len(s.Tiles), "city tile")))
	}
	if n := len(ss) - shown; n > 0 {
		lines = append(lines, fmt.Sprintf("and %s more", plural(n, "settlement")))
	}
	delivered := 0
	for _, a := range g.Actions() {
		if a.Deliver {
			delivered++
		}
	}
	lines = append(lines, fmt.Sprintf("%s delivered  ·  %s done",
		plural(delivered, "order"), plural(len(g.QuestsFinished()), "quest")))
	if best, ok := bestReign(loadReigns(saveDir()), g.Reign()); ok && best.Score > score {
		lines = append(lines, fmt.Sprintf("Best %s so far: %d", lowerFirst(reignLabel(g.Reign())), best.Score))
	} else if ok {
		lines = append(lines, "Your best "+lowerFirst(reignLabel(g.Reign()))+" yet!")
	}
	return lines
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	return string(s[0]|0x20) + s[1:]
}

// newGameMenu lets the player pick a reign's length, or an endless game,
// showing the best result for each.
func newGameMenu(f *fonts, start startFunc) *menu {
	m := &menu{fonts: f, lake: &lake{}, tiles: newTileRenderer(90), title: "New game", compact: true, back: sceneMenu}
	rs := loadReigns(saveDir())
	for _, n := range append(slices.Clone(core.ReignLengths), 0) {
		label := reignLabel(n)
		if n > 0 {
			label += fmt.Sprintf("  ·  %d rounds", n)
			if best, ok := bestReign(rs, n); ok {
				label += fmt.Sprintf("  ·  best %d", best.Score)
			}
		} else {
			label += "  ·  play as long as you like"
		}
		m.items = append(m.items, menuItem{label: label, action: func() (sceneID, error) {
			start(core.NewReign(rand.Uint64(), n), false)
			return sceneBoard, nil
		}})
	}
	m.selected = 1 // a reign of 60
	m.items = append(m.items, menuItem{label: "Back", action: func() (sceneID, error) { return sceneMenu, nil }})
	return m
}

// bestReignsMenu lists the best finished reigns of each length.
func bestReignsMenu(f *fonts) *menu {
	m := &menu{fonts: f, lake: &lake{}, tiles: newTileRenderer(90), title: "Best reigns", compact: true, back: sceneMenu}
	rs := loadReigns(saveDir())
	if len(rs) == 0 {
		m.note = "No reign finished yet."
	}
	const perLength = 3
	for _, n := range core.ReignLengths {
		k := 0
		for _, r := range rs {
			if r.Rounds != n || k >= perLength {
				continue
			}
			k++
			m.lines = append(m.lines, fmt.Sprintf("%s  ·  %d  ·  %s of %s  ·  %s",
				reignLabel(n), r.Score, r.TopRank, plural(r.Tiles, "tile"), r.Date.Format("2 Jan 2006")))
		}
	}
	m.items = append(m.items, menuItem{label: "Back", action: func() (sceneID, error) { return sceneMenu, nil }, placed: true, row: len(m.lines)})
	return m
}
