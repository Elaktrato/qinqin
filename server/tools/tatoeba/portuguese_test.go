package main

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/dict"
	"qinqin/internal/pack"
	"qinqin/internal/sentences"
)

const (
	ptFixture = "testdata/portuguese"
	ptGolden  = "testdata/portuguese/golden"
)

// ptFixtureConfig is a portuguese run over the hand-made fixture files with
// the shipped rules.json and the committed pt-lemma clitic rules.
func ptFixtureConfig(t *testing.T) filedConfig {
	t.Helper()
	r, err := loadRules("rules.json")
	if err != nil {
		t.Fatal(err)
	}
	f := func(name string) string { return filepath.Join(ptFixture, name) }
	return filedConfig{
		Rules:     r,
		Sentences: []string{f("por_sentences_detailed.tsv"), f("eng_sentences_detailed.tsv"), f("deu_sentences_detailed.tsv")},
		CC0:       []string{f("sentences_CC0.tsv")}, Links: []string{f("links.tsv")}, Tags: f("tags.tsv"),
		UserLanguages: f("user_languages.tsv"), Reviews: f("users_sentences.tsv"),
		Forms: []string{f("pt-forms")}, Words: []string{f("pt-words")}, Skip: f("skip-pt.tsv"),
		Lemma:       filepath.Join("..", "..", "..", "plugins", "data", "pt-lemma"),
		LicencePage: f("downloads.html"), ExportDate: "2026-12-22", Version: "tatoeba@2026-12-22+qinqin@fixture",
		OutDir: t.TempDir(), ReportDir: t.TempDir(), Log: io.Discard,
	}
}

func buildPtFixture(t *testing.T, mutate func(*filedConfig)) filedConfig {
	t.Helper()
	c := ptFixtureConfig(t)
	if mutate != nil {
		mutate(&c)
	}
	if err := buildPortuguese(c); err != nil {
		t.Fatalf("buildPortuguese: %v", err)
	}
	return c
}

// TestPortugueseMatchesGolden: the two packs and the reports built from the
// fixture are the committed golden files, byte for byte (UPDATE_GOLDEN=1
// rewrites them; the diff is then the review of a change).
func TestPortugueseMatchesGolden(t *testing.T) {
	c := buildPtFixture(t, nil)
	got := readTree(t, c.OutDir)
	for name, body := range readTree(t, c.ReportDir) {
		got["reports/"+name] = body
	}
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		os.RemoveAll(ptGolden)
		for rel, body := range got {
			writeFile(t, filepath.Join(ptGolden, rel), body)
		}
		t.Log("Portuguese golden files rewritten")
	}
	want := readTree(t, ptGolden)
	for rel := range want {
		if _, ok := got[rel]; !ok {
			t.Errorf("%s: in golden, not built", rel)
		}
	}
	for rel, body := range got {
		if want[rel] != body {
			t.Errorf("%s differs from %s (UPDATE_GOLDEN=1 go test ./tools/tatoeba -run TestPortugueseMatchesGolden)", rel, ptGolden)
		}
	}
}

// TestPortugueseVarietyFilter: the sentences with a Brazilian marker or a
// spelling from before 1990 are dropped from both packs and listed in
// variety-pt.tsv with the marker; neutral and European ones stay, and a
// sentence tagged European Portuguese stays whatever the markers say
// (plan P6, ruling 8.11).
func TestPortugueseVarietyFilter(t *testing.T) {
	c := buildPtFixture(t, nil)
	raw, err := os.ReadFile(filepath.Join(c.ReportDir, "variety-pt.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
		cols := strings.Split(line, "\t")
		if len(cols) != 4 {
			t.Fatalf("variety-pt.tsv line %q: %d columns, want id, marker, detail, text", line, len(cols))
		}
		got[cols[0]] = cols[1]
	}
	want := map[string]string{
		"9500041": markBrazilianWord, "9500042": markBrazilianWord, "9500043": markBrazilianWord, "9500052": markBrazilianWord,
		"9500053": markBrazilianWord, "9500044": markPhrase, "9500045": markProgressive, "9500046": markProgressive,
		"9500051": markProgressive, "9500047": markProclisis, "9500048": markProclisis, "9500049": markProclisis,
		"9500050": markBrazilTag, "9500061": markPre1990, "9500062": markPre1990,
		// Rules round 1: continuar + gerund; a subject before the pronoun; nos
		// before a verb; phrases (todo mundo, a second sentence's start, você
		// at a clause's end); a name on brazilianWords; a tag does not save a
		// spelling from before 1990; both kinds of tag leave it to the
		// markers; a tag compared without case and brackets.
		"9500081": markProgressive, "9500084": markProclisis, "9500085": markProclisis, "9500086": markPhrase,
		"9500094": markPhrase, "9500095": markPhrase, "9500089": markBrazilianWord, "9500090": markPre1990,
		"9500091": markProgressive, "9500092": markBrazilTag,
		// Rules round 3: a month capitalised inside a sentence is still a
		// spelling from before 1990.
		"9500101": markPre1990,
		// Rules round 4, the teachers' reading of the export: owners use a
		// bare Brazil tag for the variety.
		"9500071": markBrazilTag,
	}
	for id, m := range want {
		if got[id] != m {
			t.Errorf("sentence %s: marker %q, want %q", id, got[id], m)
		}
	}
	for id, m := range got {
		if _, ok := want[id]; !ok {
			t.Errorf("sentence %s dropped as %q; it is European or neutral", id, m)
		}
	}
	bundled := map[int64]bool{}
	for _, id := range []string{"pt-sentences-tatoeba-en", "pt-sentences-tatoeba-de"} {
		for _, ids := range ruGroups(t, filepath.Join(c.OutDir, id)) {
			for _, s := range ids {
				bundled[s] = true
			}
		}
	}
	for id := range want {
		var n int64
		for _, c := range id {
			n = n*10 + int64(c-'0')
		}
		if bundled[n] {
			t.Errorf("sentence %s is in a pack; the variety filter drops it", id)
		}
	}
	for id, why := range map[int64]string{
		9500002: "estar a + infinitive is European", 9500016: "a pronoun after não", 9500020: "tagged European Portuguese",
		9500023: "se at the start is if", 9500025: "a comma between estar and the gerund", 9500026: "enclisis",
		9500013: "a gente is no marker", 9500017: "você alone is no marker",
		9500082: "ficar sabendo is exempt",
		9500083: "e ends the search for a gerund", 9500087: "estômago is a neverMarker",
		9500093: "a gerund after an article is none", 9500100: "a month name first in a sentence is no spelling from before 1990",
	} {
		if !bundled[id] {
			t.Errorf("sentence %d is in no pack; it must stay (%s)", id, why)
		}
	}
	report, err := os.ReadFile(filepath.Join(c.ReportDir, "report-pt.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"kept, tagged European Portuguese: 1", markProgressive + ": 5", markBrazilianWord + ": 6"} {
		if !strings.Contains(string(report), line) {
			t.Errorf("report-pt.txt lacks %q", line)
		}
	}
}

// TestPortugueseFiling: how the fixture's sentences are filed: clitic forms
// through the pt-lemma rules, headwords that the form index holds no row
// for, contractions under their own entry, homographs not at all.
func TestPortugueseFiling(t *testing.T) {
	c := buildPtFixture(t, nil)
	en := ruGroups(t, filepath.Join(c.OutDir, "pt-sentences-tatoeba-en"))
	de := ruGroups(t, filepath.Join(c.OutDir, "pt-sentences-tatoeba-de"))
	for _, tc := range []struct {
		key, why string
		want     []int64
	}{
		{"chamar|verb", "Chamo-me (enclisis) and chamas, shortest first", []int64{9500004, 9500005}},
		{"dar|verb", "Dá-me (enclisis) and Dar-lhe-ei (mesoclisis)", []int64{9500011, 9500012}},
		{"estar|verb", "at most five, shortest first; the progressive ones left out unless tagged European", []int64{9500031, 9500002, 9500024, 9500003, 9500020}},
		{"do|contraction", "a contraction with an entry of its own is filed under it", []int64{9500032}},
		{"Lisboa|noun", "a name is filed under a proper noun of the dictionary", []int64{9500021, 9500022, 9500033}},
		{"facto|noun", "the European spelling", []int64{9500009}},
		{"ler|verb", "an infinitive the form index has no row for is its own headword", []int64{9500002, 9500001, 9500015}},
		{"gostar|verb", "9500014 is on the skip list for both packs; Gosto de first in a sentence is the verb, gosto after eu too", []int64{9500038, 9500099, 9500022}},
		{"comer|verb", "como is never told by the word before it (neverFiled: Eu como, Não o como)", []int64{9500003, 9500020, 9500025}},
		{"gosto|noun", "gosto after o (masculine singular) is the noun", []int64{9500037}},
		{"casar|verb", "casa after ele is the verb (third person singular)", []int64{9500097}},
		{"formando|noun", "formando after o is the noun, not the gerund of formar", []int64{9500093}},
		{"autocarro|noun", "9500006 is skipped in the English pack only", nil},
	} {
		if got := en[tc.key]; !slices.Equal(got, tc.want) {
			t.Errorf("en %s = %v, want %v (%s)", tc.key, got, tc.want, tc.why)
		}
	}
	if got := en["trem|noun"]; got != nil {
		t.Errorf("en trem|noun = %v, want nothing (trem is held: trem de aterragem passes the filter, the entry is the Brazilian train)", got)
	}
	if got := en["aterragem|noun"]; got != nil {
		t.Errorf("en aterragem|noun = %v, want nothing (9500088 passes the filter, trem de aterragem is a neverMarker, but trem is held: the sentence goes to the review only)", got)
	}
	if got := en["Janeiro|noun"]; !slices.Equal(got, []int64{9500100}) {
		t.Errorf("en Janeiro|noun = %v, want 9500100 (a month first in a sentence; 9500101 has it inside, before 1990)", got)
	}
	if !slices.Contains(en["casa|noun"], 9500096) {
		t.Errorf("en casa|noun = %v, want 9500096 (casa after esta: feminine singular)", en["casa|noun"])
	}
	for _, key := range []string{"como|adverb", "fato|noun", "o|article", "a|article", "ônibus|noun", "acção|noun"} {
		if got := en[key]; got != nil {
			t.Errorf("en %s = %v, want nothing (a homograph, an ambiguous form or a dropped sentence)", key, got)
		}
	}
	if got := de["autocarro|noun"]; !slices.Equal(got, []int64{9500006}) {
		t.Errorf("de autocarro = %v, want 9500006 (the skip line names the English pack)", got)
	}
	if got := de["do|contraction"]; got != nil {
		t.Errorf("de do = %v, want nothing (9500032 has no German translation)", got)
	}
}

// TestPortugueseManifestsAndImport: the packs load as sentences packs of
// language pt (the German one with glossLanguage de), carry a valid notice,
// credit every sentence, and import into a lexicon of the fixture words with
// every group filed by its key.
func TestPortugueseManifestsAndImport(t *testing.T) {
	c := buildPtFixture(t, nil)
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	words, err := pack.LoadPack(filepath.Join(ptFixture, "pt-words"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := dict.ImportLexicon(ctx, sqlDB, &words); err != nil {
		t.Fatal(err)
	}
	for id, gloss := range map[string]string{"pt-sentences-tatoeba-en": "", "pt-sentences-tatoeba-de": "de"} {
		p, err := pack.LoadPack(filepath.Join(c.OutDir, id))
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		if p.Type != pack.TypeSentences || p.Language != "pt" || p.GlossLanguage != gloss || !strings.Contains(p.License, "CC BY 2.0 FR") {
			t.Errorf("%s: manifest %+v", id, p.Manifest)
		}
		if err := pack.ValidateNotice(p.Notice); err != nil {
			t.Errorf("%s: %v", id, err)
		}
		if !strings.Contains(p.Notice, "European Portuguese") || !strings.Contains(p.Notice, "Brazil") {
			t.Errorf("%s: the notice does not say the sentences were chosen for European Portuguese: %q", id, p.Notice)
		}
		res, err := sentences.ImportPack(ctx, sqlDB, p)
		if err != nil {
			t.Fatalf("%s: import: %v", id, err)
		}
		if len(res.Skipped) != 0 || res.Sentences == 0 {
			t.Errorf("%s: import = %+v, want every group filed", id, res)
		}
		credits, err := os.ReadFile(filepath.Join(c.OutDir, id, "credits.tsv"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(credits), "9500028\thttps://tatoeba.org/en/sentences/show/9500028\tCC0 1.0\trita") {
			t.Errorf("%s: credits.tsv does not mark 9500028 CC0 1.0", id)
		}
	}
	var n int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM sentences s JOIN entries e ON e.id = s.entry_id
		WHERE s.source_pack = 'pt-sentences-tatoeba-en' AND e.ext_key = 'facto|noun' AND s.deleted_at IS NULL`).Scan(&n); err != nil || n != 1 {
		t.Errorf("facto sentences after import = %d, %v; want 1", n, err)
	}
}

// TestPortugueseRules: the shipped rules' Portuguese section passes its
// checks, and the checks refuse a section without a variety filter or with a
// phrase that is no regular expression.
func TestPortugueseRules(t *testing.T) {
	r, err := loadRules("rules.json")
	if err != nil {
		t.Fatal(err)
	}
	p := r.Portuguese
	if p == nil || p.MaxRunes > 200 || len(p.Packs) != 2 || p.Variety == nil {
		t.Fatalf("shipped Portuguese rules = %+v; want two packs, at most 200 characters and a variety filter", p)
	}
	for name, mutate := range map[string]func(*FiledRules){
		"no variety filter": func(x *FiledRules) { x.Variety = nil },
		"a phrase that is no regex": func(x *FiledRules) {
			v := *x.Variety
			v.Phrases = []VarietyPhrase{{Pattern: "(", Why: "x"}}
			x.Variety = &v
		},
		"a phrase without a reason": func(x *FiledRules) { v := *x.Variety; v.Phrases = []VarietyPhrase{{Pattern: "x"}}; x.Variety = &v },
		"no progressive verb":       func(x *FiledRules) { v := *x.Variety; v.Progressive.Verbs = nil; x.Variety = &v },
		"a phrase with \\b": func(x *FiledRules) {
			v := *x.Variety
			v.Phrases = []VarietyPhrase{{Pattern: `\bde fato\b`, Why: "x"}}
			x.Variety = &v
		},
		"no context rules": func(x *FiledRules) { x.Context = nil },
		"a nounAfter value that is no gender and number": func(x *FiledRules) {
			c := *x.Context
			c.NounAfter = map[string]string{"o": "masc"}
			x.Context = &c
		},
		"a verbAfter value that is no person": func(x *FiledRules) {
			c := *x.Context
			c.VerbAfter = map[string]string{"eu": "4s"}
			x.Context = &c
		},
	} {
		x := *p
		mutate(&x)
		if err := x.checkPortuguese(); err == nil {
			t.Errorf("%s: check passed", name)
		}
	}
	if _, err := readSkipList("skip-pt.tsv", p); err != nil {
		t.Errorf("skip-pt.tsv: %v", err)
	}
}

// TestPortugueseDropTags: the Portuguese section's dropTags are added to
// the shared ones for the Portuguese packs only (rules round 3: the real
// export's check tags, @check translation); the Russian section has none,
// so the Russian packs keep the shared list.
func TestPortugueseDropTags(t *testing.T) {
	r, err := loadRules("rules.json")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(r.Portuguese.DropTags, "@check translation") {
		t.Errorf("portuguese.dropTags = %q, want @check translation (the real tag name)", r.Portuguese.DropTags)
	}
	if len(r.Russian.DropTags) != 0 {
		t.Errorf("russian.dropTags = %q, want none (the Russian packs keep the shared list)", r.Russian.DropTags)
	}
	c := buildPtFixture(t, nil)
	for _, pack := range []string{"pt-sentences-tatoeba-en", "pt-sentences-tatoeba-de"} {
		for key, ids := range ruGroups(t, filepath.Join(c.OutDir, pack)) {
			if slices.Contains(ids, 9500103) {
				t.Errorf("%s: 9500103 under %s; it is tagged @check translation", pack, key)
			}
		}
	}
	report, err := os.ReadFile(filepath.Join(c.ReportDir, "report-pt.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(report), "unreliable tag: 1\n") {
		t.Errorf("report-pt.txt does not count 9500103 as an unreliable tag")
	}
}

// TestPortugueseReviewSkipList: the skip list the teacher review of the
// fixture wrote (testdata/portuguese/review, scripts/pt-sentence-review.mjs
// apply) takes effect: a sentence skipped as Portuguese leaves both packs, one
// skipped for a translation leaves only that pack.
func TestPortugueseReviewSkipList(t *testing.T) {
	c := buildPtFixture(t, func(c *filedConfig) { c.Skip = filepath.Join(ptFixture, "review", "skip-pt.tsv") })
	in := func(pack string, id int64) bool {
		for _, ids := range ruGroups(t, filepath.Join(c.OutDir, pack)) {
			if slices.Contains(ids, id) {
				return true
			}
		}
		return false
	}
	for _, id := range []int64{9500012, 9500020, 9500025, 9500030, 9500037} {
		for _, pack := range []string{"pt-sentences-tatoeba-en", "pt-sentences-tatoeba-de"} {
			if in(pack, id) {
				t.Errorf("%s: %d is in the pack; the review skipped the sentence", pack, id)
			}
		}
	}
	if in("pt-sentences-tatoeba-en", 9500001) || !in("pt-sentences-tatoeba-de", 9500001) {
		t.Errorf("9500001: want only the English pack to leave it out (its English translation)")
	}
	if !in("pt-sentences-tatoeba-en", 9500026) || in("pt-sentences-tatoeba-de", 9500026) {
		t.Errorf("9500026: want only the German pack to leave it out (its German translation)")
	}
}
