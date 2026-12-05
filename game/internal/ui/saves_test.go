package ui

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

func TestTheAutosaveIsTheNewestSaveAndLoads(t *testing.T) {
	dir := t.TempDir()
	g := core.NewSeeded(7)
	if _, err := saveGame(g, dir, time.Now()); err != nil {
		t.Fatal(err)
	}
	h := g.OpenSpots()[0]
	if err := g.Place(h, g.Hand()[0]); err != nil {
		t.Fatal(err)
	}
	// Make sure the autosave is newer than the save, even on a coarse clock.
	old := time.Now().Add(-time.Minute)
	saves := listSaves(dir)
	os.Chtimes(saves[0].path, old, old)
	if err := autosave(g, dir); err != nil {
		t.Fatal(err)
	}
	saves = listSaves(dir)
	if len(saves) != 2 || filepath.Base(saves[0].path) != autosaveName {
		t.Fatalf("saves, newest first: %v", saves)
	}
	got, err := saves[0].load()
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Actions()) != 1 {
		t.Errorf("the autosave has %d moves, want 1", len(got.Actions()))
	}
	if _, err := os.Stat(filepath.Join(dir, autosaveName+".tmp")); !os.IsNotExist(err) {
		t.Errorf("the autosave left its temporary file")
	}
	dropAutosave(dir)
	if saves = listSaves(dir); len(saves) != 1 {
		t.Errorf("after the game ended: %v", saves)
	}
}
