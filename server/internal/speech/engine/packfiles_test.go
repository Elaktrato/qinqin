package engine

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func mode(t *testing.T, path string) os.FileMode {
	t.Helper()
	st, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	return st.Mode().Perm()
}

// For a sidecar of another user the pack's files become readable by others
// and the dictionary's folder searchable, without following a link; the
// pack's own folder stays the server's alone. For a sidecar of the
// server's own user nothing changes.
func TestOpenPackSharesOnlyThePacksFiles(t *testing.T) {
	pk := testPack(t, true)
	dict := filepath.Join(pk.Dir, "naist-jdic")
	if err := os.WriteFile(filepath.Join(dict, "sys.dic"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(outside, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dict, "link.dic")); err != nil {
		t.Fatal(err)
	}
	dirMode := mode(t, pk.Dir)
	full, err := pk.load(DefaultThreads)
	if err != nil {
		t.Fatal(err)
	}

	pf, err := openPack(full, false)
	if err != nil {
		t.Fatal(err)
	}
	pf.close()
	if got := mode(t, filepath.Join(pk.Dir, "model.onnx")); got != 0o600 {
		t.Fatalf("a sidecar of the server's user changed the model to %o", got)
	}

	pf, err = openPack(full, true)
	if err != nil {
		t.Fatal(err)
	}
	defer pf.close()
	if len(pf.files) != 4 || pf.paths[full.Model] != "/proc/self/fd/3" || pf.paths[full.Dict] != "/proc/self/fd/6" {
		t.Fatalf("paths %v", pf.paths)
	}
	for name, want := range map[string]os.FileMode{
		"model.onnx": 0o604, "f.bin": 0o604, "m.bin": 0o604,
		"naist-jdic": 0o701, "naist-jdic/sys.dic": 0o604,
	} {
		if got := mode(t, filepath.Join(pk.Dir, name)); got != want {
			t.Errorf("%s is %o, want %o", name, got, want)
		}
	}
	if got := mode(t, pk.Dir); got != dirMode {
		t.Errorf("the pack's folder changed from %o to %o", dirMode, got)
	}
	if got := mode(t, outside); got != 0o600 {
		t.Errorf("a link in the dictionary was followed: its target is %o", got)
	}
}

// A pack file with a second hard link, or one that is a link, is never
// widened: the start fails as a load of a missing file would.
func TestOpenPackRefusesLinks(t *testing.T) {
	pk := testPack(t, false)
	full, err := pk.load(DefaultThreads)
	if err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(t.TempDir(), "other")
	if err := os.Link(filepath.Join(pk.Dir, "f.bin"), other); err != nil {
		t.Fatal(err)
	}
	if _, err := openPack(full, true); !errors.Is(err, errNotShared) {
		t.Fatalf("a hard-linked voice: %v", err)
	}
	if got := mode(t, other); got != 0o600 {
		t.Fatalf("the other link became %o", got)
	}
	if err := os.Remove(filepath.Join(pk.Dir, "f.bin")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, filepath.Join(pk.Dir, "f.bin")); err != nil {
		t.Fatal(err)
	}
	if _, err := openPack(full, false); err == nil {
		t.Fatal("a voice that is a link was opened")
	}
}
