package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/internal/fetchpack"
	"qinqin/internal/pack"
)

// fakePackFetcher writes a tiny pack of the recipe (its ids, names and
// roles, with small bodies) as the real fetcher would after every check
// passed; with err it writes nothing and returns it. It never touches the
// network: the real downloader is fetchpack's, tested there with httptest.
type fakePackFetcher struct {
	err    error
	states []string
	gotOut string
}

func (f *fakePackFetcher) Fetch(_ context.Context, r fetchpack.Recipe, out string, progress func(fetchpack.Progress)) error {
	f.gotOut = out
	progress(fetchpack.Progress{State: fetchpack.StateFetching, Total: r.Bytes()})
	f.states = append(f.states, fetchpack.StateFetching)
	if f.err != nil {
		return f.err
	}
	if _, err := os.Lstat(out); err == nil {
		return errors.New("exists already")
	}
	if err := writeTinySpeechPack(out, r); err != nil {
		return err
	}
	progress(fetchpack.Progress{State: fetchpack.StateDone, Done: r.Bytes(), Total: r.Bytes()})
	f.states = append(f.states, fetchpack.StateDone)
	return nil
}

// writeTinySpeechPack writes the files of r with small bodies and the
// manifest that pins them.
func writeTinySpeechPack(dir string, r fetchpack.Recipe) error {
	m := pack.Manifest{ID: r.ID, Name: r.Name, Version: r.Version, Type: r.Type, Language: r.Language,
		License: r.License, Attribution: r.Attribution, Format: pack.FormatKokoroONNX}
	add := func(name, role, voice string) error {
		body := []byte("tiny " + name)
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, body, 0o644); err != nil {
			return err
		}
		sum := sha256.Sum256(body)
		m.Files = append(m.Files, pack.File{Name: name, Role: role, Voice: voice, Bytes: int64(len(body)), SHA256: hex.EncodeToString(sum[:])})
		return nil
	}
	for _, f := range r.Files {
		if err := add(f.Name, f.Role, f.Voice); err != nil {
			return err
		}
	}
	for _, a := range r.Archives {
		for _, mb := range a.Members {
			if err := add(mb.Name, mb.Role, ""); err != nil {
				return err
			}
		}
	}
	if err := add("LICENSE", pack.RoleLicence, ""); err != nil {
		return err
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "manifest.json"), raw, 0o644)
}

// The folder `qinqin packs fetch` writes is a pack `qinqin seed` installs:
// the server without internet gets the same speech pack as one that
// fetched it itself.
func TestPacksFetchFolderIsImportedBySeed(t *testing.T) {
	sqlDB, dataDir := openTestDB(t)
	root := filepath.Join(t.TempDir(), "data-speech")
	out := filepath.Join(root, "kokoro-zh")
	f := &fakePackFetcher{}
	var stdout, stderr bytes.Buffer
	err := packsCmdWith(context.Background(), []string{"fetch", "kokoro-zh", "--out", out, "--print-hashes"}, &stdout, &stderr, f, fetchpack.Find)
	if err != nil {
		t.Fatalf("packs fetch: %v\n%s", err, stderr.String())
	}
	if f.gotOut != out {
		t.Errorf("fetched into %q, want %q", f.gotOut, out)
	}
	body := []byte("tiny zf_001.bin")
	sum := sha256.Sum256(body)
	if want := hex.EncodeToString(sum[:]) + "  15  zf_001.bin\n"; !strings.Contains(stdout.String(), want) {
		t.Errorf("--print-hashes printed\n%s\nwant a line %q", stdout.String(), want)
	}
	if !strings.Contains(stdout.String(), "qinqin seed --packs "+root) {
		t.Errorf("no seed hint in\n%s", stdout.String())
	}
	if !strings.Contains(stderr.String(), "fetching\n") {
		t.Errorf("progress not printed:\n%s", stderr.String())
	}

	var log bytes.Buffer
	if err := seed(context.Background(), sqlDB, dataDir, []string{root}, &log); err != nil {
		t.Fatalf("seed: %v\n%s", err, log.String())
	}
	r, _ := fetchpack.Find("kokoro-zh")
	var version, state string
	if err := sqlDB.QueryRow(`SELECT version, state FROM speech_packs WHERE pack_id = 'kokoro-zh' AND deleted_at IS NULL`).Scan(&version, &state); err != nil {
		t.Fatalf("speech pack not installed: %v\n%s", err, log.String())
	}
	if version != r.Version || state != "ready" {
		t.Errorf("installed %s %s, want %s ready", version, state, r.Version)
	}
	if _, err := os.Stat(filepath.Join(dataDir, "packs", "speech", "kokoro-zh", r.Version, "zf_001.bin")); err != nil {
		t.Errorf("pack files not in the speech store: %v", err)
	}
}

// Without --out the pack goes to plugins/data-speech/<id>, relative to the
// working directory.
func TestPacksFetchDefaultOut(t *testing.T) {
	t.Chdir(t.TempDir())
	f := &fakePackFetcher{}
	var stdout, stderr bytes.Buffer
	if err := packsCmdWith(context.Background(), []string{"fetch", "kokoro-ja"}, &stdout, &stderr, f, fetchpack.Find); err != nil {
		t.Fatalf("packs fetch: %v", err)
	}
	if want := filepath.Join("plugins", "data-speech", "kokoro-ja"); f.gotOut != want {
		t.Errorf("default out %q, want %q", f.gotOut, want)
	}
	if _, err := os.Stat(filepath.Join(f.gotOut, "naist-jdic", "dict.words")); err != nil {
		t.Errorf("the ja pack's dictionary: %v", err)
	}
}

// A failed check writes nothing and says so; usage errors name the ids.
func TestPacksFetchRefusals(t *testing.T) {
	dir := t.TempDir()
	failing := &fakePackFetcher{err: fetchpack.ErrFailed}
	var stdout, stderr bytes.Buffer
	err := packsCmdWith(context.Background(), []string{"fetch", "--out", filepath.Join(dir, "x"), "kokoro-zh"}, &stdout, &stderr, failing, fetchpack.Find)
	if !errors.Is(err, fetchpack.ErrFailed) || !strings.Contains(err.Error(), "nothing was written") {
		t.Errorf("a failed fetch: %v", err)
	}
	if failing.gotOut != filepath.Join(dir, "x") {
		t.Errorf("--out before the id: fetched into %q", failing.gotOut)
	}
	if _, err := os.Stat(filepath.Join(dir, "x")); !os.IsNotExist(err) {
		t.Errorf("a failed fetch left %s: %v", filepath.Join(dir, "x"), err)
	}
	if stdout.Len() != 0 {
		t.Errorf("a failed fetch printed %q", stdout.String())
	}
	unpinned := &fakePackFetcher{err: errors.Join(fetchpack.ErrRecipe, fetchpack.ErrUnpinned)}
	if err := packsCmdWith(context.Background(), []string{"fetch", "kokoro-zh", "--out", filepath.Join(dir, "y")}, &stdout, &stderr, unpinned, fetchpack.Find); err == nil || !strings.Contains(err.Error(), "not fully pinned") {
		t.Errorf("an unpinned recipe: %v", err)
	}
	for _, args := range [][]string{
		nil,
		{"list"},
		{"fetch"},
		{"fetch", "kokoro-es"},
		{"fetch", "kokoro-zh", "kokoro-ja"},
	} {
		f := &fakePackFetcher{}
		err := packsCmdWith(context.Background(), args, &stdout, &stderr, f, fetchpack.Find)
		if !errors.Is(err, errUsage) {
			t.Errorf("packs %q: %v, want a usage error", args, err)
		}
		if f.gotOut != "" {
			t.Errorf("packs %q fetched", args)
		}
	}
}
