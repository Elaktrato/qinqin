package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The affix rules lead a form to the nearest word known has, with the
// grammeme of its outermost rule.
func TestAnalyse(t *testing.T) {
	known := map[string]bool{
		"makan": true, "kata": true, "mengatakan": true, "beri": true, "memberi": true, "tulis": true, "sapu": true,
		"ajar": true, "kerja": true, "buku": true, "rumah": true, "lari": true, "ambil": true, "pukul": true, "baca": true,
		"cat": true, "nyanyi": true, "kirim": true, "lihat": true, "dengar": true, "cari": true, "rasa": true,
	}
	for form, want := range map[string]string{
		"memakan":         "makan actv",
		"dimakan":         "makan pssv",
		"dimakannya":      "makan pssv",
		"memberikan":      "memberi ",
		"menulis":         "tulis actv",
		"menyapu":         "sapu actv",
		"mengajar":        "ajar actv",
		"pengajaran":      "ajar ",
		"bekerja":         "kerja ",
		"belajar":         "ajar ",
		"buku-buku":       "buku plur",
		"buku-bukunya":    "buku plur",
		"rumahnya":        "rumah ",
		"berlari-lari":    "lari ",
		"mengambil":       "ambil actv",
		"memukul":         "pukul actv",
		"membaca":         "baca actv",
		"mengecat":        "cat actv",
		"menyanyi":        "nyanyi actv",
		"mengirim":        "kirim actv",
		"melihat":         "lihat actv",
		"mendengarkanlah": "dengar actv",
		"mencarikan":      "cari actv",
		"terasa":          "rasa ",
		"makanan":         "makan ",
		"kumakan":         "makan ",
		"pekerjaan":       "kerja ",
		"pelajar":         "ajar ",
	} {
		as := analyse(form, func(k string) bool { return known[k] })
		var got []string
		for _, a := range as {
			got = append(got, a.root+" "+a.tag)
		}
		if !slices.Contains(got, want) {
			t.Errorf("analyse(%q) = %q, want %q among them", form, got, want)
		}
	}
	// berlari-lari is a repeated action, not a plural.
	for _, a := range analyse("berlari-lari", func(k string) bool { return known[k] }) {
		if a.tag == "plur" {
			t.Errorf("berlari-lari is tagged a plural of %s", a.root)
		}
	}
	if as := analyse("zzqx", func(k string) bool { return known[k] }); len(as) != 0 {
		t.Errorf("analyse(zzqx) = %v, want none", as)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// build writes the dictionary, the form index, the frequency list and the
// gaps from a small extract and list.
func TestBuild(t *testing.T) {
	out := t.TempDir()
	var log bytes.Buffer
	if err := run([]string{"build", "--extract", "testdata/extract.jsonl", "--freq", "testdata/ms_full.txt", "--sense-first", "testdata/sense-first.tsv", "--version", "2026-12-23", "--out", out}, &log); err != nil {
		t.Fatalf("%v\n%s", err, log.String())
	}
	dict := readFile(t, filepath.Join(out, idDictionary, "dictionary.json"))
	var parsed struct {
		Entries []dictLine `json:"entries"`
	}
	if err := json.Unmarshal([]byte(dict), &parsed); err != nil {
		t.Fatal(err)
	}
	glosses := map[string][]string{}
	for _, l := range parsed.Entries {
		glosses[l.Written] = append(glosses[l.Written], l.Glosses...)
	}
	if strings.Contains(dict, "ماکن") {
		t.Error("a Jawi spelling is a headword")
	}
	// sense-first.tsv puts the everyday meaning of buku (book) before Wiktionary's first (a lumpy joint); a line that
	// matches nothing is named in the report.
	if g := glosses["buku"]; len(g) < 2 || !strings.HasPrefix(g[0], "book (") {
		t.Errorf("buku = %q", g)
	}
	if !strings.Contains(log.String(), "1 of 2 sense-first lines applied") || !strings.Contains(log.String(), "match no meaning (the extract changed: review them): zzzz") {
		t.Errorf("the report does not name the sense-first lines:\n%s", log.String())
	}
	// A form-of page says whose form it is and what that word means.
	if g := glosses["dimakan"]; len(g) == 0 || !strings.HasPrefix(g[0], "passive of makan – ") {
		t.Errorf("dimakan = %q", g)
	}
	// The Indonesian-only meaning of bisa ("can") comes after the Malaysian ones, labelled.
	if g := glosses["bisa"]; len(g) < 2 || strings.Contains(g[0], "Indonesia") || !strings.Contains(strings.Join(g, "|"), "(chiefly Indonesia)") {
		t.Errorf("bisa = %q", g)
	}
	forms := readFile(t, filepath.Join(out, idForms, "forms.tsv"))
	for _, row := range []string{"dimakan\tmakan\tverb\tpssv\n", "memakan\tmakan\tverb\tactv\n", "bukunya\tbuku\tnoun\t\n", "menulis\ttulis\tverb\tactv\n"} {
		if !strings.Contains(forms, row) {
			t.Errorf("forms.tsv lacks %q:\n%s", row, forms)
		}
	}
	freq := readFile(t, filepath.Join(out, idFrequency, "freq.csv"))
	lines := strings.Split(strings.TrimSpace(freq), "\n")
	// makan takes its own count and memakan's; the, zzqx and the Indonesian-only word take none.
	if lines[1] != "saya,,1" || lines[2] != "makan,,2" || strings.Contains(freq, "the,") || strings.Contains(freq, "zzqx") {
		t.Errorf("freq.csv:\n%s", freq)
	}
	if !strings.Contains(freq, "buku,,") || !strings.Contains(freq, "bisa,,") {
		t.Errorf("freq.csv misses buku (through bukunya) or bisa (it has Malaysian meanings):\n%s", freq)
	}
	for _, f := range []string{"REPORT.md", "gaps.tsv", idDictionary + "/LICENSE", idForms + "/manifest.json", idFrequency + "/ATTRIBUTION.md"} {
		if _, err := os.Stat(filepath.Join(out, f)); err != nil {
			t.Error(err)
		}
	}
}

// aipack writes the answered gap words, skips the skipped ones and refuses
// a malformed answer.
func TestAIPack(t *testing.T) {
	dir := t.TempDir()
	gaps := filepath.Join(dir, "gaps.tsv")
	answers := filepath.Join(dir, "ai.jsonl")
	if err := os.WriteFile(gaps, []byte("word\trank\tcount\troots\twordnet\npenting\t1\t9\t\timportant\nharry\t2\t8\t\t\nsila\t3\t7\t\tplease\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(answers, []byte(`{"word":"penting","pos":"adj","senses":["important"]}`+"\n"+`{"word":"harry","skip":true,"why":"a name"}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var log bytes.Buffer
	if err := run([]string{"aipack", "--gaps", gaps, "--glosses", answers, "--version", "2026-12-23", "--out", filepath.Join(dir, "pack")}, &log); err != nil {
		t.Fatal(err)
	}
	dict := readFile(t, filepath.Join(dir, "pack", "dictionary.json"))
	if !strings.Contains(dict, `{"written":"penting","key":"penting","kind":"word","pos":["adjective"],"glosses":["important"]}`) || strings.Contains(dict, "harry") {
		t.Errorf("dictionary.json:\n%s", dict)
	}
	if !strings.Contains(log.String(), "1 words with 1 meanings; 1 gap words skipped as no Malay word, 1 not answered yet") {
		t.Errorf("report: %s", log.String())
	}
	if err := os.WriteFile(answers, []byte(`{"word":"penting","pos":"thing","senses":["important"]}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"aipack", "--gaps", gaps, "--glosses", answers, "--version", "2026-12-23", "--out", filepath.Join(dir, "pack2")}, &log); err == nil {
		t.Error("an unknown part of speech is accepted")
	}
}

// A build given the AI's answers still lists the gap words they fill, so
// aipack run on that build's gaps.tsv writes them (CI passes both).
func TestBuildAnsweredKeepsGaps(t *testing.T) {
	dir := t.TempDir()
	answers := filepath.Join(dir, "ai-glosses.jsonl")
	if err := os.WriteFile(answers, []byte(`{"word":"menulis","pos":"verb","senses":["to write"]}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "packs")
	var log bytes.Buffer
	if err := run([]string{"build", "--extract", "testdata/extract.jsonl", "--freq", "testdata/ms_full.txt", "--answered", answers, "--sense-first", "testdata/sense-first.tsv", "--version", "2026-12-23", "--out", out}, &log); err != nil {
		t.Fatalf("%v\n%s", err, log.String())
	}
	if gaps := readFile(t, filepath.Join(out, "gaps.tsv")); !strings.Contains(gaps, "\nmenulis\t") {
		t.Fatalf("gaps.tsv lacks the answered word:\n%s", gaps)
	}
	if err := run([]string{"aipack", "--gaps", filepath.Join(out, "gaps.tsv"), "--glosses", answers, "--version", "2026-12-23", "--out", filepath.Join(dir, "ai")}, &log); err != nil {
		t.Fatalf("%v\n%s", err, log.String())
	}
	if !strings.Contains(readFile(t, filepath.Join(dir, "ai", "dictionary.json")), `"written":"menulis"`) {
		t.Error("ms-en-ai lacks menulis")
	}
}

// The committed sense-first.tsv reads, and every line names a gloss start.
func TestCommittedSenseFirst(t *testing.T) {
	sf, err := readSenseFirst("sense-first.tsv")
	if err != nil {
		t.Fatal(err)
	}
	if len(sf) < 200 || sf["buku"] == "" || sf["teh"] == "" {
		t.Errorf("sense-first.tsv has %d lines; want the reviewed list with buku and teh", len(sf))
	}
}
