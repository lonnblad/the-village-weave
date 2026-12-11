package ui

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// saveDir is where saved games go: the workspace's saves/ folder when
// started with `bazel run`, otherwise ./saves.
func saveDir() string {
	if ws := os.Getenv("BUILD_WORKSPACE_DIRECTORY"); ws != "" {
		return filepath.Join(ws, "saves")
	}
	return "saves"
}

// saveGame writes g into dir, named after t, and returns the file's path.
func saveGame(g *core.Game, dir string, t time.Time) (string, error) {
	data, err := g.Save()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, "game_"+t.Format("2006-01-02_15-04-05")+".json")
	return path, os.WriteFile(path, data, 0o644)
}

// autosaveName is the file the game in play is kept in after every move,
// so it can be continued if the game is closed or killed.
const autosaveName = "autosave.json"

// autosave writes g over the autosave in dir. It writes a new file and
// then renames it, so a game killed halfway through leaves the old one.
func autosave(g *core.Game, dir string) error {
	data, err := g.Save()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(dir, autosaveName)
	if err := os.WriteFile(path+".tmp", data, 0o644); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

// dropAutosave removes the autosave in dir, once its game is over.
func dropAutosave(dir string) { os.Remove(filepath.Join(dir, autosaveName)) }

// savedGame is a saved game found in the save folder.
type savedGame struct {
	name string // the file name without .json
	path string
	sum  core.SaveSummary
	mod  time.Time
}

func (s savedGame) label() string {
	round := fmt.Sprintf("round %d", s.sum.Round)
	if s.sum.Reign > 0 && s.sum.Round <= s.sum.Reign {
		round += fmt.Sprintf(" of %d", s.sum.Reign)
	}
	return fmt.Sprintf("%s  ·  %s  ·  score %d", s.name, round, s.sum.Score)
}

// load reads the game, replaying its moves.
func (s savedGame) load() (*core.Game, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return nil, err
	}
	return core.Load(data)
}

// listSaves returns the games saved in dir that can be read, newest
// first.
func listSaves(dir string) []savedGame {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []savedGame
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok || e.IsDir() {
			continue
		}
		path := filepath.Join(dir, e.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		sum, err := core.ReadSummary(data)
		if err != nil {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, savedGame{name, path, sum, info.ModTime()})
	}
	slices.SortFunc(out, func(a, b savedGame) int {
		if c := b.mod.Compare(a.mod); c != 0 {
			return c
		}
		return cmp.Compare(a.name, b.name)
	})
	return out
}
