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
	sampleEN = "testdata/enwiktionary-fr.jsonl"
	sampleDE = "testdata/dewiktionary-fr.jsonl"
	// The fill-in's extracts: German Wiktionary's German entries, English Wiktionary's English entries.
	sampleDEDE = "testdata/dewiktionary-de.jsonl"
	sampleENEN = "testdata/enwiktionary-en.jsonl"
)

func buildSample(t *testing.T) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "packs")
	var log bytes.Buffer
	err := run([]string{"build", "--language", "fr", "--enwikt", sampleEN, "--dewikt", sampleDE, "--version", "kaikki-sample", "--out", out,
		"--dewikt-de", sampleDEDE, "--enwikt-en", sampleENEN, "--fill-checks", "fill-checks-fr.tsv",
		"--gloss-overrides", "testdata/gloss-overrides-sample.tsv"}, &log)
	if err != nil {
		t.Fatalf("build: %v\n%s", err, log.String())
	}
	return out
}

// buildItalianSample builds the Italian sample (no fill extracts: the fill's rules are French's tests').
func buildItalianSample(t *testing.T) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "packs")
	var log bytes.Buffer
	err := run([]string{"build", "--language", "it", "--enwikt", "testdata/enwiktionary-it.jsonl", "--dewikt", "testdata/dewiktionary-it.jsonl",
		"--version", "kaikki-sample", "--out", out, "--gloss-overrides", ""}, &log)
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
	checkGolden(t, buildSample(t), "testdata/golden", french)
}

// TestGoldenItalian: the build of the Italian sample is testdata/golden-it, the same way.
func TestGoldenItalian(t *testing.T) {
	checkGolden(t, buildItalianSample(t), "testdata/golden-it", italian)
}

func checkGolden(t *testing.T, out, golden string, lg *language) {
	t.Helper()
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
		// A gzip file is compared by its content (fr-forms' forms.tsv.gz: the golden forms.tsv).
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
	for _, id := range []string{lg.idWords(), lg.idMeaningEN(), lg.idMeaningDE(), lg.idForms()} {
		b, err := os.ReadFile(filepath.Join(out, id, "LICENSE"))
		if err != nil || !strings.Contains(string(b), "Attribution-ShareAlike 4.0 International") {
			t.Errorf("%s/LICENSE: %v", id, err)
		}
	}
}

func words(t *testing.T, out string) map[string]dictLine {
	t.Helper()
	keys := map[string]dictLine{}
	for _, l := range readEntries[dictLine](t, filepath.Join(out, french.idWords(), "dictionary.json")) {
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

// TestWordsAndTables: the IPA of France, genders, number forms, varieties and the conjugation table.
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
		"bonjour|interjection": "/bɔ̃.ʒuʁ/", // the untagged phonemic line, not France's narrow [bõ.ʒuə̯ʁ] nor Quebec's
		"char|noun":            "/ʃaʁ/",     // not Quebec's /ʃɑʁ/
		"le|article":           "/lə/",      // not the line tagged Paris, /lø/
		"taco|noun":            "[tako]",    // a word only German Wiktionary has: its IPA
	} {
		if got := ipa(key); got != want {
			t.Errorf("IPA of %s = %q, want %q", key, got, want)
		}
	}
	for key, want := range map[string]grammar{
		"chien|noun":       {POS: "noun", Gender: "m", Plural: []string{"chiens"}, Feminine: []string{"chienne"}},
		"actrice|noun":     {POS: "noun", Gender: "f", Plural: []string{"actrices"}}, // a female equivalent's page: an entry
		"élève|noun":       {POS: "noun", Gender: "common", Plural: []string{"élèves"}},
		"gens|noun":        {POS: "noun", Gender: "m", Number: "plural-only"},
		"livre|noun":       {POS: "noun", Gender: "m", Plural: []string{"livres"}},
		"livre|noun|2":     {POS: "noun", Gender: "f", Plural: []string{"livres"}},
		"œil|noun":         {POS: "noun", Gender: "m", Plural: []string{"yeux", "œils"}},
		"beau|adjective":   {POS: "adjective", Plural: []string{"beaux"}, Feminine: []string{"belle"}, FemininePlural: []string{"belles"}},
		"facile|adjective": {POS: "adjective", Uniform: true, Plural: []string{"faciles"}},
		"du|contraction":   {POS: "other", Parts: []string{"de", "le"}},
		"au|contraction":   {POS: "other", Parts: []string{"à", "le"}},
		"parler|verb":      {POS: "verb"},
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
		"magasiner|verb": {"regional", ""}, // every sense is Quebec's
		"ognon|noun":     {"", "oignon"},   // the 1990 reform's spelling, linked though the source gives no alt_of
		"cuiller|noun":   {"", "cuillère"},
		"char|noun":      {"", ""},
	} {
		l := ws[key]
		if l.Attrs["variety"] != want[0] || l.Attrs["spelling"] != want[1] {
			t.Errorf("%s: variety %q spelling %q, want %q %q", key, l.Attrs["variety"], l.Attrs["spelling"], want[0], want[1])
		}
	}
	for _, key := range []string{"acceuil|noun", "belle|adjective", "yeux|noun", "rentrée|verb", "rentré|verb", "dog|noun", "a|character"} {
		if _, ok := ws[key]; ok {
			t.Errorf("%s is an entry: misspellings, form pages, other languages and letters make none", key)
		}
	}
	conj := func(key string) map[string]json.RawMessage {
		var c map[string]json.RawMessage
		if err := json.Unmarshal([]byte(ws[key].Attrs["conjugation"]), &c); err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		return c
	}
	parler := conj("parler|verb")
	for slot, want := range map[string]string{
		tensePresent:              `{"1p":["parlons"],"1s":["parle"],"2p":["parlez"],"2s":["parles"],"3p":["parlent"],"3s":["parle"]}`,
		tensePreterite:            `{"1p":["parlâmes"],"1s":["parlai"],"2p":["parlâtes"],"2s":["parlas"],"3p":["parlèrent"],"3s":["parla"]}`, // the passé simple
		tenseImperfectSubjunctive: `{"1p":["parlassions"],"1s":["parlasse"],"2p":["parlassiez"],"2s":["parlasses"],"3p":["parlassent"],"3s":["parlât"]}`,
		slotImperative:            `{"1p":["parlons"],"2p":["parlez"],"2s":["parle"]}`,
		slotGerund:                `["parlant"]`,
		slotParticiple:            `["parlé"]`,
		slotAuxiliary:             `["avoir"]`,
	} {
		if got := string(parler[slot]); got != want {
			t.Errorf("parler %s = %s, want %s", slot, got, want)
		}
	}
	// A pronominal verb's table writes its pronoun before the forms ("m'absente", "nous absentons", "s'être"): the cells
	// and the auxiliary go without it.
	absenter := conj("absenter|verb")
	for slot, want := range map[string]string{
		tensePresent:  `{"1p":["absentons"],"1s":["absente"],"2p":["absentez"],"2s":["absentes"],"3p":["absentent"],"3s":["absente"]}`,
		slotGerund:    `["absentant"]`,
		slotAuxiliary: `["être"]`,
	} {
		if got := string(absenter[slot]); got != want {
			t.Errorf("absenter %s = %s, want %s", slot, got, want)
		}
	}
	if got := string(conj("aller|verb")[slotAuxiliary]); got != `["être"]` {
		t.Errorf("aller auxiliary = %s, want être", got)
	}
	var pleuvoir map[string]map[string][]string
	_ = json.Unmarshal([]byte(ws["pleuvoir|verb"].Attrs["conjugation"]), &pleuvoir)
	if got := pleuvoir[tensePresent]; len(got) != 2 || got["3s"][0] != "pleut" || got["3p"][0] != "pleuvent" {
		t.Errorf("pleuvoir present = %v, want only 3s pleut and 3p pleuvent", got)
	}
}

// TestMeanings: the taught variety's and common senses first, regional ones last with their label (or the region the
// gloss names); a female equivalent's and a pronoun form's pages as entries; the German pages joined; the fills.
func TestMeanings(t *testing.T) {
	out := buildSample(t)
	en := meaningsOf(t, out, french.idMeaningEN())
	de := meaningsOf(t, out, french.idMeaningDE())
	for key, want := range map[string][]string{
		"char|noun":            {"chariot, carriage", "(parade) float", "(military) tank", "(North America) car, automobile", "(Louisiana) train", "(Louisiana, Missouri) train car, coach"},
		"bonjour|interjection": {"good day; good afternoon", "(North America) goodbye"},
		"eux|pronoun":          {"disjunctive form of ils; them"},
		"actrice|noun":         {"actress"},
		"pognon|noun":          {"(slang) dough, dosh, cash (money)"}, // the gloss override
		"taco|noun":            {"taco"},                              // filled from English Wiktionary's English entries
		"ognon|noun":           {"spelling of the 1990 reform of oignon"},
		"cuiller|noun":         {"alternative spelling of cuillère"},
		"magasiner|verb":       {"(Canada, Quebec, intransitive) to shop; to go shopping.", "(Canada, Quebec, intransitive) to shop around; to compare products, services, prices, or terms before making a purchase or commitment.", "(Canada, Quebec, transitive) to shop for; to seek out, compare, or evaluate products or services before purchasing or selecting them.", "(Canada, Quebec, reflexive) to shop for oneself; to seek out or obtain something for oneself by shopping around."},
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
		"livre|noun":  {"Buch, das"}, // the override's removal and first addition; the second livre's senses are their own
		"pognon|noun": {"Geld"},      // filled from German Wiktionary's German entries
		"parler|verb": {"sprechen, reden"},
		"élève|noun":  {"der Schüler", "die Schülerin"},
		"fute|noun":   {"Hose, Buxe"}, // a word only German Wiktionary has
	} {
		var got []string
		for _, s := range de[key] {
			got = append(got, s[0])
		}
		if !slices.Equal(got, want) {
			t.Errorf("de %s = %q, want %q", key, got, want)
		}
	}
	if _, ok := de["déjeuner|noun"]; ok {
		t.Errorf("de déjeuner: Frühstück is only the other regions' meaning; the fill holds it back")
	}
}

func TestPacksImport(t *testing.T) {
	out := buildSample(t)
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	for _, id := range []string{french.idWords(), french.idMeaningEN(), french.idMeaningDE()} {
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
	b, _ := os.ReadFile(filepath.Join(out, french.idMeaningDE(), "manifest.json"))
	if err := json.Unmarshal(b, &m); err != nil || m.GlossLanguage != "de" || m.Format != "glosses-json" || m.Language != "fr" {
		t.Errorf("%s manifest = %+v (%v)", french.idMeaningDE(), m, err)
	}
	b, _ = os.ReadFile(filepath.Join(out, french.idMeaningEN(), "manifest.json"))
	m.GlossLanguage = ""
	if err := json.Unmarshal(b, &m); err != nil || m.GlossLanguage != "" {
		t.Errorf("%s manifest = %+v (%v): an English pack states no glossLanguage", french.idMeaningEN(), m, err)
	}
}

// TestFormsInstallAndLookup: fr-forms installs, and a lookup leads a form to its word with the form's name.
func TestFormsInstallAndLookup(t *testing.T) {
	out := buildSample(t)
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	for _, id := range []string{french.idWords(), french.idMeaningEN()} {
		p, err := pack.LoadPack(filepath.Join(out, id))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := dict.ImportLexicon(ctx, sqlDB, &p); err != nil {
			t.Fatalf("import %s: %v", id, err)
		}
	}
	p, err := pack.LoadPack(filepath.Join(out, french.idForms()))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lemmaforms.Import(ctx, sqlDB, p); err != nil {
		t.Fatalf("import %s: %v", french.idForms(), err)
	}
	t.Cleanup(func() { lemmaforms.SetLive() })
	s := lookup.Service{Lexicon: lexstore.Store{DB: sqlDB}, Freq: freq.Store{DB: sqlDB}, DB: sqlDB}
	for _, c := range []struct {
		text   string
		offset int
		want   []string // term: reasons
	}{
		{"Nous parlons.", 6, []string{"parler: present 1st person plural / imperative 1st person plural"}},
		{"Il parla.", 4, []string{"parler: preterite 3rd person singular"}},
		{"le chien du voisin", 9, []string{"du: ", "du: ", "de: part of a contraction", "le: part of a contraction"}}, // the contraction and the partitive article
		{"les yeux bleus", 5, []string{"œil: plural"}},
		{"une belle maison", 5, []string{"beau: feminine singular"}},
	} {
		rs, err := s.Lookup(ctx, "fr", c.text, c.offset, nil)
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

// TestAgreeingParticiples: a page of an agreeing past participle (rentrée: "feminine singular of rentré") names the
// participle, no word of its own: the form index leads it to the verb.
func TestAgreeingParticiples(t *testing.T) {
	out := buildSample(t)
	fz, err := os.ReadFile(filepath.Join(out, french.idForms(), "forms.tsv.gz"))
	if err != nil {
		t.Fatal(err)
	}
	forms := string(gunzip(t, fz))
	for _, want := range []string{"rentrée\trentrer\tverb\tPCP,femn,sing\n", "parlé\tparler\tverb\tPCP,masc,sing\n"} {
		if !strings.Contains(forms, want) {
			t.Errorf("fr-forms lacks %q", want)
		}
	}
}

// TestTenseOf: a present participle that is no gerund (Italian parlante) has no slot; French's is the gerund.
func TestTenseOf(t *testing.T) {
	for _, c := range []struct {
		tags []string
		want string
	}{
		{[]string{"gerund", "participle", "present"}, slotGerund},
		{[]string{"participle", "present"}, ""},
		{[]string{"participle", "past"}, slotParticiple},
		{[]string{"historic", "indicative", "past", "first-person", "singular"}, tensePreterite},
		{[]string{"anterior", "indicative", "past"}, ""},
	} {
		if got := french.tenseOf(c.tags); got != c.want {
			t.Errorf("tenseOf(%v) = %q, want %q", c.tags, got, c.want)
		}
	}
}

func TestRegionNamed(t *testing.T) {
	for gloss, want := range map[string]bool{
		"(North America) car":                     true,
		"(Quebec, colloquial) car":                true,
		"(slang, vulgar, usually imperative) go!": false, // "us" inside usually is no region
		"(comparison) more":                       false,
	} {
		if got := french.regionNamed(gloss); got != want {
			t.Errorf("regionNamed(%q) = %v, want %v", gloss, got, want)
		}
	}
	if got := frenchArticle("le", "arbre"); got != "l'arbre" {
		t.Errorf("frenchArticle(le, arbre) = %q", got)
	}
	if got := frenchArticle("la", "table"); got != "la table" {
		t.Errorf("frenchArticle(la, table) = %q", got)
	}
}

func TestBuildRefusesAnotherExtract(t *testing.T) {
	empty := filepath.Join(t.TempDir(), "empty.jsonl")
	if err := os.WriteFile(empty, []byte("{\"word\":\"Haus\",\"lang_code\":\"de\"}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := run([]string{"build", "--language", "fr", "--enwikt", empty, "--dewikt", sampleDE, "--version", "v", "--out", t.TempDir()}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "no French entry") {
		t.Errorf("an extract without French: %v", err)
	}
	err = run([]string{"build", "--language", "xx", "--enwikt", sampleEN, "--dewikt", sampleDE, "--version", "v", "--out", t.TempDir()}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "want one of") {
		t.Errorf("an unknown language: %v", err)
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
		for _, lg := range languages {
			lx := newLexicon(lg)
			var st readStats
			_ = lg.readExtract(bytes.NewReader(line), lx.addEnglish, &st)
			lx.resolveSpellings()
			lx.readIPA()
			_ = lg.readExtract(bytes.NewReader(line), lx.addGerman, &st)
			lx.finish()
			lx.assignKeys()
			_ = dictionary(lx)
			_ = meanings(lx, "en", &meaningStats{})
			_ = meanings(lx, "de", &meaningStats{})
			data := formsFile(lx, &formsStats{})
			if _, err := lemmaforms.Scan(lg.Code, bytes.NewReader(data), func(lemmaforms.Row) error { return nil }); err != nil {
				t.Fatalf("the reader refuses what the builder wrote: %v\n%s", err, data)
			}
		}
	})
}
