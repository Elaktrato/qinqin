package fetchpack

import (
	"archive/tar"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// extractEntries writes entries as a tarball and extracts it against the
// archive pinning the dictionary's members.
func extractEntries(t *testing.T, entries []entry) (string, error) {
	t.Helper()
	body := tarball(t, entries)
	src := filepath.Join(t.TempDir(), "a.tar.gz")
	if err := os.WriteFile(src, body, 0o644); err != nil {
		t.Fatal(err)
	}
	dest := t.TempDir()
	return dest, extract(src, dictArchive(body), dest, nil)
}

func TestExtractWritesThePinnedMembers(t *testing.T) {
	dest, err := extractEntries(t, dictEntries())
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	b, err := os.ReadFile(filepath.Join(dest, "naist-jdic", "matrix.mtx"))
	if err != nil || string(b) != "dictionary part matrix.mtx" {
		t.Errorf("matrix.mtx = %q, %v", b, err)
	}
	entries, _ := os.ReadDir(filepath.Join(dest, "naist-jdic"))
	if len(entries) != 9 {
		t.Errorf("%d files extracted, want 9", len(entries))
	}
}

func TestExtractRefuses(t *testing.T) {
	with := func(extra ...entry) []entry { return append(dictEntries(), extra...) }
	without := func(name string) []entry {
		var out []entry
		for _, e := range dictEntries() {
			if e.name != name {
				out = append(out, e)
			}
		}
		return out
	}
	replaced := func(name, body string) []entry {
		out := dictEntries()
		for i := range out {
			if out[i].name == name {
				out[i].body = body
			}
		}
		return out
	}
	cases := []struct {
		name    string
		entries []entry
		want    string
	}{
		{"a .. member", with(entry{name: "../x", typ: tar.TypeReg, body: "x"}), "not a plain relative name"},
		{"a .. inside", with(entry{name: "naist-jdic/../../x", typ: tar.TypeReg, body: "x"}), "not a plain relative name"},
		{"an absolute member", with(entry{name: "/etc/x", typ: tar.TypeReg, body: "x"}), "not a relative name"},
		{"a symlink", with(entry{name: "naist-jdic/link", typ: tar.TypeSymlink, linkname: "/etc/passwd"}), "not a regular file"},
		{"a symlink with a pinned name", append([]entry{{name: "naist-jdic/unk.bin", typ: tar.TypeSymlink, linkname: "/etc/passwd"}}, without("naist-jdic/unk.bin")...), "not a regular file"},
		{"a hard link", with(entry{name: "naist-jdic/hard", typ: tar.TypeLink, linkname: "naist-jdic/unk.bin"}), "not a regular file"},
		{"a fifo", with(entry{name: "naist-jdic/fifo", typ: tar.TypeFifo}), "not a regular file"},
		{"an extra member", with(entry{name: "naist-jdic/extra.bin", typ: tar.TypeReg, body: "x"}), "not pinned"},
		{"a member twice", with(entry{name: "naist-jdic/unk.bin", typ: tar.TypeReg, body: "dictionary part unk.bin"}), "twice"},
		{"a missing member", without("naist-jdic/dict.words"), "missing"},
		{"a member of another size", replaced("naist-jdic/unk.bin", "dictionary part unk.bin, longer"), "bytes, want"},
		{"a member with another hash", replaced("naist-jdic/unk.bin", "dictionary part unk.biN"), "SHA-256"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// The archive pins the members of dictEntries; its own hash is
			// the one of the bad tarball, so only the member checks stand.
			body := tarball(t, c.entries)
			a := dictArchive(tarball(t, dictEntries()))
			src := filepath.Join(t.TempDir(), "a.tar.gz")
			if err := os.WriteFile(src, body, 0o644); err != nil {
				t.Fatal(err)
			}
			dest := t.TempDir()
			err := extract(src, a, dest, nil)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("extract = %v, want %q", err, c.want)
			}
			if _, err := os.Lstat(filepath.Join(filepath.Dir(dest), "x")); err == nil {
				t.Error("a file was written outside the destination")
			}
		})
	}
}

func TestExtractRefusesTooManyEntries(t *testing.T) {
	entries := dictEntries()
	for i := 0; i < maxEntries; i++ {
		entries = append(entries, entry{name: "naist-jdic/", typ: tar.TypeDir})
	}
	if _, err := extractEntries(t, entries); err == nil || !strings.Contains(err.Error(), "entries") {
		t.Fatalf("extract = %v", err)
	}
}

func TestExtractRefusesAnythingButGzip(t *testing.T) {
	src := filepath.Join(t.TempDir(), "a.tar.gz")
	os.WriteFile(src, []byte("not gzip"), 0o644)
	if err := extract(src, dictArchive(nil), t.TempDir(), nil); err == nil {
		t.Fatal("extract accepted a file that is not gzip")
	}
}

// The archive of an install with a bad member fails the install and leaves
// nothing behind, although the archive matches its own pinned hash.
func TestInstallRefusesABadArchive(t *testing.T) {
	u, f := newUpstream(t)
	r := jaRecipe(t, u)
	bad := tarball(t, append(dictEntries(), entry{name: "../x", typ: tar.TypeReg, body: "x"}))
	u.serve(dictTo, bad)
	r.Archives[0].Bytes, r.Archives[0].SHA256 = int64(len(bad)), sum(bad)
	fails(t, f, r, ErrFailed)
}
