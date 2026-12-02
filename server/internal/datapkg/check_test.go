package datapkg_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"qinqin/internal/datapkg"
	"qinqin/internal/dbtest"
	"qinqin/internal/packs"
)

func troubles(t *testing.T, reg datapkg.Registry, deep bool) map[string]string {
	t.Helper()
	got, err := reg.Check(context.Background(), deep)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, tr := range got {
		out[tr.ID] = tr.Reason
	}
	return out
}

// qinqin doctor (#309): Check finds every package a reconcile would build
// and, deep, a damaged file of the right size; Discard and a reconcile
// repair it.
func TestCheckFindsStaleAndDamagedPackages(t *testing.T) {
	ctx := context.Background()
	clock := &testClock{now: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}
	e := newPkgEnv(t, dbtest.Open(t), clock)
	if _, err := packs.Import(ctx, e.db, versionPack(t, "dictionary", "cedict", "zh", "v1"), e.onChange()); err != nil {
		t.Fatal(err)
	}
	e.drain()
	if got := troubles(t, e.reg, true); len(got) != 0 {
		t.Fatalf("a fresh build: %v", got)
	}

	// Planned but never built: a pack imported without kicking the builder.
	if _, err := packs.Import(ctx, e.db, versionPack(t, "levels", "hsk-words", "zh", "v1")); err != nil {
		t.Fatal(err)
	}
	if got := troubles(t, e.reg, false); got["levels.hsk-words"] != datapkg.ReasonMissing || len(got) != 1 {
		t.Fatalf("unbuilt: %v", got)
	}
	e.b.KickReconcile()
	e.drain()

	path := filepath.Join(e.reg.Dir, "lexicon.zh", "r1.qqpkg")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// A flipped byte keeps the size: only the deep check sees it.
	body[len(body)/2] ^= 0xff
	if err := os.WriteFile(path, body, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := troubles(t, e.reg, false); len(got) != 0 {
		t.Fatalf("quick check of a same-size file: %v", got)
	}
	if got := troubles(t, e.reg, true); got["lexicon.zh"] != datapkg.ReasonDamaged || len(got) != 1 {
		t.Fatalf("deep: %v", got)
	}
	// A reconcile alone keeps the damaged file (its size is right).
	e.b.KickReconcile()
	e.drain()
	if got := troubles(t, e.reg, true); got["lexicon.zh"] != datapkg.ReasonDamaged {
		t.Fatalf("after a plain reconcile: %v", got)
	}
	if err := e.reg.Discard(ctx, "lexicon.zh"); err != nil {
		t.Fatal(err)
	}
	if got := troubles(t, e.reg, false); got["lexicon.zh"] != datapkg.ReasonFile {
		t.Fatalf("after discard: %v", got)
	}
	e.b.KickReconcile()
	e.drain()
	if got := troubles(t, e.reg, true); len(got) != 0 {
		t.Fatalf("after the rebuild: %v", got)
	}

	// A truncated file and a failed build.
	if err := os.Truncate(path, 10); err != nil {
		t.Fatal(err)
	}
	if got := troubles(t, e.reg, false); got["lexicon.zh"] != datapkg.ReasonFile {
		t.Fatalf("truncated: %v", got)
	}
	if _, err := e.db.Exec(`UPDATE packages SET error = 'boom' WHERE id = 'levels.hsk-words'`); err != nil {
		t.Fatal(err)
	}
	if got := troubles(t, e.reg, false); got["levels.hsk-words"] != datapkg.ReasonFailed {
		t.Fatalf("failed: %v", got)
	}
	if _, err := e.db.Exec(`UPDATE packages SET format_version = 0 WHERE id = 'levels.hsk-words'`); err != nil {
		t.Fatal(err)
	}
	if _, err := e.db.Exec(`UPDATE packages SET error = '' WHERE id = 'levels.hsk-words'`); err != nil {
		t.Fatal(err)
	}
	if got := troubles(t, e.reg, false); got["levels.hsk-words"] != datapkg.ReasonFormat {
		t.Fatalf("old format: %v", got)
	}

	// An uninstalled pack whose package is not yet a tombstone.
	if err := packs.Uninstall(ctx, e.db, "levels", "hsk-words"); err != nil {
		t.Fatal(err)
	}
	if got := troubles(t, e.reg, false); got["levels.hsk-words"] != datapkg.ReasonUnplanned {
		t.Fatalf("uninstalled: %v", got)
	}
}

func TestVerifyFollowsTheFourSteps(t *testing.T) {
	ctx := context.Background()
	clock := &testClock{now: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}
	e := newPkgEnv(t, dbtest.Open(t), clock)
	if _, err := packs.Import(ctx, e.db, versionPack(t, "dictionary", "cedict", "zh", "v1"), e.onChange()); err != nil {
		t.Fatal(err)
	}
	e.drain()
	if err := e.reg.Verify(ctx, "lexicon.zh"); err != nil {
		t.Fatalf("a good file: %v", err)
	}
	// Step 2: the row's content hash no longer matches the manifest's.
	if _, err := e.db.Exec(`UPDATE packages SET content_hash = 'sha256:' || substr(content_hash, 8, 63) || '0' WHERE id = 'lexicon.zh'`); err != nil {
		t.Fatal(err)
	}
	if err := e.reg.Verify(ctx, "lexicon.zh"); err == nil {
		t.Error("a manifest that disagrees with the row verified")
	}
}
