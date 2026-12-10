package fetchpack

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"

	"qinqin/internal/pack"
	"qinqin/internal/packs"
)

// Fetch downloads and verifies r into the new directory out, a complete
// pack (manifest.json, the files, the licence texts) that `qinqin seed
// --packs` can install. The work happens in a sibling directory that is
// renamed to out only when everything matched; on any error or cancellation
// it is removed and out is not created. out must not exist.
func (f *Fetcher) Fetch(ctx context.Context, r Recipe, out string, progress func(Progress)) error {
	if err := f.acquire(); err != nil {
		return err
	}
	defer f.release()
	if _, err := os.Lstat(out); err == nil {
		return fmt.Errorf("fetchpack: %s exists already", out)
	}
	parent := filepath.Dir(out)
	work, err := os.MkdirTemp(parent, "."+filepath.Base(out)+".fetch-*")
	if err != nil {
		return fmt.Errorf("fetchpack: %w", err)
	}
	defer os.RemoveAll(work)
	dir, err := f.stage(ctx, r, work, progress)
	if err != nil {
		return err
	}
	if err := os.Rename(dir, out); err != nil {
		return fmt.Errorf("fetchpack: %w", err)
	}
	report(progress, StateDone, r.Bytes(), r.Bytes())
	return nil
}

// Install fetches r into a stage under tmpRoot ("" is the system's
// temporary directory) and installs it with packs.Import and opts (which
// must name the speech store). It returns the import's summary line. The
// stage is removed on every exit; a failure before the import leaves
// nothing installed.
func (f *Fetcher) Install(ctx context.Context, sqlDB *sql.DB, r Recipe, tmpRoot string, progress func(Progress), opts ...packs.Option) (string, error) {
	if err := f.acquire(); err != nil {
		return "", err
	}
	defer f.release()
	work, err := os.MkdirTemp(tmpRoot, "qinqin-fetch-*")
	if err != nil {
		return "", fmt.Errorf("fetchpack: %w", err)
	}
	defer os.RemoveAll(work)
	dir, err := f.stage(ctx, r, work, progress)
	if err != nil {
		return "", err
	}
	total := r.Bytes()
	report(progress, StateInstalling, total, total)
	pk, err := pack.LoadPack(dir)
	if err != nil {
		return "", fmt.Errorf("fetchpack: %s: %w", r.ID, err)
	}
	line, err := packs.Import(ctx, sqlDB, pk, opts...)
	if err != nil {
		return "", fmt.Errorf("fetchpack: install %s: %w", r.ID, err)
	}
	report(progress, StateDone, total, total)
	return line, nil
}

// stage fills work/pack with r's pack and returns that directory: it
// validates r (nothing is fetched for an unpinned recipe), downloads every
// file and archive, extracts the archives' members, and writes the licence
// texts and manifest.json. Archives are kept in work, outside the pack,
// and removed once extracted.
func (f *Fetcher) stage(ctx context.Context, r Recipe, work string, progress func(Progress)) (string, error) {
	if err := r.Validate(); err != nil {
		return "", err
	}
	m, err := r.Manifest()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(work, "pack")
	if err := os.Mkdir(dir, 0o755); err != nil {
		return "", fmt.Errorf("fetchpack: %w", err)
	}
	client := f.client()
	defer client.CloseIdleConnections()
	total := r.Bytes()
	var done atomic.Int64
	report(progress, StateFetching, 0, total)
	count := func(n int64) { report(progress, StateFetching, done.Add(n), total) }

	for _, file := range r.Files {
		dest := filepath.Join(dir, filepath.FromSlash(file.Name))
		if err := download(ctx, client, file.URL, dest, file.Bytes, file.SHA256, count); err != nil {
			return "", failed(ctx, file.Name, err)
		}
	}
	archives := make([]string, len(r.Archives))
	for i, a := range r.Archives {
		archives[i] = filepath.Join(work, fmt.Sprintf("archive-%d.tar.gz", i))
		if err := download(ctx, client, a.URL, archives[i], a.Bytes, a.SHA256, count); err != nil {
			return "", failed(ctx, fmt.Sprintf("archive %d", i), err)
		}
	}
	report(progress, StateVerifying, total, total)
	for i, a := range r.Archives {
		if err := ctx.Err(); err != nil {
			return "", fmt.Errorf("fetchpack: %w", err)
		}
		if err := extract(archives[i], a, dir, nil); err != nil {
			return "", failed(ctx, fmt.Sprintf("archive %d", i), err)
		}
		if err := os.Remove(archives[i]); err != nil {
			return "", fmt.Errorf("fetchpack: %w", err)
		}
	}
	for _, name := range r.LicenceFiles {
		text, err := licenceText(name)
		if err != nil {
			return "", fmt.Errorf("%w: %w: %v", ErrRecipe, ErrUnpinned, err)
		}
		if err := os.WriteFile(filepath.Join(dir, licenceNames[name]), text, 0o644); err != nil {
			return "", fmt.Errorf("fetchpack: %w", err)
		}
	}
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return "", fmt.Errorf("fetchpack: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), append(raw, '\n'), 0o644); err != nil {
		return "", fmt.Errorf("fetchpack: %w", err)
	}
	return dir, nil
}

// report calls progress, when there is one.
func report(progress func(Progress), state string, done, total int64) {
	if progress != nil {
		progress(Progress{State: state, Done: done, Total: total})
	}
}
