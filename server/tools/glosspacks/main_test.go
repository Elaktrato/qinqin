package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"qinqin/internal/dbtest"
	"qinqin/internal/dict"
	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
	"qinqin/tools/internal/packkit"
)

const (
	jmdictFixture    = "testdata/jmdict-multi.xml"
	handedictFixture = "testdata/handedict-sample.u8"
)

// build runs the tool and returns its pack directory and its output.
func build(t *testing.T, args ...string) (string, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "pack")
	var out bytes.Buffer
	if err := run(append(args, "--out", dir), &out); err != nil {
		t.Fatalf("run %v: %v", args, err)
	}
	return dir, out.String()
}

func gunzip(t *testing.T, path string) string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	if zr.Name != "" || !zr.ModTime.IsZero() {
		t.Errorf("%s: gzip header carries name %q, time %v", path, zr.Name, zr.ModTime)
	}
	b, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func readManifest(t *testing.T, dir string) map[string]string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]string{}
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestJMdictSpanish(t *testing.T) {
	dir, out := build(t, "jmdict", "--src", jmdictFixture, "--lang", "es")
	xml := gunzip(t, filepath.Join(dir, "jmdict.xml.gz"))
	for _, want := range []string{
		"<!ENTITY uk \"word usually written using kana alone\">", "<!-- JMdict created: 2026-12-14 -->",
		"<gloss xml:lang=\"spa\">escuela</gloss>", "<gloss xml:lang=\"spa\">estar &amp; quedarse</gloss>",
		"<keb>學校</keb>\n<ke_inf>&oK;</ke_inf>", "<re_pri>nf02</re_pri>", "</JMdict>",
	} {
		if !strings.Contains(xml, want) {
			t.Errorf("output lacks %q", want)
		}
	}
	for _, gone := range []string{"school", "Schule", "sein", "これ", "ゝ", "to stay", "ある・1", "\n\n"} {
		if strings.Contains(xml, gone) {
			t.Errorf("output keeps %q:\n%s", gone, xml)
		}
	}
	// The first kept sense of 学校 states the entry's parts of speech, which
	// it gets from the removed English sense in the full file; いる keeps
	// its first sense's uk on a gloss-less first sense, 上げる its word's
	// uk on a gloss-less last sense, and its kept senses after a stated
	// part of speech are left as they are.
	if !strings.Contains(xml, "<sense>\n<pos>&n;</pos>\n<gloss xml:lang=\"spa\">escuela</gloss>") {
		t.Errorf("学校 sense without the entry's pos:\n%s", xml)
	}
	if !strings.Contains(xml, "</r_ele>\n<sense>\n<misc>&uk;</misc>\n</sense>\n<sense>\n<pos>&v1;</pos>\n<pos>&vi;</pos>\n<gloss xml:lang=\"spa\">estar") {
		t.Errorf("いる senses:\n%s", xml)
	}
	if !strings.Contains(xml, "<sense>\n<pos>&v1;</pos>\n<pos>&vt;</pos>\n<pos>&vi;</pos>\n<pos>&n;</pos>\n<gloss xml:lang=\"spa\">subir</gloss>\n</sense>\n"+
		"<sense>\n<pos>&n;</pos>\n<gloss xml:lang=\"spa\">subida</gloss>\n</sense>\n<sense>\n<gloss xml:lang=\"spa\">alza</gloss>\n</sense>\n"+
		"<sense>\n<misc>&uk;</misc>\n</sense>\n</entry>") {
		t.Errorf("上げる senses:\n%s", xml)
	}
	if !strings.Contains(xml, "<sense>\n<stagr>くださる</stagr>\n<pos>&v5aru;</pos>\n<pos>&vt;</pos>\n<ant>くれる</ant>") {
		t.Errorf("下さる sense:\n%s", xml)
	}
	// A blank gloss in the language keeps neither its sense nor itself, as
	// the importer skips it: 静か's last sense gets the <pos> of the sense
	// that carries only a blank Spanish gloss.
	if strings.Contains(xml, "<gloss xml:lang=\"spa\"> </gloss>") ||
		!strings.Contains(xml, "<sense>\n<pos>&n;</pos>\n<pos>&v1;</pos>\n<pos>&adj-na;</pos>\n<gloss xml:lang=\"spa\">z</gloss>\n</sense>\n</entry>") {
		t.Errorf("静か senses:\n%s", xml)
	}
	for _, want := range []string{"7 read, 5 kept", "20 read, 7 kept, 8 glosses kept", "parts of speech: 5", "first sense's uk): 2", "word's uk): 1"} {
		if !strings.Contains(out, want) {
			t.Errorf("report lacks %q:\n%s", want, out)
		}
	}
	report, _ := os.ReadFile(filepath.Join(dir, "REPORT.md"))
	if string(report) != out {
		t.Error("REPORT.md is not what was printed")
	}
	m := readManifest(t, dir)
	want := map[string]string{
		"id": "jmdict-es", "name": "JMdict (Spanish meanings)", "version": "2026-12-14", "type": "dictionary",
		"language": "ja", "glossLanguage": "es", "license": "CC BY-SA 4.0", "format": "jmdict",
	}
	for k, v := range want {
		if m[k] != v {
			t.Errorf("manifest %s = %q, want %q", k, m[k], v)
		}
	}
	if !strings.Contains(m["attribution"], "EDRDG") || !strings.Contains(m["notice"], "only the Spanish meanings") {
		t.Errorf("manifest attribution %q, notice %q", m["attribution"], m["notice"])
	}
	attr, _ := os.ReadFile(filepath.Join(dir, "ATTRIBUTION.md"))
	for _, want := range []string{"EDRDG", edrdgLicenceURL, "only the Spanish meanings kept", "created 2026-12-14"} {
		if !strings.Contains(string(attr), want) {
			t.Errorf("ATTRIBUTION.md lacks %q", want)
		}
	}
}

func TestJMdictGerman(t *testing.T) {
	dir, out := build(t, "jmdict", "--src", jmdictFixture, "--lang", "de")
	xml := gunzip(t, filepath.Join(dir, "jmdict.xml.gz"))
	if !strings.Contains(xml, "<ent_seq>1528300</ent_seq>") || strings.Contains(xml, "escuela") || !strings.Contains(xml, ">existieren<") {
		t.Errorf("German output:\n%s", xml)
	}
	if !strings.Contains(out, "7 read, 6 kept") || strings.Contains(xml, "<gloss xml:lang=\"ger\"> </gloss>") {
		t.Errorf("report:\n%s", out)
	}
	if m := readManifest(t, dir); m["id"] != "jmdict-de" || m["name"] != "JMdict (German meanings)" || m["glossLanguage"] != "de" {
		t.Errorf("manifest = %v", m)
	}
}

// The same input gives the same bytes, also from a gzip source.
func TestJMdictDeterministic(t *testing.T) {
	a, _ := build(t, "jmdict", "--src", jmdictFixture, "--lang", "es")
	raw, err := os.ReadFile(jmdictFixture)
	if err != nil {
		t.Fatal(err)
	}
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	zw.Name = "JMdict"
	zw.Write(raw)
	zw.Close()
	src := filepath.Join(t.TempDir(), "JMdict.gz")
	if err := os.WriteFile(src, gz.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	b, _ := build(t, "jmdict", "--src", src, "--lang", "es")
	sameFiles(t, a, b)
}

func sameFiles(t *testing.T, a, b string) {
	t.Helper()
	for _, name := range []string{"manifest.json", "LICENSE", "ATTRIBUTION.md", "REPORT.md", "jmdict.xml.gz", "dictionary.txt.gz"} {
		x, errA := os.ReadFile(filepath.Join(a, name))
		y, errB := os.ReadFile(filepath.Join(b, name))
		if (errA == nil) != (errB == nil) || !bytes.Equal(x, y) {
			t.Errorf("%s differs between two builds", name)
		}
	}
}

// importPack imports the pack directory with the real importer.
func importPack(t *testing.T, sqlDB *sql.DB, dir string) dict.Result {
	t.Helper()
	pk, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatalf("LoadPack %s: %v", dir, err)
	}
	res, err := dict.ImportLexicon(context.Background(), sqlDB, &pk)
	if err != nil {
		t.Fatalf("import %s: %v", dir, err)
	}
	return res
}

// entries reads every Japanese word entry by its key, without ids.
func entries(t *testing.T, sqlDB *sql.DB) map[string]lexicon.Entry {
	t.Helper()
	rows, err := sqlDB.Query(`SELECT id, ext_key FROM entries WHERE language = 'ja' AND kind = 'word'`)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]int64{}
	for rows.Next() {
		var (
			id  int64
			key string
		)
		if err := rows.Scan(&id, &key); err != nil {
			t.Fatal(err)
		}
		ids[key] = id
	}
	rows.Close()
	out := map[string]lexicon.Entry{}
	for key, id := range ids {
		e, err := lexicon.Store{DB: sqlDB}.Get(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		e.ID = 0
		e.UpdatedAt = time.Time{} // the import's clock, not the entry
		for i := range e.Senses {
			e.Senses[i].ID, e.Senses[i].DictionaryID = 0, 0
		}
		out[key] = *e
	}
	return out
}

// The filtered pack imports with the real importer, reports its gloss
// language, and gives the entries the full multilingual file gives with
// the same glossLanguage.
func TestJMdictImportsLikeTheFullFile(t *testing.T) {
	for _, lang := range []string{"es", "de"} {
		t.Run(lang, func(t *testing.T) {
			dir, _ := build(t, "jmdict", "--src", jmdictFixture, "--lang", lang)
			filtered := dbtest.Open(t)
			res := importPack(t, filtered, dir)
			var gloss string
			if err := filtered.QueryRow(`SELECT gloss_language FROM dictionaries WHERE pack_id = ?`, "jmdict-"+lang).Scan(&gloss); err != nil || gloss != lang {
				t.Errorf("gloss_language = %q (err %v), want %s", gloss, err, lang)
			}
			if res.Skipped != 0 {
				t.Errorf("import of the filtered pack skipped %d entries", res.Skipped)
			}

			full := t.TempDir()
			raw, err := os.ReadFile(jmdictFixture)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(full, "jmdict.xml"), raw, 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(full, "manifest.json"), mustRead(t, filepath.Join(dir, "manifest.json")), 0o644); err != nil {
				t.Fatal(err)
			}
			whole := dbtest.Open(t)
			wres := importPack(t, whole, full)
			if wres.Entries != res.Entries || wres.Senses != res.Senses {
				t.Errorf("full file: %+v, filtered: %+v", wres, res)
			}
			got, want := entries(t, filtered), entries(t, whole)
			if len(got) == 0 || !reflect.DeepEqual(got, want) {
				t.Errorf("filtered entries:\n%+v\nfull file's:\n%+v", got, want)
			}
		})
	}
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestJMdictRefusals(t *testing.T) {
	var out bytes.Buffer
	dir := filepath.Join(t.TempDir(), "p")
	if err := run([]string{"jmdict", "--src", jmdictFixture, "--lang", "fr", "--out", dir}, &out); err == nil {
		t.Error("--lang fr passed")
	}
	noDate := filepath.Join(t.TempDir(), "JMdict")
	os.WriteFile(noDate, []byte(strings.Replace(string(mustRead(t, jmdictFixture)), "<!-- JMdict created: 2026-12-14 -->", "", 1)), 0o644)
	if err := run([]string{"jmdict", "--src", noDate, "--lang", "es", "--out", dir}, &out); err == nil || !strings.Contains(err.Error(), "JMdict created") {
		t.Errorf("a file without its creation date: %v", err)
	}
	english := filepath.Join(t.TempDir(), "JMdict_e")
	os.WriteFile(english, []byte(strings.NewReplacer("xml:lang=\"spa\"", "", "xml:lang=\"ger\"", "").Replace(string(mustRead(t, jmdictFixture)))), 0o644)
	if err := run([]string{"jmdict", "--src", english, "--lang", "es", "--out", dir}, &out); err == nil || !strings.Contains(err.Error(), "no entry has a Spanish gloss") {
		t.Errorf("an English-only file: %v", err)
	}
	full := t.TempDir()
	os.WriteFile(filepath.Join(full, "stale"), nil, 0o644)
	if err := run([]string{"jmdict", "--src", jmdictFixture, "--lang", "es", "--out", full}, &out); err == nil || !strings.Contains(err.Error(), "not empty") {
		t.Errorf("a non-empty --out: %v", err)
	}
}

// LICENSE is the CC BY-SA 4.0 legal code every other CC BY-SA pack ships.
func TestLicenceText(t *testing.T) {
	for _, other := range []string{"../wiktionary/templates/CC-BY-SA-4.0.txt", "../../../plugins/data/jmdict/LICENSE"} {
		b, err := os.ReadFile(other)
		if os.IsNotExist(err) && strings.Contains(other, "plugins") {
			continue // the remote packs are not fetched
		}
		if err != nil || string(b) != packkit.CCBySA4 {
			t.Errorf("the embedded licence differs from %s (err %v)", other, err)
		}
	}
}

func TestHanDeDict(t *testing.T) {
	dir, out := build(t, "handedict", "--src", handedictFixture)
	text := gunzip(t, filepath.Join(dir, "dictionary.txt.gz"))
	want := "# HanDeDict Chinesisch-Deutsches Wörterbuch\n#! version=1\n#! format=ts\n#! charset=UTF-8\n" +
		"#! license=http://creativecommons.org/licenses/by-sa/2.0/de/\n#! date=2011-08-09\n#! publisher=HanDeDict\n" +
		"學校 学校 [xue2 xiao4] /Schule (S)/\n你好 你好 [ni3 hao3] /Hallo/Guten Tag/\n中國 中国 [zhong1 guo2] /China (Eig, Geo)/\n" +
		"電腦 电脑 [dian4 nao3] /Computer (S)/\n"
	if text != want {
		t.Errorf("dictionary.txt =\n%s\nwant\n%s", text, want)
	}
	// The cedict parser reads every line strictly.
	es, err := dict.ParseCedict(strings.NewReader(text))
	if err != nil || len(es) != 4 {
		t.Errorf("ParseCedict: %d entries, %v", len(es), err)
	}
	for _, w := range []string{"CC BY-SA 2.0 DE", "2011-08-09, from the file header", "14 read, 4 entries kept (2 rewritten", "1 not entry lines, 1 without a meaning, 0 not UTF-8", "line 13: \"壞行\""} {
		if !strings.Contains(out, w) {
			t.Errorf("report lacks %q:\n%s", w, out)
		}
	}
	m := readManifest(t, dir)
	for k, v := range map[string]string{"id": "handedict", "name": "HanDeDict", "version": "2011-08-09", "language": "zh",
		"glossLanguage": "de", "format": "cedict", "license": "CC BY-SA 2.0 DE", "attribution": "HanDeDict, https://handedict.zydeo.net/"} {
		if m[k] != v {
			t.Errorf("manifest %s = %q, want %q", k, m[k], v)
		}
	}
	lic := string(mustRead(t, filepath.Join(dir, "LICENSE")))
	if !strings.Contains(lic, "CC BY-SA 2.0 DE") || !strings.Contains(lic, "https://creativecommons.org/licenses/by-sa/2.0/de/") {
		t.Errorf("LICENSE = %s", lic)
	}

	sqlDB := dbtest.Open(t)
	res := importPack(t, sqlDB, dir)
	if res.Skipped != 0 || res.Entries == 0 {
		t.Errorf("import: %+v", res)
	}
	var gloss string
	if err := sqlDB.QueryRow(`SELECT gloss_language FROM dictionaries WHERE pack_id = 'handedict'`).Scan(&gloss); err != nil || gloss != "de" {
		t.Errorf("gloss_language = %q (err %v)", gloss, err)
	}

	again, _ := build(t, "handedict", "--src", handedictFixture)
	sameFiles(t, dir, again)
}

func writeSource(t *testing.T, text string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "handedict.u8")
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestHanDeDictLicenceAndVersion(t *testing.T) {
	const entry = "學校 学校 [xue2 xiao4] /Schule/\n"
	cases := map[string]struct {
		header, version, wantErr, wantLicence, wantVersion string
	}{
		"no licence":     {header: "# HanDeDict\n", version: "2026-12-16", wantErr: "names no Creative Commons licence"},
		"non-commercial": {header: "#! license=https://creativecommons.org/licenses/by-nc-sa/3.0/\n", version: "2026-12-16", wantErr: "not a Creative Commons BY-SA licence"},
		"two licences": {header: "# https://creativecommons.org/licenses/by-sa/2.0/de/\n# https://creativecommons.org/licenses/by-sa/3.0/\n",
			version: "2026-12-16", wantErr: "two licences"},
		"by name, no date": {header: "# Lizenz: Creative Commons Attribution-Share Alike 2.0 Germany\n", version: "2026-12-16",
			wantLicence: "CC BY-SA 2.0 DE", wantVersion: "2026-12-16"},
		"no date, no flag": {header: "#! license=http://creativecommons.org/licenses/by-sa/2.0/de/\n", wantErr: "--version"},
		"another host": {header: "#! license=https://creativecommons.org.example.com/licenses/by-sa/3.0/\n", version: "2026-12-16",
			wantErr: "names no Creative Commons licence"},
		"www host": {header: "#! license=https://www.creativecommons.org/licenses/by-sa/3.0/\n", version: "2026-12-16",
			wantLicence: "CC BY-SA 3.0", wantVersion: "2026-12-16"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "p")
			args := []string{"handedict", "--src", writeSource(t, c.header+entry), "--out", dir}
			if c.version != "" {
				args = append(args, "--version", c.version)
			}
			err := run(args, io.Discard)
			if c.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), c.wantErr) {
					t.Errorf("err = %v, want %q", err, c.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if m := readManifest(t, dir); m["license"] != c.wantLicence || m["version"] != c.wantVersion {
				t.Errorf("manifest = %v", m)
			}
		})
	}
}

func TestUsage(t *testing.T) {
	for _, args := range [][]string{nil, {"other"}, {"jmdict"}, {"handedict", "--src", "x"}, {"jmdict", "extra"}} {
		if err := run(args, io.Discard); err == nil {
			t.Errorf("run %v passed", args)
		}
	}
}
