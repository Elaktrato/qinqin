// Package speechpack installs and removes speech packs (the pack type
// speech, docs/contracts/speech/): the Kokoro model, voices, tokenizer and,
// for Japanese, the naist-jdic dictionary, or a Piper voice's model and
// config, that the server's speech engine loads. Unlike the other pack types its data stays in files: Import checks
// every file of the manifest against its size and SHA-256 and keeps a copy
// under <store>/<pack id>/<version>/ (<store> is <data>/packs/speech), and
// the registry row speech_packs records the file list.
package speechpack

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"

	"qinqin/internal/dbx"
	"qinqin/internal/pack"
)

// ErrNotFound reports an uninstall of a speech pack that is not installed.
var ErrNotFound = pack.NotFound("speech pack not installed")

// Result counts what an import keeps: the pack's files and their bytes.
type Result struct {
	Files int
	Bytes int64
}

// The states of an installed pack (speech_packs.state).
const (
	StateReady        = "ready"
	StateFilesMissing = "files-missing"
)

// dirName is a pack id or version that may name a directory.
var dirName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

// Dir is the directory of a pack's files: <store>/<pack id>/<version>. An id
// or version that is not a plain directory name is ErrInvalidPack.
func Dir(store, packID, version string) (string, error) {
	if !dirName.MatchString(packID) || !dirName.MatchString(version) {
		return "", fmt.Errorf("%w: the speech pack id %q or version %q is not a plain directory name", pack.ErrInvalidPack, packID, version)
	}
	return filepath.Join(store, packID, version), nil
}

// Import installs the speech pack pk. Every file of its manifest must be a
// regular file of the stated size and SHA-256 (ErrInvalidPack otherwise).
// The files are copied into the pack's directory under store, unless an
// identical copy is there already or pk is that directory, so an unchanged
// pack copies nothing and writes no row. After the row is committed, the
// directories of the pack's other versions are removed.
func Import(ctx context.Context, sqlDB *sql.DB, pk pack.Pack, store string) (Result, error) {
	m := pk.Manifest
	if err := m.Validate(); err != nil {
		return Result{}, fmt.Errorf("%w: %v", pack.ErrInvalidPack, err)
	}
	if m.Type != pack.TypeSpeech || (m.Format != pack.FormatKokoroONNX && m.Format != pack.FormatPiperONNX) {
		return Result{}, fmt.Errorf("%w: %q is not a %s or %s speech pack", pack.ErrInvalidPack, m.ID, pack.FormatKokoroONNX, pack.FormatPiperONNX)
	}
	dest, err := Dir(store, m.ID, m.Version)
	if err != nil {
		return Result{}, err
	}
	res := Result{Files: len(m.Files)}
	for _, f := range m.Files {
		res.Bytes += f.Bytes
	}
	if sameDir(pk.Dir, dest) {
		if err := verifyAll(dest, m.Files); err != nil {
			return Result{}, fmt.Errorf("%w: %s: %v", pack.ErrInvalidPack, m.ID, err)
		}
	} else if verifyAll(dest, m.Files) != nil || !sameManifest(dest, m) {
		if err := place(pk.Dir, dest, m); err != nil {
			return Result{}, err
		}
	}

	files, err := json.Marshal(m.Files)
	if err != nil {
		return Result{}, fmt.Errorf("import speech %s: %w", m.ID, err)
	}
	licences, err := json.Marshal(m.LicenceFiles())
	if err != nil {
		return Result{}, fmt.Errorf("import speech %s: %w", m.ID, err)
	}
	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return Result{}, fmt.Errorf("import speech %s: %w", m.ID, err)
	}
	defer tx.Rollback()
	stamp := pack.Now()
	if _, _, err := pack.UpsertRegistry(ctx, tx, pack.Registry{Table: "speech_packs", PackID: m.ID, Stamp: stamp,
		Columns: pack.ManifestColumns(m,
			pack.Column{Name: "language", Value: m.Language},
			pack.Column{Name: "files", Value: string(files)},
			pack.Column{Name: "license_files", Value: string(licences)},
			pack.Column{Name: "state", Value: StateReady},
			pack.Column{Name: "created_at", Value: stamp, InsertOnly: true})}); err != nil {
		return Result{}, fmt.Errorf("import speech %s: %w", m.ID, err)
	}
	if err := tx.Commit(); err != nil {
		return Result{}, fmt.Errorf("import speech %s: %w", m.ID, err)
	}
	// After the commit: a failure here only leaves an old version's files.
	if err := removeOthers(filepath.Dir(dest), filepath.Base(dest)); err != nil {
		return res, fmt.Errorf("import speech %s: %w", m.ID, err)
	}
	return res, nil
}

// Uninstall soft-deletes the live speech pack packID (a later import revives
// it) and then removes its files under store. A pack that is not installed
// is ErrNotFound.
func Uninstall(ctx context.Context, sqlDB *sql.DB, packID, store string) error {
	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return fmt.Errorf("uninstall speech %s: %w", packID, err)
	}
	defer tx.Rollback()
	stamp := pack.Now()
	r, err := tx.ExecContext(ctx, `UPDATE speech_packs SET deleted_at = ?, updated_at = ? WHERE pack_id = ? AND deleted_at IS NULL`, stamp, stamp, packID)
	if err != nil {
		return fmt.Errorf("uninstall speech %s: %w", packID, err)
	}
	if n, _ := r.RowsAffected(); n == 0 {
		return fmt.Errorf("%w: %s", ErrNotFound, packID)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("uninstall speech %s: %w", packID, err)
	}
	if !dirName.MatchString(packID) {
		return nil // never a directory of ours: Import refuses such an id
	}
	if err := os.RemoveAll(filepath.Join(store, packID)); err != nil {
		return fmt.Errorf("uninstall speech %s: remove its files: %w", packID, err)
	}
	return nil
}

// sameDir reports whether a and b are the same existing directory.
func sameDir(a, b string) bool {
	ia, err := os.Stat(a)
	if err != nil {
		return false
	}
	ib, err := os.Stat(b)
	if err != nil {
		return false
	}
	return os.SameFile(ia, ib)
}

// sameManifest reports whether dir's manifest.json is m's.
func sameManifest(dir string, m pack.Manifest) bool {
	want, err := manifestBytes(m)
	if err != nil {
		return false
	}
	got, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	return err == nil && string(got) == string(want)
}

func manifestBytes(m pack.Manifest) ([]byte, error) {
	b, err := json.MarshalIndent(m, "", " ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// verifyAll checks every file of files in dir.
func verifyAll(dir string, files []pack.File) error {
	for _, f := range files {
		if err := copyVerified(filepath.Join(dir, filepath.FromSlash(f.Name)), "", f); err != nil {
			return err
		}
	}
	return nil
}

// place copies the pack's files from src into a stage beside dest, each
// checked while it is copied, writes the manifest there and then puts the
// stage in dest's place. An installed copy is moved aside first and removed
// once the new one is in place; on any failure the stage goes and dest is
// as it was.
func place(src, dest string, m pack.Manifest) (err error) {
	parent := filepath.Dir(dest)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return fmt.Errorf("import speech %s: %w", m.ID, err)
	}
	stage, err := os.MkdirTemp(parent, ".stage-")
	if err != nil {
		return fmt.Errorf("import speech %s: %w", m.ID, err)
	}
	defer func() {
		if err != nil {
			os.RemoveAll(stage)
		}
	}()
	for _, f := range m.Files {
		to := filepath.Join(stage, filepath.FromSlash(f.Name))
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return fmt.Errorf("import speech %s: %w", m.ID, err)
		}
		if err := copyVerified(filepath.Join(src, filepath.FromSlash(f.Name)), to, f); err != nil {
			return err
		}
	}
	b, err := manifestBytes(m)
	if err != nil {
		return fmt.Errorf("import speech %s: %w", m.ID, err)
	}
	if err := os.WriteFile(filepath.Join(stage, "manifest.json"), b, 0o644); err != nil {
		return fmt.Errorf("import speech %s: %w", m.ID, err)
	}
	aside := ""
	if _, err := os.Lstat(dest); err == nil {
		aside = stage + "-old"
		if err := os.Rename(dest, aside); err != nil {
			return fmt.Errorf("import speech %s: move the installed files aside: %w", m.ID, err)
		}
	}
	if err := os.Rename(stage, dest); err != nil {
		if aside != "" {
			if rerr := os.Rename(aside, dest); rerr != nil {
				log.Printf("speechpack: put back %s after a failed replace: %v", dest, rerr)
			}
		}
		return fmt.Errorf("import speech %s: %w", m.ID, err)
	}
	if aside != "" {
		os.RemoveAll(aside)
	}
	return nil
}

// invalidFile is a pack file that is missing or not what the manifest says.
func invalidFile(f pack.File, format string, args ...any) error {
	return fmt.Errorf("%w: %s: %s", pack.ErrInvalidPack, f.Name, fmt.Sprintf(format, args...))
}

// copyVerified reads the regular file from (never through a link) and checks
// its size and SHA-256 against f, writing it to to unless to is "". A file
// that is missing, not regular or different is ErrInvalidPack; a failing
// write is a plain error. A written file that fails the check is removed.
func copyVerified(from, to string, f pack.File) (err error) {
	info, err := os.Lstat(from)
	if err != nil {
		return invalidFile(f, "missing: %v", err)
	}
	if !info.Mode().IsRegular() {
		return invalidFile(f, "not a regular file")
	}
	if info.Size() != f.Bytes {
		return invalidFile(f, "%d bytes, the manifest says %d", info.Size(), f.Bytes)
	}
	in, err := os.Open(from)
	if err != nil {
		return invalidFile(f, "%v", err)
	}
	defer in.Close()
	h := sha256.New()
	w := io.Writer(h)
	if to != "" {
		out, err := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err != nil {
			return fmt.Errorf("speech pack file %s: %w", f.Name, err)
		}
		defer func() {
			if cerr := out.Close(); err == nil && cerr != nil {
				err = fmt.Errorf("speech pack file %s: %w", f.Name, cerr)
			}
			if err != nil {
				os.Remove(to)
			}
		}()
		w = io.MultiWriter(h, &writeFailure{w: out})
	}
	n, err := io.Copy(w, io.LimitReader(in, f.Bytes+1))
	var wf *writeFailure
	if errors.As(err, &wf) {
		return fmt.Errorf("speech pack file %s: %w", f.Name, wf.err)
	}
	if err != nil {
		return invalidFile(f, "read: %v", err)
	}
	if n != f.Bytes {
		return invalidFile(f, "%d bytes, the manifest says %d", n, f.Bytes)
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != f.SHA256 {
		return invalidFile(f, "SHA-256 %s, the manifest says %s", got, f.SHA256)
	}
	return nil
}

// writeFailure marks an error of the destination, so a full disk is never
// blamed on the pack.
type writeFailure struct {
	w   io.Writer
	err error
}

func (wf *writeFailure) Write(b []byte) (int, error) {
	n, err := wf.w.Write(b)
	if err != nil {
		wf.err = err
		return n, wf
	}
	return n, nil
}

func (wf *writeFailure) Error() string { return wf.err.Error() }

// removeOthers removes every entry of dir but keep: the pack's other
// versions and any stage an interrupted import left.
func removeOthers(dir, keep string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.Name() == keep {
			continue
		}
		if err := os.RemoveAll(filepath.Join(dir, e.Name())); err != nil {
			return err
		}
	}
	return nil
}
