package main

import (
	"context"
	"io"
	"reflect"
	"strings"
	"testing"

	"qinqin/internal/api"
	"qinqin/internal/packs"
	"qinqin/internal/seedchoice"
)

// seedEvery is a configuration that names every language: the auto-seed
// installs every bundled pack, as it did before the choice existed.
var seedEvery = autoSeedConfig{On: true, Choice: seedchoice.Every, Chosen: true}

func TestAutoSeedWithoutLanguagesWaitsForTheAdministrator(t *testing.T) {
	ctx := context.Background()
	sqlDB, dir := openTestDB(t)
	root := autoSeedRoot(t)
	for start := 1; start <= 2; start++ {
		var rec logRecorder
		if err := autoSeed(ctx, sqlDB, dir, []string{root}, autoSeedConfig{On: true}, rec.logf); err != nil {
			t.Fatalf("start %d: %v", start, err)
		}
		if ids := installedIDs(t, sqlDB); len(ids) != 0 {
			t.Fatalf("start %d installed %v while waiting", start, ids)
		}
		if m, _ := packs.SeedMarker(ctx, sqlDB); m != packs.SeedWaiting {
			t.Fatalf("start %d: marker %q, want waiting", start, m)
		}
		if len(rec.lines) != 1 || !strings.Contains(rec.lines[0], "Setup") || !strings.Contains(rec.lines[0], "QINQIN_SEED_LANGUAGES") {
			t.Errorf("start %d: log %q", start, rec.lines)
		}
	}
	// The strokes install themselves at every start: still waiting.
	if err := autoInstallStrokes(ctx, sqlDB, []string{root}, func(string, ...any) {}); err != nil {
		t.Fatal(err)
	}
	if err := autoSeed(ctx, sqlDB, dir, []string{root}, autoSeedConfig{On: true}, func(string, ...any) {}); err != nil {
		t.Fatal(err)
	}
	if m, _ := packs.SeedMarker(ctx, sqlDB); m != packs.SeedWaiting {
		t.Fatalf("after the strokes: marker %q, want waiting", m)
	}
	// Seeded by hand meanwhile: the next start is done with it.
	if err := seed(ctx, sqlDB, dir, []string{root}, io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := autoSeed(ctx, sqlDB, dir, []string{root}, autoSeedConfig{On: true}, func(string, ...any) {}); err != nil {
		t.Fatal(err)
	}
	if done, _ := autoSeedDone(ctx, sqlDB); !done {
		t.Error("a waiting server seeded by hand is not done")
	}
}

func TestAutoSeedInstallsTheLanguagesNamed(t *testing.T) {
	ctx := context.Background()
	sqlDB, dir := openTestDB(t)
	root := autoSeedRoot(t)
	zh := seedchoice.Choice{Languages: []string{"zh"}, Meanings: []string{}}
	if err := autoSeed(ctx, sqlDB, dir, []string{root}, autoSeedConfig{On: true, Choice: zh, Chosen: true}, func(string, ...any) {}); err != nil {
		t.Fatal(err)
	}
	ids := installedIDs(t, sqlDB)
	for _, want := range []string{"zh-mini", "hsk-mini", "hw-strokes"} {
		if !ids[want] {
			t.Errorf("%s not installed: %v", want, ids)
		}
	}
	for _, not := range []string{"ja-mini", "jlpt-mini", "es-mini"} {
		if ids[not] {
			t.Errorf("%s installed for zh alone", not)
		}
	}
	if c, ok, err := packs.StoredSeedChoice(ctx, sqlDB); err != nil || !ok || !reflect.DeepEqual(c, zh) {
		t.Errorf("stored choice %+v, %v, %v", c, ok, err)
	}
	if done, _ := autoSeedDone(ctx, sqlDB); !done {
		t.Error("marker not done")
	}
}

// A seed cut short goes on at the next start with the languages it began
// with, though the configuration names none.
func TestAutoSeedResumesWithTheStoredLanguages(t *testing.T) {
	ctx := context.Background()
	sqlDB, dir := openTestDB(t)
	root := autoSeedRoot(t)
	if err := packs.SaveSeedChoice(ctx, sqlDB, seedchoice.Choice{Languages: []string{"ja"}}); err != nil {
		t.Fatal(err)
	}
	if err := packs.SetSeedMarker(ctx, sqlDB, packs.SeedRunning); err != nil {
		t.Fatal(err)
	}
	if err := autoSeed(ctx, sqlDB, dir, []string{root}, autoSeedConfig{On: true}, func(string, ...any) {}); err != nil {
		t.Fatal(err)
	}
	ids := installedIDs(t, sqlDB)
	if !ids["ja-mini"] || ids["zh-mini"] {
		t.Errorf("resumed with %v, want Japanese alone", ids)
	}
}

func TestFirstSeederOffersAndInstallsTheLanguagesPicked(t *testing.T) {
	ctx := context.Background()
	sqlDB, dir := openTestDB(t)
	root := autoSeedRoot(t)
	f := &firstSeeder{db: sqlDB, dataDir: dir, roots: []string{root}, on: true}
	offer, err := f.Offer(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if offer.State != api.SeedStateOff {
		t.Errorf("before the first start: state %q, want off", offer.State)
	}
	var codes []string
	for _, l := range offer.Languages {
		codes = append(codes, l.Code)
		if l.Packs == 0 || l.Bytes <= 0 {
			t.Errorf("language %+v without packs or size", l)
		}
	}
	if strings.Join(codes, ",") != "ja,zh" {
		t.Errorf("languages %v, want ja,zh (no demo)", codes)
	}
	if err := autoSeed(ctx, sqlDB, dir, []string{root}, autoSeedConfig{On: true}, func(string, ...any) {}); err != nil {
		t.Fatal(err)
	}
	if offer, _ = f.Offer(ctx); offer.State != api.SeedStateWaiting {
		t.Fatalf("state %q, want waiting", offer.State)
	}
	var steps [][2]int
	if err := f.Run(ctx, seedchoice.Choice{Languages: []string{"zh"}}, func(done, total int) { steps = append(steps, [2]int{done, total}) }); err != nil {
		t.Fatal(err)
	}
	if len(steps) < 2 || steps[0] != [2]int{0, steps[0][1]} || steps[len(steps)-1][0] != steps[len(steps)-1][1] {
		t.Errorf("progress %v", steps)
	}
	ids := installedIDs(t, sqlDB)
	if !ids["zh-mini"] || ids["ja-mini"] {
		t.Errorf("installed %v, want Chinese alone", ids)
	}
	if offer, _ = f.Offer(ctx); offer.State != api.SeedStateDone {
		t.Errorf("state %q after the run, want done", offer.State)
	}
	if (&firstSeeder{db: sqlDB, roots: []string{root}}).mustOffer(t).State != api.SeedStateOff {
		t.Error("QINQIN_AUTO_SEED=0 must read as off")
	}
	// A seed that failed before the server listened: the administrator may pick again.
	if err := packs.SetSeedMarker(ctx, sqlDB, packs.SeedRunning); err != nil {
		t.Fatal(err)
	}
	if got := (&firstSeeder{db: sqlDB, roots: []string{root}, on: true}).mustOffer(t).State; got != api.SeedStateWaiting {
		t.Errorf("a failed seed reads as %q, want waiting", got)
	}
	if got := (&firstSeeder{db: sqlDB, roots: []string{root}, on: true, chosen: true}).mustOffer(t).State; got != api.SeedStateOff {
		t.Errorf("QINQIN_SEED_LANGUAGES set: %q, want off", got)
	}
}

func (f *firstSeeder) mustOffer(t *testing.T) api.SeedOffer {
	t.Helper()
	o, err := f.Offer(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return o
}

func TestSeedCommandChoice(t *testing.T) {
	ctx := context.Background()
	sqlDB, _ := openTestDB(t)
	env := map[string]string{}
	getenv := func(k string) string { return env[k] }
	if c, _, err := seedCmdChoice(ctx, sqlDB, "", "", false, getenv); err != nil || !c.All {
		t.Fatalf("nothing named or stored: %+v, %v", c, err)
	}
	if err := packs.SaveSeedChoice(ctx, sqlDB, seedchoice.Choice{Languages: []string{"ja"}}); err != nil {
		t.Fatal(err)
	}
	if c, _, _ := seedCmdChoice(ctx, sqlDB, "", "", false, getenv); c.All || c.Languages[0] != "ja" {
		t.Errorf("stored: %+v", c)
	}
	if c, _, _ := seedCmdChoice(ctx, sqlDB, "", "", true, getenv); !c.All {
		t.Errorf("--packs named: %+v, want every pack", c)
	}
	env["QINQIN_SEED_LANGUAGES"] = "zh"
	if c, from, _ := seedCmdChoice(ctx, sqlDB, "", "", false, getenv); c.Languages[0] != "zh" || from == fromFlags {
		t.Errorf("environment: %+v from %q", c, from)
	}
	if c, _, _ := seedCmdChoice(ctx, sqlDB, "", "", true, getenv); !c.All {
		t.Errorf("--packs named with the environment set: %+v, want every pack", c)
	}
	if c, from, _ := seedCmdChoice(ctx, sqlDB, "ja", "", true, getenv); c.All || from != fromFlags {
		t.Errorf("--languages filters --packs: %+v from %q", c, from)
	}
	if c, _, _ := seedCmdChoice(ctx, sqlDB, "all", "", false, getenv); !c.All {
		t.Errorf("--languages all: %+v", c)
	}
	if _, _, err := seedCmdChoice(ctx, sqlDB, "z;h", "", false, getenv); err == nil {
		t.Error("a bad flag must fail")
	}
}

// Without any dictionary here (the remote packs not fetched) Setup has
// nothing to offer: the packs that are here install as before.
func TestAutoSeedWithoutADictionaryInstallsWhatIsHere(t *testing.T) {
	ctx := context.Background()
	sqlDB, dir := openTestDB(t)
	root := t.TempDir()
	writeStrokesPack(t, root)
	if err := autoSeed(ctx, sqlDB, dir, []string{root}, autoSeedConfig{On: true}, func(string, ...any) {}); err != nil {
		t.Fatal(err)
	}
	if ids := installedIDs(t, sqlDB); !ids["hw-strokes"] {
		t.Errorf("installed %v, want the strokes", ids)
	}
	if done, _ := autoSeedDone(ctx, sqlDB); !done {
		t.Error("marker not done")
	}
}

// QINQIN_AUTO_SEED=0 on a waiting server: nobody is asked any more.
func TestAutoSeedSwitchedOffWhileWaiting(t *testing.T) {
	ctx := context.Background()
	sqlDB, dir := openTestDB(t)
	if err := packs.SetSeedMarker(ctx, sqlDB, packs.SeedWaiting); err != nil {
		t.Fatal(err)
	}
	if err := autoSeed(ctx, sqlDB, dir, []string{autoSeedRoot(t)}, autoSeedConfig{}, func(string, ...any) {}); err != nil {
		t.Fatal(err)
	}
	if done, _ := autoSeedDone(ctx, sqlDB); !done {
		t.Error("a waiting server switched off still waits")
	}
}

// A Setup run cut short (a shutdown) stays running: Setup offers the choice
// again, and the next start finishes it with the stored languages.
func TestFirstSeederCutShortIsFinishedNextStart(t *testing.T) {
	sqlDB, dir := openTestDB(t)
	root := autoSeedRoot(t)
	if err := autoSeed(context.Background(), sqlDB, dir, []string{root}, autoSeedConfig{On: true}, func(string, ...any) {}); err != nil {
		t.Fatal(err)
	}
	f := &firstSeeder{db: sqlDB, dataDir: dir, roots: []string{root}, on: true}
	ctx, cancel := context.WithCancel(context.Background())
	err := f.Run(ctx, seedchoice.Choice{Languages: []string{"ja"}}, func(done, total int) {
		if done == 1 {
			cancel()
		}
	})
	if err == nil {
		t.Fatal("the cut-short run reported success")
	}
	if m, _ := packs.SeedMarker(context.Background(), sqlDB); m != packs.SeedRunning {
		t.Fatalf("marker %q after the cut, want running", m)
	}
	if got := f.mustOffer(t).State; got != api.SeedStateWaiting {
		t.Errorf("Setup reads %q, want waiting", got)
	}
	if err := autoSeed(context.Background(), sqlDB, dir, []string{root}, autoSeedConfig{On: true}, func(string, ...any) {}); err != nil {
		t.Fatal(err)
	}
	ids := installedIDs(t, sqlDB)
	if !ids["ja-mini"] || !ids["jlpt-mini"] || ids["zh-mini"] {
		t.Errorf("after the next start: %v, want Japanese alone", ids)
	}
	if done, _ := autoSeedDone(context.Background(), sqlDB); !done {
		t.Error("marker not done")
	}
}

// Plain `qinqin seed` after a Setup for Chinese: Chinese and the demo, not
// Japanese.
func TestSeedWithTheStoredChoiceKeepsTheDemo(t *testing.T) {
	ctx := context.Background()
	sqlDB, dir := openTestDB(t)
	root := autoSeedRoot(t)
	if err := seedChosen(ctx, sqlDB, dir, []string{root}, seedchoice.Choice{Languages: []string{"zh"}}, true, io.Discard); err != nil {
		t.Fatal(err)
	}
	ids := installedIDs(t, sqlDB)
	if !ids["zh-mini"] || !ids["es-mini"] || ids["ja-mini"] {
		t.Errorf("installed %v", ids)
	}
}

// A waiting server seeded by hand while it runs: Setup stops asking.
func TestFirstSeederStopsAskingOnceADictionaryIsIn(t *testing.T) {
	ctx := context.Background()
	sqlDB, dir := openTestDB(t)
	root := autoSeedRoot(t)
	if err := autoSeed(ctx, sqlDB, dir, []string{root}, autoSeedConfig{On: true}, func(string, ...any) {}); err != nil {
		t.Fatal(err)
	}
	f := &firstSeeder{db: sqlDB, dataDir: dir, roots: []string{root}, on: true}
	if got := f.mustOffer(t).State; got != api.SeedStateWaiting {
		t.Fatalf("state %q, want waiting", got)
	}
	if err := seed(ctx, sqlDB, dir, []string{root}, io.Discard); err != nil {
		t.Fatal(err)
	}
	if got := f.mustOffer(t).State; got != api.SeedStateDone {
		t.Errorf("after qinqin seed: %q, want done", got)
	}
}

// `qinqin seed --languages zh` on a fresh server records the choice and
// ends the wait for Setup; on a server the first start already seeded it
// changes nothing.
func TestSeedCommandRemembersTheFirstChoice(t *testing.T) {
	ctx := context.Background()
	sqlDB, dir := openTestDB(t)
	root := autoSeedRoot(t)
	if err := packs.SetSeedMarker(ctx, sqlDB, packs.SeedWaiting); err != nil {
		t.Fatal(err)
	}
	zh := seedchoice.Choice{Languages: []string{"zh"}}
	if err := rememberSeedChoice(ctx, sqlDB, zh, false); err != nil {
		t.Fatal(err)
	}
	if m, _ := packs.SeedMarker(ctx, sqlDB); m != packs.SeedWaiting {
		t.Fatalf("nothing installed yet: marker %q, want waiting", m)
	}
	if err := seedChosen(ctx, sqlDB, dir, []string{root}, zh, false, io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := rememberSeedChoice(ctx, sqlDB, zh, false); err != nil {
		t.Fatal(err)
	}
	if m, _ := packs.SeedMarker(ctx, sqlDB); m != packs.SeedDone {
		t.Errorf("marker %q, want done", m)
	}
	if c, ok, _ := packs.StoredSeedChoice(ctx, sqlDB); !ok || c.All || c.Languages[0] != "zh" {
		t.Errorf("stored %+v %v", c, ok)
	}
	if err := rememberSeedChoice(ctx, sqlDB, seedchoice.Choice{Languages: []string{"ja"}}, false); err != nil {
		t.Fatal(err)
	}
	if c, _, _ := packs.StoredSeedChoice(ctx, sqlDB); c.Languages[0] != "zh" {
		t.Errorf("a later seed replaced the first choice: %+v", c)
	}
}

// A Setup run cut short leaves the marker running; plain `qinqin seed`
// (the stored choice) or a seed of every pack finishes it, another
// language does not.
func TestSeedCommandFinishesACutSeed(t *testing.T) {
	ctx := context.Background()
	sqlDB, _ := openTestDB(t)
	zh := seedchoice.Choice{Languages: []string{"zh"}}
	if err := packs.SaveSeedChoice(ctx, sqlDB, zh); err != nil {
		t.Fatal(err)
	}
	if err := packs.SetSeedMarker(ctx, sqlDB, packs.SeedRunning); err != nil {
		t.Fatal(err)
	}
	if err := rememberSeedChoice(ctx, sqlDB, seedchoice.Choice{Languages: []string{"ja"}}, false); err != nil {
		t.Fatal(err)
	}
	if m, _ := packs.SeedMarker(ctx, sqlDB); m != packs.SeedRunning {
		t.Fatalf("another language: marker %q, want running", m)
	}
	if err := rememberSeedChoice(ctx, sqlDB, seedchoice.Every, true); err != nil {
		t.Fatal(err)
	}
	if m, _ := packs.SeedMarker(ctx, sqlDB); m != packs.SeedRunning {
		t.Fatalf("--packs of local packs: marker %q, want running", m)
	}
	if err := rememberSeedChoice(ctx, sqlDB, zh, false); err != nil {
		t.Fatal(err)
	}
	if m, _ := packs.SeedMarker(ctx, sqlDB); m != packs.SeedDone {
		t.Errorf("the stored choice: marker %q, want done", m)
	}
}
