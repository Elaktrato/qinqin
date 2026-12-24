package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"flag"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/dict"
	"qinqin/internal/freq"
	"qinqin/internal/lemmaforms"
	lexstore "qinqin/internal/lexicon"
	"qinqin/internal/lookup"
	"qinqin/internal/pack"
)

var update = flag.Bool("update", false, "rewrite testdata/golden from the build")

const (
	sampleEN = "testdata/enwiktionary-es.jsonl"
	sampleDE = "testdata/dewiktionary-es.jsonl"
	// The fill-in's extracts: German Wiktionary's German entries, English Wiktionary's English entries.
	sampleDEDE = "testdata/dewiktionary-de.jsonl"
	sampleENEN = "testdata/enwiktionary-en.jsonl"
)

func buildSample(t *testing.T) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "packs")
	var log bytes.Buffer
	err := run([]string{"build", "--enwikt", sampleEN, "--dewikt", sampleDE, "--version", "kaikki-sample", "--out", out,
		"--dewikt-de", sampleDEDE, "--enwikt-en", sampleENEN, "--fill-checks", "fill-checks.tsv",
		"--gloss-overrides", "testdata/gloss-overrides-sample.tsv"}, &log)
	if err != nil {
		t.Fatalf("build: %v\n%s", err, log.String())
	}
	return out
}

func readEntries[T any](t *testing.T, path string) []T {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var f struct{ Entries []T }
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return f.Entries
}

func gunzip(t *testing.T, b []byte) []byte {
	t.Helper()
	zr, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	out, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// TestGolden: the build of the sample is testdata/golden, file for file (the LICENSE files are the CC BY-SA 4.0
// text, checked apart; REPORT.md names the sample's SHA-256, which a changed sample changes).
func TestGolden(t *testing.T) {
	out := buildSample(t)
	golden := "testdata/golden"
	var files []string
	err := filepath.WalkDir(out, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() == "LICENSE" {
			return err
		}
		rel, _ := filepath.Rel(out, path)
		files = append(files, rel)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(files)
	if *update {
		if err := os.RemoveAll(golden); err != nil {
			t.Fatal(err)
		}
	}
	for _, rel := range files {
		got, err := os.ReadFile(filepath.Join(out, rel))
		if err != nil {
			t.Fatal(err)
		}
		// A gzip file is compared by its content (es-forms' forms.tsv.gz: the golden forms.tsv).
		if strings.HasSuffix(rel, ".gz") {
			got, rel = gunzip(t, got), strings.TrimSuffix(rel, ".gz")
		}
		path := filepath.Join(golden, rel)
		if *update {
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, got, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("%s: %v (run with -update after a deliberate change)", rel, err)
			continue
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s differs from the golden file (run with -update after a deliberate change, and read the diff)", rel)
		}
	}
	for _, id := range []string{idWords, idMeaningEN, idMeaningDE, idForms} {
		b, err := os.ReadFile(filepath.Join(out, id, "LICENSE"))
		if err != nil || !strings.Contains(string(b), "Attribution-ShareAlike 4.0 International") {
			t.Errorf("%s/LICENSE: %v", id, err)
		}
	}
}

func words(t *testing.T, out string) map[string]dictLine {
	t.Helper()
	keys := map[string]dictLine{}
	for _, l := range readEntries[dictLine](t, filepath.Join(out, idWords, "dictionary.json")) {
		if _, dup := keys[l.Key]; dup {
			t.Errorf("key %s twice", l.Key)
		}
		keys[l.Key] = l
	}
	return keys
}

func meaningsOf(t *testing.T, out, id string) map[string][][]string {
	t.Helper()
	m := map[string][][]string{}
	for _, l := range readEntries[glossLine](t, filepath.Join(out, id, "glosses.json")) {
		m[l.Key] = l.Senses
	}
	return m
}

func grammarOf(t *testing.T, l dictLine) grammar {
	t.Helper()
	var g grammar
	if err := decodeGrammar(l.Attrs["grammar"], &g); err != nil {
		t.Fatalf("%s: grammar %q: %v", l.Key, l.Attrs["grammar"], err)
	}
	return g
}

// TestWordsAndTables: the IPA of Spain, genders, number forms, varieties, spellings and the conjugation table.
func TestWordsAndTables(t *testing.T) {
	out := buildSample(t)
	ws := words(t, out)
	ipa := func(key string) string {
		var xs []string
		for _, r := range ws[key].Readings {
			xs = append(xs, r.Value)
		}
		return strings.Join(xs, " ")
	}
	for key, want := range map[string]string{
		"decir|verb":       "/deˈθiɾ/", // Spain's distinción, the first of the four
		"casa|noun":        "/ˈkasa/",
		"feliz|adjective":  "/feˈliθ/",
		"che|interjection": "", // only a Latin American pronunciation
		"zebra|noun":       "", // another spelling: its headword has the IPA
	} {
		if got := ipa(key); got != want {
			t.Errorf("IPA of %s = %q, want %q", key, got, want)
		}
	}
	for key, want := range map[string]grammar{
		"casa|noun":         {POS: "noun", Gender: "f", Plural: []string{"casas"}},
		"estudiante|noun":   {POS: "noun", Gender: "common", Plural: []string{"estudiantes"}},
		"mar|noun":          {POS: "noun", Gender: "common", Plural: []string{"mares"}},
		"gafas|noun":        {POS: "noun", Gender: "f", Number: "plural-only"},
		"capital|noun":      {POS: "noun", Gender: "m", Plural: []string{"capitales"}},
		"capital|noun|2":    {POS: "noun", Gender: "f", Plural: []string{"capitales"}},
		"hijo|noun":         {POS: "noun", Gender: "m", Plural: []string{"hijos"}, Feminine: []string{"hija"}, FemininePlural: []string{"hijas"}},
		"hija|noun":         {POS: "noun", Gender: "f", Plural: []string{"hijas"}},
		"feliz|adjective":   {POS: "adjective", Uniform: true, Plural: []string{"felices"}},
		"bonito|adjective":  {POS: "adjective", Plural: []string{"bonitos"}, Feminine: []string{"bonita"}, FemininePlural: []string{"bonitas"}},
		"del|contraction":   {POS: "other", Parts: []string{"de", "el"}},
		"al|contraction":    {POS: "other", Parts: []string{"a", "el"}},
		"hablar|verb":       {POS: "verb"},
		"zebra|noun":        {POS: "noun"},
		"vale|interjection": {POS: "other"},
	} {
		l, ok := ws[key]
		if !ok {
			t.Errorf("no entry %s", key)
			continue
		}
		got, _ := json.Marshal(grammarOf(t, l))
		wantJSON, _ := json.Marshal(want)
		if string(got) != string(wantJSON) {
			t.Errorf("grammar of %s = %s, want %s", key, got, wantJSON)
		}
	}
	for key, want := range map[string][2]string{ // variety, spelling
		"ordenador|noun":    {varietyES, ""}, // its one sense is Spain's
		"computadora|noun":  {varietyLatAm, ""},
		"gafas|noun":        {varietyES, ""},
		"vale|interjection": {varietyES, ""},
		"jugo|noun":         {varietyLatAm, ""}, // the Canaries and Latin America
		"herir|verb":        {"", ""},           // "colloquially chiefly Latam": a preference, not a limit
		"me|pronoun":        {"", ""},           // "accusative of yo" is common Spanish beside a Latin American sense
		"carro|noun":        {"", ""},
		"zebra|noun":        {varietyOld, "cebra"},
		"Iraq|name":         {varietyOld, "Irak"},
		"guiski|noun":       {"", ""}, // its headword (whisky) is not in the extract: a word with its line
	} {
		l := ws[key]
		if l.Attrs["variety"] != want[0] || l.Attrs["spelling"] != want[1] {
			t.Errorf("%s: variety %q spelling %q, want %q %q", key, l.Attrs["variety"], l.Attrs["spelling"], want[0], want[1])
		}
	}
	for _, key := range []string{"Qatar|name", "bonita|adjective", "casas|noun", "dámelo|verb", "dímelo|verb", "estás|unknown"} {
		if _, ok := ws[key]; ok {
			t.Errorf("%s is an entry: misspellings and form pages make none", key)
		}
	}
	var conj map[string]json.RawMessage
	if err := json.Unmarshal([]byte(ws["hablar|verb"].Attrs["conjugation"]), &conj); err != nil {
		t.Fatal(err)
	}
	for slot, want := range map[string]string{
		tensePresent:              `{"1p":["hablamos"],"1s":["hablo"],"2p":["habláis"],"2s":["hablas"],"3p":["hablan"],"3s":["habla"]}`,
		tenseImperfectSubjunctive: `{"1p":["habláramos","hablásemos"],"1s":["hablara","hablase"],"2p":["hablarais","hablaseis"],"2s":["hablaras","hablases"],"3p":["hablaran","hablasen"],"3s":["hablara","hablase"]}`,
		slotImperative:            `{"1p":["hablemos"],"2p":["hablad"],"2s":["habla"],"3p":["hablen"],"3s":["hable"]}`,
		slotNegativeImperative:    `{"1p":["hablemos"],"2p":["habléis"],"2s":["hables"],"3p":["hablen"],"3s":["hable"]}`,
		slotGerund:                `["hablando"]`,
		slotParticiple:            `["hablado"]`,
	} {
		if got := string(conj[slot]); got != want {
			t.Errorf("hablar %s = %s, want %s", slot, got, want)
		}
	}
	// A participle of the Americas only (escripto: Argentina, Uruguay) and an archaic one (scripto) stay out of the
	// table; the form index keeps escripto, which a reader of Argentine text meets.
	var escribir map[string]json.RawMessage
	if err := json.Unmarshal([]byte(ws["escribir|verb"].Attrs["conjugation"]), &escribir); err != nil {
		t.Fatal(err)
	}
	if got := string(escribir[slotParticiple]); got != `["escrito"]` {
		t.Errorf("escribir participle = %s, want only escrito", got)
	}
	fz, err := os.ReadFile(filepath.Join(out, idForms, "forms.tsv.gz"))
	if err != nil {
		t.Fatal(err)
	}
	if forms := string(gunzip(t, fz)); !strings.Contains(forms, "\nescripto\tescribir\t") || strings.Contains(forms, "\nscripto\t") {
		t.Errorf("es-forms: want escripto indexed and the archaic scripto not")
	}
	var llover map[string]map[string][]string
	_ = json.Unmarshal([]byte(ws["llover|verb"].Attrs["conjugation"]), &llover)
	if got := llover[tensePresent]; len(got) != 1 || got["3s"][0] != "llueve" {
		t.Errorf("llover present = %v, want only 3s llueve", got)
	}
}

// TestMeanings: Spain's and common senses first, Latin American ones last with their label; a parent sense kept;
// another spelling's line; the German pages joined and labelled.
func TestMeanings(t *testing.T) {
	out := buildSample(t)
	en := meaningsOf(t, out, idMeaningEN)
	de := meaningsOf(t, out, idMeaningDE)
	for key, want := range map[string][]string{
		"carro|noun":       {"cart", "(Latin America) car", "(Peru) bus"},
		"ordenador|noun":   {"(Spain) computer"},
		"jugo|noun":        {"(Canary Islands, Latin America) juice"},
		"banco|noun":       {"bench", "park bench", "workbench", "bank (institution)"},
		"zebra|noun":       {"obsolete spelling of cebra"},
		"tortilla|noun":    {"tortilla"}, // filled from English Wiktionary's English entries
		"computadora|noun": {"(Latin America) computer"},
		"eso|pronoun":      {"neuter singular of ése; that"}, // a pronoun's form page is an entry too
		"herir|verb":       {"to wound, injure"},             // no Latin America label from a preference head label
		"sobrina|noun":     {"female equivalent of sobrino: niece"},
		// An object pronoun's page names it a form of the subject pronoun: an entry of its own (lo), its case senses
		// kept beside the others (me).
		"lo|pronoun": {"accusative of él and usted; him, it, you (formal)"},
		"lo|article": {"neuter definite article before an adjective used as a noun: the, what is"},
		"me|pronoun": {"(personal) accusative of yo: me", "dative of yo: to me, for me", "(Latin America) Used as an emphatic pronoun or as an expletive."},
	} {
		var got []string
		for _, s := range en[key] {
			got = append(got, s[0])
		}
		if !slices.Equal(got, want) {
			t.Errorf("en %s = %q, want %q", key, got, want)
		}
	}
	for key, want := range map[string][]string{
		"carro|noun":      {"Karren", "(Lateinamerika, umgangssprachlich) Auto"},
		"zebra|noun":      {"veraltete Schreibung von cebra"},
		"estudiante|noun": {"Student"},            // filled from German Wiktionary's German entries
		"ordenador|noun":  {"(Spanien) Computer"}, // the table's label
		"hablar|verb":     {"sprechen"},
	} {
		var got []string
		for _, s := range de[key] {
			got = append(got, s[0])
		}
		if !slices.Equal(got, want) {
			t.Errorf("de %s = %q, want %q", key, got, want)
		}
	}
}

func TestPacksImport(t *testing.T) {
	out := buildSample(t)
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	for _, id := range []string{idWords, idMeaningEN, idMeaningDE} {
		p, err := pack.LoadPack(filepath.Join(out, id))
		if err != nil {
			t.Fatal(err)
		}
		res, err := dict.ImportLexicon(ctx, sqlDB, &p)
		if err != nil {
			t.Fatalf("import %s: %v", id, err)
		}
		if res.Unknown != 0 {
			t.Errorf("%s: %d lines found no word", id, res.Unknown)
		}
	}
	var m struct{ GlossLanguage, Format, Language string }
	b, _ := os.ReadFile(filepath.Join(out, idMeaningDE, "manifest.json"))
	if err := json.Unmarshal(b, &m); err != nil || m.GlossLanguage != "de" || m.Format != "glosses-json" || m.Language != "es" {
		t.Errorf("%s manifest = %+v (%v)", idMeaningDE, m, err)
	}
	b, _ = os.ReadFile(filepath.Join(out, idMeaningEN, "manifest.json"))
	m.GlossLanguage = ""
	if err := json.Unmarshal(b, &m); err != nil || m.GlossLanguage != "" {
		t.Errorf("%s manifest = %+v (%v): an English pack states no glossLanguage", idMeaningEN, m, err)
	}
}

// TestFormsInstallAndLookup: es-forms installs, and a lookup leads a form to its word with the form's name.
func TestFormsInstallAndLookup(t *testing.T) {
	out := buildSample(t)
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	for _, id := range []string{idWords, idMeaningEN} {
		p, err := pack.LoadPack(filepath.Join(out, id))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := dict.ImportLexicon(ctx, sqlDB, &p); err != nil {
			t.Fatalf("import %s: %v", id, err)
		}
	}
	p, err := pack.LoadPack(filepath.Join(out, idForms))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lemmaforms.Import(ctx, sqlDB, p); err != nil {
		t.Fatalf("import %s: %v", idForms, err)
	}
	t.Cleanup(func() { lemmaforms.SetLive() })
	s := lookup.Service{Lexicon: lexstore.Store{DB: sqlDB}, Freq: freq.Store{DB: sqlDB}, DB: sqlDB}
	for _, c := range []struct {
		text   string
		offset int
		want   []string // term: reasons
	}{
		{"Yo fui allí.", 3, []string{"ir: preterite 1st person singular", "ser: preterite 1st person singular"}},
		// The pronouns joined to the verb (lookup encliticProbes): dar, then me and lo.
		{"¡Dámelo!", 2, []string{"dar: pronoun me; pronoun lo; imperative 2nd person singular", "me: attached pronoun", "lo: attached pronoun"}},
		{"Vos hablás.", 4, []string{"hablar: present 2nd person singular"}},
		{"la casa del pueblo", 8, []string{"del: ", "de: part of a contraction", "el: part of a contraction"}},
		{"las casas", 4, []string{"casa: plural", "casar: present 2nd person singular"}},
		{"una niña bonita", 9, []string{"bonito: feminine singular"}},
	} {
		rs, err := s.Lookup(ctx, "es", c.text, c.offset, nil)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, r := range rs {
			got = append(got, r.Term+": "+strings.Join(r.Reasons, "; "))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("Lookup(%q, %d) = %q, want %q", c.text, c.offset, got, c.want)
		}
	}
}

func TestBuildRefusesAnotherExtract(t *testing.T) {
	empty := filepath.Join(t.TempDir(), "empty.jsonl")
	if err := os.WriteFile(empty, []byte("{\"word\":\"Haus\",\"lang_code\":\"de\"}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"build", "--enwikt", empty, "--dewikt", sampleDE, "--version", "v", "--out", t.TempDir()}, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "no Spanish entry") {
		t.Errorf("an extract without Spanish: %v", err)
	}
}

// FuzzReadExtract: any extract line reads without a panic, through every step of the build, and the form index it
// writes the server's reader accepts.
func FuzzReadExtract(f *testing.F) {
	for _, p := range []string{sampleEN, sampleDE} {
		b, err := os.ReadFile(p)
		if err != nil {
			f.Fatal(err)
		}
		for _, line := range bytes.Split(b, []byte("\n")) {
			f.Add(line)
		}
	}
	f.Fuzz(func(t *testing.T, line []byte) {
		lx := newLexicon()
		var st readStats
		_ = readExtract(bytes.NewReader(line), lx.addEnglish, &st)
		lx.resolveSpellings()
		lx.readIPA()
		_ = readExtract(bytes.NewReader(line), lx.addGerman, &st)
		lx.finish()
		lx.assignKeys()
		_ = dictionary(lx)
		_ = meanings(lx, "en", &meaningStats{})
		_ = meanings(lx, "de", &meaningStats{})
		data := formsFile(lx, &formsStats{})
		if _, err := lemmaforms.Scan("es", bytes.NewReader(data), func(lemmaforms.Row) error { return nil }); err != nil {
			t.Fatalf("the reader refuses what the builder wrote: %v\n%s", err, data)
		}
	})
}
