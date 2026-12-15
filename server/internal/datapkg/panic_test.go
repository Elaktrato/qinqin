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
	found := false
	for _, p := range cat.Packages {
		if p.ID != "lexicon.zh" {
			continue
		}
		found = true
		if p.State == "building" || !strings.Contains(p.Error, "panicked") {
			t.Fatalf("after the panic: %+v, want a failed build that says it panicked", p)
		}
	}
	if !found {
		t.Fatal("lexicon.zh is not in the catalogue")
	}
	b.Kick("lexicon.zh")
	if err := b.Wait(wctx); err != nil {
		t.Fatal(err)
	}
	if n := builds.Load(); n != 2 {
		t.Fatalf("%d builds, want 2 (the panicking one and the next)", n)
	}
}

// panickingExtra panics in its reconcile and in its builds.
type panickingExtra struct{}

func (panickingExtra) Accepts(key string) bool                                      { return key == "offline.test" }
func (panickingExtra) Build(context.Context, string) error                          { panic("extra build exploded") }
func (panickingExtra) Reconcile(context.Context) error                              { panic("extra reconcile exploded") }
func (panickingExtra) PackChanged(context.Context, string, string, string) []string { return nil }

// A reconcile or build that panics outside the package file build is
// counted, so seed can fail on it, and the builder still goes idle (#596).
func TestBuilderCountsPanickingPasses(t *testing.T) {
	sqlDB := dbtest.Open(t)
	reg := datapkg.Registry{DB: sqlDB, Dir: filepath.Join(t.TempDir(), "packages"), AudioDir: t.TempDir()}
	b := datapkg.NewBuilder(reg, t.Logf)
	b.SetExtra(panickingExtra{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go b.Run(ctx)
	wctx, wcancel := context.WithTimeout(ctx, time.Minute)
	defer wcancel()
	b.KickReconcile()
	if err := b.Wait(wctx); err != nil {
		t.Fatal(err)
	}
	b.Kick("offline.test")
	if err := b.Wait(wctx); err != nil {
		t.Fatal(err)
	}
	if n := b.Panicked(); n != 2 {
		t.Fatalf("Panicked = %d, want 2 (the reconcile and the build)", n)
	}
}
