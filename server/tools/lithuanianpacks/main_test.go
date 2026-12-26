package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/lang"
	"qinqin/internal/lemmaforms"
	"qinqin/tools/internal/packkit"
)

// buildFixture runs build on testdata's extracts (excerpts of kaikki.org's English and German Wiktionary extracts).
func buildFixture(t *testing.T) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "out")
	if err := run([]string{"build", "--enwikt", "testdata/en.jsonl", "--dewikt", "testdata/de.jsonl", "--version", "test", "--out", out,
		"--ai-gaps", "testdata/ai-gaps.jsonl", "--ai-de", "testdata/ai-de.jsonl", "--gloss-overrides", "testdata/gloss-overrides.tsv"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	return out
}

func readLines[T any](t *testing.T, path string) map[string]T {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Entries []json.RawMessage `json:"entries"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	out := map[string]T{}
	for _, raw := range f.Entries {
		var k struct {
			Key string `json:"key"`
		}
		var v T
		if err := json.Unmarshal(raw, &k); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Fatal(err)
		}
		out[k.Key] = v
	}
	return out
}

func TestBuildWords(t *testing.T) {
	out := buildFixture(t)
	words := readLines[dictLine](t, filepath.Join(out, idWords, "dictionary.json"))
	if _, ok := words["vaiko|noun"]; ok {
		t.Error("vaiko, a form page, became an entry")
	}
	for key, stressed := range map[string]string{"namas|noun": "nãmas", "eiti|verb": "eĩti", "ir|conjunction": "ir̃", "geras|adjective": "gẽras"} {
		w, ok := words[key]
		if !ok {
			t.Errorf("%s: missing", key)
			continue
		}
		if len(w.Readings) != 1 || w.Readings[0].Type != lang.ReadingStress || w.Readings[0].Value != stressed {
			t.Errorf("%s: readings %v, want stress %s", key, w.Readings, stressed)
		}
		if lang.StripReading("lt", w.Readings[0].Value) != w.Written {
			t.Errorf("%s: the reading is not the headword with marks", key)
		}
	}
	if g := words["namas|noun"].Attrs["grammar"]; g != `{"pos":"noun","gender":"m"}` {
		t.Errorf("namas grammar %s", g)
	}
	var decl map[string]map[string][]string
	if err := json.Unmarshal([]byte(words["namas|noun"].Attrs["declension"]), &decl); err != nil {
		t.Fatal(err)
	}
	if got := decl["plural"]["locative"]; len(got) != 1 || got[0] != "namuosè" {
		t.Errorf("namas locative plural %v", got)
	}
	if got := decl["singular"]["vocative"]; len(got) != 1 || got[0] != "nãme" {
		t.Errorf("namas vocative singular %v", got)
	}
	if err := json.Unmarshal([]byte(words["geras|adjective"].Attrs["declension"]), &decl); err != nil {
		t.Fatal(err)
	}
	if got := decl["feminine"]["nominative"]; len(got) != 1 || got[0] != "gerà" {
		t.Errorf("geras feminine nominative %v (the definite form stays out of the table)", got)
	}
	if _, ok := decl["masculine-plural"]; !ok {
		t.Errorf("geras has no masculine-plural column: %v", decl)
	}
	var conj map[string]map[string][]string
	if err := json.Unmarshal([]byte(words["eiti|verb"].Attrs["conjugation"]), &conj); err != nil {
		t.Fatal(err)
	}
	for tense, want := range map[string]string{"present": "einù", "past": "ėjaũ", "past-frequentative": "eĩdavau", "future": "eĩsiu", "conditional": "eĩčiau"} {
		if got := conj[tense]["1s"]; len(got) == 0 || got[0] != want {
			t.Errorf("eiti %s 1s %v, want %s", tense, got, want)
		}
	}
	if got := conj["imperative"]["2s"]; len(got) == 0 || got[0] != "eĩk" {
		t.Errorf("eiti imperative 2s %v", got)
	}
	if !strings.Contains(words["labai|adverb"].Attrs["comparison"], "labiaũ") {
		t.Errorf("labai comparison %q", words["labai|adverb"].Attrs["comparison"])
	}
	if _, ok := words["katė|noun"]; !ok {
		t.Error("katė, only in German Wiktionary, is missing")
	}
}

func TestBuildMeanings(t *testing.T) {
	out := buildFixture(t)
	en := readLines[glossLine](t, filepath.Join(out, idMeaningEN, "glosses.json"))
	if s := en["eiti|verb"].Senses; len(s) == 0 || s[0][0] != "to go" {
		t.Errorf("eiti senses %v", s)
	}
	de := readLines[glossLine](t, filepath.Join(out, idMeaningDE, "glosses.json"))
	if _, ok := de["namas|noun"]; !ok {
		t.Error("namas has no German meaning")
	}
	if _, ok := de["katė|noun"]; !ok {
		t.Error("katė has no German meaning")
	}
	m, err := os.ReadFile(filepath.Join(out, idMeaningDE, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(m, []byte(`"glossLanguage": "de"`)) {
		t.Errorf("the German pack's manifest has no glossLanguage: %s", m)
	}
}

func TestBuildForms(t *testing.T) {
	out := buildFixture(t)
	f, err := os.Open(filepath.Join(out, idForms, lemmaforms.FileGz))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	rows := map[string][]lemmaforms.Row{}
	if _, err := lemmaforms.Scan("lt", zr, func(r lemmaforms.Row) error {
		rows[r.Form] = append(rows[r.Form], r)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	has := func(form, lemma, tags, stressed string) {
		t.Helper()
		for _, r := range rows[form] {
			if r.Lemma == lemma && strings.Join(r.Tags, ",") == tags && r.Stressed == stressed {
				return
			}
		}
		t.Errorf("no row %s → %s %s %s; rows %v", form, lemma, tags, stressed, rows[form])
	}
	has("vaiko", "vaikas", "gent,sing", "vaĩko")
	has("ėjo", "eiti", "past,3per,sing", "ė̃jo")
	has("eidavau", "eiti", "freq,1per,sing", "eĩdavau")
	has("namuose", "namas", "loc2,plur", "namuosè")
	has("geroji", "geras", "nomn,femn,sing", "geróji")
	has("geresnis", "geras", "COMP,nomn,masc,sing", "gerèsnis")
	has("geriausias", "geras", "Supr,nomn,masc,sing", "geriáusias")
	for _, r := range rows["geresnis"] {
		if !slices.Contains(r.Tags, "COMP") {
			t.Errorf("geresnis indexed as a positive form: %v", r)
		}
	}
}

// TestTablesContract: the fixture's Lithuanian cases are the attrs build writes for those entries of the test extract
// (docs/contracts/inflection/tables.json, the cases with an ltKey).
func TestTablesContract(t *testing.T) {
	b, err := os.ReadFile("../../../docs/contracts/inflection/tables.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Cases []struct {
			Name  string            `json:"name"`
			LtKey string            `json:"ltKey"`
			Attrs map[string]string `json:"attrs"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(b, &fixture); err != nil {
		t.Fatal(err)
	}
	words := readLines[dictLine](t, filepath.Join(buildFixture(t), idWords, "dictionary.json"))
	n := 0
	for _, c := range fixture.Cases {
		if c.LtKey == "" {
			continue
		}
		n++
		w, ok := words[c.LtKey]
		if !ok {
			t.Errorf("%s: no entry %s", c.Name, c.LtKey)
			continue
		}
		for k, v := range c.Attrs {
			if w.Attrs[k] != v {
				t.Errorf("%s: attr %s\n got %s\nwant %s", c.Name, k, w.Attrs[k], v)
			}
		}
	}
	if n == 0 {
		t.Error("the fixture has no Lithuanian case")
	}
}

func TestFrequency(t *testing.T) {
	out := buildFixture(t)
	dir := t.TempDir()
	list := filepath.Join(dir, "lt_full.txt")
	// vaiko is a form of vaikas; nežinau no word (no žinoti here); nėjo is ne + ėjo, of eiti; ir a headword.
	if err := os.WriteFile(list, []byte("ir 100\nvaiko 40\nvaikas 30\nnėjo 20\nnežinau 10\nbad line here\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	size, sum, err := packkit.FileSHA256(list)
	if err != nil {
		t.Fatal(err)
	}
	pin := filepath.Join(dir, "pin.json")
	pinJSON := `{"repository":"r","commit":"0123456789","path":"p","bytes":` + strconv.FormatInt(size, 10) + `,"sha256":"` + sum + `","licence":"CC BY-SA 4.0"}`
	if err := os.WriteFile(pin, []byte(pinJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"frequency", "--packs", out, "--list", list, "--list-pin", pin, "--version", "test", "--out", out}, io.Discard); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(out, idFrequency, "freq.csv"))
	if err != nil {
		t.Fatal(err)
	}
	want := "term,reading,rank\nir,ir̃,1\nvaikas,vaĩkas,2\neiti,eĩti,3\n"
	if string(b) != want {
		t.Errorf("freq.csv:\n%s\nwant:\n%s", b, want)
	}
	if err := os.WriteFile(list, []byte("ir 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"frequency", "--packs", out, "--list", list, "--list-pin", pin, "--version", "test", "--out", t.TempDir()}, io.Discard); err == nil {
		t.Error("a list that differs from its pin was read")
	}
}

func TestBuildAI(t *testing.T) {
	out := buildFixture(t)
	words := readLines[dictLine](t, filepath.Join(out, idWordsAI, "dictionary.json"))
	if len(words) != 3 || words["na|particle"].Written != "na" || words["pamiršti|verb"].Written != "pamiršti" || words["pareiti|verb"].Written != "pareiti" {
		t.Errorf("lt-words-ai %v, want na, pamiršti and pareiti (vaikas is Wiktionary's, saša a name)", words)
	}
	en := readLines[glossLine](t, filepath.Join(out, idMeaningENAI, "glosses.json"))
	if s := en["pamiršti|verb"].Senses; len(s) != 1 || s[0][0] != "to forget" {
		t.Errorf("lt-en-ai pamiršti %v", s)
	}
	de := readLines[glossLine](t, filepath.Join(out, idMeaningDEAI, "glosses.json"))
	if s := de["geras|adjective"].Senses; len(s) != 1 || s[0][0] != "gut" {
		t.Errorf("lt-de-ai geras %v (German Wiktionary has no geras in the test extract)", s)
	}
	if _, ok := de["namas|noun"]; ok {
		t.Error("lt-de-ai gives namas, which German Wiktionary already has, a meaning")
	}
	if _, ok := de["na|particle"]; !ok {
		t.Error("lt-de-ai has no na")
	}
	f, err := os.Open(filepath.Join(out, idFormsAI, lemmaforms.FileGz))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	if _, err := lemmaforms.Scan("lt", zr, func(r lemmaforms.Row) error {
		got = append(got, r.Form+">"+r.Lemma)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	// The AI's forms, then pareiti's, derived from eiti's table (parėjau's untagged row replaced), then the negated
	// forms of pamiršti, which has no table.
	all := strings.Join(got, " ")
	if !strings.HasPrefix(all, "vaikai>vaikas pamiršau>pamiršti pamiršk>pamiršti pareinu>pareiti ") || strings.Count(" "+all+" ", " parėjau>pareiti ") != 1 ||
		!strings.HasSuffix(all, " nepamiršau>pamiršti nepamiršti>pamiršti nepamiršk>pamiršti") {
		t.Errorf("lt-forms-ai (%d rows) %.400s … %s", len(got), all, all[max(0, len(all)-200):])
	}
}

func TestPageGrams(t *testing.T) {
	for _, c := range []struct {
		tags []string
		want string
	}{
		{[]string{"form-of", "first-person", "singular", "subjunctive"}, "cond,1per,sing"},
		{[]string{"form-of", "past", "frequentative", "third-person", "singular"}, "freq,3per,sing"},
		{[]string{"active", "form-of", "imperative", "present", "singular", "second-person"}, "impr,2per,sing"},
		{[]string{"form-of", "future", "third-person", "singular", "plural"}, "futr,3per"},
		{[]string{"form-of", "negative", "third-person"}, "neg,3per"},
		{[]string{"participle", "past", "frequentative", "active"}, "PRTF,freq,actv"},
	} {
		if got := strings.Join(pageGrams(c.tags), ","); got != c.want {
			t.Errorf("pageGrams(%v) = %q, want %q", c.tags, got, c.want)
		}
	}
}

func TestGermanCaseFormGlosses(t *testing.T) {
	for g, want := range map[string]bool{
		"Personalpronomen 2. Person Singular Dativ":                  true,
		"Dativ Singular des Pronomens aš":                            true,
		"[1] Singular Maskulinum Genitiv des Personalpronomens jis":  true,
		"Personalpronomen 3. Person Plural Femininum Nominativ: sie": false,
		"Haus": false,
	} {
		if got := deCaseForm.MatchString(g); got != want {
			t.Errorf("deCaseForm(%q) = %v, want %v", g, got, want)
		}
	}
	if got := dePerson("Imperfekt der Wiederholung 1. Person Singular"); !slices.Contains(got, "frequentative") {
		t.Errorf("dePerson(Wiederholung) = %v", got)
	}
	if _, _, ok := gloss(kSense{Glosses: []string{"mit Genitiv:"}}, "de"); ok {
		t.Error(`"mit Genitiv:" kept as a German sense`)
	}
	if got := dePerson("2. Person Singular Imperativ Präsens Aktiv des Verbs eiti"); !slices.Equal(got, []string{"second-person", "present", "singular"}) {
		t.Errorf("dePerson = %v", got)
	}
}

func TestConjugationForms(t *testing.T) {
	var e kEntry
	for i := range 36 {
		f := "f" + strconv.Itoa(i)
		if i == 30 {
			f = "-"
		}
		e.Forms = append(e.Forms, kForm{Form: f, Tags: []string{"error-unrecognized-form"}, Source: "conjugation"})
	}
	tpl := conjugationForms(e)
	if tpl == nil || tpl.arg("30") != "f29" || tpl.arg("31") != "f31" || tpl.arg("35") != "f35" {
		t.Fatalf("conjugationForms = %v", tpl)
	}
	e.Forms = e.Forms[:35]
	if conjugationForms(e) != nil {
		t.Error("a table of 35 cells placed")
	}
}

func TestAdjectiveNocompDefinite(t *testing.T) {
	args := map[string]any{}
	for i := 1; i <= 57; i++ {
		args[strconv.Itoa(i)] = "a" + strconv.Itoa(i)
	}
	args["29"] = "neuter"
	e := kEntry{InflectionTemplates: []kTemplate{{Name: "lt-decl-adj-nocomp", Args: args}}}
	_, cells, ok := adjectiveDeclension(e)
	if !ok {
		t.Fatal("nocomp template not read")
	}
	for _, c := range cells {
		if c.form == "neuter" {
			t.Errorf("the neuter indexed as %v", c.tags)
		}
		if c.form == "a30" && strings.Join(c.tags, ",") != "nomn,masc,sing" {
			t.Errorf("the first definite form tagged %v", c.tags)
		}
	}
}
