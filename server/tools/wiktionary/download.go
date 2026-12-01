package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// httpClient fetches the extracts; tests replace it.
var httpClient = http.DefaultClient

// download fetches the extract into dir as <file>.part and returns that
// path, its SHA-256 and the server's Last-Modified time (zero if none).
// The caller renames or removes the part file.
func download(ctx context.Context, e Extract, dir string, log io.Writer) (part, sum string, modified time.Time, err error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", "", time.Time{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, e.URL, nil)
	if err != nil {
		return "", "", time.Time{}, err
	}
	fmt.Fprintf(log, "downloading %s\n", e.URL)
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", "", time.Time{}, fmt.Errorf("download %s: %w", e.Name, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", time.Time{}, fmt.Errorf("download %s: %s", e.URL, resp.Status)
	}
	part = filepath.Join(dir, e.file()+".part")
	f, err := os.Create(part)
	if err != nil {
		return "", "", time.Time{}, err
	}
	h := sha256.New()
	_, err = io.Copy(io.MultiWriter(f, h), resp.Body)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(part)
		return "", "", time.Time{}, fmt.Errorf("download %s: %w", e.Name, err)
	}
	if lm := resp.Header.Get("Last-Modified"); lm != "" {
		modified, _ = http.ParseTime(lm)
	}
	return part, hex.EncodeToString(h.Sum(nil)), modified, nil
}

// pinCmd downloads the named extracts afresh (every extract when names is
// empty), records each hash and extract date and the licence check, and
// keeps the files in dir. A changed hash needs repin; then nothing is
// written or replaced.
func pinCmd(ctx context.Context, pinFile, dir, licenceChecked, extractDate string, names []string, repin bool, log io.Writer) error {
	p, err := loadPin(pinFile)
	if err != nil {
		return err
	}
	if err := statementProblem(p.Licence.Statement); err != nil {
		return fmt.Errorf("pin: %w", err)
	}
	if len(names) == 0 {
		names = p.names()
	}
	parts := map[string]string{}
	defer func() {
		for _, part := range parts {
			os.Remove(part)
		}
	}()
	for _, name := range names {
		e, ok := p.extract(name)
		if !ok {
			return fmt.Errorf("pin: pin.json lists no extract %q (it lists %v)", name, p.names())
		}
		part, sum, modified, err := download(ctx, e, dir, log)
		if err != nil {
			return err
		}
		parts[name] = part
		date := extractDate
		if date == "" && !modified.IsZero() {
			date = modified.UTC().Format("2006-01-02")
		}
		if date == "" {
			return fmt.Errorf("pin: the server sent no Last-Modified date for %s; pass --extract-date YYYY-MM-DD (the extraction date kaikki.org's page states)", name)
		}
		if err := p.record(name, sum, date, licenceChecked, repin); err != nil {
			return err
		}
	}
	for _, name := range names {
		e, _ := p.extract(name)
		if err := os.Rename(parts[name], filepath.Join(dir, e.file())); err != nil {
			return err
		}
		delete(parts, name)
	}
	if err := p.save(pinFile); err != nil {
		return err
	}
	fmt.Fprintf(log, "pinned %v in %s; commit it, then run `go run ./tools/wiktionary origins` (or dictionary)\n", names, pinFile)
	return nil
}

// fetchMissing downloads the pinned extract when it is not in dir yet,
// keeping it only when its hash is the pinned one, then verifies it.
func fetchMissing(ctx context.Context, e Extract, dir string, log io.Writer) error {
	if _, err := os.Stat(filepath.Join(dir, e.file())); err != nil {
		part, sum, _, err := download(ctx, e, dir, log)
		if err != nil {
			return err
		}
		if sum != e.SHA256 {
			os.Remove(part)
			return fmt.Errorf("download %s: SHA-256 %s, pinned %s; kaikki.org has published a newer extract: re-pin it (pin --repin) or restore the pinned file into %s", e.Name, sum, e.SHA256, dir)
		}
		if err := os.Rename(part, filepath.Join(dir, e.file())); err != nil {
			return err
		}
	}
	return e.verify(dir)
}
