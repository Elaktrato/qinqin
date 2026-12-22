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
	"qinqin/internal/pack"
)

var update = flag.Bool("update", false, "rewrite testdata/golden from the build")

const (
	sampleEN        = "testdata/enwiktionary-pt.jsonl"
	sampleDE        = "testdata/dewiktionary-pt.jsonl"
	sampleOverrides = "variety-overrides.tsv"
	// The fill-in's extracts (#742): German Wiktionary's German entries, English Wiktionary's English entries.
	sampleDEDE = "testdata/dewiktionary-de.jsonl"
	sampleENEN = "testdata/enwiktionary-en.jsonl"
)

func buildSample(t *testing.T, overrides string) (string, string) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "packs")
	var log bytes.Buffer
	err := run([]string{"build", "--enwikt", sampleEN, "--dewikt", sampleDE, "--version", "kaikki-sample", "--out", out,
		"--overrides", overrides, "--dewikt-de", sampleDEDE, "--enwikt-en", sampleENEN, "--fill-checks", "fill-checks.tsv", "--gloss-overrides", "testdata/gloss-overrides-sample.tsv", "--grammar-overrides", "grammar-overrides.tsv"}, &log)
	if err != nil {
		t.Fatalf("build: %v\n%s", err, log.String())
	}
	return out, log.String()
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

// TestGolden: the build of the sample is testdata/golden, file for file (the LICENSE files are the CC BY-SA 4.0
// text, checked apart; REPORT.md names the sample's SHA-256, which a changed sample changes).
func TestGolden(t *testing.T) {
	out, _ := buildSample(t, sampleOverrides)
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
		// A gzip file is compared by its content (pt-forms' forms.tsv.gz: the golden forms.tsv).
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

func words(t *testing.T, out string) (map[string]dictLine, map[string][]dictLine) {
	t.Helper()
	keys := map[string]dictLine{}
	byWord := map[string][]dictLine{}
	for _, l := range readEntries[dictLine](t, filepath.Join(out, idWords, "dictionary.json")) {
		if _, dup := keys[l.Key]; dup {
			t.Errorf("key %s twice", l.Key)
		}
		keys[l.Key] = l
		byWord[l.Written] = append(byWord[l.Written], l)
	}
	return keys, byWord
}

func meaningsOf(t *testing.T, out, id string) map[string][][]string {
	t.Helper()
	m := map[string][][]string{}
	for _, l := range readEntries[glossLine](t, filepath.Join(out, id, "glosses.json")) {
		m[l.Key] = l.Senses
	}
	return m
}

// TestDoubleSpellings is the P1 teachers' blocking condition (#772): a word written two ways (Portugal and Brazil)
// is one word: the European spelling is the headword, with no variety, and the Brazilian one carries variety BR and
// names it, so a typed answer never counts the other spelling as another word. The pages English Wiktionary files
// under the Brazilian spelling (económico, ténis, contacto, bebé, facto) and the two full pages the overrides join
// (sector, setor) all come out this way.
func TestDoubleSpellings(t *testing.T) {
	out, _ := buildSample(t, sampleOverrides)
	_, byWord := words(t, out)
	en := meaningsOf(t, out, idMeaningEN)
	for _, p := range []struct{ pt, br, pos, variety, line string }{
		{"económico", "econômico", "adjective", varietyBR, "Brazilian spelling of económico"},
		{"ténis", "tênis", "noun", varietyBR, "Brazilian spelling of ténis"},
		{"contacto", "contato", "noun", varietyBR, "Brazilian spelling of contacto"},
		{"bebé", "bebê", "noun", varietyBR, "Brazilian spelling of bebé"},
		{"facto", "fato", "noun", varietyBR, "Brazilian spelling of facto"},
		// AO1990 admits both; Portugal writes setor today, sector before it applied the agreement (teacher review).
		{"setor", "sector", "noun", varietyPre1990, "former spelling of setor (before the 1990 spelling reform)"},
	} {
		var head, other *dictLine
		for i, l := range byWord[p.pt] {
			if l.POS[0] == p.pos {
				head = &byWord[p.pt][i]
			}
		}
		for i, l := range byWord[p.br] {
			if l.POS[0] == p.pos && l.Attrs["spelling"] != "" {
				other = &byWord[p.br][i]
			}
		}
		if head == nil || other == nil {
			t.Errorf("%s/%s: headword %v, other spelling %v", p.pt, p.br, head, other)
			continue
		}
		if head.Attrs["variety"] != "" || head.Attrs["spelling"] != "" || len(head.Readings) == 0 || len(en[head.Key]) == 0 {
			t.Errorf("%s: want the headword with its IPA and meanings, no variety, got %+v, meanings %v", p.pt, head, en[head.Key])
		}
		if other.Attrs["variety"] != p.variety || other.Attrs["spelling"] != p.pt || len(other.Readings) != 0 {
			t.Errorf("%s: want variety %s and spelling %s, got %+v", p.br, p.variety, p.pt, other)
		}
		if got := en[other.Key]; len(got) != 1 || got[0][0] != p.line {
			t.Errorf("%s (en) = %v, want %q", p.br, got, p.line)
		}
	}
	// The Brazilian label of facto's senses named the spelling fato: facto means "fact", unlabelled.
	if got := en["facto|noun"]; len(got) == 0 || got[0][0] != "fact" {
		t.Errorf("facto (en) = %v, want fact first and unlabelled", got)
	}
	// fato "suit" is another word of Portugal, not a spelling, and takes the first key (teacher review).
	if got := en["fato|noun"]; len(got) != 1 || !strings.Contains(got[0][0], "suit") {
		t.Errorf("fato|noun = %v, want the suit", got)
	}
	if got := en["fato|noun|2"]; len(got) != 1 || got[0][0] != "Brazilian spelling of facto" {
		t.Errorf("fato|noun|2 = %v, want the Brazilian spelling of facto", got)
	}
	// Without the overrides, sector and setor are two words: the override is what joins them.
	out2, _ := buildSample(t, "")
	_, byWord2 := words(t, out2)
	if s := byWord2["sector"]; len(s) != 1 || s[0].Attrs["spelling"] != "" {
		t.Errorf("sector without overrides = %+v", s)
	}
}

// TestVarieties: labels of whole words and of senses, spellings from before 1990, the order of senses.
func TestVarieties(t *testing.T) {
	out, report := buildSample(t, sampleOverrides)
	keys, _ := words(t, out)
	en := meaningsOf(t, out, idMeaningEN)
	de := meaningsOf(t, out, idMeaningDE)
	for k, want := range map[string]string{
		"autocarro|noun": varietyPT, "ônibus|noun": varietyBR, "equipa|noun": varietyPT, "time|noun": varietyBR,
		"comboio|noun": "", "trem|noun": varietyBR, "telemóvel|noun": varietyPT, "celular|noun": varietyBR,
		"celular|adjective": "", "rapariga|noun": "", "acção|noun": varietyPre1990, "óptimo|adjective": varietyPre1990,
		"pharmacia|noun": varietyPre1990, "bica|noun": varietyPT, "saudade|noun": "", "ação|noun": "",
	} {
		l, ok := keys[k]
		if !ok {
			t.Errorf("no entry %s", k)
			continue
		}
		if l.Attrs["variety"] != want {
			t.Errorf("%s: variety %q, want %q", k, l.Attrs["variety"], want)
		}
	}
	if keys["acção|noun"].Attrs["spelling"] != "ação" || keys["óptimo|adjective"].Attrs["spelling"] != "ótimo" {
		t.Errorf("acção, óptimo: %v, %v", keys["acção|noun"].Attrs, keys["óptimo|adjective"].Attrs)
	}
	// rapariga: the Portugal sense first, the Brazilian one last and labelled, in both languages.
	if got := en["rapariga|noun"]; len(got) != 2 || !strings.Contains(got[0][0], "girl") || !strings.HasPrefix(got[1][0], "(Brazil") {
		t.Errorf("rapariga (en) = %v", got)
	}
	// The source's register label stays beside the country label.
	if got := de["rapariga|noun"]; len(got) != 2 || got[0][0] != "Mädchen" || got[1][0] != "(Brasilien, abwertend) Prostituierte" {
		t.Errorf("rapariga (de) = %v", got)
	}
	if got := de["ônibus|noun"]; len(got) != 1 || got[0][0] != "(Brasilien) Bus" {
		t.Errorf("ônibus (de) = %v", got)
	}
	// German meanings of a Brazilian spelling's page go to the headword, without the label that named the spelling.
	if got := de["económico|adjective"]; len(got) != 2 || got[0][0] != "wirtschaftlich" {
		t.Errorf("económico (de) = %v", got)
	}
	// pharmacia: Wiktionary calls it obsolete (before 1911): not "former spelling … 1990" (teacher review).
	if got := en["pharmacia|noun"]; len(got) != 1 || got[0][0] != "obsolete spelling of farmácia" {
		t.Errorf("pharmacia (en) = %v", got)
	}
	if got := de["acção|noun"]; len(got) != 1 || got[0][0] != "alte Schreibweise von ação (vor der Rechtschreibreform von 1990)" {
		t.Errorf("acção (de) = %v", got)
	}
	for _, want := range []string{"other-spelling pages: 30 (BR 1, PT 12, PT form 3, pre1990 14)", "European spellings made the headword", "variety overrides applied: 19"} {
		if !strings.Contains(report, want) {
			t.Errorf("REPORT.md lacks %q:\n%s", want, report)
		}
	}
}

// TestWordsAndIPA: homographs by IPA, the IPA of Portugal only, grammar, contractions, entries from German
// Wiktionary.
func TestWordsAndIPA(t *testing.T) {
	out, report := buildSample(t, sampleOverrides)
	keys, _ := words(t, out)
	de := meaningsOf(t, out, idMeaningDE)
	ipa := func(k string) []string {
		var out []string
		for _, r := range keys[k].Readings {
			if r.Type != readingIPA {
				t.Errorf("%s: reading type %s", k, r.Type)
			}
			out = append(out, r.Value)
		}
		return out
	}
	for k, want := range map[string][]string{
		"sede|noun": {"[ˈse.ðɨ]"}, "sede|noun|2": {"[ˈsɛ.ðɨ]"}, "colher|verb": {"[kuˈʎeɾ]"}, "colher|noun": {"[kuˈʎɛɾ]"},
		"cão|noun": {"[ˈkɐ̃w̃]"}, "ônibus|noun": nil, "pão|noun": {"[ˈpɐ̃w̃]"}, "bica|noun": nil,
	} {
		if got := ipa(k); !slices.Equal(got, want) {
			t.Errorf("%s: IPA %v, want %v (Portugal's phonetic transcription, no region, no Brazil)", k, got, want)
		}
	}
	// German meanings of homographs go by IPA.
	if got := de["sede|noun"]; len(got) != 1 || got[0][0] != "Durst" {
		t.Errorf("sede (thirst, de) = %v", got)
	}
	if got := de["sede|noun|2"]; len(got) != 2 || got[0][0] != "Sitz" {
		t.Errorf("sede (seat, de) = %v", got)
	}
	gram := func(k string) grammar {
		var g grammar
		if err := json.Unmarshal([]byte(keys[k].Attrs["grammar"]), &g); err != nil {
			t.Errorf("%s: grammar %v", k, err)
		}
		return g
	}
	if g := gram("alemão|noun"); g.Gender != "m" || !slices.Equal(g.Plural, []string{"alemães"}) || !slices.Equal(g.Feminine, []string{"alemã"}) || !slices.Equal(g.FemininePlural, []string{"alemãs"}) {
		t.Errorf("alemão = %+v", g)
	}
	if g := gram("estudante|noun"); g.Gender != "common" {
		t.Errorf("estudante = %+v, want common gender (o/a estudante)", g)
	}
	// grammar-overrides.tsv (#748): Portugal says o bebé for either sex, so the Starter card shows its article.
	if g := gram("bebé|noun"); g.Gender != "m" {
		t.Errorf("bebé = %+v, want masculine (grammar-overrides.tsv)", g)
	}
	if g := gram("feliz|adjective"); !g.Uniform || g.Gender != "" {
		t.Errorf("feliz = %+v, want uniform", g)
	}
	if g := gram("capital|noun"); g.Gender != "" {
		t.Errorf("capital = %+v, want no gender (o capital, a capital)", g)
	}
	if g := gram("do|contraction"); !slices.Equal(g.Parts, []string{"de", "o"}) || g.POS != "other" {
		t.Errorf("do = %+v, want parts de + o", g)
	}
	if _, ok := keys["guarda-chuva|noun"]; !ok {
		t.Error("guarda-chuva is one entry")
	}
	for _, k := range []string{"pães|noun", "falámos|verb", "ç|character", "bread|noun", "Brot|noun"} {
		if _, ok := keys[k]; ok {
			t.Errorf("%s: a form page, a letter or another language makes no entry", k)
		}
	}
	// falar's preterite: Portugal's falámos, not Brazil's falamos.
	raw := map[string]json.RawMessage{}
	_ = json.Unmarshal([]byte(keys["falar|verb"].Attrs["conjugation"]), &raw)
	var pret map[string][]string
	_ = json.Unmarshal(raw["preterite"], &pret)
	if !slices.Equal(pret["1p"], []string{"falámos"}) {
		t.Errorf("falar preterite 1p = %v, want falámos", pret["1p"])
	}
	// chover: an impersonal verb keeps its third persons (chove, choveu), the other cells empty (teacher review).
	var pres map[string][]string
	raw = map[string]json.RawMessage{}
	_ = json.Unmarshal([]byte(keys["chover|verb"].Attrs["conjugation"]), &raw)
	_ = json.Unmarshal(raw["present"], &pres)
	if len(pres) != 2 || !slices.Equal(pres["3s"], []string{"chove"}) {
		t.Errorf("chover present = %v, want 3s chove and 3p chovem only", pres)
	}
	// aceitar: Portugal's participle aceite first, beside aceitado; Brazil's aceito left out.
	var part []string
	raw = map[string]json.RawMessage{}
	_ = json.Unmarshal([]byte(keys["aceitar|verb"].Attrs["conjugation"]), &raw)
	_ = json.Unmarshal(raw["participle"], &part)
	if !slices.Equal(part, []string{"aceite", "aceitado"}) {
		t.Errorf("aceitar participle = %v, want aceite, aceitado", part)
	}
	if g := gram("celular|adjective"); !g.Uniform {
		t.Errorf("celular (adjective) = %+v, want uniform", g)
	}
	for k, want := range map[string][]string{"ténis|noun": {"ténis"}, "bica|noun": {"bicas"}, "saudade|noun": {"saudades"}} {
		if g := gram(k); !slices.Equal(g.Plural, want) {
			t.Errorf("%s plural = %v, want %v", k, g.Plural, want)
		}
	}
	for _, want := range []string{"tenses with fewer than six persons (kept, the cells empty): 9", "regional pronunciations left out: 1", "new entries 3"} {
		if !strings.Contains(report, want) {
			t.Errorf("REPORT.md lacks %q:\n%s", want, report)
		}
	}
}

// The packs import with the real importer: every meaning line finds its word, by key.
func TestPacksImport(t *testing.T) {
	out, _ := buildSample(t, sampleOverrides)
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
	if err := json.Unmarshal(b, &m); err != nil || m.GlossLanguage != "de" || m.Format != "glosses-json" || m.Language != "pt" {
		t.Errorf("%s manifest = %+v (%v)", idMeaningDE, m, err)
	}
	b, _ = os.ReadFile(filepath.Join(out, idMeaningEN, "manifest.json"))
	m.GlossLanguage = ""
	if err := json.Unmarshal(b, &m); err != nil || m.GlossLanguage != "" {
		t.Errorf("%s manifest = %+v (%v): an English pack states no glossLanguage", idMeaningEN, m, err)
	}
}

func TestReadOverrides(t *testing.T) {
	ov, err := readOverrides(sampleOverrides)
	if err != nil || len(ov) == 0 {
		t.Fatalf("variety-overrides.tsv: %v (%d lines)", err, len(ov))
	}
	for _, bad := range []string{
		"word\tpos\n",
		"word\tpos\tvariety\tspelling\treason\nsetor\tnoun\tXX\tsector\twhy\n",
		"word\tpos\tvariety\tspelling\treason\nsetor\tnoun\tBR\tsector\n",
		"word\tpos\tvariety\tspelling\treason\nsetor\tnoun\tBR\tsetor\twhy\n",
		"word\tpos\tvariety\tspelling\treason\n\tnoun\tBR\tsector\twhy\n",
	} {
		if _, err := parseOverrides(strings.NewReader(bad)); err == nil {
			t.Errorf("parseOverrides accepted %q", bad)
		}
	}
}

func TestSpellingLines(t *testing.T) {
	for _, c := range []struct {
		br, head string
		want     bool
	}{
		{"recepção", "receção", true}, {"aspecto", "aspeto", true}, {"perspectiva", "perspetiva", true},
		{"contato", "contacto", false}, {"fato", "facto", false}, {"econômico", "económico", false}, {"setor", "sector", false},
	} {
		if got := formerInPortugal(c.br, c.head); got != c.want {
			t.Errorf("formerInPortugal(%s, %s) = %v", c.br, c.head, got)
		}
	}
	l := &lemma{word: "recepção", spelling: "receção", variety: varietyBR}
	if got := spellingGloss(l, "en"); got != "Brazilian spelling of receção; in Portugal, the former spelling (before the 1990 spelling reform)" {
		t.Errorf("recepção (en) = %q", got)
	}
	if got := spellingGloss(l, "de"); got != "brasilianische Schreibweise von receção; in Portugal die alte Schreibweise (vor der Rechtschreibreform von 1990)" {
		t.Errorf("recepção (de) = %q", got)
	}
	if got := spellingGloss(&lemma{word: "loiro", spelling: "louro"}, "de"); got != "Nebenform von louro" {
		t.Errorf("an alternative form (de) = %q", got)
	}
}

// An override line with no spelling makes a word that was another spelling a headword with its old headword's
// meanings; an unknown part of speech fails the file.
func TestOverridesRelink(t *testing.T) {
	lx := newLexicon()
	sector := &lemma{word: "sector", pos: "noun", en: []sense{{gloss: "sector"}}}
	setor := &lemma{word: "setor", pos: "noun", spelling: "sector", variety: varietyBR}
	lx.push(sector)
	lx.push(setor)
	lx.applyOverrides([]override{
		{word: "setor", pos: "noun", variety: "-"},
		{word: "sector", pos: "noun", variety: varietyPre1990, spelling: "setor"},
	})
	if setor.spelling != "" || setor.variety != "" || len(setor.en) != 1 || sector.spelling != "setor" || sector.variety != varietyPre1990 || sector.en != nil {
		t.Errorf("setor %+v, sector %+v", setor, sector)
	}
	if _, err := parseOverrides(strings.NewReader("word\tpos\tvariety\tspelling\treason\ndezesseis\tnum\tBR\tdezasseis\twhy\n")); err == nil || !strings.Contains(err.Error(), "part of speech") {
		t.Errorf("an unknown part of speech: %v", err)
	}
}

func TestBuildRefusesAnotherExtract(t *testing.T) {
	empty := filepath.Join(t.TempDir(), "empty.jsonl")
	if err := os.WriteFile(empty, []byte("{\"word\":\"Haus\",\"lang_code\":\"de\"}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"build", "--enwikt", empty, "--dewikt", sampleDE, "--version", "v", "--out", t.TempDir(), "--overrides", "", "--grammar-overrides", ""}, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "no Portuguese entry") {
		t.Errorf("an extract without Portuguese: %v", err)
	}
}

func TestTemplateMatchesGermanpacks(t *testing.T) {
	a, _ := os.ReadFile("../internal/packkit/templates/CC-BY-SA-4.0.txt")
	b, _ := os.ReadFile("../germanpacks/templates/CC-BY-SA-4.0.txt")
	if len(a) == 0 || !bytes.Equal(a, b) {
		t.Error("packkit's CC-BY-SA-4.0.txt differs from germanpacks' copy")
	}
}

// FuzzReadExtract: any extract line reads without a panic, through every step of the build.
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
	})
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
