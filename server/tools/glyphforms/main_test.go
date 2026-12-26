package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"qinqin/internal/glyphforms"
)

const inkscape = `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
<!-- Created with Inkscape -->
<svg xmlns="http://www.w3.org/2000/svg" xmlns:sodipodi="http://sodipodi.sourceforge.net/DTD/sodipodi-0.dtd"
  xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#" width="120" height="100" version="1.0" sodipodi:docname="x.svg">
  <metadata><rdf:RDF><rdf:Description/></rdf:RDF></metadata>
  <sodipodi:namedview pagecolor="#ffffff"/>
  <title>horse</title>
  <g style="fill:#000000;stroke:none;font-family:Sans" onclick="alert(1)">
    <path d="M 0,0 L 10,10 Z"/>
    <script>alert(1)</script>
  </g>
</svg>`

func TestCleanStripsEditorDataAndRecolours(t *testing.T) {
	svg, recoloured, err := clean([]byte(inkscape), "p-")
	if err != nil {
		t.Fatal(err)
	}
	want := `<svg xmlns="http://www.w3.org/2000/svg" version="1.0" viewBox="0 0 120 100" fill="currentColor"><g fill="currentColor" stroke="none"><path d="M 0,0 L 10,10 Z"/></g></svg>`
	if string(svg) != want || !recoloured {
		t.Fatalf("clean =\n%s (recoloured %v)\nwant\n%s", svg, recoloured, want)
	}
}

func TestCleanKeepsAColouredDrawing(t *testing.T) {
	in := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><rect width="10" height="10" fill="#fff"/><path d="M0 0L5 5" stroke="black"/></svg>`
	svg, recoloured, err := clean([]byte(in), "p-")
	if err != nil || recoloured {
		t.Fatalf("clean: %v, recoloured %v", err, recoloured)
	}
	if !strings.Contains(string(svg), `fill="#fff"`) || !strings.Contains(string(svg), `stroke="black"`) {
		t.Fatalf("colours changed: %s", svg)
	}
}

func TestCleanRefusesWhatIsNotADrawing(t *testing.T) {
	for _, in := range []string{
		`<html/>`,
		`<svg xmlns="http://www.w3.org/2000/svg"><use href="https://example.com/x.svg#a"/></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg"><path d="M0 0" fill="url(https://example.com/x)"/></svg>`,
		`not xml`,
	} {
		if _, _, err := clean([]byte(in), "p-"); err == nil {
			t.Errorf("clean(%q) passed", in)
		}
	}
}

func TestParseVariants(t *testing.T) {
	v, err := parseVariants(strings.NewReader("# comment\nU+9A6C\tkTraditionalVariant\tU+99AC\nU+6C17\tkJapaneseOldVariant\tU+6C23\n" +
		"U+4E00\tkSemanticVariant\tU+5F0C<kMatthews\nU+6C17\tkZVariant\tU+6C23<kHanYu U+6C17\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := candidates("马", v); strings.Join(got, "") != "马馬" {
		t.Errorf("candidates 马 = %v", got)
	}
	if got := candidates("気", v); strings.Join(got, "") != "気氣" {
		t.Errorf("candidates 気 = %v (a variant twice or the character itself as its variant)", got)
	}
	if got := candidates("一", v); len(got) != 1 {
		t.Errorf("a semantic variant was taken: %v", got)
	}
}

// fakeCommons answers the API and serves the files of files (title ->
// licence, artist, body); a body "" is a missing page.
type fakeFile struct{ licence, artist, body, sha, attribution string }

func fakeCommons(t *testing.T, files map[string]fakeFile, redirects map[string]string) http.RoundTripper {
	mux := http.NewServeMux()
	mux.HandleFunc("/w/api.php", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("a request without User-Agent")
		}
		type ii struct {
			URL         string                    `json:"url"`
			SHA1        string                    `json:"sha1"`
			Timestamp   string                    `json:"timestamp"`
			ExtMetadata map[string]map[string]any `json:"extmetadata"`
		}
		type pg struct {
			Title     string `json:"title"`
			Missing   bool   `json:"missing,omitempty"`
			ImageInfo []ii   `json:"imageinfo,omitempty"`
		}
		var ans struct {
			Query struct {
				Redirects []map[string]string `json:"redirects,omitempty"`
				Pages     []pg                `json:"pages"`
			} `json:"query"`
		}
		for _, tt := range strings.Split(r.URL.Query().Get("titles"), "|") {
			if to, ok := redirects[tt]; ok {
				ans.Query.Redirects = append(ans.Query.Redirects, map[string]string{"from": tt, "to": to})
				tt = to
			}
			f, ok := files[tt]
			if !ok {
				ans.Query.Pages = append(ans.Query.Pages, pg{Title: tt, Missing: true})
				continue
			}
			sum := sha1.Sum([]byte(f.body))
			sha := hex.EncodeToString(sum[:])
			if f.sha != "" {
				sha = f.sha
			}
			meta := map[string]map[string]any{"LicenseShortName": {"value": f.licence}}
			if f.artist != "" {
				meta["Artist"] = map[string]any{"value": f.artist}
			}
			if f.attribution != "" {
				meta["Attribution"] = map[string]any{"value": f.attribution}
			}
			ans.Query.Pages = append(ans.Query.Pages, pg{Title: tt, ImageInfo: []ii{{
				URL: "https://upload.wikimedia.org/x/" + url.PathEscape(strings.TrimPrefix(tt, "File:")), SHA1: sha,
				Timestamp: "2024-05-01T12:00:00Z", ExtMetadata: meta}}})
		}
		_ = json.NewEncoder(w).Encode(ans)
	})
	mux.HandleFunc("/x/", func(w http.ResponseWriter, r *http.Request) {
		name, _ := url.PathUnescape(strings.TrimPrefix(r.URL.EscapedPath(), "/x/"))
		f, ok := files["File:"+name]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = io.WriteString(w, f.body)
	})
	return roundTripper(func(r *http.Request) (*http.Response, error) {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, r)
		return rec.Result(), nil
	})
}

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func writeLevels(t *testing.T, dir string, levels map[string][]string, names ...string) {
	t.Helper()
	type level struct {
		Name    string   `json:"name"`
		Entries []string `json:"entries"`
	}
	var ls []level
	for _, n := range names {
		ls = append(ls, level{n, levels[n]})
	}
	b, _ := json.Marshal(map[string]any{"unit": "character", "levels": ls})
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "levels.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRunBuildsAPackWithCheckedLicences(t *testing.T) {
	root := t.TempDir()
	data := filepath.Join(root, "plugins", "data")
	writeLevels(t, filepath.Join(data, "hsk-chars"), map[string][]string{"HSK 1": {"马", "人"}, "HSK 2": {"山"}}, "HSK 1", "HSK 2", "HSK 3", "HSK 4")
	writeLevels(t, filepath.Join(data, "jlpt-kanji"), map[string][]string{"N5": {"人", "気"}}, "N5", "N4", "N3")
	writeLevels(t, filepath.Join(data, "joyo-grades"), map[string][]string{"Grade 1": {"山"}}, "Grade 1")
	var zb bytes.Buffer
	zw := zip.NewWriter(&zb)
	w, _ := zw.Create("Unihan_Variants.txt")
	_, _ = io.WriteString(w, "U+9A6C\tkTraditionalVariant\tU+99AC\nU+6C17\tkJapaneseOldVariant\tU+6C23\n")
	_ = zw.Close()
	unihan := filepath.Join(root, "Unihan.zip")
	if err := os.WriteFile(unihan, zb.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	drawing := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><path d="M0 0L5 5"/></svg>`
	transport = fakeCommons(t, map[string]fakeFile{
		"File:馬-oracle.svg":   {licence: "Public domain", body: drawing},
		"File:馬-seal.svg":     {licence: "CC BY-NC-SA 4.0", artist: "Someone", body: drawing},
		"File:人-bronze.svg":   {licence: "CC BY-SA 4.0", artist: `<a href="https://commons.wikimedia.org/wiki/User:Ex">Ex</a>`, body: drawing, attribution: "<i>Drawn by</i> Ex &amp; Y"}, // its own attribution wins
		"File:人-oracle.svg":   {licence: "CC BY 4.0", body: drawing},                                                                                                                      // no author
		"File:人-seal.svg":     {licence: "Public domain", body: drawing, sha: "00"},
		"File:山-clerical.svg": {licence: "Public domain", body: `<svg xmlns="http://www.w3.org/2000/svg"><foreignObject/></svg>`},
		"File:山-seal.svg":     {licence: "CC0", body: drawing},
		"File:氣-bronze.svg":   {licence: "Public domain", body: drawing},
		"File:気-oracle.svg":   {licence: "Public domain", body: drawing}, // redirected away from the scheme
		"File:山-bronze.svg":   {licence: "Public domain", body: drawing}, // reached only through a redirect from 山-oracle
	}, map[string]string{"File:気-oracle.svg": "File:Ki old.svg", "File:山-oracle.svg": "File:山-bronze.svg"})
	t.Cleanup(func() { transport = nil })

	var log bytes.Buffer
	out := filepath.Join(root, "out")
	if err := run(t.Context(), []string{"--root", root, "--out", out, "--unihan", unihan, "--delay", "0", "--date", "2026-12-16",
		"--api", "https://commons.example/w/api.php"}, &log); err != nil {
		t.Fatalf("run: %v\n%s", err, log.String())
	}
	c, err := glyphforms.Load(out)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range c.Rows {
		got = append(got, r.Char+" "+r.Script+" "+r.Of+" "+r.License+" "+r.Author)
	}
	want := []string{
		"人 bronze 人 CC BY-SA 4.0 Drawn by Ex & Y",
		"山 bronze 山 Public domain " + anonymous,
		"山 seal 山 CC0 " + anonymous,
		"気 bronze 氣 Public domain " + anonymous,
		"马 oracle 馬 Public domain " + anonymous,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("rows:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for _, f := range []string{"manifest.json", "LICENSE", "ATTRIBUTION.md", "REPORT.md"} {
		if _, err := os.Stat(filepath.Join(out, f)); err != nil {
			t.Error(err)
		}
	}
	att, _ := os.ReadFile(filepath.Join(out, "ATTRIBUTION.md"))
	for _, s := range []string{"licence not allowed: 1", "no author for CC BY 4.0", "checksum differs from Commons: 1", "refused by the picture gate: 1"} {
		if !strings.Contains(string(att), strings.SplitN(s, ":", 2)[0]) {
			t.Errorf("ATTRIBUTION.md does not count %q:\n%s", s, att)
		}
	}
	rep, _ := os.ReadFile(filepath.Join(out, "REPORT.md"))
	if !strings.Contains(string(rep), "| HSK 1-4 | 3 | 3 (100%) |") || !strings.Contains(string(rep), "| JLPT N5-N3 | 2 | 2 (100%) |") {
		t.Errorf("REPORT.md:\n%s", rep)
	}
}

func TestAuthorIsCutOnARuneBoundary(t *testing.T) {
	for _, n := range []int{99, 101, 110, 200} {
		a := author("", strings.Repeat("漢", n), "CC BY 4.0")
		if len(a) > maxAuthor || !utf8.ValidString(a) {
			t.Errorf("%d runes: %d bytes, valid %v", n, len(a), utf8.ValidString(a))
		}
		if n*3 > maxAuthor && !strings.HasSuffix(a, "…") {
			t.Errorf("%d runes: no ellipsis", n)
		}
	}
}

func TestCleanRefusesAStylesheet(t *testing.T) {
	in := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><style>.s{fill:none;stroke:#000}</style><path class="s" d="M0 0L5 5"/></svg>`
	if _, _, err := clean([]byte(in), "p-"); err == nil {
		t.Fatal("a drawing styled by a stylesheet passed")
	}
	in = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><style> </style><path d="M0 0L5 5"/></svg>`
	if _, _, err := clean([]byte(in), "p-"); err != nil {
		t.Fatalf("an empty <style>: %v", err)
	}
}

func TestCleanScopesIDs(t *testing.T) {
	in := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" viewBox="0 0 10 10">` +
		`<defs><clipPath id="c1"><rect width="5" height="5"/></clipPath><path id="p1" d="M0 0L5 5"/>` +
		`<clipPath id="c2"><rect width="4" height="4"/></clipPath></defs>` +
		`<g id="layer1" clip-path="url(#c1)"><use xlink:href="#p1"/><path id="path10" d="M1 1L2 2" clip-path="URL(' #c2')"/></g></svg>`
	svg, _, err := clean([]byte(in), "gf-99ac-seal-")
	if err != nil {
		t.Fatal(err)
	}
	s := string(svg)
	for _, want := range []string{`id="gf-99ac-seal-c1"`, `clip-path="url(#gf-99ac-seal-c1)"`, `href="#gf-99ac-seal-p1"`, `id="gf-99ac-seal-p1"`,
		`id="gf-99ac-seal-c2"`, `clip-path="url(#gf-99ac-seal-c2)"`} {
		if !strings.Contains(s, want) {
			t.Errorf("no %s in %s", want, s)
		}
	}
	if strings.Contains(s, "layer1") || strings.Contains(s, "path10") {
		t.Errorf("an id nothing refers to was kept: %s", s)
	}
}

func TestAFailedWriteKeepsTheOldPack(t *testing.T) {
	out := filepath.Join(t.TempDir(), "pack")
	if err := os.MkdirAll(out, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "old"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	b := newBuild(config{out: out, date: "2026-12-16"}, io.Discard)
	file := glyphforms.FileName("馬", "seal")
	b.files[file] = &fileState{SVG: []byte(`<svg xmlns="http://www.w3.org/2000/svg"><path d="M0 0"/></svg>`)}
	b.rows = []glyphforms.Row{{Char: "馬", Script: "seal", File: file, Of: "馬", Author: "", License: "Public domain",
		Page: glyphforms.PageURL("馬", "seal"), Revised: "2024-05-01T12:00:00Z"}}
	if err := b.write([]list{{Name: "x", Chars: []string{"馬"}}}); err == nil {
		t.Fatal("a pack with an empty author was written")
	}
	if _, err := os.Stat(filepath.Join(out, "old")); err != nil {
		t.Fatalf("the old pack is gone: %v", err)
	}
}

func TestMetaTextDecodesEntities(t *testing.T) {
	got := metaText(`<a href="x">O&#039;Neil</a>&#160;&amp;&nbsp;Co &lt;3&gt;` + "\u202e")
	if got != "O'Neil & Co <3>" {
		t.Fatalf("metaText = %q", got)
	}
}

// Commons fills the Artist field of the project's files with a pointer to the file history that names nobody; the
// credit is then the project, not that sentence.
func TestAuthorSkipsCommonsPlaceholder(t *testing.T) {
	placeholder := "Digital file creation, see the contributor names shown in the “ User ” column of the “ File history ” section below."
	if got := author("", placeholder, "Public domain"); got != anonymous {
		t.Errorf("public domain: %q, want %q", got, anonymous)
	}
	if got := author("", placeholder, "CC BY 4.0"); got != "" {
		t.Errorf("CC BY with only the placeholder: %q, want none", got)
	}
	if got := author("", "Benlisquare", "Public domain"); got != "Benlisquare" {
		t.Errorf("a named artist: %q", got)
	}
}
