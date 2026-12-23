package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"slices"
	"sort"

	"qinqin/internal/api"
	"qinqin/internal/pack"
	"qinqin/internal/packs"
	"qinqin/internal/seedchoice"
)

// bundledPack is one bundled pack as Server admin → Packs → Languages reads
// it: the pack, its registry id (what packs.List names) and size on disk.
type bundledPack struct {
	seedPack
	regID string
	bytes int64
}

// study is the pack's study languages (none: a pack of no language).
func (p bundledPack) study() []string {
	m := p.pack.Manifest
	if m.Language != "" {
		return []string{m.Language}
	}
	return m.Languages
}

// only reports whether the pack serves code and no other language.
func (p bundledPack) only(code string) bool {
	s := p.study()
	return len(s) == 1 && s[0] == code
}

// gloss is the pack's meaning language for the choice ("" English).
func (p bundledPack) gloss() string {
	if g := p.pack.ChoiceGloss(); g != "en" {
		return g
	}
	return ""
}

// bundle reads the roots' packs once it succeeds (they do not change while
// serving), with their sizes, and the languages offered: those with a
// dictionary in English (offersLanguage).
func (f *firstSeeder) bundle() ([]bundledPack, map[string]bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.bundled != nil {
		return f.bundled, f.offered, nil
	}
	found, err := bundledPacks(f.roots, seedchoice.Every, "", nil)
	if err != nil {
		return nil, nil, err
	}
	sortSeedPacks(found)
	list := make([]bundledPack, 0, len(found))
	offered := map[string]bool{}
	seen := map[string]bool{}
	for _, p := range found {
		if p.pack.Type == pack.TypeLemmaRules {
			// Every start installs the bundled lemma rules whatever the
			// choice (syncBundledLemmaPacks): no language's own.
			continue
		}
		id, _, _ := packs.RegistryTerms(p.pack.Manifest)
		b := bundledPack{seedPack: p, regID: id}
		if seen[b.key()] {
			continue // the same pack in two roots: the first copy counts, as seed's order imports it first
		}
		seen[b.key()] = true
		b.bytes = dirSize(p.dir)
		list = append(list, b)
		if offersLanguage(p.pack.Manifest) {
			offered[p.pack.Language] = true
		}
	}
	f.bundled, f.offered = list, offered
	return list, offered, nil
}

// installedVersions maps "type/id" of every installed pack to its version.
func installedVersions(ctx context.Context, f *firstSeeder) (map[string]string, error) {
	installed, err := packs.List(ctx, f.db)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(installed))
	for _, p := range installed {
		out[p.Type+"/"+p.PackID] = p.Version
	}
	return out, nil
}

func (p bundledPack) key() string { return p.pack.Type + "/" + p.regID }

// Bundled lists the offered study languages with their packs of that
// language alone: English (or no) meanings in the language's counts, other
// meaning languages apart.
func (f *firstSeeder) Bundled(ctx context.Context) ([]api.BundledLanguage, error) {
	list, offered, err := f.bundle()
	if err != nil {
		return nil, err
	}
	installed, err := installedVersions(ctx, f)
	if err != nil {
		return nil, err
	}
	byCode := map[string]*api.BundledLanguage{}
	for code := range offered {
		byCode[code] = &api.BundledLanguage{Code: code, Meanings: []api.BundledMeaning{}}
	}
	for _, p := range list {
		s := p.study()
		if len(s) != 1 || byCode[s[0]] == nil {
			continue
		}
		l := byCode[s[0]]
		_, in := installed[p.key()]
		if g := p.gloss(); g != "" {
			i := slices.IndexFunc(l.Meanings, func(m api.BundledMeaning) bool { return m.Code == g })
			if i < 0 {
				l.Meanings = append(l.Meanings, api.BundledMeaning{Code: g})
				i = len(l.Meanings) - 1
			}
			m := &l.Meanings[i]
			m.Packs++
			m.Bytes += p.bytes
			if in {
				m.Installed++
			}
			continue
		}
		l.Packs++
		l.Bytes += p.bytes
		if in {
			l.Installed++
		}
	}
	out := make([]api.BundledLanguage, 0, len(byCode))
	for _, l := range byCode {
		sort.Slice(l.Meanings, func(i, j int) bool { return l.Meanings[i].Code < l.Meanings[j].Code })
		out = append(out, *l)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out, nil
}

// Install imports, in seed's order, the bundled packs the choice of language
// (with meanings) wants that serve it and are not installed in their
// bundled version, then records the server's choice.
func (f *firstSeeder) Install(ctx context.Context, language string, meanings []string, progress func(done, total int)) (int, error) {
	defer f.kickRebuild()
	list, offered, err := f.bundle()
	if err != nil {
		return 0, err
	}
	if !offered[language] {
		return 0, fmt.Errorf("no bundled dictionary of %q", language)
	}
	installed, err := installedVersions(ctx, f)
	if err != nil {
		return 0, err
	}
	choice := seedchoice.Choice{Languages: []string{language}, Meanings: meanings}.Normal()
	var todo []bundledPack
	for _, p := range list {
		m := p.pack.Manifest
		if !slices.Contains(p.study(), language) || !choice.Wants(m.Language, m.Languages, m.ChoiceGloss()) {
			continue
		}
		if v, ok := installed[p.key()]; ok && v == p.pack.Version {
			continue
		}
		todo = append(todo, p)
	}
	progress(0, len(todo))
	log.Printf("packs: installing %d bundled packs of %s", len(todo), choice)
	for i, p := range todo {
		line, err := packs.Import(ctx, f.db, p.pack, seedImportOptions(f.dataDir, f.onChange)...)
		if err != nil {
			return i, fmt.Errorf("pack %s (%s): %w", p.pack.ID, p.dir, err)
		}
		log.Printf("packs: %-14s %-10s %s", p.pack.ID, p.pack.Type, line)
		progress(i+1, len(todo))
	}
	return len(todo), f.recordChoice(ctx, true, "")
}

// Remove uninstalls the installed bundled packs of language alone, in the
// reverse of seed's order, then records the server's choice.
func (f *firstSeeder) Remove(ctx context.Context, language string, removed func(typ, packID string)) (n int, err error) {
	defer f.kickRebuild()
	// The choice follows what is installed, also after a removal that stopped partway.
	defer func() {
		if cErr := f.recordChoice(ctx, false, language); err == nil {
			err = cErr
		}
	}()
	list, _, err := f.bundle()
	if err != nil {
		return 0, err
	}
	installed, err := installedVersions(ctx, f)
	if err != nil {
		return 0, err
	}
	for i := len(list) - 1; i >= 0; i-- {
		p := list[i]
		if !p.only(language) {
			continue
		}
		if _, ok := installed[p.key()]; !ok {
			continue
		}
		delete(installed, p.key())
		err := packs.Uninstall(ctx, f.db, p.pack.Type, p.regID, seedImportOptions(f.dataDir, f.onChange)...)
		if err != nil && !errors.Is(err, packs.ErrNotFound) {
			return n, fmt.Errorf("uninstall pack %s: %w", p.regID, err)
		}
		if err == nil {
			n++
			removed(p.pack.Type, p.regID)
		}
	}
	log.Printf("packs: removed %d bundled packs of %s", n, language)
	return n, nil
}

// recordChoice stores the languages whose bundled packs are installed now as
// the server's choice (what `qinqin seed` installs without flags): each
// language with a bundled pack of its own installed and, since a choice's
// meaning languages count for all its languages, each meaning language that
// every chosen language offering it has installed (or one has, when it was
// chosen before). A stored "every pack", or none, stays while packs are
// only added.
func (f *firstSeeder) recordChoice(ctx context.Context, adding bool, removed string) error {
	stored, ok, err := packs.StoredSeedChoice(ctx, f.db)
	if err != nil {
		return err
	}
	if adding && (!ok || stored.All) {
		return nil // no choice stored is every pack too
	}
	list, _, err := f.bundle()
	if err != nil {
		return err
	}
	installed, err := installedVersions(ctx, f)
	if err != nil {
		return err
	}
	var c seedchoice.Choice
	// gloss -> language -> whether a pack of it is installed
	glosses := map[string]map[string]bool{}
	for _, p := range list {
		// Every language with a pack of its own installed, offered or not
		// (a grammar pack of a language without a bundled dictionary).
		s := p.study()
		if len(s) != 1 {
			continue
		}
		_, in := installed[p.key()]
		if g := p.gloss(); g != "" {
			if glosses[g] == nil {
				glosses[g] = map[string]bool{}
			}
			glosses[g][s[0]] = glosses[g][s[0]] || in
		}
		if in {
			c.Languages = append(c.Languages, s[0])
		}
	}
	c = c.Normal()
	for g, by := range glosses {
		some, all := false, true
		for _, l := range c.Languages {
			if in, offers := by[l]; offers {
				some = some || in
				all = all && in
			}
		}
		// One meaning list serves every language of the choice: a meaning
		// language goes in when each chosen language offering it has it, and
		// stays when it was chosen before and one still has it.
		if some && (all || slices.Contains(stored.Meanings, g)) {
			c.Meanings = append(c.Meanings, g)
		}
	}
	// A first-start seed that stopped partway resumes with the stored choice
	// at the next start: its languages stay in it, but for one removed now.
	if marker, err := packs.SeedMarker(ctx, f.db); err != nil {
		return err
	} else if marker == packs.SeedRunning && ok {
		for _, l := range stored.Languages {
			if l != removed { // the language just removed stays out
				c.Languages = append(c.Languages, l)
			}
		}
		c.Meanings = append(c.Meanings, stored.Meanings...)
		c = c.Normal()
	}
	sort.Strings(c.Languages)
	sort.Strings(c.Meanings)
	return packs.SaveSeedChoice(ctx, f.db, c)
}
