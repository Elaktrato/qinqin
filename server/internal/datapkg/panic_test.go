package datapkg_test

import (
	"context"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"qinqin/internal/datapkg"
	"qinqin/internal/dbtest"
	"qinqin/internal/packs"
)

// A build that panics is recorded as the package's failed build and the
// builder goes on with its queue: a later kick of the same package builds
// (#596).
func TestBuilderSurvivesAPanickingBuild(t *testing.T) {
	sqlDB := dbtest.Open(t)
	clock := &testClock{now: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)}
	reg := datapkg.Registry{DB: sqlDB, Dir: filepath.Join(t.TempDir(), "packages"), AudioDir: t.TempDir(), Now: clock.Now}
	if _, err := packs.Import(context.Background(), sqlDB, versionPack(t, "dictionary", "cedict", "zh", "v1")); err != nil {
		t.Fatal(err)
	}
	var builds atomic.Int32
	restore := datapkg.SetBuildHookForTest(func(id string) error {
		if builds.Add(1) == 1 {
			panic("build exploded")
		}
		return nil
	})
	defer restore()
	b := datapkg.NewBuilder(reg, t.Logf)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go b.Run(ctx)
	wctx, wcancel := context.WithTimeout(ctx, time.Minute)
	defer wcancel()
	b.Kick("lexicon.zh")
	if err := b.Wait(wctx); err != nil {
		t.Fatal(err)
	}
	// The panic is the build's recorded failure, not a row left building.
	cat, err := reg.Catalogue(ctx, []string{datapkg.AllLanguages}, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range cat.Packages {
		if p.ID == "lexicon.zh" && (p.State == "building" || !strings.Contains(p.Error, "panicked")) {
			t.Fatalf("after the panic: %+v, want a failed build that says it panicked", p)
		}
	}
	b.Kick("lexicon.zh")
	if err := b.Wait(wctx); err != nil {
		t.Fatal(err)
	}
	if n := builds.Load(); n != 2 {
		t.Fatalf("%d builds, want 2 (the panicking one and the next)", n)
	}
}
