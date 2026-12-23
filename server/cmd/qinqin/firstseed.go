package main

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"log"
	"path/filepath"
	"slices"
	"sort"
	"sync"

	"qinqin/internal/api"
	"qinqin/internal/packs"
	"qinqin/internal/seedchoice"
)

// firstSeeder is the first start's language choice (api.FirstSeeder): when
// QINQIN_SEED_LANGUAGES named none, autoSeed leaves a fresh server waiting
// and its first administrator picks the languages in Setup; Run then
// installs their bundled packs through the running package builder
// (onChange), as the auto-seed would have.
type firstSeeder struct {
	db       *sql.DB
	dataDir  string
	roots    []string
	on       bool                               // QINQIN_AUTO_SEED is not off
	chosen   bool                               // QINQIN_SEED_LANGUAGES names the languages: Setup never asks
	onChange func(typ, packID, language string) // the running builder's PackChanged; nil: none
	// rebuild queues one reconcile of the data packages (the running
	// builder's KickReconcile; nil: none) once a Setup install, a language's
	// install or its removal ends. A package kicked while a long import holds
	// the write lock fails with SQLITE_BUSY and is dropped from the queue, so
	// without it the packages of such a run stay unbuilt until the next start.
	rebuild func()

	mu     sync.Mutex
	loaded bool
	offer  api.SeedOffer // the languages of the roots' packs; they do not change while serving
	// The roots' packs and the languages offered, read once for Server
	// admin → Packs → Languages (languagepacks.go).
	bundled []bundledPack
	offered map[string]bool
}

// languages reads what the bundled packs offer, once it succeeds (a failed
// read is tried again at the next call): each pack's size on
// disk goes to its study language when its meanings are English (or it has
// none) and to its meaning language otherwise. Packs of no language (fonts,
// the historical forms) come with every choice and are not listed, nor is
// a language without a dictionary here.
func (f *firstSeeder) languages() (api.SeedOffer, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.loaded {
		return f.offer, nil
	}
	found, err := bundledPacks(f.roots, seedchoice.Every, "", nil)
	if err != nil {
		return api.SeedOffer{}, err // read again next time
	}
	// A language is offered when a dictionary of it is here (an image
	// built for other languages still holds their small committed
	// packs, such as the level lists).
	dictionary := map[string]bool{}
	for _, p := range found {
		if m := p.pack.Manifest; offersLanguage(m) {
			dictionary[m.Language] = true
		}
	}
	langs := map[string]*api.SeedLanguage{}
	means := map[string]*api.SeedMeaning{}
	for _, p := range found {
		m := p.pack.Manifest
		study := m.Languages
		if m.Language != "" {
			study = []string{m.Language}
		}
		if len(study) == 0 {
			continue
		}
		size := dirSize(p.dir)
		if g := m.GlossLanguage; g != "" && g != "en" {
			me := means[g]
			if me == nil {
				me = &api.SeedMeaning{Code: g, Languages: []string{}}
				means[g] = me
			}
			me.Packs++
			me.Bytes += size
			for _, l := range study {
				if !slices.Contains(me.Languages, l) {
					me.Languages = append(me.Languages, l)
				}
			}
			continue
		}
		// A pack of several languages (strokes) counts for each.
		for _, l := range study {
			la := langs[l]
			if la == nil {
				la = &api.SeedLanguage{Code: l}
				langs[l] = la
			}
			la.Packs++
			la.Bytes += size / int64(len(study))
		}
	}
	f.offer.Languages = []api.SeedLanguage{}
	for _, l := range langs {
		if dictionary[l.Code] {
			f.offer.Languages = append(f.offer.Languages, *l)
		}
	}
	sort.Slice(f.offer.Languages, func(i, j int) bool { return f.offer.Languages[i].Code < f.offer.Languages[j].Code })
	f.offer.Meanings = []api.SeedMeaning{}
	for _, m := range means {
		m.Languages = slices.DeleteFunc(m.Languages, func(l string) bool { return !dictionary[l] })
		if len(m.Languages) == 0 {
			continue
		}
		sort.Strings(m.Languages)
		f.offer.Meanings = append(f.offer.Meanings, *m)
	}
	sort.Slice(f.offer.Meanings, func(i, j int) bool { return f.offer.Meanings[i].Code < f.offer.Meanings[j].Code })
	f.loaded = true
	return f.offer, nil
}

// dirSize is the size of the files under dir (0 when it cannot be read).
func dirSize(dir string) int64 {
	var n int64
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.Type().IsRegular() {
			if info, err := d.Info(); err == nil {
				n += info.Size()
			}
		}
		return nil
	})
	return n
}

// Offer reports the first-start seed's state from its marker, and the
// languages the bundled packs offer. It is off when the configuration
// decides (QINQIN_AUTO_SEED=0, QINQIN_SEED_LANGUAGES). A marker still
// "running" while the server serves is a seed that failed: the start seeds
// before it listens, and a run from Setup is the API's own (it reports that
// one as running itself), so the administrator may pick again.
func (f *firstSeeder) Offer(ctx context.Context) (api.SeedOffer, error) {
	offer, err := f.languages()
	if err != nil {
		return api.SeedOffer{}, err
	}
	offer.State = api.SeedStateOff
	if !f.on || f.chosen || len(offer.Languages) == 0 {
		return offer, nil
	}
	marker, err := packs.SeedMarker(ctx, f.db)
	if err != nil {
		return api.SeedOffer{}, err
	}
	switch marker {
	case packs.SeedWaiting:
		// Seeded another way meanwhile (`qinqin seed`, an upload), as the
		// next start would find.
		has, err := packs.HasDictionary(ctx, f.db)
		if err != nil {
			return api.SeedOffer{}, err
		}
		offer.State = api.SeedStateWaiting
		if has {
			offer.State = api.SeedStateDone
		}
	case packs.SeedRunning:
		offer.State = api.SeedStateWaiting
	case packs.SeedDone:
		offer.State = api.SeedStateDone
	}
	return offer, nil
}

// Run installs the bundled packs choice wants in seed's order, after
// storing the choice and marking the seed running (a restart in between
// goes on with them, autoSeed); done at the end. A failure (a shutdown
// too) leaves it running: the next start finishes the seed, and Setup offers
// the choice again meanwhile; the packs installed before it stay.
func (f *firstSeeder) Run(ctx context.Context, choice seedchoice.Choice, progress func(done, total int)) error {
	defer f.kickRebuild()
	found, err := bundledPacks(f.roots, choice, "setup: ", log.Printf)
	if err != nil {
		return err
	}
	if err := packs.SaveSeedChoice(ctx, f.db, choice); err != nil {
		return err
	}
	if err := packs.SetSeedMarker(ctx, f.db, packs.SeedRunning); err != nil {
		return err
	}
	sortSeedPacks(found)
	progress(0, len(found))
	log.Printf("setup: installing %d bundled packs for the languages %s", len(found), choice)
	for i, p := range found {
		line, err := packs.Import(ctx, f.db, p.pack, seedImportOptions(f.dataDir, f.onChange)...)
		if err != nil {
			// The marker stays "running": the next start goes on with the
			// stored languages, and Offer reads it as waiting meanwhile, so
			// the administrator may also pick again.
			return fmt.Errorf("pack %s (%s): %w", p.pack.ID, p.dir, err)
		}
		log.Printf("setup: %-14s %-10s %s", p.pack.ID, p.pack.Type, line)
		progress(i+1, len(found))
	}
	return markAutoSeedDone(ctx, f.db)
}

// kickRebuild queues the data packages' reconcile when a builder runs.
func (f *firstSeeder) kickRebuild() {
	if f.rebuild != nil {
		f.rebuild()
	}
}
