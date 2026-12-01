package yomitan_test

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/pack"
	"qinqin/internal/yomitan"
)

// fixtureDir is the fixture dictionary (CC0, written for the tests).
const fixtureDir = "testdata/fixture"

// writeZip zips files (name -> bytes) to a file in t's temp dir.
func writeZip(t *testing.T, files map[string][]byte) string {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, n := range names {
		w, err := zw.Create(n)
		if err != nil {
			t.Fatal(err)
		}
		w.Write(files[n])
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "dict.zip")
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func fixtureFiles(t *testing.T) map[string][]byte {
	t.Helper()
	files := map[string][]byte{}
	err := filepath.WalkDir(fixtureDir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(fixtureDir, p)
		data, err := os.ReadFile(p)
		files[filepath.ToSlash(rel)] = data
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestFixtureReadsTheSameFromTheDirectoryAndTheZip(t *testing.T) {
	dir, err := yomitan.Open(fixtureDir)
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	z, err := yomitan.OpenZip(writeZip(t, fixtureFiles(t)))
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	for _, s := range []*yomitan.Source{dir, z} {
		if got := s.Banks("term"); !slices.Equal(got, []string{"term_bank_1.json", "term_bank_2.json"}) {
			t.Errorf("term banks %v", got)
		}
		ix, err := s.ReadIndex()
		if err != nil || ix.FormatVersion() != 3 || ix.SourceLanguage != "ja" {
			t.Fatalf("index %+v, %v", ix, err)
		}
		tags, err := s.ReadTags()
		if err != nil || tags["n"].Category != yomitan.PartOfSpeech {
			t.Fatalf("tags %v, %v", tags, err)
		}
		var terms []yomitan.Term
		var done []string
		isImage := func(p string) bool { _, _, ok, _ := s.Image(p); return ok }
		if err := s.EachTerm(3, tags, isImage, func(b string) { done = append(done, b) }, func(tm yomitan.Term) error {
			terms = append(terms, tm)
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		// 8 rows, the deinflection-only row gives no sense.
		if len(terms) != 7 || len(done) != 2 {
			t.Fatalf("%d terms, %d banks done", len(terms), len(done))
		}
		if terms[6].Expression != "走る" || terms[6].Glosses[0] != "to flow (of liquids)" {
			t.Errorf("the second bank comes last: %+v", terms[6])
		}
		freqs, err := s.KanjiFrequencies()
		if err != nil || freqs["猫"] != "1300" || freqs["学"] != "60" {
			t.Errorf("kanji frequencies %v, %v", freqs, err)
		}
		f, p, o, err := s.MetaCounts()
		if err != nil || f != 2 || p != 1 || o != 1 {
			t.Errorf("meta counts %d %d %d, %v", f, p, o, err)
		}
		if _, mime, ok, _ := s.Image("img/nekomata.png"); !ok || mime != "image/png" {
			t.Errorf("the png is a picture: %v %s", ok, mime)
		}
		if _, _, ok, _ := s.Image("img/fake.png"); ok {
			t.Error("an SVG named .png is not a picture")
		}
		if _, _, ok, _ := s.Image("../index.json"); ok {
			t.Error("a path out of the dictionary is not a picture")
		}
	}
}

func TestZipMembersMustBeCleanPaths(t *testing.T) {
	for _, name := range []string{"../evil.json", "/abs.json", "a\\b.json", "a//b.json", "./x.json"} {
		path := writeZip(t, map[string][]byte{"index.json": []byte(`{}`), name: []byte(`[]`)})
		if _, err := yomitan.OpenZip(path); !errors.Is(err, pack.ErrInvalidPack) {
			t.Errorf("%q: %v, want an invalid pack", name, err)
		}
	}
}

func TestMembersAreCappedByTheBytesRead(t *testing.T) {
	old := yomitan.MaxBankBytes
	yomitan.MaxBankBytes = 64
	defer func() { yomitan.MaxBankBytes = old }()
	big := []byte(`[["a","","","",0,["` + strings.Repeat("x", 200) + `"],0,""]]`)
	s, err := yomitan.OpenZip(writeZip(t, map[string][]byte{"index.json": []byte(`{"title":"t","format":3}`), "term_bank_1.json": big}))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	err = s.EachTerm(3, yomitan.Tags{}, nil, nil, func(yomitan.Term) error { return nil })
	if !errors.Is(err, pack.ErrInvalidPack) || !strings.Contains(err.Error(), "term_bank_1.json") {
		t.Errorf("error %v, want the bank named over its cap", err)
	}
}

func TestPlainZipDetection(t *testing.T) {
	read := func(files map[string][]byte) bool {
		zr, err := zip.OpenReader(writeZip(t, files))
		if err != nil {
			t.Fatal(err)
		}
		defer zr.Close()
		return yomitan.IsPlainZip(&zr.Reader)
	}
	if !read(map[string][]byte{"index.json": nil, "term_bank_1.json": nil}) {
		t.Error("index.json at the top is a plain Yomitan zip")
	}
	if read(map[string][]byte{"index.json": nil, "manifest.json": nil}) {
		t.Error("a zip with a manifest is a pack")
	}
	if read(map[string][]byte{"dict/index.json": nil}) {
		t.Error("index.json in a folder is not at the top")
	}
}

func TestSanitizeLimits(t *testing.T) {
	items := make([]string, yomitan.MaxNodes+10)
	for i := range items {
		items[i] = `{"tag":"span","content":"x"}`
	}
	nodes := yomitan.Sanitize(json.RawMessage("["+strings.Join(items, ",")+"]"), nil)
	count := 0
	var walk func([]yomitan.Node)
	walk = func(ns []yomitan.Node) {
		for _, n := range ns {
			count++
			walk(n.Content)
		}
	}
	walk(nodes)
	if count > yomitan.MaxNodes {
		t.Errorf("%d nodes, at most %d", count, yomitan.MaxNodes)
	}
	long, _ := json.Marshal(strings.Repeat("é", yomitan.MaxTextBytes))
	nodes = yomitan.Sanitize(long, nil)
	if len(nodes) != 1 || len(nodes[0].Text) > yomitan.MaxTextBytes || !strings.HasPrefix(nodes[0].Text, "éé") {
		t.Errorf("a long text is cut at %d bytes on a rune boundary: %d bytes", yomitan.MaxTextBytes, len(nodes[0].Text))
	}
}

func TestRichRoundTrips(t *testing.T) {
	in := yomitan.Sanitize(json.RawMessage(`[{"tag":"td","colSpan":2,"content":[{"tag":"img","path":"a.png","width":32}]},"x"]`), func(string) bool { return true })
	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var out []yomitan.Node
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	again, _ := json.Marshal(out)
	if string(again) != string(raw) {
		t.Errorf("%s != %s", again, raw)
	}
}

// Fingerprint's reads count against MaxTotalBytes (a zip bomb of picture
// candidates, which nothing else opens, never inflates past it), and a
// picture candidate is read at most MaxImageBytes (+1) like Image reads it.
// Since #324 a zip that declares more than MaxTotalBytes is refused when it
// is opened, before any read.
func TestFingerprintKeepsTheTotalReadCap(t *testing.T) {
	oldTotal, oldImage := yomitan.MaxTotalBytes, yomitan.MaxImageBytes
	defer func() { yomitan.MaxTotalBytes, yomitan.MaxImageBytes = oldTotal, oldImage }()
	files := map[string][]byte{"index.json": []byte(`{"title":"t","format":3}`)}
	for i := range 5 {
		files["img/"+strconv.Itoa(i)+".png"] = bytes.Repeat([]byte{0}, 400)
	}
	path := writeZip(t, files)
	fingerprint := func() error {
		s, err := yomitan.OpenZip(path)
		if err != nil {
			return err
		}
		defer s.Close()
		_, err = s.Fingerprint("x")
		return err
	}
	yomitan.MaxTotalBytes = 1000
	if err := fingerprint(); !errors.Is(err, pack.ErrInvalidPack) {
		t.Fatalf("2000 bytes of pictures under a 1000-byte budget: %v, want an invalid pack", err)
	}
	yomitan.MaxTotalBytes = 2100
	yomitan.MaxImageBytes = 10
	if err := fingerprint(); err != nil {
		t.Fatalf("pictures read at most 11 bytes each: %v", err)
	}
}
