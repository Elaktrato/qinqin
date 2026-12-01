package main

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestReseederFindsChangedBundledPacks(t *testing.T) {
	ctx := context.Background()
	sqlDB, root := seededPacks(t)
	var kicked []string
	r := &bundledReseeder{db: sqlDB, dataDir: t.TempDir(), roots: []string{root, filepath.Join(root, "missing")},
		onChange: func(typ, id, _ string) { kicked = append(kicked, typ+"/"+id) }}
	due, err := r.Due(ctx)
	if err != nil || len(due) != 0 {
		t.Fatalf("freshly seeded: due %v, %v", due, err)
	}
	// The image ships a new version of one pack and new terms for another;
	// the demo pack changes too but is never reseeded this way.
	editManifest(t, filepath.Join(root, "hsk-mini"), "version", "9.9.9")
	editManifest(t, filepath.Join(root, "zh-mini"), "notice", "New caveat.")
	editManifest(t, filepath.Join(root, "es-demo"), "version", "9.9.9")
	due, err = r.Due(ctx)
	if err != nil || !slices.Equal(due, []string{"hsk-mini", "zh-mini"}) {
		t.Fatalf("due %v, %v", due, err)
	}
	n, err := r.Run(ctx)
	if err != nil || n != 2 {
		t.Fatalf("run: %d, %v", n, err)
	}
	if len(kicked) == 0 {
		t.Errorf("the running package builder was not told")
	}
	if due, _ := r.Due(ctx); len(due) != 0 {
		t.Errorf("still due after the run: %v", due)
	}
	var demoVersion string
	sqlDB.QueryRow(`SELECT version FROM dictionaries WHERE pack_id = 'es-demo'`).Scan(&demoVersion)
	if strings.HasPrefix(demoVersion, "9.9") {
		t.Errorf("the demo pack was reseeded")
	}
}

func TestReseederSkipsUninstalledPacks(t *testing.T) {
	ctx := context.Background()
	sqlDB, root := seededPacks(t)
	if _, err := sqlDB.Exec(`UPDATE schemes SET deleted_at = 't' WHERE pack_id = 'hsk-mini'`); err != nil {
		t.Fatal(err)
	}
	editManifest(t, filepath.Join(root, "hsk-mini"), "version", "9.9.9")
	r := &bundledReseeder{db: sqlDB, dataDir: t.TempDir(), roots: []string{root}}
	if due, err := r.Due(ctx); err != nil || len(due) != 0 {
		t.Errorf("an uninstalled pack is due: %v %v", due, err)
	}
}
