package main

import (
	"context"
	"path/filepath"
	"testing"

	"qinqin/internal/seedchoice"
)

// Builds kicked while a long import holds the write lock fail with
// SQLITE_BUSY and are dropped, so every path that imports packs into a
// running server queues one reconcile of the data packages when it ends.
func TestSeedPathsQueueAPackageRebuildWhenTheyEnd(t *testing.T) {
	ctx := context.Background()
	sqlDB, dir := openTestDB(t)
	rebuilds := 0
	f := &firstSeeder{db: sqlDB, dataDir: dir, roots: []string{autoSeedRoot(t)}, on: true,
		rebuild: func() { rebuilds++ }}

	if err := f.Run(ctx, seedchoice.Choice{Languages: []string{"zh"}}, func(int, int) {}); err != nil {
		t.Fatal(err)
	}
	if rebuilds != 1 {
		t.Errorf("after Setup: %d rebuilds, want 1", rebuilds)
	}
	if _, err := f.Install(ctx, "ja", nil, func(int, int) {}); err != nil {
		t.Fatal(err)
	}
	if rebuilds != 2 {
		t.Errorf("after a language's install: %d rebuilds, want 2", rebuilds)
	}
	if _, err := f.Remove(ctx, "ja", func(string, string) {}); err != nil {
		t.Fatal(err)
	}
	if rebuilds != 3 {
		t.Errorf("after a language's removal: %d rebuilds, want 3", rebuilds)
	}

	db2, root := seededPacks(t)
	reseeds := 0
	r := &bundledReseeder{db: db2, dataDir: t.TempDir(), roots: []string{root}, rebuild: func() { reseeds++ }}
	editManifest(t, filepath.Join(root, "hsk-mini"), "version", "9.9.9")
	if n, err := r.Run(ctx); err != nil || n != 1 {
		t.Fatalf("run seed: %d, %v", n, err)
	}
	if reseeds != 1 {
		t.Errorf("after Run seed: %d rebuilds, want 1", reseeds)
	}
}
