package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"qinqin/internal/packs"
)

// bundledReseeder is the one-click "run seed" of Settings, Admin, Updates
// (#155, api.Reseeder): after an image update it finds the installed
// bundled packs whose stored copy differs from the image's (another version,
// other licence terms or notice, licence texts never stored) and reimports
// exactly those, through the running package builder (onChange). Packs that
// are not installed (an administrator removed them) and the demo packs are
// never touched; `qinqin seed` stays the way to install everything.
type bundledReseeder struct {
	db       *sql.DB
	dataDir  string
	roots    []string
	onChange func(typ, packID, language string) // the running builder's PackChanged; nil: none
	rebuild  func()                             // the running builder's KickReconcile, once the reseed ends; nil: none
}

// due loads the bundled packs of the roots that exist and keeps the changed
// installed ones.
func (r *bundledReseeder) due(ctx context.Context) ([]seedPack, error) {
	installed, err := packs.List(ctx, r.db)
	if err != nil {
		return nil, err
	}
	byKey := map[string]packs.Installed{}
	for _, p := range installed {
		byKey[p.Type+"/"+p.PackID] = p
	}
	var out []seedPack
	for _, root := range r.roots {
		if info, err := os.Stat(root); err != nil || !info.IsDir() {
			continue
		}
		found, err := findPacksIn(root)
		if err != nil {
			return nil, err
		}
		for _, p := range found {
			if demoPacks[p.pack.ID] {
				continue
			}
			id, license, attribution := packs.RegistryTerms(p.pack.Manifest)
			inst, ok := byKey[p.pack.Type+"/"+id]
			if !ok {
				continue
			}
			changed := inst.Version != p.pack.Version || inst.License != license || inst.Attribution != attribution || inst.Notice != p.pack.Notice
			if !changed {
				stored, err := packs.TextsStored(ctx, r.db, p.pack.Type, id)
				if err != nil {
					return nil, err
				}
				changed = !stored
			}
			if changed {
				out = append(out, p)
			}
		}
	}
	return out, nil
}

// Due lists the pack ids a reseed would import, sorted.
func (r *bundledReseeder) Due(ctx context.Context) ([]string, error) {
	found, err := r.due(ctx)
	if err != nil {
		return nil, err
	}
	ids := []string{}
	for _, p := range found {
		ids = append(ids, p.pack.ID)
	}
	sort.Strings(ids)
	return ids, nil
}

// Run reimports the due packs in seed's order and returns how many it
// imported; the first failing pack stops it.
func (r *bundledReseeder) Run(ctx context.Context) (int, error) {
	if r.rebuild != nil {
		defer r.rebuild()
	}
	found, err := r.due(ctx)
	if err != nil {
		return 0, err
	}
	sort.SliceStable(found, func(i, j int) bool {
		ri, rj := importRank(found[i].pack.Type), importRank(found[j].pack.Type)
		if ri != rj {
			return ri < rj
		}
		return found[i].dir < found[j].dir
	})
	opts := []packs.Option{packs.WithAudioStore(filepath.Join(r.dataDir, "audio")), packs.WithFontStore(filepath.Join(r.dataDir, "fonts")),
		packs.WithSpeechStore(packs.SpeechStore(r.dataDir))}
	if r.onChange != nil {
		opts = append(opts, packs.WithOnChange(r.onChange))
	}
	n := 0
	for _, p := range found {
		if _, err := packs.Import(ctx, r.db, p.pack, opts...); err != nil {
			return n, fmt.Errorf("reseed pack %s: %w", p.pack.ID, err)
		}
		n++
	}
	return n, nil
}
