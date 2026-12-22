package doctor

import (
	"bufio"
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"qinqin/internal/packs"
	"qinqin/internal/seedchoice"
)

// PinFile is the file of a seed root that pins its upstream files by
// SHA-256 (plugins/data/UPSTREAM.sha256, in the image at
// /opt/qinqin/packs/UPSTREAM.sha256): "<sha256>  <path>" per line.
const PinFile = "UPSTREAM.sha256"

var pinLine = regexp.MustCompile(`^([0-9a-f]{64})\s+\*?(\S.*)$`)

func checkSeed(ctx context.Context, env Env, r *Report) {
	var roots []string
	for _, root := range env.Roots {
		if info, err := os.Stat(root); err == nil && info.IsDir() {
			roots = append(roots, root)
		}
	}
	seedFix := &Fix{Command: "qinqin seed"}
	check(r, CheckSeedMissing, "", nil, func(c *collector) error {
		if len(roots) == 0 {
			c.add("noRoots", OK, nil, nil, "No bundled packs are found here (QINQIN_PACKS or plugins/data).")
			return nil
		}
		var marker string
		err := env.DB.QueryRowContext(ctx, `SELECT value FROM server_meta WHERE key = ?`, packs.AutoSeedMarker).Scan(&marker)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		switch marker {
		case packs.SeedRunning:
			c.add("unfinished", Warning, nil, seedFix, "The first-start seed did not finish; the next start tries again, or run qinqin seed.")
		case packs.SeedWaiting:
			c.add("waiting", Warning, nil, nil, "No bundled pack is installed yet: the first administrator picks the languages in Setup (or set QINQIN_SEED_LANGUAGES and restart).")
			return nil
		}
		// The languages the first start installed: the others' packs are
		// not missed.
		choice, chosen, err := packs.StoredSeedChoice(ctx, env.DB)
		if err != nil {
			return err
		}
		if !chosen {
			choice = seedchoice.Every
		}
		installed, err := packs.List(ctx, env.DB)
		if err != nil {
			return err
		}
		version := map[string]string{}
		for _, p := range installed {
			version[p.Type+"/"+p.PackID] = p.Version
		}
		found, _ := WalkPacks(roots)
		bundled := 0
		for _, f := range found {
			m := f.Pack.Manifest
			if packs.DemoPacks[m.ID] {
				continue
			}
			// The server's languages decide which packs should be there;
			// an installed pack of another language is still checked for
			// a newer bundled version.
			id := packs.RegistryID(m)
			v, ok := version[m.Type+"/"+id]
			if !ok && !choice.Wants(m.Language, m.Languages, m.ChoiceGloss()) {
				continue
			}
			bundled++
			switch {
			case !ok:
				c.add("missing", Warning, map[string]any{"type": m.Type, "pack": m.ID}, seedFix,
					"The bundled %s pack %s (%s) is not installed. A fresh install would have it; if you removed it on purpose, ignore this.", m.Type, m.ID, m.Name)
			case v != m.Version:
				c.add("outdated", Warning, map[string]any{"type": m.Type, "pack": m.ID, "installed": v, "bundled": m.Version}, seedFix,
					"%s %s is installed at version %s; this build bundles %s.", m.Type, m.ID, v, m.Version)
			}
		}
		if len(c.out) == 0 {
			c.add("ok", OK, map[string]any{"count": bundled}, nil, "All %d bundled packs are installed at their bundled version.", bundled)
		}
		return nil
	})

	check(r, CheckSeedPins, "", nil, func(c *collector) error {
		if env.Mode == Quick {
			c.add("skipped", OK, nil, &Fix{Command: "qinqin doctor"}, "The bundled files are checked against their pins by the CLI only.")
			return nil
		}
		checked := 0
		for _, root := range roots {
			n, err := checkPins(ctx, root, c)
			if err != nil {
				return err
			}
			checked += n
		}
		if checked == 0 && len(c.out) == 0 {
			c.add("skipped", OK, nil, nil, "No pinned files (%s) are found in the seed roots.", PinFile)
		} else if len(c.out) == 0 {
			c.add("ok", OK, map[string]any{"count": checked}, nil, "All %d pinned bundled files match their SHA-256.", checked)
		}
		return nil
	})
}

// checkPins checks the files of root's pin file; it returns how many it
// checked (0 without a pin file). A missing file is a warning (a build
// that left an optional download out), a different one a problem.
func checkPins(ctx context.Context, root string, c *collector) (int, error) {
	f, err := os.Open(filepath.Join(root, PinFile))
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	defer f.Close()
	n := 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if err := ctx.Err(); err != nil {
			return n, err
		}
		m := pinLine.FindStringSubmatch(strings.TrimSpace(sc.Text()))
		if m == nil {
			continue
		}
		rel := filepath.FromSlash(m[2])
		if filepath.IsAbs(rel) || strings.HasPrefix(filepath.Clean(rel), "..") {
			continue
		}
		path := filepath.Join(root, rel)
		sum, err := fileSHA256(path)
		switch {
		case errors.Is(err, os.ErrNotExist):
			c.add("missingFile", Warning, map[string]any{"file": m[2]}, nil, "The pinned file %s is not in %s.", m[2], root)
		case err != nil:
			return n, err
		case sum != m[1]:
			c.add("mismatch", Problem, map[string]any{"file": m[2]}, &Fix{Command: "scripts/fetch-seeds.sh"},
				"The bundled file %s in %s does not match its pinned SHA-256: it is damaged or was replaced.", m[2], root)
		default:
			n++
		}
	}
	return n, sc.Err()
}
