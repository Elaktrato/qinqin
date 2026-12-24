package main

import (
	"context"
	"strings"
	"testing"

	"qinqin/internal/api"
	"qinqin/internal/lemma"
	"qinqin/internal/packs"
	"qinqin/internal/seedchoice"
)

func bundledByCode(t *testing.T, f *firstSeeder) map[string]api.BundledLanguage {
	t.Helper()
	list, err := f.Bundled(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]api.BundledLanguage{}
	for _, l := range list {
		out[l.Code] = l
	}
	return out
}

// Server admin → Packs → Languages: one language installs and goes again on
// its own; a pack of several languages stays, and the stored choice follows.
func TestLanguagePacksInstallAndRemoveOneLanguage(t *testing.T) {
	ctx := context.Background()
	sqlDB, dir := openTestDB(t)
	f := &firstSeeder{db: sqlDB, dataDir: dir, roots: []string{autoSeedRoot(t)}, on: true}

	// A lemma pack every start installs (syncBundledLemmaPacks) makes no language installed.
	t.Cleanup(func() { lemma.SetInstalled(nil) })
	writeLemmaPack(t, f.roots[0], "xja-lemma", "ja", lemmaTable("ja", "1"))
	if err := syncBundledLemmaPacks(ctx, sqlDB, f.roots, func(string, ...any) {}); err != nil {
		t.Fatal(err)
	}
	got := bundledByCode(t, f)
	if len(got) != 2 || got["zh"].Packs == 0 || got["zh"].Installed != 0 || got["ja"].Bytes <= 0 {
		t.Fatalf("before any install: %+v", got)
	}
	var steps [][2]int
	n, err := f.Install(ctx, "ja", nil, func(done, total int) { steps = append(steps, [2]int{done, total}) })
	if err != nil {
		t.Fatal(err)
	}
	ids := installedIDs(t, sqlDB)
	if !ids["ja-mini"] || !ids["hw-strokes"] || ids["zh-mini"] || ids["es-mini"] {
		t.Errorf("installed %v, want Japanese and the strokes alone", ids)
	}
	if n == 0 || steps[len(steps)-1] != [2]int{n, n} {
		t.Errorf("installed %d, progress %v", n, steps)
	}
	if again, err := f.Install(ctx, "ja", nil, func(int, int) {}); err != nil || again != 0 {
		t.Errorf("installing again: %d packs, %v; want none", again, err)
	}
	if _, err := f.Install(ctx, "zh", nil, func(int, int) {}); err != nil {
		t.Fatal(err)
	}
	got = bundledByCode(t, f)
	if got["ja"].Installed != got["ja"].Packs || got["zh"].Installed != got["zh"].Packs {
		t.Errorf("after both installs: %+v", got)
	}
	if _, ok, _ := packs.StoredSeedChoice(ctx, sqlDB); ok {
		t.Error("installs stored a choice on a server that had none (every pack)")
	}

	var removed []string
	n, err = f.Remove(ctx, "ja", func(typ, id string) { removed = append(removed, typ+"/"+id) })
	if err != nil {
		t.Fatal(err)
	}
	if n != len(removed) || n == 0 {
		t.Errorf("removed %d, reported %v", n, removed)
	}
	ids = installedIDs(t, sqlDB)
	if !ids["xja-lemma"] {
		t.Error("the lemma rules every start installs were removed")
	}
	if ids["ja-mini"] || ids["jlpt-mini"] || !ids["zh-mini"] || !ids["hsk-mini"] || !ids["hw-strokes"] {
		t.Errorf("after removing Japanese: %v", ids)
	}
	if got = bundledByCode(t, f); got["ja"].Installed != 0 {
		t.Errorf("Japanese still counts %d installed", got["ja"].Installed)
	}
	if c, _, _ := packs.StoredSeedChoice(ctx, sqlDB); strings.Join(c.Languages, ",") != "zh" {
		t.Errorf("stored choice %+v, want zh", c)
	}
	// Installing it again revives it.
	if _, err := f.Install(ctx, "ja", nil, func(int, int) {}); err != nil {
		t.Fatal(err)
	}
	if !installedIDs(t, sqlDB)["ja-mini"] {
		t.Error("Japanese not back")
	}
	if _, err := f.Install(ctx, "xx", nil, func(int, int) {}); err == nil {
		t.Error("a language the packs do not offer must fail")
	}
}

// A server that installs every pack keeps that choice while a language is
// only added; a removal narrows it to what is installed.
func TestLanguagePacksKeepEveryPackUntilARemoval(t *testing.T) {
	ctx := context.Background()
	sqlDB, dir := openTestDB(t)
	f := &firstSeeder{db: sqlDB, dataDir: dir, roots: []string{autoSeedRoot(t)}, on: true}
	if err := packs.SaveSeedChoice(ctx, sqlDB, seedchoice.Every); err != nil {
		t.Fatal(err)
	}
	for _, code := range []string{"ja", "zh"} {
		if _, err := f.Install(ctx, code, nil, func(int, int) {}); err != nil {
			t.Fatal(err)
		}
	}
	if c, _, _ := packs.StoredSeedChoice(ctx, sqlDB); !c.All {
		t.Errorf("after installs: %+v, want every pack", c)
	}
	if _, err := f.Remove(ctx, "zh", func(string, string) {}); err != nil {
		t.Fatal(err)
	}
	if c, _, _ := packs.StoredSeedChoice(ctx, sqlDB); c.All || strings.Join(c.Languages, ",") != "ja" {
		t.Errorf("after removing zh: %+v, want ja", c)
	}
}

// A Setup seed that stopped partway keeps its languages in the stored choice,
// but for a language removed meanwhile: the next start finishes the rest.
func TestLanguagePacksKeepACutShortSetupChoice(t *testing.T) {
	ctx := context.Background()
	sqlDB, dir := openTestDB(t)
	f := &firstSeeder{db: sqlDB, dataDir: dir, roots: []string{autoSeedRoot(t)}, on: true}
	if err := packs.SaveSeedChoice(ctx, sqlDB, seedchoice.Choice{Languages: []string{"ja", "zh"}}); err != nil {
		t.Fatal(err)
	}
	if err := packs.SetSeedMarker(ctx, sqlDB, packs.SeedRunning); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Install(ctx, "zh", nil, func(int, int) {}); err != nil {
		t.Fatal(err)
	}
	if c, _, _ := packs.StoredSeedChoice(ctx, sqlDB); strings.Join(c.Languages, ",") != "ja,zh" {
		t.Errorf("after an install: %+v, want ja,zh kept", c)
	}
	if _, err := f.Remove(ctx, "zh", func(string, string) {}); err != nil {
		t.Fatal(err)
	}
	if c, _, _ := packs.StoredSeedChoice(ctx, sqlDB); strings.Join(c.Languages, ",") != "ja" {
		t.Errorf("stored choice %+v, want ja kept and the removed zh gone", c)
	}
}
