package main

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

func TestHistoryRestoresZeroFieldsInLaterBatches(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	old := &catalogue{
		summary: scanSummary{Root: root},
		entries: []entry{
			{sizes: sizes{4096, 40}, name: root, parent: -1, folder: true},
			{sizes: sizes{4096, 40}, name: "Programas", parent: 0, folder: true},
			{sizes: sizes{4096, 40}, name: "Componente", parent: 1, folder: true},
		},
	}
	for len(old.entries) < snapshotBatch {
		id := len(old.entries)
		old.entries = append(old.entries, entry{name: fmt.Sprintf("parte-%d", id), parent: 2})
	}
	old.entries = append(old.entries,
		entry{name: "Descargas", parent: 0, folder: true},
		entry{name: "vacío.txt", parent: snapshotBatch},
		entry{name: "nota.txt", parent: 0},
	)
	ref, err := saveSnapshot(ctx, t.TempDir(), old, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	fromDisk, err := readSnapshot(ctx, ref, root)
	if err != nil {
		t.Fatal(err)
	}
	for id, expected := range old.entries {
		if got := fromDisk.entries[id]; got != expected {
			t.Fatalf("entry %d inherits fields from the previous batch: got %#v, want %#v", id, got, expected)
		}
	}
	if got := fromDisk.children[0]; len(got) != 3 || got[1] != snapshotBatch || got[2] != snapshotBatch+2 {
		t.Fatalf("root children moved after reloading: %v", got)
	}
	diff, err := compareCatalogues(ctx, fromDisk, fromDisk, ref)
	if err != nil {
		t.Fatal(err)
	}
	for id := range fromDisk.entries {
		if diff.hasChange(id, false) || diff.hasChange(id, true) {
			t.Fatalf("unchanged entry %d was reported as changed", id)
		}
	}
}

func TestComparisonAfterRestart(t *testing.T) {
	root, history := t.TempDir(), t.TempDir()
	ctx := context.Background()
	before := time.Date(2026, 6, 1, 9, 0, 0, 0, time.UTC)
	now := before.AddDate(0, 1, 1)
	makeCatalogue := func(entries []entry) *catalogue {
		result := &catalogue{
			summary:  scanSummary{Root: root},
			entries:  entries,
			children: make(map[int][]int),
		}
		for id, item := range entries {
			if item.parent >= 0 {
				result.children[item.parent] = append(result.children[item.parent], id)
			}
		}
		return result
	}
	old := makeCatalogue([]entry{
		{sizes: sizes{4096, 20}, name: root, parent: -1, folder: true},
		{sizes: sizes{4096, 20}, name: "Biblioteca", parent: 0, folder: true},
		{sizes: sizes{4096, 20}, name: "Anterior", parent: 1, folder: true},
		{sizes: sizes{4096, 20}, name: "viejo.bin", parent: 2},
	})
	if err := recordHistory(ctx, history, old, before); err != nil {
		t.Fatal(err)
	}
	if len(old.summary.References) != 0 {
		t.Fatal("the first scan cannot compare to itself")
	}
	current := makeCatalogue([]entry{
		{sizes: sizes{4096, 20}, name: root, parent: -1, folder: true},
		{sizes: sizes{4096, 20}, name: "Biblioteca", parent: 0, folder: true},
		{sizes: sizes{4096, 20}, name: "Nuevo", parent: 1, folder: true},
		{sizes: sizes{4096, 20}, name: "nuevo.bin", parent: 2},
	})
	if err := recordHistory(ctx, history, current, now); err != nil {
		t.Fatal(err)
	}
	if refs := current.summary.References; refs["previous"] != before.UnixMilli() || refs["30d"] != before.UnixMilli() || refs["3m"] != 0 {
		t.Fatalf("unexpected dates: %+v", refs)
	}
	diff, err := current.compare(ctx, "30d", nil)
	if err != nil {
		t.Fatal(err)
	}
	page, ok := diff.browse(0, true, "change", "", true, 1)
	if !ok || len(page.Rows) != 1 || page.Rows[0].Change != "inside" || page.Rows[0].Delta != 0 {
		t.Fatalf("balanced changes disappeared: %+v", page)
	}
	branch, _ := diff.browse(1, true, "change", "", true, 1)
	if len(branch.Rows) != 2 {
		t.Fatalf("unexpected branch: %+v", branch)
	}
	var removed, created resultRow
	for _, row := range branch.Rows {
		switch row.Change {
		case "new":
			created = row
		case "removed":
			removed = row
		}
	}
	if created.Delta != 20 || removed.Delta != -20 {
		t.Fatalf("wrong changes: %+v", branch.Rows)
	}
	reductions, _ := diff.browse(1, true, "change", "decrease", true, 1)
	if reductions.Movement.Increased != 20 || reductions.Movement.Reduced != 20 ||
		len(reductions.Rows) != 1 || reductions.Rows[0].ID != removed.ID {
		t.Fatalf("zero-net branch lost its reductions: %+v", reductions)
	}
	ghost, valid := diff.browse(removed.ID, true, "change", "", true, 1)
	if !valid || len(ghost.Rows) != 1 || ghost.Rows[0].Name != "viejo.bin" ||
		ghost.Rows[0].Path != filepath.Join(root, "Biblioteca", "Anterior", "viejo.bin") ||
		ghost.Crumbs[len(ghost.Crumbs)-2].ID != 1 {
		t.Fatalf("removed branch is not navigable: %+v", ghost)
	}
}

func TestKnownFolderSearchUsesBothLanguages(t *testing.T) {
	root := t.TempDir()
	data := &catalogue{
		summary: scanSummary{Root: root},
		entries: []entry{{name: root, parent: -1, folder: true},
			{name: "Redirected", parent: 0, folder: true}, {name: "Downloads", parent: 0, folder: true}},
		children: map[int][]int{0: {1, 2}},
		order:    [2][]int{{1, 2}, {1, 2}},
	}
	data.addAliases([]knownFolder{{filepath.Join(root, "Redirected"), folderLabel{"Descargas", "Downloads"}}})
	page := data.search(context.Background(), "descargas", "folders", 0, false, false, 1)
	if page.Count != 1 || page.Rows[0].Name != "Redirected" || page.Rows[0].Alias.Spanish != "Descargas" {
		t.Fatalf("unexpected Spanish matches: %+v", page)
	}
	if page := data.search(context.Background(), "downloads", "folders", 0, false, false, 1); page.Count != 2 {
		t.Fatalf("unexpected English matches: %+v", page)
	}
}
