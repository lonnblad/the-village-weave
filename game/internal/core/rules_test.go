package core

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/cucumber/godog"
)

// TestRules runs the rule scenarios in game/rules: the game's rules written
// out as examples, in Gherkin. See game/rules/README.md for how to write
// them.
func TestRules(t *testing.T) {
	suite := godog.TestSuite{
		ScenarioInitializer: func(sc *godog.ScenarioContext) {
			w := &world{}
			sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
				*w = world{board: NewBoard(), at: map[string]Hex{}}
				return ctx, nil
			})
			w.steps(sc)
		},
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    []string{"../../rules"},
			Strict:   true,
			NoColors: true,
			TestingT: t,
		},
	}
	if suite.Run() != 0 {
		t.Fatal("rule scenarios failed")
	}
}

// world is the state of one scenario: a board, and the names given to its
// tiles and spots.
type world struct {
	board *Board
	at    map[string]Hex
}

func (w *world) steps(sc *godog.ScenarioContext) {
	sc.Step(`^the old rules, where the croft's own tile is upgraded$`, func() { w.board.homeUpgrades = true })
	sc.Step(`^the board:$`, w.setUp)
	sc.Step(`^a city is built over (\w+)$`, func(n string) error { return w.do(n, func(h Hex) { w.board.BuildOver(h, City) }) })
	sc.Step(`^(?:a |an )?(forest|field|mountain|city) is placed at (\w+)$`, func(kind, n string) error {
		return w.do(n, func(h Hex) { w.board.Place(h, tileKinds[kind]) })
	})
	sc.Step(`^(\w+) is upgraded$`, func(n string) error { return w.do(n, w.board.Upgrade) })

	sc.Step(`^(\w+) is a (croft|quarry|windmill|charcoal kiln)$`, w.isHomestead)
	sc.Step(`^(\w+) is not a homestead$`, w.isNoHomestead)
	sc.Step(`^(\w+) is a (windmill|charcoal kiln) worked by (\w+)$`, w.isWorkshop)
	sc.Step(`^(\w+) works (\w+(?:(?:, | and )\w+)*)$`, w.works)
	sc.Step(`^(\w+) can become a town centre$`, func(n string) error { return w.check(n, "can become a town centre", true, w.board.CanBeCentre) })
	sc.Step(`^(\w+) can't become a town centre$`, func(n string) error { return w.check(n, "can become a town centre", false, w.board.CanBeCentre) })
	sc.Step(`^(\w+) is a town centre$`, func(n string) error { return w.check(n, "is a town centre", true, w.board.IsTown) })
	sc.Step(`^(\w+) has a canal$`, func(n string) error {
		return w.check(n, "has a canal", true, func(h Hex) bool { _, ok := w.board.Canal(h); return ok })
	})
	sc.Step(`^a tile at (\w+) needs a canal$`, func(n string) error { return w.check(n, "needs a canal", true, w.board.NeedsCanal) })
	sc.Step(`^a tile at (\w+) needs no canal$`, func(n string) error { return w.check(n, "needs a canal", false, w.board.NeedsCanal) })
	sc.Step(`^(\w+)'s canal runs from (\w+) to (\w+)$`, w.canalRuns)
	sc.Step(`^a mountain can't be placed at (\w+)$`, func(n string) error {
		return w.check(n, "would shut the harbour", true, func(h Hex) bool { return w.board.BlocksHarbour(h, Mountain) })
	})
	sc.Step(`^only a city may be placed at (\w+)$`, func(n string) error { return w.check(n, "is harbour water", true, w.board.IsHarbourWater) })
	sc.Step(`^(\w+) has a harbour at (\w+(?:(?:, | and )\w+)*)$`, w.hasHarbour)
	sc.Step(`^(\w+) works no other land$`, func(n string) error { return w.works(n, "") })
}

var tileKinds = map[string]TileType{"forest": Forest, "field": Grain, "mountain": Mountain, "city": City}

// A board is drawn with a hex every four columns, each row shifted two
// columns from the one above (r grows downwards, q to the right):
//
//	  C   C
//	Fa  Fb  M
//	  Ka  .x
//
// Each hex is a letter for its tile, then an optional name for steps to
// refer to it by:
//
//	F forest   G field   M mountain   C city
//	K a forest upgraded to a charcoal kiln, W a field upgraded to a windmill
//	. an empty spot, to place a tile on later
//
// The tiles are placed in reading order, which is also how old they are,
// and then the K and W tiles are upgraded: as in the game, only land a
// croft works can be (see Game.Place).
var boardLetters = map[byte]TileType{'F': Forest, 'G': Grain, 'M': Mountain, 'C': City, 'K': Forest, 'W': Grain}

func (w *world) setUp(doc *godog.DocString) error {
	var upgrades []Hex
	base := -1
	for r, line := range strings.Split(doc.Content, "\n") {
		for c := 0; c < len(line); {
			if line[c] == ' ' {
				c++
				continue
			}
			end := c
			for end < len(line) && line[end] != ' ' {
				end++
			}
			tok := line[c:end]
			if base < 0 {
				base = ((c-2*r)%4 + 4) % 4
			}
			if (c-2*r-base)%4 != 0 {
				return fmt.Errorf("row %d: %q is not on the hex grid (a hex every 4 columns, each row shifted 2)", r+1, tok)
			}
			h := Hex{Q: (c - 2*r - base) / 4, R: r}
			if name := tok[1:]; name != "" {
				if _, dup := w.at[name]; dup {
					return fmt.Errorf("two hexes are named %q", name)
				}
				w.at[name] = h
			}
			switch t, ok := boardLetters[tok[0]]; {
			case tok[0] == '.':
			case !ok:
				return fmt.Errorf("row %d: unknown tile %q", r+1, tok)
			default:
				w.board.Place(h, t)
				if tok[0] == 'K' || tok[0] == 'W' {
					upgrades = append(upgrades, h)
				}
			}
			c = end
		}
	}
	for _, h := range upgrades {
		if _, home := w.board.Homesteads()[h]; !w.board.homeUpgrades && (home || !w.worked(h)) {
			return fmt.Errorf("%s can't be upgraded: only land a croft works can (%s)", w.nameOf(h), w.describe(h))
		}
		w.board.Upgrade(h)
	}
	return nil
}

func (w *world) worked(h Hex) bool {
	_, ok := w.board.WorkedBy()[h]
	return ok
}

func (w *world) hex(name string) (Hex, error) {
	h, ok := w.at[name]
	if !ok {
		return h, fmt.Errorf("no hex is named %q on the board", name)
	}
	return h, nil
}

func (w *world) do(name string, f func(Hex)) error {
	h, err := w.hex(name)
	if err == nil {
		f(h)
	}
	return err
}

// nameOf names h for messages: by its name on the board, or else where it is.
func (w *world) nameOf(h Hex) string {
	for n, at := range w.at {
		if at == h {
			return n
		}
	}
	return fmt.Sprintf("(%d,%d)", h.Q, h.R)
}

var tradesNamed = map[string]Trade{"croft": Croft, "quarry": Quarry, "windmill": Windmill, "charcoal kiln": CharcoalKiln}

func (w *world) isHomestead(name, trade string) error {
	h, err := w.hex(name)
	if err != nil {
		return err
	}
	home, ok := w.board.Homesteads()[h]
	switch {
	case !ok:
		return fmt.Errorf("%s is not a homestead (%s)", name, w.describe(h))
	case home.Trade != tradesNamed[trade]:
		return fmt.Errorf("%s is a %v, not a %s", name, strings.ToLower(home.Trade.String()), trade)
	}
	return nil
}

func (w *world) isNoHomestead(name string) error {
	h, err := w.hex(name)
	if err != nil {
		return err
	}
	if home, ok := w.board.Homesteads()[h]; ok {
		return fmt.Errorf("%s is a %v homestead", name, strings.ToLower(home.Trade.String()))
	}
	return nil
}

func (w *world) isWorkshop(name, trade, by string) error {
	h, err := w.hex(name)
	if err != nil {
		return err
	}
	c, err := w.hex(by)
	if err != nil {
		return err
	}
	shop, ok := w.board.Workshops()[h]
	switch {
	case !ok:
		return fmt.Errorf("%s is not a workshop (%s)", name, w.describe(h))
	case shop.Trade != tradesNamed[trade]:
		return fmt.Errorf("%s is a %v, not a %s", name, strings.ToLower(shop.Trade.String()), trade)
	case w.board.WorkedBy()[h] != c:
		return fmt.Errorf("%s is worked by %s, not %s", name, w.nameOf(w.board.WorkedBy()[h]), by)
	}
	return nil
}

// names splits "a, b and c" into its names.
func names(list string) []string {
	if list == "" {
		return nil
	}
	return strings.FieldsFunc(strings.ReplaceAll(list, " and ", ","), func(r rune) bool { return r == ',' || r == ' ' })
}

func (w *world) works(name, list string) error {
	if name == "nobody" {
		return w.nobodyWorks(list)
	}
	c, err := w.hex(name)
	if err != nil {
		return err
	}
	var want, got []string
	for _, n := range names(list) {
		if _, err := w.hex(n); err != nil {
			return err
		}
		want = append(want, n)
	}
	for t, by := range w.board.WorkedBy() {
		if by == c && t != c {
			got = append(got, w.nameOf(t))
		}
	}
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(want, got) {
		return fmt.Errorf("%s works %v, not %v", name, got, want)
	}
	return nil
}

// check reports whether f says what it should about the hex named n: want
// is whether n what (as in "x is a town centre").
func (w *world) check(n, what string, want bool, f func(Hex) bool) error {
	h, err := w.hex(n)
	if err != nil {
		return err
	}
	if f(h) != want {
		not := " not"
		if !want {
			not = ""
		}
		return fmt.Errorf("it's%s so that %s %s", not, n, what)
	}
	return nil
}

func (w *world) hasHarbour(name, list string) error {
	c, err := w.hex(name)
	if err != nil {
		return err
	}
	var want, got []string
	for _, n := range names(list) {
		if _, err := w.hex(n); err != nil {
			return err
		}
		want = append(want, n)
	}
	for _, g := range w.board.Harbours()[c] {
		got = append(got, w.nameOf(g))
	}
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(want, got) {
		return fmt.Errorf("%s has a harbour at %v, not %v", name, got, want)
	}
	return nil
}

func (w *world) nobodyWorks(list string) error {
	for _, n := range names(list) {
		h, err := w.hex(n)
		if err != nil {
			return err
		}
		if by, ok := w.board.WorkedBy()[h]; ok {
			return fmt.Errorf("%s is worked by %s", n, w.nameOf(by))
		}
	}
	return nil
}

// describe says what a tile is, for messages.
func (w *world) describe(h Hex) string {
	t, ok := w.board.At(h)
	if !ok {
		return "nothing there"
	}
	s := strings.ToLower(t.String())
	if w.board.Upgraded(h) {
		s += ", upgraded"
	}
	if by, ok := w.board.WorkedBy()[h]; ok {
		s += ", worked by " + w.nameOf(by)
	} else {
		s += ", worked by nobody"
	}
	return s
}

func (w *world) canalRuns(name, from, to string) error {
	h, err := w.hex(name)
	if err != nil {
		return err
	}
	way, ok := w.board.Canal(h)
	if !ok {
		return fmt.Errorf("%s has no canal", name)
	}
	nb := h.Neighbors()
	if got := [2]string{w.nameOf(nb[way.In]), w.nameOf(nb[way.Out])}; got != [2]string{from, to} {
		return fmt.Errorf("%s's canal runs from %s to %s", name, got[0], got[1])
	}
	return nil
}
