package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"qinqin/internal/seedchoice"
)

// writePack writes a small pack directory id under root with the given
// extra files (slash paths) and returns its path.
func writePack(t *testing.T, root, id, version string, extra map[string]string) string {
	t.Helper()
	dir := filepath.Join(root, id)
	files := map[string]string{
		"manifest.json":  `{"id": "` + id + `", "version": "` + version + `", "type": "dictionary"}`,
		"LICENSE":        "licence text\n",
		"ATTRIBUTION.md": "# Attribution\n",
	}
	for k, v := range extra {
		files[k] = v
	}
	for name, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func sha(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// zipOf builds the archive of dir in memory.
func zipOf(t *testing.T, dir, id string) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := writeZip(&buf, dir, id); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// rawZip writes a zip with the given members (name -> body), for archives
// the tool would never build.
func rawZip(t *testing.T, members []zip.FileHeader, bodies []string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for i := range members {
		w, err := zw.CreateHeader(&members[i])
		if err != nil {
			t.Fatal(err)
		}
		io.WriteString(w, bodies[i])
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestZipIsDeterministicAndCarriesTheLicence(t *testing.T) {
	root := t.TempDir()
	dir := writePack(t, root, "demo", "1", map[string]string{"data.json": strings.Repeat(`{"a": 1}`, 500), "sub/words.txt.gz": "gzbytes"})
	a := zipOf(t, dir, "demo")
	// Other modification times and modes give the same bytes.
	if err := os.Chtimes(filepath.Join(dir, "data.json"), zipTime.AddDate(30, 0, 0), zipTime.AddDate(30, 0, 0)); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(dir, "LICENSE"), 0o600); err != nil {
		t.Fatal(err)
	}
	if b := zipOf(t, dir, "demo"); !bytes.Equal(a, b) {
		t.Fatal("two builds of one pack differ")
	}
	zr, err := zip.NewReader(bytes.NewReader(a), int64(len(a)))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range zr.File {
		names = append(names, f.Name)
		if f.Name == "demo/sub/words.txt.gz" && f.Method != zip.Store {
			t.Errorf("%s: method %d, want stored", f.Name, f.Method)
		}
		if f.Name == "demo/data.json" && f.Method != zip.Deflate {
			t.Errorf("%s: method %d, want deflate", f.Name, f.Method)
		}
	}
	want := "demo/ATTRIBUTION.md demo/LICENSE demo/data.json demo/manifest.json demo/sub/words.txt.gz"
	if got := strings.Join(names, " "); got != want {
		t.Errorf("members = %s, want %s", got, want)
	}
}

func TestPackDirMustBeComplete(t *testing.T) {
	root := t.TempDir()
	dir := writePack(t, root, "demo", "1", nil)
	if _, err := checkPackDir(dir, "other"); err == nil {
		t.Error("a manifest id that is not the directory's name passed")
	}
	os.Remove(filepath.Join(dir, "ATTRIBUTION.md"))
	if _, err := checkPackDir(dir, "demo"); err == nil || !strings.Contains(err.Error(), "ATTRIBUTION.md") {
		t.Errorf("missing ATTRIBUTION.md: err = %v", err)
	}
	dir2 := writePack(t, root, "demo2", "1", map[string]string{".env": "x"})
	if err := writeZip(io.Discard, dir2, "demo2"); err == nil {
		t.Error("a hidden file was packed")
	}
	dir3 := writePack(t, root, "demo3", "1", nil)
	if err := os.Symlink("/etc/passwd", filepath.Join(dir3, "link")); err != nil {
		t.Fatal(err)
	}
	if err := writeZip(io.Discard, dir3, "demo3"); err == nil {
		t.Error("a symbolic link was packed")
	}
}

func TestMemberPathRefusesEscapes(t *testing.T) {
	for _, name := range []string{
		"other/x", "demo", "demo/", "demo/../x", "demo/a/../../x", "demo//x", "demo/./x", `demo/a\b`, "/demo/x", "demo/.hidden", "../demo/x",
	} {
		if _, err := memberPath(name, "demo"); err == nil {
			t.Errorf("memberPath(%q) passed", name)
		}
	}
	for _, name := range []string{"demo/x", "demo/a/b.json", "demo/a/"} {
		if _, err := memberPath(name, "demo"); err != nil {
			t.Errorf("memberPath(%q): %v", name, err)
		}
	}
}

func TestExtractRefusesLinksAndStrayMembers(t *testing.T) {
	dir := t.TempDir()
	link := zip.FileHeader{Name: "demo/link"}
	link.SetMode(os.ModeSymlink | 0o777)
	for name, z := range map[string][]byte{
		"link":  rawZip(t, []zip.FileHeader{{Name: "demo/manifest.json"}, link}, []string{"{}", "/etc/passwd"}),
		"stray": rawZip(t, []zip.FileHeader{{Name: "demo/manifest.json"}, {Name: "other/x"}}, []string{"{}", "x"}),
		"slip":  rawZip(t, []zip.FileHeader{{Name: "demo/../../x"}}, []string{"x"}),
	} {
		f := filepath.Join(dir, name+".zip")
		os.WriteFile(f, z, 0o644)
		if err := extractZip(f, "demo", filepath.Join(dir, name)); err == nil {
			t.Errorf("%s: extracted", name)
		}
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(dir), "x")); err == nil {
		t.Error("a member was written outside the destination")
	}
}

func TestLockRoundTripAndValidation(t *testing.T) {
	e := entry{ID: "cedict", Version: "2026-11-11", Bytes: 10, SHA256: strings.Repeat("a", 64), URL: "https://github.com/o/r/releases/download/data-2026-12-15/cedict.zip", Language: "zh", Gloss: "-"}
	b := entry{ID: "a-pack", Version: "v 1", Bytes: 1, SHA256: strings.Repeat("0", 64), URL: "https://example.org/a-pack.zip", Language: "ja,zh", Gloss: "de"}
	got, err := parseLock(formatLock([]entry{e, b}), "lock")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != b || got[1] != e {
		t.Errorf("round trip = %+v", got)
	}
	bad := []entry{
		{ID: "Cedict", Version: "1", Bytes: 1, SHA256: e.SHA256, URL: e.URL},
		{ID: "cedict", Version: "", Bytes: 1, SHA256: e.SHA256, URL: e.URL},
		{ID: "cedict", Version: "1", Bytes: 0, SHA256: e.SHA256, URL: e.URL},
		{ID: "cedict", Version: "1", Bytes: 1, SHA256: "ABC", URL: e.URL},
		{ID: "cedict", Version: "1", Bytes: 1, SHA256: e.SHA256, URL: "http://example.org/cedict.zip"},
		{ID: "cedict", Version: "1", Bytes: 1, SHA256: e.SHA256, URL: "https://example.org/jmdict.zip"},
		{ID: "cedict", Version: "1", Bytes: 1, SHA256: e.SHA256, URL: "https://u:p@example.org/cedict.zip"},
		{ID: "cedict", Version: "1", Bytes: 1, SHA256: e.SHA256, URL: e.URL, Language: "", Gloss: "-"},
		{ID: "cedict", Version: "1", Bytes: 1, SHA256: e.SHA256, URL: e.URL, Language: "ZH", Gloss: "-"},
		{ID: "cedict", Version: "1", Bytes: 1, SHA256: e.SHA256, URL: e.URL, Language: "zh,", Gloss: "-"},
		{ID: "cedict", Version: "1", Bytes: 1, SHA256: e.SHA256, URL: e.URL, Language: "zh", Gloss: ""},
	}
	for _, x := range bad {
		if err := x.validate(); err == nil {
			t.Errorf("validate(%+v) passed", x)
		}
	}
	if _, err := parseLock(formatLock([]entry{e, e}), "lock"); err == nil {
		t.Error("a pack listed twice passed")
	}
	if _, err := parseLock([]byte("cedict\t1\t2\n"), "lock"); err == nil {
		t.Error("a short line passed")
	}
	if _, err := selectEntries([]entry{e}, []string{"jmdict"}); err == nil {
		t.Error("an unknown id was selected")
	}
}

// release serves archives by name and counts the requests.
type release struct {
	files    map[string][]byte
	requests atomic.Int32
	fail     atomic.Int32 // answer 500 to this many requests first
}

func (r *release) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.requests.Add(1)
	if r.fail.Load() > 0 {
		r.fail.Add(-1)
		http.Error(w, "busy", http.StatusInternalServerError)
		return
	}
	b, ok := r.files[filepath.Base(req.URL.Path)]
	if !ok {
		http.NotFound(w, req)
		return
	}
	w.Write(b)
}

// published packs a pack, serves its zip over TLS and returns its pin.
func published(t *testing.T, id, version string) (*release, *httptest.Server, entry) {
	t.Helper()
	z := zipOf(t, writePack(t, t.TempDir(), id, version, map[string]string{"data.json": "[1,2,3]"}), id)
	rel := &release{files: map[string][]byte{id + ".zip": z}}
	srv := httptest.NewTLSServer(rel)
	t.Cleanup(srv.Close)
	return rel, srv, entry{ID: id, Version: version, Bytes: int64(len(z)), SHA256: sha(z), URL: srv.URL + "/data-2026-12-15/" + id + ".zip", Language: "-", Gloss: "-"}
}

func TestFetchDownloadsChecksAndKeepsCurrentPacks(t *testing.T) {
	rel, srv, e := published(t, "demo", "1")
	packs := filepath.Join(t.TempDir(), "data")
	var log bytes.Buffer
	f := &fetcher{Client: srv.Client(), Log: &log, Pause: 1}
	rel.fail.Store(1)
	if err := f.fetchAll(context.Background(), packs, "", []entry{e}, false); err != nil {
		t.Fatalf("fetch: %v\n%s", err, log.String())
	}
	if b, err := os.ReadFile(filepath.Join(packs, "demo", "data.json")); err != nil || string(b) != "[1,2,3]" {
		t.Fatalf("data.json = %q, %v", b, err)
	}
	if readState(packs, "demo").Archive != e.SHA256 {
		t.Error("no state written")
	}
	n := rel.requests.Load()
	if err := f.fetchAll(context.Background(), packs, "", []entry{e}, false); err != nil {
		t.Fatal(err)
	}
	if rel.requests.Load() != n {
		t.Error("a current pack was downloaded again")
	}
	// No work folder is left beside the root.
	left, _ := filepath.Glob(filepath.Join(filepath.Dir(packs), ".datapacks-*"))
	if len(left) > 0 {
		t.Errorf("left behind: %v", left)
	}
}

func TestFetchRefusesAWrongArchive(t *testing.T) {
	_, srv, e := published(t, "demo", "1")
	packs := filepath.Join(t.TempDir(), "data")
	f := &fetcher{Client: srv.Client(), Log: io.Discard, Pause: 1}
	wrong := e
	wrong.SHA256 = strings.Repeat("0", 64)
	if err := f.fetchAll(context.Background(), packs, "", []entry{wrong}, false); !errors.Is(err, errMismatch) {
		t.Errorf("wrong hash: err = %v", err)
	}
	short := e
	short.Bytes--
	if err := f.fetchAll(context.Background(), packs, "", []entry{short}, false); !errors.Is(err, errMismatch) {
		t.Errorf("longer than pinned: err = %v", err)
	}
	ver := e
	ver.Version = "2"
	if err := f.fetchAll(context.Background(), packs, "", []entry{ver}, false); err == nil || !strings.Contains(err.Error(), "version") {
		t.Errorf("other version: err = %v", err)
	}
	if err := f.fetchAll(context.Background(), packs, "", []entry{{ID: "nope", Version: "1", Bytes: 1, SHA256: e.SHA256, URL: srv.URL + "/nope.zip"}}, false); !errors.Is(err, errNotFound) {
		t.Errorf("404: err = %v", err)
	}
	if _, err := os.Stat(filepath.Join(packs, "demo")); err == nil {
		t.Error("a refused archive was unpacked")
	}
}

func TestFetchLeavesALocalBuildAlone(t *testing.T) {
	_, srv, e := published(t, "demo", "1")
	packs := t.TempDir()
	writePack(t, packs, "demo", "local", nil)
	f := &fetcher{Client: srv.Client(), Log: io.Discard}
	if err := f.fetchAll(context.Background(), packs, "", []entry{e}, false); err == nil || !strings.Contains(err.Error(), "--force") {
		t.Fatalf("err = %v, want a refusal naming --force", err)
	}
	if m, _ := readManifest(filepath.Join(packs, "demo")); m.Version != "local" {
		t.Fatal("the local build was replaced")
	}
	if err := f.fetchAll(context.Background(), packs, "", []entry{e}, true); err != nil {
		t.Fatal(err)
	}
	if m, _ := readManifest(filepath.Join(packs, "demo")); m.Version != "1" {
		t.Errorf("version = %q after --force", m.Version)
	}
}

func TestFetchAdoptsADirectoryThatIsThePinnedPack(t *testing.T) {
	rel, srv, e := published(t, "demo", "1")
	packs := t.TempDir()
	writePack(t, packs, "demo", "1", map[string]string{"data.json": "[1,2,3]"})
	f := &fetcher{Client: srv.Client(), Log: io.Discard}
	if err := f.fetchAll(context.Background(), packs, "", []entry{e}, false); err != nil {
		t.Fatal(err)
	}
	if rel.requests.Load() != 0 {
		t.Errorf("%d downloads of a pack already in place", rel.requests.Load())
	}
	if readState(packs, "demo").Archive != e.SHA256 {
		t.Error("the pack was not recorded")
	}
}

func TestFetchFromAFolder(t *testing.T) {
	src := t.TempDir()
	dir := writePack(t, t.TempDir(), "demo", "1", nil)
	size, sum, err := buildZip(dir, "demo", filepath.Join(src, "demo.zip"))
	if err != nil {
		t.Fatal(err)
	}
	e := entry{ID: "demo", Version: "1", Bytes: size, SHA256: sum, URL: "https://example.invalid/demo.zip"}
	packs := filepath.Join(t.TempDir(), "data")
	f := &fetcher{Log: io.Discard}
	if err := f.fetchAll(context.Background(), packs, src, []entry{e}, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(packs, "demo", "LICENSE")); err != nil {
		t.Error(err)
	}
	if err := f.fetchAll(context.Background(), filepath.Join(t.TempDir(), "d"), t.TempDir(), []entry{e}, false); err == nil {
		t.Error("an empty folder passed")
	}
}

func TestPackPinsAndCheckVerifies(t *testing.T) {
	root := t.TempDir()
	packs := filepath.Join(root, "plugins", "data")
	writePack(t, packs, "demo", "1", map[string]string{"data.json": "[]"})
	lock := filepath.Join(packs, lockName)
	var out bytes.Buffer
	if err := run(context.Background(), []string{"pack", "--root", root, "--release", "data-2026-12-15", "demo"}, &out); err != nil {
		t.Fatalf("pack: %v\n%s", err, out.String())
	}
	entries, err := readLock(lock)
	if err != nil || len(entries) != 1 {
		t.Fatalf("lock = %+v, %v", entries, err)
	}
	if want := defaultBaseURL + "/data-2026-12-15/demo.zip"; entries[0].URL != want {
		t.Errorf("url = %s, want %s", entries[0].URL, want)
	}
	if st := readState(packs, "demo"); st.Archive != entries[0].SHA256 || st.Origin != originPacked {
		t.Error("pack did not record the directory as current")
	}
	if err := run(context.Background(), []string{"check", "--root", root}, &out); err != nil {
		t.Fatalf("check: %v", err)
	}
	os.WriteFile(filepath.Join(packs, "demo", "data.json"), []byte("[1]"), 0o644)
	if err := run(context.Background(), []string{"check", "--root", root}, &out); err == nil {
		t.Error("check passed a changed pack")
	}
	if err := run(context.Background(), []string{"pack", "--root", root, "--release", "data-2026-12-15", "demo"}, &out); err == nil || !strings.Contains(err.Error(), "new tag") {
		t.Errorf("re-pin under the same tag: err = %v", err)
	}
	if err := run(context.Background(), []string{"pack", "--root", root, "--release", "data-2026-12-15.2", "demo"}, &out); err != nil {
		t.Errorf("re-pin under a new tag: %v", err)
	}
	if err := run(context.Background(), []string{"pack", "--root", root, "--release", "v1.0.0", "demo"}, &out); err == nil {
		t.Error("pack took a release tag that is not data-YYYY-MM-DD")
	}
}

// The committed list is well formed, and where its packs are present (a
// fetched or committed plugins/data) their rebuilt zips match the pins.
func TestCommittedListMatchesThePacks(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	entries, err := readLock(filepath.Join(root, "plugins", "data", lockName))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("plugins/data/remote-packs.tsv lists no packs")
	}
	var present []entry
	for _, e := range entries {
		if !strings.HasPrefix(e.URL, defaultBaseURL+"/data-") {
			t.Errorf("%s: %s is not a qinqin data release", e.ID, e.URL)
		}
		if isDir(filepath.Join(root, "plugins", "data", e.ID)) {
			present = append(present, e)
		}
	}
	if len(present) == 0 {
		t.Skip("no pinned pack is in plugins/data (run make data)")
	}
	if err := checkCmd(filepath.Join(root, "plugins", "data"), t.TempDir(), present, io.Discard); err != nil {
		t.Error(err)
	}
}

func TestFetchKeepsAFolderItDidNotWrite(t *testing.T) {
	_, srv, e := published(t, "demo", "1")
	packs := t.TempDir()
	os.MkdirAll(filepath.Join(packs, "demo"), 0o755)
	os.WriteFile(filepath.Join(packs, "demo", "notes.txt"), []byte("x"), 0o644)
	f := &fetcher{Client: srv.Client(), Log: io.Discard}
	if err := f.fetchAll(context.Background(), packs, "", []entry{e}, false); err == nil {
		t.Fatal("a folder the tool did not write was replaced without --force")
	}
	if err := f.fetchAll(context.Background(), packs, "", []entry{e}, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(packs, "demo", "notes.txt")); err == nil {
		t.Error("--force did not replace the folder")
	}
}

func TestFetchKeepsALocalRebuild(t *testing.T) {
	_, srv, e := published(t, "demo", "1")
	packs := filepath.Join(t.TempDir(), "data")
	f := &fetcher{Client: srv.Client(), Log: io.Discard}
	if err := f.fetchAll(context.Background(), packs, "", []entry{e}, false); err != nil {
		t.Fatal(err)
	}
	// A maintainer rebuilds the pack in place; the old state is still there,
	// and the pin has moved on (another branch's list).
	os.WriteFile(filepath.Join(packs, "demo", "data.json"), []byte("[4]"), 0o644)
	_, srv2, moved := published(t, "demo", "2")
	f2 := &fetcher{Client: srv2.Client(), Log: io.Discard}
	if err := f2.fetchAll(context.Background(), packs, "", []entry{moved}, false); err == nil || !strings.Contains(err.Error(), "changed since") {
		t.Fatalf("err = %v, want a refusal", err)
	}
	if b, _ := os.ReadFile(filepath.Join(packs, "demo", "data.json")); string(b) != "[4]" {
		t.Error("the rebuild was replaced")
	}
}

func TestFetchKeepsALocalChangeUnderTheSamePin(t *testing.T) {
	rel, srv, e := published(t, "demo", "1")
	packs := filepath.Join(t.TempDir(), "data")
	var log bytes.Buffer
	f := &fetcher{Client: srv.Client(), Log: &log}
	if err := f.fetchAll(context.Background(), packs, "", []entry{e}, false); err != nil {
		t.Fatal(err)
	}
	n := rel.requests.Load()
	os.WriteFile(filepath.Join(packs, "demo", "data.json"), []byte("[9]"), 0o644)
	if err := f.fetchAll(context.Background(), packs, "", []entry{e}, false); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(log.String(), "changed locally") || rel.requests.Load() != n {
		t.Errorf("log = %q, requests %d -> %d", log.String(), n, rel.requests.Load())
	}
}

func TestFetchKeepsTheChosenLanguages(t *testing.T) {
	zh := entry{Language: "zh", Gloss: "-"}
	de := entry{Language: "zh", Gloss: "de"}
	ja := entry{Language: "ja", Gloss: "-"}
	none := entry{Language: "-", Gloss: "-"}
	both := entry{Language: "ja,zh", Gloss: "-"}
	c := seedchoice.Choice{Languages: []string{"zh"}}
	for _, tc := range []struct {
		e    entry
		want bool
	}{{zh, true}, {de, false}, {ja, false}, {none, true}, {both, true}} {
		if got := tc.e.wanted(c); got != tc.want {
			t.Errorf("%+v wanted = %v", tc.e, got)
		}
	}
	if c.Meanings = []string{"de"}; !de.wanted(c) {
		t.Error("German meanings were picked")
	}
	// A choice that keeps nothing downloads nothing (the URLs are never reached).
	root := t.TempDir()
	lock := filepath.Join(root, "plugins", "data", lockName)
	os.MkdirAll(filepath.Dir(lock), 0o755)
	pinned := entry{ID: "cedict", Version: "1", Bytes: 1, SHA256: strings.Repeat("a", 64), URL: "https://example.invalid/cedict.zip", Language: "zh", Gloss: "-"}
	os.WriteFile(lock, formatLock([]entry{pinned}), 0o644)
	var log bytes.Buffer
	if err := run(context.Background(), []string{"fetch", "--root", root, "--languages", "ja"}, &log); err != nil {
		t.Fatalf("fetch: %v", err)
	}
	if !strings.Contains(log.String(), "0 of 1") {
		t.Errorf("log = %q", log.String())
	}
	if err := run(context.Background(), []string{"fetch", "--root", root, "--languages", "j;a"}, io.Discard); err == nil {
		t.Error("a bad language passed")
	}
}

func TestFetchNeverReplacesAPackedBuildWhoseListWasReverted(t *testing.T) {
	_, srv, e := published(t, "demo", "1")
	root := t.TempDir()
	packs := filepath.Join(root, "plugins", "data")
	lock := filepath.Join(packs, lockName)
	f := &fetcher{Client: srv.Client(), Log: io.Discard}
	if err := f.fetchAll(context.Background(), packs, "", []entry{e}, false); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(lock, formatLock([]entry{e}), 0o644)
	os.WriteFile(filepath.Join(packs, "demo", "data.json"), []byte("[5]"), 0o644)
	if err := run(context.Background(), []string{"pack", "--root", root, "--release", "data-2026-12-16", "demo"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	// git checkout of the list: the old pin again.
	if err := f.fetchAll(context.Background(), packs, "", []entry{e}, false); err == nil {
		t.Fatal("a packed local build was replaced")
	}
	if b, _ := os.ReadFile(filepath.Join(packs, "demo", "data.json")); string(b) != "[5]" {
		t.Error("the local build is gone")
	}
}

func TestPackWritesNoStateWhenAPackFails(t *testing.T) {
	root := t.TempDir()
	packs := filepath.Join(root, "plugins", "data")
	writePack(t, packs, "aa", "1", nil)
	bb := writePack(t, packs, "bb", "1", nil)
	os.Remove(filepath.Join(bb, "LICENSE"))
	if err := run(context.Background(), []string{"pack", "--root", root, "--release", "data-2026-12-16", "aa", "bb"}, io.Discard); err == nil {
		t.Fatal("pack passed a pack without LICENSE")
	}
	if st := readState(packs, "aa"); st.Origin != "" {
		t.Errorf("state written for aa: %+v", st)
	}
}

func TestFetchKeepsAPackedBuildChangedAfterPinning(t *testing.T) {
	root := t.TempDir()
	packs := filepath.Join(root, "plugins", "data")
	writePack(t, packs, "demo", "1", map[string]string{"data.json": "[]"})
	if err := run(context.Background(), []string{"pack", "--root", root, "--release", "data-2026-12-16", "demo"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(packs, "demo", "data.json"), []byte("[7]"), 0o644)
	var log bytes.Buffer
	// The pin still names the build: fetch keeps it without downloading
	// (the URL is the real release host, which this test never reaches).
	if err := run(context.Background(), []string{"fetch", "--root", root}, &log); err != nil {
		t.Fatalf("fetch: %v", err)
	}
	if !strings.Contains(log.String(), "changed locally since it was packed") {
		t.Errorf("log = %q", log.String())
	}
}

// When the local Go compresses differently, the files decide: the pinned zip
// is downloaded and compared, and the directory is kept.
func TestFetchAdoptsByFilesWhenTheZipDiffers(t *testing.T) {
	packs := t.TempDir()
	writePack(t, packs, "demo", "1", map[string]string{"data.json": "[1,2,3]"})
	// A stand-in for another compressor: the pin names a zip with other bytes
	// but the same files.
	z := rawZip(t, []zip.FileHeader{{Name: "demo/ATTRIBUTION.md"}, {Name: "demo/LICENSE"}, {Name: "demo/data.json"}, {Name: "demo/manifest.json"}},
		[]string{"# Attribution\n", "licence text\n", "[1,2,3]", `{"id": "demo", "version": "1", "type": "dictionary"}`})
	rel := &release{files: map[string][]byte{"demo.zip": z}}
	srv2 := httptest.NewTLSServer(rel)
	defer srv2.Close()
	e2 := entry{ID: "demo", Version: "1", Bytes: int64(len(z)), SHA256: sha(z), URL: srv2.URL + "/demo.zip"}
	f := &fetcher{Client: srv2.Client(), Log: io.Discard}
	if err := f.fetchAll(context.Background(), packs, "", []entry{e2}, false); err != nil {
		t.Fatal(err)
	}
	if rel.requests.Load() != 1 || readState(packs, "demo").Archive != e2.SHA256 {
		t.Errorf("requests %d, state %+v", rel.requests.Load(), readState(packs, "demo"))
	}
}

func TestFileManagerMetadataIsLeftOut(t *testing.T) {
	root := t.TempDir()
	dir := writePack(t, root, "demo", "1", nil)
	a := zipOf(t, dir, "demo")
	d1, err := contentDigest(dir)
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, ".DS_Store"), []byte("x"), 0o644)
	os.MkdirAll(filepath.Join(dir, "__MACOSX"), 0o755)
	os.WriteFile(filepath.Join(dir, "__MACOSX", "f"), []byte("x"), 0o644)
	if b := zipOf(t, dir, "demo"); !bytes.Equal(a, b) {
		t.Error("metadata changed the zip")
	}
	if d2, err := contentDigest(dir); err != nil || d2 != d1 {
		t.Errorf("metadata changed the digest (%v)", err)
	}
}

func TestInsideRefusesEscapes(t *testing.T) {
	dest := t.TempDir()
	for _, rel := range []string{"../x", "a/../../x", ""} {
		if _, err := inside(dest, rel); err == nil {
			t.Errorf("inside(%q) passed", rel)
		}
	}
	if _, err := inside(dest, "a/b"); err != nil {
		t.Error(err)
	}
}
