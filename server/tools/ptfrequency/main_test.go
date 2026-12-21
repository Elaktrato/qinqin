package main

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite testdata/golden")

func testConfig(t *testing.T) config {
	t.Helper()
	return config{
		words: "testdata/pt-words", rules: "../../../plugins/data/pt-lemma/rules.json", list: "testdata/list.txt", listPin: "testdata/pin.json",
		stoplist: "testdata/stoplist.tsv", spellings: "testdata/spellings.tsv", brazilian: "testdata/brazilian.tsv",
		version: "test", out: t.TempDir(),
	}
}

func TestBuildMatchesGolden(t *testing.T) {
	c := testConfig(t)
	var out bytes.Buffer
	if err := build(c, &out); err != nil {
		t.Fatal(err)
	}
	golden := "testdata/golden"
	if *update {
		if err := os.RemoveAll(golden); err != nil {
			t.Fatal(err)
		}
		if err := os.CopyFS(golden, os.DirFS(c.out)); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{"pt-frequency/manifest.json", "pt-frequency/freq.csv", "pt-frequency/ATTRIBUTION.md", "pt-frequency/LICENSE", "REPORT-frequency.md"} {
		got, err := os.ReadFile(filepath.Join(c.out, f))
		if err != nil {
			t.Fatal(err)
		}
		want, err := os.ReadFile(filepath.Join(golden, f))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s differs from the golden file (go test ./tools/ptfrequency -update):\n%s", f, got)
		}
	}
}

// ranks builds from the test data and returns headword -> rank.
func ranks(t *testing.T) map[string]int {
	t.Helper()
	c := testConfig(t)
	if err := build(c, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(c.out, "pt-frequency/freq.csv"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]int{}
	for i, l := range strings.Split(strings.TrimSpace(string(b)), "\n")[1:] {
		out[strings.Split(l, ",")[0]] = i + 1
	}
	return out
}

func TestFormsCountForTheirWords(t *testing.T) {
	r := ranks(t)
	before := func(a, b string) {
		t.Helper()
		if r[a] == 0 || (r[b] != 0 && r[a] > r[b]) {
			t.Errorf("%s (rank %d) should come before %s (rank %d)", a, r[a], b, r[b])
		}
	}
	// óptimo (3,500) counts for ótimo with ótimo (1,500) and ótimas (100):
	// 5,100, above deixar (4,000 from deixa-me).
	before("ótimo", "deixar")
	// acção (2,700) + ação (1,200) = 3,900 > trem's 2,900.
	before("ação", "trem")
	// pára (spellings.tsv) and paro count for parar, not for the preposition.
	before("parar", "comboio")
	// cadê is Brazilian only (brazilian.tsv) and pt-words does not mark it:
	// no count. ônibus is named too, but pt-words marks it BR: it keeps its rank.
	for _, w := range []string{"óptimo", "acção", "Maria", "caralho", "oh", "pato", "cadê"} {
		if r[w] != 0 {
			t.Errorf("%s has rank %d, want none", w, r[w])
		}
	}
	// Brazilian words keep their rank (a lookup shows it); the Top decks skip them.
	for _, w := range []string{"trem", "ônibus", "pacto", "fazer", "dar", "ver", "pôr", "chamar", "guarda-chuva", "colher", "rosa", "não", "doutor"} {
		if r[w] == 0 {
			t.Errorf("%s has no rank", w)
		}
	}
	if _, ok := r["Rosa"]; ok {
		t.Error("rosa counted for the name Rosa beside the noun")
	}
}

// The clitic split is pt-lemma's (#741): the verb forms its rules read, likelier first; nothing for a word the rules
// do not read.
func TestCliticHosts(t *testing.T) {
	tb, err := readRules("../../../plugins/data/pt-lemma/rules.json")
	if err != nil {
		t.Fatal(err)
	}
	for form, want := range map[string][]string{
		"deixa-me":        {"deixa"},
		"fazê-lo":         {"fazer", "fazez", "fazês"},
		"ajudá-la":        {"ajudar", "ajudaz", "ajudás"},
		"fá-lo":           {"far", "faz", "fás"},
		"pô-lo":           {"pôr", "por", "pôs"},
		"parti-lo":        {"partir", "partiz", "partis"},
		"fazemo-lo":       {"fazemos"},
		"vemo-nos":        {"vemo", "vemos"},
		"dar-lhe-ei":      {"darei"},
		"far-se-ia":       {"faria"},
		"dá-no-lo":        {"dá-nos", "dá"},
		"bem-vindo":       nil,
		"guarda-me-chuva": nil,
		"-me":             nil,
		"me":              nil,
	} {
		if got := cliticHosts(tb, form); !slices.Equal(got, want) {
			t.Errorf("cliticHosts(%q) = %q, want %q", form, got, want)
		}
	}
}

func TestPinMismatchIsRefused(t *testing.T) {
	c := testConfig(t)
	c.list = "testdata/stoplist.tsv"
	if err := build(c, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "the pin says") {
		t.Fatalf("build with another list: %v", err)
	}
}

func TestRunNeedsItsFlags(t *testing.T) {
	if err := run([]string{"--words", "x"}, &bytes.Buffer{}); err == nil {
		t.Fatal("run without --list, --version and --out should fail")
	}
	if err := run([]string{"--words", "x", "--list", "y", "--version", "1", "--out", "z", "extra"}, &bytes.Buffer{}); err == nil {
		t.Fatal("run with an argument should fail")
	}
}

func TestBadFilesAreRefused(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.tsv")
	if err := os.WriteFile(bad, []byte("only-one-column\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := readStoplist(bad); err == nil {
		t.Error("a stoplist line without a reason should be refused")
	}
	if _, err := readSpellings(bad); err == nil {
		t.Error("a spellings line without a word and a reason should be refused")
	}
	if err := os.WriteFile(bad, []byte("a\tx\na\ty\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := readStoplist(bad); err == nil {
		t.Error("a stoplist entry twice should be refused")
	}
	words := filepath.Join(dir, "words")
	if err := os.MkdirAll(words, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{`{"entries":[]}`, `{"entries":[{"written":""}]}`, `not json`} {
		if err := os.WriteFile(filepath.Join(words, "dictionary.json"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := newIndex().addWords(words); err == nil {
			t.Errorf("addWords(%s) should fail", body)
		}
	}
}

// FuzzRank feeds arbitrary list text to the reader: it must never panic,
// and every row it gives is a word of the index.
func FuzzRank(f *testing.F) {
	b, err := os.ReadFile("testdata/list.txt")
	if err != nil {
		f.Fatal(err)
	}
	f.Add(string(b))
	f.Add("a 1\nb -1\n\xff 3\nfazê-lo 9\n-- 1\n-me-- 2\n")
	ix := newIndex()
	if err := ix.addWords("testdata/pt-words"); err != nil {
		f.Fatal(err)
	}
	stop, err := readStoplist("testdata/stoplist.tsv")
	if err != nil {
		f.Fatal(err)
	}
	sp, err := readSpellings("testdata/spellings.tsv")
	if err != nil {
		f.Fatal(err)
	}
	br, err := readBrazilian("testdata/brazilian.tsv")
	if err != nil {
		f.Fatal(err)
	}
	f.Fuzz(func(t *testing.T, list string) {
		var st freqStats
		rows, err := ix.rank(strings.NewReader(list), stop, sp, br, &st)
		if err != nil {
			return // a line over the limit
		}
		for _, r := range rows {
			if len(ix.byWritten[formKey(r.written)]) == 0 || r.count <= 0 {
				t.Fatalf("row %+v is no word of the index", r)
			}
		}
	})
}

// TestCommittedFilesRead reads the reviewed files the build uses by default.
func TestCommittedFilesRead(t *testing.T) {
	stop, err := readStoplist("stoplist.tsv")
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"John", "caralho", "foda-se"} {
		if _, ok := stop.words[w]; !ok {
			t.Errorf("stoplist.tsv lacks the word %s", w)
		}
	}
	for _, f := range []string{"the", "puta", "tradução"} {
		if _, ok := stop.forms[f]; !ok {
			t.Errorf("stoplist.tsv lacks the form %s", f)
		}
	}
	sp, err := readSpellings("spellings.tsv")
	if err != nil {
		t.Fatal(err)
	}
	if sp["pára"] != "parar" || sp["hei-de"] != "haver" {
		t.Errorf("spellings.tsv: pára → %q, hei-de → %q", sp["pára"], sp["hei-de"])
	}
	for _, kept := range []string{"pôde", "pôr", "facto", "contacto", "cor-de-rosa"} {
		if _, ok := sp[kept]; ok {
			t.Errorf("spellings.tsv moves %s, a spelling of today", kept)
		}
	}
	br, err := readBrazilian("brazilian.tsv")
	if err != nil {
		t.Fatal(err)
	}
	if br["cadê"] == "" {
		t.Error("brazilian.tsv lacks cadê")
	}
	for _, w := range []string{"cara", "legal", "banheiro", "garota"} {
		if _, ok := br[w]; ok {
			t.Errorf("brazilian.tsv names %s, which has a pt-PT sense", w)
		}
	}
	if _, err := checkListPin("pin.json", "testdata/list.txt"); err == nil || !strings.Contains(err.Error(), "9531379 bytes") {
		t.Errorf("pin.json should pin the 9,531,379-byte list: %v", err)
	}
}

// pt-words (#736) keeps a noun's and an adjective's plural and feminine forms
// in its grammar attr (docs/contracts/inflection/grammar.json); they count for
// the word, its gender and a contraction's parts do not.
func TestGrammarFormsCount(t *testing.T) {
	dir := t.TempDir()
	dict := `{"entries":[
{"written":"alemão","key":"alemão|adjective","attrs":{"grammar":"{\"pos\":\"adjective\",\"plural\":[\"alemães\"],\"feminine\":[\"alemã\"],\"femininePlural\":[\"alemãs\"]}"}},
{"written":"do","key":"do|contraction","attrs":{"grammar":"{\"pos\":\"contraction\",\"gender\":\"m\",\"parts\":[\"de\",\"o\"]}"}}]}`
	if err := os.WriteFile(filepath.Join(dir, "dictionary.json"), []byte(dict), 0o644); err != nil {
		t.Fatal(err)
	}
	ix := newIndex()
	if err := ix.addWords(dir); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"alemães", "alemã", "alemãs"} {
		if !slices.Equal(ix.forms[f], []int{0}) {
			t.Errorf("%s: %v, want alemão", f, ix.forms[f])
		}
	}
	for _, f := range []string{"de", "o", "m"} {
		if len(ix.forms[f]) != 0 {
			t.Errorf("%s counts for %v", f, ix.forms[f])
		}
	}
}

// pt-forms is one more source of forms (#741): a form counts for the words of its lemma and part of speech; a
// contraction's parts take nothing.
func TestFormsAreFormsOfTheirWords(t *testing.T) {
	ix := newIndex()
	if err := ix.addWords("testdata/pt-words"); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	body := "casinha\tcasa\tnoun\tNOUN,dimin\ncolhi\tcolher\tverb\tVERB,pret,1per,sing\nnão\tque\tpronoun\tCNTR\n"
	if err := os.WriteFile(filepath.Join(dir, "forms.tsv"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := ix.addForms(dir); err != nil {
		t.Fatal(err)
	}
	keys := func(form string) []string {
		var out []string
		for _, i := range ix.forms[formKey(form)] {
			out = append(out, ix.words[i].key)
		}
		return out
	}
	if got := keys("casinha"); !slices.Equal(got, []string{"casa|noun"}) {
		t.Errorf("casinha is a form of %v, want casa|noun", got)
	}
	if got := keys("colhi"); !slices.Equal(got, []string{"colher|verb"}) {
		t.Errorf("colhi is a form of %v, want colher|verb only", got)
	}
	if got := keys("não"); !slices.Equal(got, []string{"não|adv"}) {
		t.Errorf("não is a form of %v: a contraction's part adds nothing", got)
	}
	if err := ix.addForms(t.TempDir()); err == nil {
		t.Error("a directory without forms.tsv must fail")
	}
}
