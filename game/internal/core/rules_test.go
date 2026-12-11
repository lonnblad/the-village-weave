package core

import (
	"context"
	"fmt"
	"regexp"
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
			// Whatever a scenario does, the board keeps to its rules.
			sc.StepContext().After(func(ctx context.Context, _ *godog.Step, _ godog.StepResultStatus, err error) (context.Context, error) {
				if err == nil {
					err = w.board.Check()
				}
				return ctx, err
			})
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
	game  *Game // for the steps about orders, quests and ranks, playing on board
	rules int   // the rules the game is played by, if not the current ones
}

func (w *world) steps(sc *godog.ScenarioContext) {
	sc.Step(`^the old rules, where the croft's own tile is upgraded$`, func() { w.board.homeUpgrades = true })
	old := func(rules int) func() {
		return func() {
			w.rules = rules
			w.board.setRules(rules)
		}
	}
	sc.Step(`^the old rules, before the ladder$`, old(rulesStoreOrders))
	sc.Step(`^the old rules, before sawmills$`, old(rulesLadder))
	sc.Step(`^the old rules, before iron$`, old(rulesSawmill))
	sc.Step(`^the old rules, before walls$`, old(rulesIron))
	sc.Step(`^the old rules, before mines worked more land$`, old(rulesWalls))
	sc.Step(`^the old rules, before crofts moved$`, old(rulesMineLand))
	sc.Step(`^the settlement at (\w+) has (a palisade|a stone wall|no wall)$`, func(at, want string) error {
		h, err := w.hex(at)
		if err != nil {
			return err
		}
		got := w.board.RampartAt(h).String()
		if want != "no wall" {
			want = want[2:]
		}
		if got != want {
			return fmt.Errorf("the settlement at %s has %s", at, got)
		}
		return nil
	})
	sc.Step(`^the board:$`, w.setUp)
	sc.Step(`^a city is built over (\w+)$`, func(n string) error { return w.do(n, func(h Hex) { w.board.BuildOver(h, City) }) })
	sc.Step(`^(?:a |an )?(forest|field|mountain|city) is placed at (\w+)$`, func(kind, n string) error {
		return w.do(n, func(h Hex) { w.board.Place(h, tileKinds[kind]) })
	})
	sc.Step(`^(\w+) is upgraded$`, func(n string) error { return w.do(n, w.board.Upgrade) })

	sc.Step(`^(\w+) is an? (croft|quarry|windmill|charcoal kiln|sawmill|mine|farmstead|forestry)$`, w.isHomestead)
	sc.Step(`^(\w+) is not a homestead$`, w.isNoHomestead)
	sc.Step(`^(\w+) is an? (windmill|charcoal kiln|sawmill|ironworks) worked by (\w+)$`, w.isWorkshop)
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
	w.questSteps(sc)
	w.ladderSteps(sc)
	w.sawmillSteps(sc)
	w.ironSteps(sc)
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
var boardLetters = map[byte]TileType{'F': Forest, 'G': Grain, 'M': Mountain, 'C': City, 'K': Forest, 'W': Grain, 'S': Forest}

func (w *world) setUp(doc *godog.DocString) error {
	var upgrades, sawmills []Hex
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
				switch tok[0] {
				case 'K', 'W':
					upgrades = append(upgrades, h)
				case 'S':
					sawmills = append(sawmills, h)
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
	for _, h := range sawmills {
		if _, home := w.board.Homesteads()[h]; home || !w.worked(h) {
			return fmt.Errorf("%s can't be a sawmill: only land a croft works can (%s)", w.nameOf(h), w.describe(h))
		}
		w.board.BuildSawmill(h)
	}
	// The game played on the board: what is on it already has been paid for.
	w.playing().notePaid()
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
		if w.game != nil {
			w.game.checkBoard()
		}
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

var tradesNamed = map[string]Trade{"croft": Croft, "quarry": Quarry, "windmill": Windmill, "charcoal kiln": CharcoalKiln, "sawmill": Sawmill,
	"mine": Mine, "ironworks": Ironworks, "farmstead": Farmstead, "forestry": Forestry}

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

// questSteps are the steps about orders and land quests, played on the
// board as a game with an empty store.
func (w *world) questSteps(sc *godog.ScenarioContext) {
	sc.Step(`^an order from (\w+) for (.+), paying (.+) and (\d+) points, due in (\d+) rounds?$`,
		func(from, want, pays string, points, due int) error {
			h, err := w.hex(from)
			if err != nil {
				return err
			}
			g := w.playing()
			g.qs.order = &Order{From: h, Want: goodsNamed(want), Pays: goodsNamed(pays), Points: points, Due: g.round + due - 1}
			return nil
		})
	sc.Step(`^a quest to grow (\w+) into a stand of (\d+), paying (.+) and (\d+) points, due in (\d+) rounds?$`,
		func(at string, size int, pays string, points, due int) error {
			h, err := w.hex(at)
			if err != nil {
				return err
			}
			g := w.playing()
			t, _ := w.board.At(h)
			g.qs.quests = append(g.qs.quests, Quest{Kind: QuestStand, At: h, Land: t, Size: size, Pays: goodsNamed(pays), Points: points, Due: g.round + due - 1})
			return nil
		})
	sc.Step(`^a quest to grow the settlement at (\w+), paying (.+) and (\d+) points, due in (\d+) rounds?$`,
		func(at, pays string, points, due int) error {
			h, err := w.hex(at)
			if err != nil {
				return err
			}
			g := w.playing()
			s, _ := w.board.SettlementAt(h)
			q := Quest{Kind: QuestGrow, At: h, Pays: goodsNamed(pays), Points: points, Due: g.round + due - 1}
			if s.Level == "Hamlet" {
				q.Tiles = 3
			} else {
				q.Centres = s.Centres + 1
			}
			g.qs.quests = append(g.qs.quests, q)
			return nil
		})
	sc.Step(`^the store has (.+)$`, func(goods string) { w.playing().store = goodsNamed(goods) })
	sc.Step(`^the store holds (.+)$`, func(goods string) error {
		if got, want := w.playing().store, goodsNamed(goods); got != want {
			return fmt.Errorf("the store holds %v, not %v", got, want)
		}
		return nil
	})
	sc.Step(`^the score is (\d+)$`, func(n int) error {
		if got := w.playing().score; got != n {
			return fmt.Errorf("the score is %d, not %d", got, n)
		}
		return nil
	})
	sc.Step(`^a reign of (\d+) rounds$`, func(n int) { w.playing().reign = n })
	sc.Step(`^an endless game$`, func() { w.playing().reign = 0 })
	sc.Step(`^(\d+) rounds? (?:is|are) left$`, func(n int) error {
		if got := w.playing().RoundsLeft(); got != n {
			return fmt.Errorf("%d rounds are left", got)
		}
		return nil
	})
	sc.Step(`^the reign is over, with a final score of (\d+)$`, func(n int) error {
		g := w.playing()
		if !g.ReignOver() {
			return fmt.Errorf("the reign isn't over in round %d", g.Round())
		}
		if got, _ := g.FinalScore(); got != n {
			return fmt.Errorf("the final score is %d", got)
		}
		return nil
	})
	sc.Step(`^the reign is not over$`, func() error {
		if w.playing().ReignOver() {
			return fmt.Errorf("the reign is over")
		}
		return nil
	})
	sc.Step(`^the reign's final score is still (\d+)$`, func(n int) error {
		if got, ok := w.playing().FinalScore(); !ok || got != n {
			return fmt.Errorf("the final score is %d (%v)", got, ok)
		}
		return nil
	})
	sc.Step(`^no card can be played$`, func() error {
		g := w.playing()
		for _, h := range []Hex{{Q: 2}, {R: 1}} {
			if err := g.CanPlay(h, Grain); err != ErrReignOver {
				return fmt.Errorf("a field card at %v: %v", h, err)
			}
		}
		return nil
	})
	sc.Step(`^cards can be played again$`, func() error { return w.playing().CanPlay(Hex{R: 1}, Grain) })
	sc.Step(`^the round can't be ended$`, func() error {
		if _, err := w.playing().Do(Action{End: true}); err != ErrReignOver {
			return fmt.Errorf("ending the round: %v", err)
		}
		return nil
	})
	sc.Step(`^the game carries on$`, func() error { return w.playing().CarryOn() })
	sc.Step(`^the order is delivered$`, func() error { return w.playing().Deliver() })
	sc.Step(`^the order can't be delivered yet$`, func() error {
		if err := w.playing().CanDeliver(); err != ErrCantDeliver {
			return fmt.Errorf("delivering it: %v, want %v", err, ErrCantDeliver)
		}
		return nil
	})
	sc.Step(`^the order is still open$`, func() error {
		if _, ok := w.playing().Order(); !ok {
			return fmt.Errorf("there is no order")
		}
		return nil
	})
	sc.Step(`^there is no order$`, func() error {
		if o, ok := w.playing().Order(); ok {
			return fmt.Errorf("there is an order, for %v", o.Want)
		}
		return nil
	})
	sc.Step(`^(\d+) rounds? (?:is|are) played$`, func(n int) {
		g := w.playing()
		for range n {
			g.EndRound()
		}
	})
	sc.Step(`^(\d+) rounds? pass(?:es)?$`, func(n int) {
		g := w.playing()
		for range n {
			g.round++
			g.lapse()
		}
	})
	sc.Step(`^the quest at (\w+) is (done|still open)$`, func(at, state string) error {
		h, err := w.hex(at)
		if err != nil {
			return err
		}
		g := w.playing()
		open := slices.ContainsFunc(g.qs.quests, func(q Quest) bool { return q.At == h })
		done := slices.ContainsFunc(g.qs.finished, func(q Quest) bool { return q.At == h })
		switch {
		case state == "done" && !done:
			return fmt.Errorf("the quest at %s isn't done (open: %v)", at, open)
		case state == "still open" && !open:
			return fmt.Errorf("the quest at %s isn't open (done: %v)", at, done)
		}
		return nil
	})
	sc.Step(`^there is no quest at (\w+)$`, func(at string) error {
		h, err := w.hex(at)
		if err != nil {
			return err
		}
		if slices.ContainsFunc(w.playing().qs.quests, func(q Quest) bool { return q.At == h }) {
			return fmt.Errorf("there is a quest at %s", at)
		}
		return nil
	})
}

// playing returns the game played on the scenario's board, with an empty
// store, starting it if need be.
func (w *world) playing() *Game {
	if w.game == nil {
		w.game = NewSeeded(1)
		w.game.board = w.board
		w.game.store = Goods{}
		if w.rules != 0 {
			w.game.rules = w.rules
		}
	}
	return w.game
}

// goodsNamed reads goods written out: "6 charcoal", "3 stone and 2 flour"
// or "nothing".
func goodsNamed(s string) Goods {
	var g Goods
	for _, part := range strings.Split(strings.ReplaceAll(s, " and ", ", "), ", ") {
		var n int
		var name string
		if _, err := fmt.Sscanf(part, "%d %s", &n, &name); err != nil {
			continue
		}
		for _, r := range Resources() {
			if r.String() == name {
				g[r] += n
			}
		}
	}
	return g
}

// ladderSteps are the steps about settlements' ranks.
func (w *world) ladderSteps(sc *godog.ScenarioContext) {
	settlement := func(at string) (Settlement, error) {
		h, err := w.hex(at)
		if err != nil {
			return Settlement{}, err
		}
		s, ok := w.board.SettlementAt(h)
		if !ok {
			return s, fmt.Errorf("%s is not a city tile", at)
		}
		return s, nil
	}
	sc.Step(`^the settlement at (\w+) is an? (hamlet|village|market town|town|city|royal city)$`, func(at, rank string) error {
		s, err := settlement(at)
		if err == nil && !strings.EqualFold(s.Level, rank) {
			err = fmt.Errorf("the settlement at %s is a %s", at, strings.ToLower(s.Level))
		}
		return err
	})
	sc.Step(`^each tile of the settlement at (\w+) scores (\d+) points? a round$`, func(at string, n int) error {
		s, err := settlement(at)
		if err == nil && w.board.TilePoints(s) != n {
			err = fmt.Errorf("each tile of the %s scores %d", strings.ToLower(s.Level), w.board.TilePoints(s))
		}
		return err
	})
}

// sawmillSteps are the steps about sawmills and planks.
func (w *world) sawmillSteps(sc *godog.ScenarioContext) {
	sc.Step(`^(\w+) yields (.+)$`, func(at, goods string) error {
		h, err := w.hex(at)
		if err != nil {
			return err
		}
		if got, want := w.board.Economy().Yield[h], goodsNamed(goods); got != want {
			return fmt.Errorf("%s yields %v, not %v", at, got, want)
		}
		return nil
	})
	sc.Step(`^a sawmill (can|can't) be built at (\w+)$`, func(can, at string) error {
		h, err := w.hex(at)
		if err != nil {
			return err
		}
		g := w.playing()
		store := g.store
		g.store = SawmillCost // what it costs is not the question here
		err = g.CanBuildSawmill(h)
		g.store = store
		switch {
		case can == "can" && err != nil:
			return fmt.Errorf("a sawmill can't be built at %s: %v", at, err)
		case can == "can't" && err == nil:
			return fmt.Errorf("a sawmill can be built at %s", at)
		}
		return nil
	})
	sc.Step(`^the settlement at (\w+) needs (.+) a round besides its houses' needs$`, func(at, goods string) error {
		h, err := w.hex(at)
		if err != nil {
			return err
		}
		s, ok := w.board.Economy().SettlementOf(h)
		if !ok {
			return fmt.Errorf("%s is not a city tile", at)
		}
		houses := Goods{ResGrain: len(s.Tiles), ResWood: len(s.Tiles)}
		if len(s.Tiles) >= 3 {
			houses[ResStone] = len(s.Tiles)
		}
		got := s.Need.Sub(houses)
		if want := goodsNamed(regexp.MustCompile(` \([^)]*\)`).ReplaceAllString(goods, "")); got != want {
			return fmt.Errorf("the %s needs %v besides its houses' needs, not %v", strings.ToLower(s.Level), got, want)
		}
		return nil
	})
}

var cardsNamed = map[string]TileType{"field": Grain, "forest": Forest, "mountain": Mountain, "city": City}

// ironSteps are the steps about the iron chain, and cards played on tiles
// of their own kind.
func (w *world) ironSteps(sc *godog.ScenarioContext) {
	sc.Step(`^an? (field|forest|mountain|city) card is played on (\w+)$`, func(card, at string) error {
		h, err := w.hex(at)
		if err != nil {
			return err
		}
		g := w.playing()
		g.store = g.store.Add(g.play(g.board, h, cardsNamed[card]))
		g.checkBoard()
		return nil
	})
	sc.Step(`^an? (field|forest|mountain|city) card (can|can't) be played on (\w+)$`, func(card, can, at string) error {
		h, err := w.hex(at)
		if err != nil {
			return err
		}
		g := w.playing()
		store := g.store
		for _, r := range Resources() {
			g.store[r] = 100 // what it costs is not the question here
		}
		err = g.CanPlay(h, cardsNamed[card])
		g.store = store
		switch {
		case can == "can" && err != nil:
			return fmt.Errorf("a %s card can't be played on %s: %v", card, at, err)
		case can == "can't" && err == nil:
			return fmt.Errorf("a %s card can be played on %s", card, at)
		}
		return nil
	})
	sc.Step(`^the round turns (.+) into (.+)$`, func(in, out string) error {
		want := goodsNamed(out).Sub(goodsNamed(in))
		if got := w.playing().Economy().Made; got != want {
			return fmt.Errorf("the round makes %v (signed), not %v", signedString(got), signedString(want))
		}
		return nil
	})
	sc.Step(`^(\w+) and (\w+) are town centres$`, func(a, b string) error {
		for _, n := range []string{a, b} {
			h, err := w.hex(n)
			if err != nil {
				return err
			}
			if !w.board.CanBeCentre(h) {
				return fmt.Errorf("%s can't become a town centre", n)
			}
			w.board.Upgrade(h)
		}
		w.playing().notePaid()
		return nil
	})
	sc.Step(`^a town of (\d+) centres at (\w+)$`, func(n int, name string) {
		var centres []Hex
		for i := range n {
			centres = append(centres, Hex{Q: i})
		}
		for _, c := range centres {
			nb := c.Neighbors()
			for _, h := range append(nb[:], c) {
				if _, ok := w.board.At(h); !ok {
					w.board.Place(h, City)
				}
			}
		}
		for _, c := range centres {
			w.board.Upgrade(c)
		}
		w.at[name] = centres[0]
		w.playing().notePaid()
	})
}

func signedString(g Goods) string {
	var parts []string
	for _, r := range Resources() {
		if g[r] != 0 {
			parts = append(parts, fmt.Sprintf("%+d %s", g[r], r))
		}
	}
	return strings.Join(parts, " · ")
}
