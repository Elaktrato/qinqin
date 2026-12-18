package main

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"time"

	"qinqin/internal/pack"
	"qinqin/internal/packs"
	"qinqin/internal/seedchoice"
)

// demoPacks are the example packs of plugins/data: `qinqin seed` imports
// them, the first-start auto-seed does not.
var demoPacks = packs.DemoPacks

// autoSeedConfig is what serve's configuration says about the first-start
// seed: On is false when QINQIN_AUTO_SEED is 0/false/off; Chosen is true
// when QINQIN_SEED_LANGUAGES names the languages (Choice), so nobody is
// asked.
type autoSeedConfig struct {
	On     bool
	Choice seedchoice.Choice
	Chosen bool
}

// autoSeedDone reports whether the one-time auto-seed has run (or decided to
// skip) on this database.
func autoSeedDone(ctx context.Context, sqlDB *sql.DB) (bool, error) {
	v, err := packs.SeedMarker(ctx, sqlDB)
	return v == packs.SeedDone, err
}

func markAutoSeedDone(ctx context.Context, sqlDB *sql.DB) error {
	return packs.SetSeedMarker(ctx, sqlDB, packs.SeedDone)
}

// bundledPacks loads the bundled packs of the roots that exist, without the
// demo packs, and keeps those choice wants. A root that misses remote packs
// choice wants is logged (warn: the line's prefix).
func bundledPacks(roots []string, choice seedchoice.Choice, warn string, logf func(string, ...any)) ([]seedPack, error) {
	var found []seedPack
	for _, root := range roots {
		if info, err := os.Stat(root); err != nil || !info.IsDir() {
			continue
		}
		if w := remotePacksWarning(root, choice); w != "" && logf != nil {
			logf("%s%s", warn, w)
		}
		in, err := findPacksIn(root)
		if err != nil {
			return nil, err
		}
		for _, p := range in {
			m := p.pack.Manifest
			if !demoPacks[m.ID] && choice.Wants(m.Language, m.Languages, m.GlossLanguage) {
				found = append(found, p)
			}
		}
	}
	return found, nil
}

// offersLanguage reports whether a pack makes its language one Setup
// offers: a dictionary of a study language with English meanings (the
// dictionaries in other meaning languages add to it).
func offersLanguage(m pack.Manifest) bool {
	return m.Type == pack.TypeDictionary && m.Language != "" && (m.GlossLanguage == "" || m.GlossLanguage == "en")
}

// anyDictionary reports whether found makes Setup offer a language
// (offersLanguage): what the language choice needs to ask anything.
func anyDictionary(found []seedPack) bool {
	for _, p := range found {
		if offersLanguage(p.pack.Manifest) {
			return true
		}
	}
	return false
}

// autoSeed installs the bundled packs, except the demo packs, at the first
// serve of a fresh instance, so no one has to run `qinqin seed` by hand. It
// installs the packs of the languages QINQIN_SEED_LANGUAGES names; when it
// names none, it installs nothing and waits (marker "waiting") for the first
// administrator to pick the languages in Setup (firstSeeder, which then
// imports them while the server runs).
//
// "Fresh" means no pack of any type is installed (packs.List is empty) and
// the marker (packs.AutoSeedMarker in server_meta) is unset, or the marker
// says an earlier auto-seed is unfinished ("running") or waits for its
// languages ("waiting"). The marker is "done" once the seed finished, or
// when an installed pack shows the instance is not fresh (a dictionary, for
// a waiting one: it was seeded another way), so an upgraded or curated
// instance is never touched and an administrator who uninstalled everything
// is not given the packs back. Nothing is done (and no marker set) when
// cfg.On is false or when the roots hold no pack.
//
// The marker is "running" from before the first import until the seed
// finished. A failing pack, a signal (#170) or a crash leaves it so: the
// caller logs the error and starts the server anyway (or stops), and the
// next start seeds again although packs are installed (imports are
// idempotent), with the languages stored when it began; `qinqin seed` can
// be run by hand meanwhile. Roots that do not exist are skipped.
func autoSeed(ctx context.Context, sqlDB *sql.DB, dataDir string, roots []string, cfg autoSeedConfig, logf func(string, ...any)) error {
	marker, err := packs.SeedMarker(ctx, sqlDB)
	if err != nil || marker == packs.SeedDone {
		return err
	}
	if !cfg.On {
		// Switched off while waiting for Setup: the administrator manages
		// the packs now, and nobody is asked.
		if marker == packs.SeedWaiting {
			return markAutoSeedDone(ctx, sqlDB)
		}
		return nil
	}
	switch marker {
	case "":
		// Never started here: packs already installed mean the instance
		// was seeded or curated by hand (before auto-seed existed, or with
		// QINQIN_AUTO_SEED=0); never touch it.
		installed, err := packs.List(ctx, sqlDB)
		if err != nil {
			return fmt.Errorf("auto-seed: %w", err)
		}
		if len(installed) > 0 {
			return markAutoSeedDone(ctx, sqlDB)
		}
	case packs.SeedWaiting:
		// The strokes and the reading fonts install themselves at every
		// start, so only a dictionary says the server was seeded meanwhile.
		has, err := packs.HasDictionary(ctx, sqlDB)
		if err != nil {
			return fmt.Errorf("auto-seed: %w", err)
		}
		if has {
			return markAutoSeedDone(ctx, sqlDB)
		}
	}
	choice, chosen := cfg.Choice, cfg.Chosen
	if !chosen && marker == packs.SeedRunning {
		// Our own unfinished seed: the same languages again (every pack
		// when it began before the choice was stored).
		stored, ok, err := packs.StoredSeedChoice(ctx, sqlDB)
		if err != nil {
			return fmt.Errorf("auto-seed: %w", err)
		}
		choice, chosen = seedchoice.Every, true
		if ok {
			choice = stored
		}
	}
	if !chosen {
		found, err := bundledPacks(roots, seedchoice.Every, "", nil)
		if err != nil {
			return fmt.Errorf("auto-seed: %w", err)
		}
		if len(found) == 0 {
			return nil
		}
		// Setup offers the languages that have a dictionary here; without
		// one (the remote packs not fetched) there is nothing to pick from,
		// and the packs that are here install as before.
		if !anyDictionary(found) {
			choice, chosen = seedchoice.Every, true
		}
	}
	if !chosen {
		if marker != packs.SeedWaiting {
			if err := packs.SetSeedMarker(ctx, sqlDB, packs.SeedWaiting); err != nil {
				return fmt.Errorf("auto-seed: %w", err)
			}
		}
		logf("auto-seed: fresh instance; the first administrator picks the languages to install in Setup (or set QINQIN_SEED_LANGUAGES, such as zh,ja; QINQIN_AUTO_SEED=0 turns this off)")
		return nil
	}
	found, err := bundledPacks(roots, choice, "auto-", logf)
	if err != nil {
		return fmt.Errorf("auto-seed: %w", err)
	}
	if len(found) == 0 {
		return nil
	}
	if err := packs.SaveSeedChoice(ctx, sqlDB, choice); err != nil {
		return fmt.Errorf("auto-seed: %w", err)
	}
	if err := packs.SetSeedMarker(ctx, sqlDB, packs.SeedRunning); err != nil {
		return fmt.Errorf("auto-seed: %w", err)
	}
	start := time.Now()
	if marker == packs.SeedRunning {
		logf("auto-seed: the last start's seed did not finish; installing again")
	}
	logf("auto-seed: fresh instance, installing %d bundled packs for the languages %s (demo packs excluded; QINQIN_AUTO_SEED=0 turns this off)", len(found), choice)
	if err := seedPacks(ctx, sqlDB, dataDir, found, lineLogger{logf}); err != nil {
		return fmt.Errorf("auto-seed failed (will retry at the next start; or run `qinqin seed`): %w", err)
	}
	if err := markAutoSeedDone(ctx, sqlDB); err != nil {
		return err
	}
	logf("auto-seed: done in %s", time.Since(start).Round(100*time.Millisecond))
	return nil
}

// lineLogger is an io.Writer that logs each line written to it.
type lineLogger struct{ logf func(string, ...any) }

func (l lineLogger) Write(p []byte) (int, error) {
	for _, line := range strings.Split(string(bytes.TrimRight(p, "\n")), "\n") {
		l.logf("auto-seed: %s", line)
	}
	return len(p), nil
}
