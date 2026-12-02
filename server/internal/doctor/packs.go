package doctor

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"

	"qinqin/internal/audio"
	"qinqin/internal/fonts"
	"qinqin/internal/pack"
	"qinqin/internal/packs"
	"qinqin/internal/storage"
)

// FoundPack is a pack directory under a root.
type FoundPack struct {
	Dir  string
	Pack pack.Pack
}

// SkippedPack is a directory with a manifest.json that does not load, or a
// directory the walk could not read.
type SkippedPack struct {
	Path string
	Err  error
}

// WalkPacks finds the packs under roots the way `qinqin seed` does: a
// directory holding a manifest.json is a pack and is not descended into. A
// root that does not exist is skipped silently.
func WalkPacks(roots []string) (found []FoundPack, skipped []SkippedPack) {
	for _, root := range roots {
		if info, err := os.Stat(root); err != nil || !info.IsDir() {
			continue
		}
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				skipped = append(skipped, SkippedPack{Path: path, Err: err})
				if d != nil && d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if !d.IsDir() {
				return nil
			}
			if _, err := os.Stat(filepath.Join(path, "manifest.json")); err != nil {
				return nil
			}
			pk, err := pack.LoadPack(path)
			if err != nil {
				skipped = append(skipped, SkippedPack{Path: path, Err: err})
				return filepath.SkipDir
			}
			found = append(found, FoundPack{Dir: path, Pack: pk})
			return filepath.SkipDir
		})
	}
	return found, skipped
}

// StaleTerms is an installed pack whose stored licence, attribution or
// notice differs from its manifest.
type StaleTerms struct {
	Type, PackID, Manifest string
}

// FindStaleTerms compares each found pack's terms with its installed
// registry row (packs that are not installed have none): the Sources page
// shows the stored copy, which only `qinqin seed` refreshes.
func FindStaleTerms(ctx context.Context, sqlDB *sql.DB, found []FoundPack) ([]StaleTerms, error) {
	type terms struct{ license, attribution, notice string }
	stored := map[string]map[string]terms{}
	for _, d := range pack.All {
		rows, err := sqlDB.QueryContext(ctx, `SELECT pack_id, license, attribution, notice FROM `+d.Registry+` WHERE deleted_at IS NULL`)
		if err != nil {
			return nil, err
		}
		m := map[string]terms{}
		for rows.Next() {
			var id string
			var t terms
			if err := rows.Scan(&id, &t.license, &t.attribution, &t.notice); err != nil {
				rows.Close()
				return nil, err
			}
			m[id] = t
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
		stored[d.Type] = m
	}
	var out []StaleTerms
	for _, f := range found {
		m := f.Pack.Manifest
		id, license, attribution := packs.RegistryTerms(m)
		if got, ok := stored[m.Type][id]; ok && got != (terms{license, attribution, m.Notice}) {
			out = append(out, StaleTerms{Type: m.Type, PackID: m.ID, Manifest: filepath.Join(f.Dir, "manifest.json")})
		}
	}
	return out, nil
}

// MissingTexts lists the installed packs whose licence files were never
// collected (imported before the server kept them).
func MissingTexts(ctx context.Context, sqlDB *sql.DB) ([]packs.Installed, error) {
	installed, err := packs.List(ctx, sqlDB)
	if err != nil {
		return nil, err
	}
	var out []packs.Installed
	for _, p := range installed {
		ok, err := packs.TextsStored(ctx, sqlDB, p.Type, p.PackID)
		if err != nil {
			return nil, err
		}
		if !ok {
			out = append(out, p)
		}
	}
	return out, nil
}

// installedFolders loads the folder an upload placed each installed pack
// in (<data>/packs/<type>/<id>/<version>/, when it is there; seeded packs
// keep none).
func installedFolders(ctx context.Context, env Env) (found []FoundPack, skipped []SkippedPack, err error) {
	installed, err := packs.List(ctx, env.DB)
	if err != nil {
		return nil, nil, err
	}
	for _, p := range installed {
		dir := filepath.Join(env.DataDir, "packs", p.Type, p.PackID, p.Version)
		if _, err := os.Stat(filepath.Join(dir, "manifest.json")); err != nil {
			continue
		}
		pk, err := pack.LoadPack(dir)
		if err != nil {
			skipped = append(skipped, SkippedPack{Path: dir, Err: err})
			continue
		}
		found = append(found, FoundPack{Dir: dir, Pack: pk})
	}
	return found, skipped, nil
}

func checkPacks(ctx context.Context, env Env, r *Report) {
	seedFix := &Fix{Command: "qinqin seed"}
	check(r, CheckPacksManifest, "Every pack folder found has a valid manifest, and the stored licence terms match it.", nil, func(c *collector) error {
		found, skipped := WalkPacks(env.Roots)
		upFound, upSkipped, err := installedFolders(ctx, env)
		if err != nil {
			return err
		}
		found, skipped = append(found, upFound...), append(skipped, upSkipped...)
		for _, s := range skipped {
			c.add("invalid", Problem, map[string]any{"path": s.Path}, nil, "The pack at %s does not load: %s", s.Path, short(s.Err.Error()))
		}
		stale, err := FindStaleTerms(ctx, env.DB, found)
		if err != nil {
			return err
		}
		seen := map[string]bool{}
		for _, s := range stale {
			if seen[s.Type+"/"+s.PackID] {
				continue // a pack in a root and under packs/ is reported once
			}
			seen[s.Type+"/"+s.PackID] = true
			c.add("staleTerms", Warning, map[string]any{"type": s.Type, "pack": s.PackID}, seedFix,
				"The stored licence, attribution or notice of %s %s differs from %s; the Sources page shows the stored copy.", s.Type, s.PackID, s.Manifest)
		}
		return nil
	})

	check(r, CheckPacksLicence, "Every installed pack has its licence files stored.", nil, func(c *collector) error {
		missing, err := MissingTexts(ctx, env.DB)
		if err != nil {
			return err
		}
		for _, p := range missing {
			c.add("missing", Warning, map[string]any{"type": p.Type, "pack": p.PackID}, seedFix,
				"%s %s has no licence files stored (installed before the server kept them); its data package names the licence only.", p.Type, p.PackID)
		}
		return nil
	})

	check(r, CheckPacksFiles, "", nil, func(c *collector) error {
		n, err := checkBlobs(ctx, env, c, seedFix)
		if err == nil && len(c.out) == 0 {
			c.add("ok", OK, map[string]any{"count": n}, nil, "All %d audio clips and font slices of the installed packs are in place.", n)
		}
		return err
	})

	check(r, CheckPacksOrphans, "No pack content belongs to a pack that is not installed.", nil, func(c *collector) error {
		orphans, err := storage.OrphanPackRows(ctx, env.DB)
		if err != nil {
			return err
		}
		for _, o := range orphans {
			c.add("orphans", Warning, map[string]any{"type": o.Type, "pack": o.Key, "table": o.Table, "count": o.Rows}, nil,
				"%d row(s) of %s belong to %s %s, which is not installed. Install the pack again and uninstall it to clear them.", o.Rows, o.Table, o.Type, o.Key)
		}
		return nil
	})
}

// blob is one pack blob a registry row needs.
type blob struct {
	pack, path, sha string
	bytes           int64 // -1: unknown (font slices)
}

// checkBlobs checks the audio clips and font slices of the live packs: the
// file exists, has the stored size and (Full) the SHA-256 it is named by.
// It returns how many blobs it checked.
func checkBlobs(ctx context.Context, env Env, c *collector, fix *Fix) (int, error) {
	var blobs []blob
	rows, err := env.DB.QueryContext(ctx, `SELECT DISTINCT p.pack_id, c.sha256, c.ext, c.bytes FROM audio_clips c
		JOIN audio_packs p ON p.id = c.pack_id WHERE p.deleted_at IS NULL`)
	if err != nil {
		return 0, err
	}
	for rows.Next() {
		var b blob
		var ext string
		if err := rows.Scan(&b.pack, &b.sha, &ext, &b.bytes); err != nil {
			rows.Close()
			return 0, err
		}
		if len(b.sha) < 2 {
			continue
		}
		b.path = audio.BlobPath(filepath.Join(env.DataDir, "audio"), b.sha, ext)
		blobs = append(blobs, b)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	rows, err = env.DB.QueryContext(ctx, `SELECT DISTINCT s.pack_id, s.sha FROM font_slices s
		JOIN font_packs p ON p.pack_id = s.pack_id WHERE p.deleted_at IS NULL`)
	if err != nil {
		return 0, err
	}
	for rows.Next() {
		b := blob{bytes: -1}
		if err := rows.Scan(&b.pack, &b.sha); err != nil {
			rows.Close()
			return 0, err
		}
		if len(b.sha) < 2 {
			continue
		}
		b.path = fonts.BlobPath(filepath.Join(env.DataDir, "fonts"), b.sha)
		blobs = append(blobs, b)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	type tally struct{ missing, damaged int }
	per := map[string]*tally{}
	for _, b := range blobs {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		t := per[b.pack]
		if t == nil {
			t = &tally{}
			per[b.pack] = t
		}
		st, err := os.Stat(b.path)
		if err != nil {
			t.missing++
			continue
		}
		if b.bytes >= 0 && st.Size() != b.bytes {
			t.damaged++
			continue
		}
		if env.Mode == Full {
			if sum, err := fileSHA256(b.path); err != nil || sum != b.sha {
				t.damaged++
			}
		}
	}
	names := make([]string, 0, len(per))
	for p := range per {
		names = append(names, p)
	}
	sort.Strings(names)
	for _, p := range names {
		t := per[p]
		if t.missing == 0 && t.damaged == 0 {
			continue
		}
		c.add("damaged", Problem, map[string]any{"pack": p, "missing": t.missing, "damaged": t.damaged}, fix,
			"Pack %s: %d file(s) missing and %d damaged in the audio or font store. Seeding the pack again writes them back.", p, t.missing, t.damaged)
	}
	return len(blobs), nil
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
