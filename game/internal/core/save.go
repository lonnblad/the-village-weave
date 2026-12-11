package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
)

// saveVersion is the version of the save format written by Game.Save.
// Older saves are played by the rules of their time (see Game.rules) and
// written back as they were: version 2 from before windmills and kilns
// moved onto worked land, version 3 from before orders and quests, and
// version 4 from before orders took in the store, and version 5 from before
// the rank ladder, version 6 from before sawmills, version 7 from before
// iron, version 8 from before walls, and version 9 from before mines
// worked a second mountain.
const saveVersion = 11

// saveVersions maps each version of the save format to its rules.
var saveVersions = map[int]int{2: rulesHomeUpgrades, 3: rulesWorkedUpgrades, 4: rulesQuests, 5: rulesStoreOrders, 6: rulesLadder, 7: rulesSawmill, 8: rulesIron, 9: rulesWalls, 10: rulesMineLand, saveVersion: rulesMovingCrofts}

// savedGame is a game as written to a save file: its seed and every move,
// so loading replays it exactly, plus the round and score to show without
// replaying.
type savedGame struct {
	Version int    `json:"version"`
	Seed    string `json:"seed"` // a string: JSON numbers lose 64-bit precision
	Round   int    `json:"round"`
	Score   int    `json:"score"`
	// Reign is how many rounds the game's reign lasts; saves without one
	// (as all from before reigns) are endless games.
	Reign   int           `json:"reign,omitempty"`
	Actions []savedAction `json:"actions"`
}

// savedAction is a card played ({"play":"Grain","q":1,"r":0}), an order
// delivered ({"deliver":true}) or the end of a round
// ({"end":true,"discard":["City"]}).
type savedAction struct {
	Play    string   `json:"play,omitempty"`
	Deliver bool     `json:"deliver,omitempty"`
	Sawmill bool     `json:"sawmill,omitempty"`
	CarryOn bool     `json:"carry_on,omitempty"`
	Q       int      `json:"q,omitempty"`
	R       int      `json:"r,omitempty"`
	End     bool     `json:"end,omitempty"`
	Discard []string `json:"discard,omitempty"`
}

// ErrBadSave is returned by Load for a save it can't read.
var ErrBadSave = errors.New("not a saved game")

// Save writes the game: its seed and every move, so Load can carry it on
// where it was left, drawing the same cards, or replay it.
func (g *Game) Save() ([]byte, error) {
	s := savedGame{
		Version: saveVersion,
		Seed:    strconv.FormatUint(g.seed, 10),
		Round:   g.round,
		Score:   g.score,
		Reign:   g.reign,
		Actions: make([]savedAction, 0, len(g.log)),
	}
	for v, rules := range saveVersions {
		if rules == g.rules {
			s.Version = v
		}
	}
	for _, a := range g.log {
		if a.CarryOn {
			s.Actions = append(s.Actions, savedAction{CarryOn: true})
		} else if a.Deliver {
			s.Actions = append(s.Actions, savedAction{Deliver: true})
		} else if a.End {
			sa := savedAction{End: true}
			for _, t := range a.Discard {
				sa.Discard = append(sa.Discard, t.String())
			}
			s.Actions = append(s.Actions, sa)
		} else {
			s.Actions = append(s.Actions, savedAction{Play: a.Tile.String(), Sawmill: a.Sawmill, Q: a.At.Q, R: a.At.R})
		}
	}
	return json.MarshalIndent(s, "", "  ")
}

// SaveSummary is what a save file says about its game without replaying
// it.
type SaveSummary struct {
	Round, Score, Actions int
	Reign                 int // the reign's length in rounds, or 0 for an endless game
}

// ReadSummary reads a save's round and score.
func ReadSummary(data []byte) (SaveSummary, error) {
	s, err := readSave(data)
	if err != nil {
		return SaveSummary{}, err
	}
	return SaveSummary{s.Round, s.Score, len(s.Actions), s.Reign}, nil
}

func readSave(data []byte) (savedGame, error) {
	var s savedGame
	if err := json.Unmarshal(data, &s); err != nil {
		return s, fmt.Errorf("%w: %v", ErrBadSave, err)
	}
	if _, ok := saveVersions[s.Version]; !ok {
		return s, fmt.Errorf("%w: version %d", ErrBadSave, s.Version)
	}
	return s, nil
}

// Load reads a game written by Game.Save, replaying its moves.
func Load(data []byte) (*Game, error) {
	s, err := readSave(data)
	if err != nil {
		return nil, err
	}
	seed, err := strconv.ParseUint(s.Seed, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("%w: seed %q", ErrBadSave, s.Seed)
	}
	g := NewReign(seed, s.Reign)
	g.setRules(saveVersions[s.Version])
	for i, sa := range s.Actions {
		a := Action{End: sa.End, Deliver: sa.Deliver, Sawmill: sa.Sawmill, CarryOn: sa.CarryOn, At: Hex{sa.Q, sa.R}}
		switch {
		case sa.Deliver, sa.CarryOn:
		case sa.End:
			for _, name := range sa.Discard {
				t, err := tileNamed(name)
				if err != nil {
					return nil, err
				}
				a.Discard = append(a.Discard, t)
			}
		default:
			if a.Tile, err = tileNamed(sa.Play); err != nil {
				return nil, err
			}
		}
		if _, err := g.Do(a); err != nil {
			return nil, fmt.Errorf("%w: move %d: %v", ErrBadSave, i+1, err)
		}
	}
	return g, nil
}

func tileNamed(name string) (TileType, error) {
	for _, t := range []TileType{Forest, Grain, Mountain, City} {
		if t.String() == name {
			return t, nil
		}
	}
	return 0, fmt.Errorf("%w: unknown tile %q", ErrBadSave, name)
}
