package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// stateDir holds, for each pack the tool fetched or packed, the SHA-256 of
// the archive the directory matches (<packs>/.fetched/<id>). It is how fetch
// knows a pack is current, and that a directory without it is someone's own
// build it must not replace.
const stateDir = ".fetched"

// userAgent names the tool to the release host.
const userAgent = "qinqin-datapacks"

// errNotFound is a download answered 404: the archive is not published.
var errNotFound = errors.New("not published (404)")

// errShort is an archive that ended before its pinned size (a cut transfer).
var errShort = errors.New("the archive is shorter than its pin")

// errMismatch is an archive whose size or SHA-256 differs from its pin.
var errMismatch = errors.New("the archive does not match its pin")

// fetcher downloads, checks and unpacks pinned packs.
type fetcher struct {
	Client *http.Client
	Log    io.Writer
	// Tries is how often one download is attempted (default 3).
	Tries int
	// Pause is the wait between attempts (default 3 s).
	Pause time.Duration
}

// state records what the tool last wrote into a pack directory: Origin
// "fetched" (unpacked from the pinned zip Archive) or "packed" (a local build
// pinned with pack), and Digest, the digest of the directory's files then.
type state struct {
	Origin  string
	Archive string
	Digest  string
}

const (
	originFetched = "fetched"
	originPacked  = "packed"
)

func readState(packs, id string) state {
	raw, err := os.ReadFile(filepath.Join(packs, stateDir, id))
	if err != nil {
		return state{}
	}
	f := strings.Split(strings.TrimSpace(string(raw)), "\t")
	if len(f) != 3 {
		return state{}
	}
	return state{Origin: f[0], Archive: f[1], Digest: f[2]}
}

func writeState(packs, id string, st state) error {
	dir := filepath.Join(packs, stateDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, id), []byte(st.Origin+"\t"+st.Archive+"\t"+st.Digest+"\n"), 0o644)
}

// contentDigest is the SHA-256 of the sorted list of a pack directory's files
// with each file's SHA-256: it changes when any file does, and unlike the zip
// it does not depend on the Go that compresses.
func contentDigest(dir string) (string, error) {
	files, err := packFiles(dir)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	for _, rel := range files {
		f, err := os.Open(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil {
			return "", err
		}
		fh := sha256.New()
		_, err = io.Copy(fh, f)
		f.Close()
		if err != nil {
			return "", err
		}
		fmt.Fprintf(h, "%s\x00%x\n", rel, fh.Sum(nil))
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func isDir(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}

// fetchAll makes every entry's pack directory under packs match its pin:
// a current pack is left alone, any other is downloaded (or taken from the
// folder from, where <id>.zip waits), checked by size and SHA-256, unpacked
// and put in place of the old one. Only a directory the tool unpacked and
// nobody changed since is replaced; any other is kept or refused unless
// force (it may be a local build).
func (f *fetcher) fetchAll(ctx context.Context, packs, from string, entries []entry, force bool) error {
	if err := os.MkdirAll(packs, 0o755); err != nil {
		return err
	}
	for _, e := range entries {
		if err := f.fetchOne(ctx, packs, from, e, force); err != nil {
			return fmt.Errorf("%s: %w", e.ID, err)
		}
	}
	return nil
}

func (f *fetcher) fetchOne(ctx context.Context, packs, from string, e entry, force bool) error {
	dir := filepath.Join(packs, e.ID)
	st := readState(packs, e.ID)
	exists := false
	if _, err := os.Lstat(dir); err == nil {
		exists = true
	}
	var digest string
	if exists {
		var err error
		if digest, err = contentDigest(dir); err != nil {
			if !force {
				return fmt.Errorf("%s cannot be checked (%v): fix it, move it away, or pass --force to replace it", dir, err)
			}
			digest = ""
		}
		if digest != "" && digest == st.Digest && st.Archive == e.SHA256 {
			fmt.Fprintf(f.Log, "%-22s up to date (%s)\n", e.ID, e.Version)
			return nil
		}
		// A pack the list still pins, changed here since: someone's work.
		if !force && st.Archive == e.SHA256 && (st.Origin == originFetched || st.Origin == originPacked) {
			fmt.Fprintf(f.Log, "%-22s changed locally since it was %s, kept (--force replaces it)\n", e.ID, st.Origin)
			return nil
		}
	}
	// The work folder sits beside the pack root, outside it, so a seed of the
	// root never sees a half written pack. The final rename needs it on the
	// same file system: the parent of the pack root must be writable and not
	// on another mount (give --packs a folder inside a mounted volume, not the
	// mount point itself).
	work, err := os.MkdirTemp(filepath.Dir(filepath.Clean(packs)), ".datapacks-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	if exists && digest != "" {
		// The cheap check first: a directory whose zip is the pinned one is
		// kept without a download. (Another Go may compress differently; the
		// file comparison below then decides.)
		if _, sum, err := buildZip(dir, e.ID, filepath.Join(work, "current.zip")); err == nil && sum == e.SHA256 {
			fmt.Fprintf(f.Log, "%-22s up to date (%s)\n", e.ID, e.Version)
			return writeState(packs, e.ID, state{Origin: originFetched, Archive: e.SHA256, Digest: digest})
		}
	}

	archive := filepath.Join(work, e.ID+".zip")
	if from != "" {
		src := filepath.Join(from, e.ID+".zip")
		if err := copyChecked(src, archive, e); err != nil {
			return err
		}
	} else if err := f.download(ctx, e, archive); err != nil {
		return err
	}
	stage := filepath.Join(work, e.ID)
	if err := extractZip(archive, e.ID, stage); err != nil {
		return err
	}
	m, err := checkPackDir(stage, e.ID)
	if err != nil {
		return err
	}
	if m.Version != e.Version {
		return fmt.Errorf("the archive's manifest says version %q, the pin %q", m.Version, e.Version)
	}
	pinned, err := contentDigest(stage)
	if err != nil {
		return err
	}
	if exists {
		// A directory that holds exactly the pinned files (a checkout from
		// before #421, or a pack built here) is kept and recorded.
		if digest == pinned {
			fmt.Fprintf(f.Log, "%-22s up to date (%s)\n", e.ID, e.Version)
			return writeState(packs, e.ID, state{Origin: originFetched, Archive: e.SHA256, Digest: pinned})
		}
		// Only a pack this tool unpacked, unchanged since, is replaced.
		if !force {
			switch {
			case st.Origin == "":
				return fmt.Errorf("%s exists but was not fetched by this tool (a local build?): move it away, or pass --force to replace it", dir)
			case st.Origin == originPacked:
				return fmt.Errorf("%s is a local build pinned with pack that the list no longer names: move it away, or pass --force to replace it", dir)
			case digest != st.Digest:
				return fmt.Errorf("%s changed since it was fetched (a local rebuild?): pin it with `go run ./tools/datapacks pack`, move it away, or pass --force to replace it", dir)
			}
		}
		old := filepath.Join(work, "old")
		if err := os.Rename(dir, old); err != nil {
			return err
		}
		if err := os.Rename(stage, dir); err != nil {
			if rerr := os.Rename(old, dir); rerr != nil {
				return fmt.Errorf("%w; the old pack is left in %s: %v", err, old, rerr)
			}
			return err
		}
	} else if err := os.Rename(stage, dir); err != nil {
		return err
	}
	if err := writeState(packs, e.ID, state{Origin: originFetched, Archive: e.SHA256, Digest: pinned}); err != nil {
		return err
	}
	fmt.Fprintf(f.Log, "%-22s %s, %s\n", e.ID, e.Version, sizeText(e.Bytes))
	return nil
}

// copyChecked copies the archive src (a manual download) to dst, checking
// its size and SHA-256 against e.
func copyChecked(src, dst string, e entry) error {
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("no archive to take: %w (download %s into that folder)", err, e.URL)
	}
	defer in.Close()
	return writeChecked(in, dst, e)
}

// writeChecked writes r to dst, failing unless it is exactly e.Bytes long
// with e.SHA256; on failure dst is removed.
func writeChecked(r io.Reader, dst string, e entry) error {
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(out, h), io.LimitReader(r, e.Bytes+1))
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil && n < e.Bytes {
		err = fmt.Errorf("%w: %d bytes, the pin says %d", errShort, n, e.Bytes)
	}
	if err == nil && n > e.Bytes {
		err = fmt.Errorf("%w: longer than %d bytes; refusing it", errMismatch, e.Bytes)
	}
	if err == nil {
		if got := hex.EncodeToString(h.Sum(nil)); got != e.SHA256 {
			err = fmt.Errorf("%w: SHA-256 %s, the pin says %s; refusing it", errMismatch, got, e.SHA256)
		}
	}
	if err != nil {
		os.Remove(dst)
	}
	return err
}

// download fetches e.URL into dst, checked (writeChecked), trying again after
// a network error or a server error.
func (f *fetcher) download(ctx context.Context, e entry, dst string) error {
	tries, pause := f.Tries, f.Pause
	if tries <= 0 {
		tries = 3
	}
	if pause <= 0 {
		pause = 3 * time.Second
	}
	var err error
	for i := 0; i < tries; i++ {
		if i > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(pause):
			}
		}
		var retry bool
		retry, err = f.downloadOnce(ctx, e, dst)
		if err == nil || !retry {
			return err
		}
		fmt.Fprintf(f.Log, "%-22s attempt %d failed: %v\n", e.ID, i+1, err)
	}
	return err
}

func (f *fetcher) downloadOnce(ctx context.Context, e entry, dst string) (retry bool, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, e.URL, nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("User-Agent", userAgent)
	client := f.Client
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Minute}
	}
	resp, err := client.Do(req)
	if err != nil {
		return true, fmt.Errorf("download %s: %w", e.URL, err)
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return false, fmt.Errorf("download %s: %w", e.URL, errNotFound)
	case resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests:
		return true, fmt.Errorf("download %s: %s", e.URL, resp.Status)
	case resp.StatusCode != http.StatusOK:
		return false, fmt.Errorf("download %s: %s", e.URL, resp.Status)
	}
	if err := writeChecked(resp.Body, dst, e); err != nil {
		// A cut transfer is worth another try; a wrong archive is not.
		return !errors.Is(err, errMismatch), err
	}
	return false, nil
}

func sizeText(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.0f KB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%d bytes", n)
}
