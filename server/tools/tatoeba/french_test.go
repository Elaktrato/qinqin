package main

import (
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestFrenchPieces: an elided word keeps its apostrophe (l', qu'), an elided word and the next that are one headword
// together stay one word (aujourd'hui, quelqu'un), a hyphenated word that is no headword is read by its pieces without
// the t between a verb and its pronoun (dit-il, mange-t-il; va-t'en keeps t', the pronoun), and a hyphenated headword (peut-être) or a form of
// one (grands-mères) stays whole.
func TestFrenchPieces(t *testing.T) {
	words := &wordIndex{byLemma: map[string][]entryWord{}, headwords: map[string][]formRow{}, language: "fr"}
	words.joined = map[string]bool{"grands-mères": true}
	for _, w := range []string{"aujourd'hui", "quelqu'un", "peut-être", "l'", "homme", "il", "dit", "a", "va", "en"} {
		words.headwords[strings.ToLower(w)] = []formRow{{form: w, lemma: w, pos: "noun"}}
	}
	read := func(s string) []string {
		var out []string
		for _, w := range joinPieces(splitWords(s, frenchLang), frenchLang, words) {
			out = append(out, w.text)
		}
		return out
	}
	for text, want := range map[string][]string{
		"L'homme qu'il voit.":           {"L'", "homme", "qu'", "il", "voit"},
		"Aujourd'hui, quelqu'un vient.": {"Aujourd'hui", "quelqu'un", "vient"},
		"« Oui », dit-il.":              {"Oui", "dit", "il"},
		"Y a-t-il du pain ?":            {"Y", "a", "il", "du", "pain"},
		"Va-t'en !":                     {"Va", "t'", "en"},
		"C'est peut-être vrai.":         {"C'", "est", "peut-être", "vrai"},
		"Mes grands-mères dansent.":     {"Mes", "grands-mères", "dansent"},
	} {
		if got := read(text); !slices.Equal(got, want) {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
	// The first piece keeps the start of the sentence: Dit-il… starts it, il does not.
	toks := joinPieces(splitWords("Dit-il vrai ?", frenchLang), frenchLang, words)
	if !toks[0].start || !toks[0].initial || toks[1].start || toks[1].initial {
		t.Errorf("Dit-il: start/initial %v %v / %v %v", toks[0].start, toks[0].initial, toks[1].start, toks[1].initial)
	}
	// Italian has no pieces: dell'acqua and a hyphenated word pass unchanged.
	if got := joinPieces(splitWords("dell'acqua e-mail", italianLang), italianLang, words); len(got) != 3 {
		t.Errorf("Italian: %+v", got)
	}
}

// TestFrenchTexts: every edit that makes the French ATTRIBUTION.md out of the Italian one still matches, and neither
// the attribution nor the notice speaks of Italian.
func TestFrenchTexts(t *testing.T) {
	for i := 0; i < len(frAttributionEdits); i += 2 {
		if !strings.Contains(itAttributionText, frAttributionEdits[i]) {
			t.Errorf("the Italian attribution no longer has %q", frAttributionEdits[i])
		}
	}
	notice := frNotice(FiledPack{PackID: "fr-sentences-tatoeba-en", Translation: "eng"}, "2026-12-25", 5)
	for _, text := range []string{frAttributionText, notice} {
		for _, bad := range []string{"Italian", "skip-it", "dell'", "it-words"} {
			if strings.Contains(text, bad) {
				t.Errorf("French text has %q", bad)
			}
		}
	}
}

// TestFrenchLinks: the French rules file the auxiliaries under the verb, not under the regional pronoun a, the noun a,
// the adjective est (eastern) or the noun été (summer) written alike (preferLemmas), and a form of a standard word
// and of another spelling of it under the standard word (standardFirst: connais is connaître's, not connaitre's); une is the article's, monde the noun's, minutes
// minute's (a noun before a verb), parents the noun's, the infinitive dire the verb's
// (verbHeadwordFirst), saurais savoir's, not the rare saurer's (rareLemmas), laisse before -moi the verb's
// (verbFirst), suis before -moi the imperative's (suivre, not être), and garde of garde-à-vous the noun's: the
// pronoun is not right after it.
func TestFrenchLinks(t *testing.T) {
	rr, err := loadRules("rules.json")
	if err != nil {
		t.Fatal(err)
	}
	words := &wordIndex{byLemma: map[string][]entryWord{}, headwords: map[string][]formRow{}, language: "fr"}
	add := func(written, pos, variety, spelling string) {
		words.byLemma[written+"\t"+pos] = append(words.byLemma[written+"\t"+pos], entryWord{key: written + "|" + pos, written: written, pos: pos, variety: variety, spelling: spelling})
		words.headwords[strings.ToLower(written)] = append(words.headwords[strings.ToLower(written)], formRow{form: written, lemma: written, pos: pos})
	}
	add("avoir", "verb", "", "")
	add("a", "pronoun", "regional", "elle")
	add("a", "noun", "", "")
	add("être", "verb", "", "")
	add("est", "adjective", "", "")
	add("été", "noun", "", "")
	add("connaître", "verb", "", "")
	add("connaitre", "verb", "", "connaître")
	add("tu", "pronoun", "", "")
	add("il", "pronoun", "", "")
	add("un", "article", "", "")
	add("une", "noun", "", "")
	add("monde", "noun", "", "")
	add("monde", "adjective", "", "")
	add("minute", "noun", "", "")
	add("minuter", "verb", "", "")
	add("parent", "noun", "", "")
	add("parent", "adjective", "", "")
	add("dire", "verb", "", "")
	add("dire", "noun", "", "")
	add("savoir", "verb", "", "")
	add("saurer", "verb", "", "")
	add("laisser", "verb", "", "")
	add("laisse", "noun", "", "")
	add("moi", "pronoun", "", "")
	add("suivre", "verb", "", "")
	add("garde", "noun", "", "")
	add("garder", "verb", "", "")
	add("vous", "pronoun", "", "")
	forms := &formIndex{byKey: map[string][]formRow{
		"a":       {{form: "a", lemma: "avoir", pos: "verb"}},
		"est":     {{form: "est", lemma: "être", pos: "verb"}},
		"été":     {{form: "été", lemma: "être", pos: "verb"}},
		"connais": {{form: "connais", lemma: "connaître", pos: "verb"}, {form: "connais", lemma: "connaitre", pos: "verb"}},
		"une":     {{form: "une", lemma: "un", pos: "article"}},
		"saurais": {{form: "saurais", lemma: "savoir", pos: "verb"}, {form: "saurais", lemma: "saurer", pos: "verb"}},
		"laisse":  {{form: "laisse", lemma: "laisser", pos: "verb"}},
		"suis":    {{form: "suis", lemma: "être", pos: "verb", tags: "VERB,pres,1per,sing"}, {form: "suis", lemma: "suivre", pos: "verb", tags: "VERB,impr,2per,sing"}},
		"garde":   {{form: "garde", lemma: "garder", pos: "verb", tags: "VERB,impr,2per,sing"}},
		"minutes": {{form: "minutes", lemma: "minute", pos: "noun"}, {form: "minutes", lemma: "minuter", pos: "verb"}},
		"parents": {{form: "parents", lemma: "parent", pos: "noun"}, {form: "parents", lemma: "parent", pos: "adjective"}},
	}}
	l := &wordLinker{forms: forms, words: words, names: newNameCounts(), rules: rr.French, skip: map[string]bool{}, headwords: true, held: map[string]bool{}}
	for text, want := range map[string][]string{
		"Il a été là.":    {"il|pronoun", "avoir|verb", "être|verb"},
		"Il est connu.":   {"il|pronoun", "être|verb"},
		"Tu connais Ana.": {"tu|pronoun", "connaître|verb"},
		"Une monde.":      {"un|article", "monde|noun"},
		"Tu minutes.":     {"tu|pronoun", "minute|noun"},
		"Il parents.":     {"il|pronoun", "parent|noun"},
		"Il dire.":        {"il|pronoun", "dire|verb"},
		"Tu saurais.":     {"tu|pronoun", "savoir|verb"},
		"Laisse-moi.":     {"laisser|verb", "moi|pronoun"},
		"Suis-moi.":       {"suivre|verb", "moi|pronoun"},
		"Je suis.":        {"", "être|verb"},
		"Garde-à-vous.":   {"garde|noun"},
	} {
		toks := joinPieces(splitWords(text, frenchLang), frenchLang, words)
		for i, w := range want {
			if got, _, _ := l.link(toks, i); got.key != w {
				t.Errorf("%q word %d (%s): %q, want %q", text, i, toks[i].text, got.key, w)
			}
		}
	}
}

const frFixture = "testdata/french"

// TestFrenchFiling: the french command, end to end on testdata/french. A form of a hyphenated word that fr-forms has
// stays whole (grands-mères: grand-mère), a verb and the pronoun a hyphen joins to it are each filed (dit-il: dire and
// il; laisse-moi: laisser, not the noun laisse; dis-le: le the pronoun, not the article; va-t'en: en the pronoun), an
// elided headword stays one word (aujourd'hui), and only the sentence with a German translation goes to the German pack.
func TestFrenchFiling(t *testing.T) {
	r, err := loadRules("rules.json")
	if err != nil {
		t.Fatal(err)
	}
	f := func(name string) string { return filepath.Join(frFixture, name) }
	c := filedConfig{
		Rules:     r,
		Sentences: []string{f("fra_sentences_detailed.tsv"), f("eng_sentences_detailed.tsv"), f("deu_sentences_detailed.tsv")},
		CC0:       []string{f("sentences_CC0.tsv")}, Links: []string{f("links.tsv")}, Tags: f("tags.tsv"),
		UserLanguages: f("user_languages.tsv"), Reviews: f("users_sentences.tsv"),
		Forms: []string{f("fr-forms")}, Words: []string{f("fr-words")}, Skip: "skip-fr.tsv",
		LicencePage: f("downloads.html"), ExportDate: "2026-12-25", Version: "tatoeba@2026-12-25+qinqin@fixture",
		OutDir: t.TempDir(), ReportDir: t.TempDir(), Log: io.Discard,
	}
	if err := buildFrench(c); err != nil {
		t.Fatalf("buildFrench: %v", err)
	}
	en := ruGroups(t, filepath.Join(c.OutDir, "fr-sentences-tatoeba-en"))
	for key, id := range map[string]int64{
		"grand-mère|noun": 9800001, "danser|verb": 9800001, "dire|verb": 9800002, "il|pronoun": 9800002,
		"laisser|verb": 9800003, "moi|pronoun": 9800003, "aujourd'hui|adverb": 9800004, "avoir|verb": 9800004,
		"le|pronoun": 9800005, "être|verb": 9800006, "aller|verb": 9800007, "t'|pronoun": 9800007, "en|pronoun": 9800007,
	} {
		if !slices.Contains(en[key], id) {
			t.Errorf("%s: sentences %v, want %d among them", key, en[key], id)
		}
	}
	for _, key := range []string{"laisse|noun", "le|article", "en|preposition", "a|noun", "est|adjective", "dit|noun"} {
		if len(en[key]) > 0 {
			t.Errorf("%s: sentences %v, want none", key, en[key])
		}
	}
	de := ruGroups(t, filepath.Join(c.OutDir, "fr-sentences-tatoeba-de"))
	if !slices.Contains(de["grand-mère|noun"], 9800001) || len(de["dire|verb"]) > 0 {
		t.Errorf("German pack: grand-mère %v, dire %v; want only the sentence with a German translation", de["grand-mère|noun"], de["dire|verb"])
	}
	attribution, err := os.ReadFile(filepath.Join(c.OutDir, "fr-sentences-tatoeba-en", "ATTRIBUTION.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(attribution), "French example sentences") || strings.Contains(string(attribution), "Italian") {
		t.Errorf("ATTRIBUTION.md does not read as the French one:\n%s", attribution)
	}
}

// TestFrenchLinkLimits: rareLemmas drops the rare lemma only when the common one has the form too (a form only saurer
// has stays saurer's), and verbFirst keeps a piece's readings when it has no verb one (chez of chez-moi stays the
// preposition).
func TestFrenchLinkLimits(t *testing.T) {
	rr, err := loadRules("rules.json")
	if err != nil {
		t.Fatal(err)
	}
	words := &wordIndex{byLemma: map[string][]entryWord{}, headwords: map[string][]formRow{}, language: "fr"}
	for _, e := range [][2]string{{"saurer", "verb"}, {"chez", "preposition"}, {"moi", "pronoun"}, {"il", "pronoun"}} {
		words.byLemma[e[0]+"\t"+e[1]] = []entryWord{{key: e[0] + "|" + e[1], written: e[0], pos: e[1]}}
		words.headwords[e[0]] = []formRow{{form: e[0], lemma: e[0], pos: e[1]}}
	}
	forms := &formIndex{byKey: map[string][]formRow{"saure": {{form: "saure", lemma: "saurer", pos: "verb"}}}}
	l := &wordLinker{forms: forms, words: words, names: newNameCounts(), rules: rr.French, skip: map[string]bool{}, headwords: true, held: map[string]bool{}}
	for text, want := range map[string][]string{
		"Il saure.":    {"il|pronoun", "saurer|verb"},
		"Chez-moi il.": {"chez|preposition", "moi|pronoun", "il|pronoun"},
	} {
		toks := joinPieces(splitWords(text, frenchLang), frenchLang, words)
		for i, w := range want {
			if got, _, _ := l.link(toks, i); got.key != w {
				t.Errorf("%q word %d (%s): %q, want %q", text, i, toks[i].text, got.key, w)
			}
		}
	}
}

// TestFrenchRulesCheck: the rules check refuses a French section that reads another Tatoeba language and a rareLemmas
// line that names one lemma twice, and a commonShare below 0 or not below nameShare.
func TestFrenchRulesCheck(t *testing.T) {
	for name, edit := range map[string]func(*FiledRules){
		"tatoeba must be fra":  func(f *FiledRules) { f.Tatoeba = "ita" },
		"need two different":   func(f *FiledRules) { f.RareLemmas = map[string]string{"voir": "voir"} },
		"context rules":        func(f *FiledRules) { f.Context = &ContextRules{} },
		"commonShare must be":  func(f *FiledRules) { f.CommonShare = -0.1 },
		"commonShare must be ": func(f *FiledRules) { f.CommonShare = f.NameShare },
	} {
		r, err := loadRules("rules.json")
		if err != nil {
			t.Fatal(err)
		}
		edit(r.French)
		if err := r.check(); err == nil || !strings.Contains(err.Error(), strings.TrimSpace(name)) {
			t.Errorf("%s: check said %v", name, err)
		}
	}
}

// TestFrenchStartNotName: a common word that starts a sentence and is mostly written small inside sentences is the
// common word, not a name written alike (Cette is ce's, not the town Cette, at most a tenth of capitals: commonShare);
// with too few sightings, or with a capital more often (3 of 10, the shape of Cuba beside a cube), it keeps the name
// rows; with commonShare unset (every other language) the rule is off.
func TestFrenchStartNotName(t *testing.T) {
	rr, err := loadRules("rules.json")
	if err != nil {
		t.Fatal(err)
	}
	words := &wordIndex{byLemma: map[string][]entryWord{}, headwords: map[string][]formRow{}, language: "fr"}
	for _, e := range [][2]string{{"ce", "determiner"}, {"Cette", "name"}, {"maison", "noun"}} {
		words.byLemma[e[0]+"\t"+e[1]] = []entryWord{{key: e[0] + "|" + e[1], written: e[0], pos: e[1]}}
		words.headwords[strings.ToLower(e[0])] = append(words.headwords[strings.ToLower(e[0])], formRow{form: e[0], lemma: e[0], pos: e[1]})
	}
	forms := &formIndex{byKey: map[string][]formRow{"cette": {{form: "cette", lemma: "ce", pos: "determiner"}}}}
	for _, c := range []struct {
		small, capital int
		want           string
		off            bool // commonShare unset, as in every other language
	}{{3, 0, "ce|determiner", false}, {0, 0, "Cette|name", false}, {7, 3, "Cette|name", false}, {19, 1, "ce|determiner", false}, {19, 0, "Cette|name", true}} {
		names := newNameCounts()
		for range c.small {
			names.add(joinPieces(splitWords("Il aime cette maison.", frenchLang), frenchLang, words))
		}
		for range c.capital {
			names.add(joinPieces(splitWords("Il aime Cette.", frenchLang), frenchLang, words))
		}
		rules := *rr.French
		if c.off {
			rules.CommonShare = 0
		}
		l := &wordLinker{forms: forms, words: words, names: names, rules: &rules, skip: map[string]bool{}, headwords: true, held: map[string]bool{}}
		toks := joinPieces(splitWords("Cette maison.", frenchLang), frenchLang, words)
		if got, _, _ := l.link(toks, 0); got.key != c.want {
			t.Errorf("Cette seen %d times small and %d with a capital inside sentences: %q, want %q", c.small, c.capital, got.key, c.want)
		}
	}
}
