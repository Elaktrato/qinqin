package datapkg_test

import (
	"context"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"qinqin/internal/datapkg"
	"qinqin/internal/dbtest"
	"qinqin/internal/packs"
)

// Maintenance (#340): a paused builder keeps its queue and builds nothing
// until the pause ends; Wake makes it look again at once.
func TestPausedBuilderKeepsItsQueue(t *testing.T) {
	sqlDB := dbtest.Open(t)
	clock := &testClock{now: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)}
	reg := datapkg.Registry{DB: sqlDB, Dir: filepath.Join(t.TempDir(), "packages"), AudioDir: t.TempDir(), Now: clock.Now}
	if _, err := packs.Import(context.Background(), sqlDB, versionPack(t, "dictionary", "cedict", "zh", "v1")); err != nil {
		t.Fatal(err)
	}
	var builds atomic.Int32
	restore := datapkg.SetBuildHookForTest(func(id string) error { builds.Add(1); return nil })
	defer restore()
	b := datapkg.NewBuilder(reg, t.Logf)
	var paused atomic.Bool
	paused.Store(true)
	checked := make(chan struct{}, 16)
	b.SetPause(func(context.Context) bool {
		select {
		case checked <- struct{}{}:
		default:
		}
		return paused.Load()
	}, time.Hour) // only Wake ends the wait in this test
	b.Kick("lexicon.zh")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go b.Run(ctx)
	<-checked // the builder looked and is paused
	if n := builds.Load(); n != 0 {
		t.Fatalf("%d builds while paused", n)
	}
	if !b.Busy() {
		t.Fatal("Busy is false with a queued id while paused")
	}
	paused.Store(false)
	b.Wake()
	wctx, wcancel := context.WithTimeout(ctx, time.Minute)
	defer wcancel()
	if err := b.Wait(wctx); err != nil {
		t.Fatal(err)
	}
	if n := builds.Load(); n != 1 {
		t.Fatalf("%d builds after the pause, want 1", n)
	}
}
