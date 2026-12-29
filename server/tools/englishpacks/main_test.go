package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"qinqin/tools/internal/packkit"
)

func buildFixture(t *testing.T) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "packs")
	err := run([]string{"build", "--enwikt", "testdata/enwiktionary-en.jsonl", "--dewikt", "testdata/dewiktionary-en.jsonl",
		"--freq", "testdata/en_full.txt", "--freq-pin", "pin.json", "--version", "test", "--out", out, "--gloss-overrides", "", "--ai-glosses", "testdata/ai-glosses.jsonl"}, io.Discard)
	if err != nil {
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

// The words: the British spelling is the headword (colour takes color's meanings, color points to it), a US spelling
// page links to its British headword, North American words are marked, names, rare words and entries with only old
// meanings are left out, and the British IPA is the reading with the American one beside it.
func TestWords(t *testing.T) {
	out := buildFixture(t)
	words := readLines[dictLine](t, filepath.Join(out, idWords, "dictionary.json"))
	var keys []string
	for k := range words {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	want := []string{"January|name", "anaesthetise|verb", "anaesthetize|verb", "anesthetize|verb", "color|noun", "colour|noun", "draught|noun", "favorite|adjective", "favourite|adjective", "good evening|interjection", "go|adjective", "go|verb", "gray|noun", "grey|noun", "house|noun",
		"plaintiff|noun", "realise|verb", "realize|verb", "sidewalk|noun", "species|noun", "storey|noun", "story|noun", "tire|noun", "tyre|noun", "well|adverb", "well|noun", "zorbleflux|noun"}
	if !slices.Equal(keys, want) {
		t.Fatalf("keys %v, want %v", keys, want)
	}
	if c := words["color|noun"]; c.Attrs["variety"] != varietyUS || c.Attrs["spelling"] != "colour" {
		t.Errorf("color %+v", c)
	}
	if c := words["colour|noun"]; c.Attrs["variety"] != "" || len(c.Readings) != 1 || c.Readings[0].Value != "/ˈkʌl.ə(ɹ)/" || c.Attrs["ipaUS"] != "/ˈkʌl.ɚ/" {
		t.Errorf("colour %+v", c)
	}
	// storey spells one sense of story, realise is a British spelling beside Oxford's realize: the headwords stay.
	for _, k := range []string{"story|noun", "realize|verb"} {
		if w := words[k]; w.Attrs["variety"] != "" || w.Attrs["spelling"] != "" {
			t.Errorf("%s keeps its own meanings, no label: %+v", k, w)
		}
	}
	if w := words["tire|noun"]; w.Attrs["spelling"] != "tyre" || w.Attrs["variety"] != "" {
		t.Errorf("tire: the other etymology's entry links tyre, unlabelled: %+v", w)
	}
	if w := words["anesthetize|verb"]; w.Attrs["spelling"] != "anaesthetize" {
		t.Errorf("anesthetize %+v", w)
	}
	if f := words["favorite|adjective"]; f.Attrs["variety"] != varietyUS || f.Attrs["spelling"] != "favourite" {
		t.Errorf("favorite %+v", f)
	}
	if s := words["sidewalk|noun"]; s.Attrs["variety"] != varietyUS || s.Readings[0].Value != "/ˈsaɪdwɔːk/" {
		t.Errorf("sidewalk %+v", s)
	}
	// "(generally formal in US, Canada)", tagged only "Canada" as on Wiktionary, names the register there, not a word only America uses: no variety (good evening).
	if g := words["good evening|interjection"]; g.Attrs["variety"] != "" {
		t.Errorf("good evening: a register label in the US is no American word: %+v", g)
	}
	if h := words["house|noun"]; h.Attrs["ipaUS"] != "" || h.Readings[0].Value != "/haʊs/" {
		t.Errorf("house: one transcription for both accents, no ipaUS: %+v", h)
	}
	if s := words["species|noun"]; len(s.Readings) != 1 {
		t.Errorf("species: an IPA with no accent named is the reading: %+v", s)
	}
	m, err := os.ReadFile(filepath.Join(out, idWords, "manifest.json"))
	if err != nil || !strings.Contains(string(m), `"language": "en"`) {
		t.Errorf("manifest %s %v", m, err)
	}
}

// The meanings: English definitions without old senses; German from the tables first, else German Wiktionary, nouns
// with their article; Croatian from Latin Serbo-Croatian lines without tone marks, Cyrillic and ekavian lines left out;
// a US spelling's one line.
func TestMeanings(t *testing.T) {
	out := buildFixture(t)
	en := readLines[packkit.GlossLine](t, filepath.Join(out, idMeaningEN, "glosses.json"))
	de := readLines[packkit.GlossLine](t, filepath.Join(out, idMeaningDE, "glosses.json"))
	hr := readLines[packkit.GlossLine](t, filepath.Join(out, idMeaningHR, "glosses.json"))
	check := func(name string, got packkit.GlossLine, want [][]string) {
		t.Helper()
		if len(got.Senses) != len(want) {
			t.Errorf("%s: %q, want %q", name, got.Senses, want)
			return
		}
		for i := range want {
			if !slices.Equal(got.Senses[i], want[i]) {
				t.Errorf("%s: %q, want %q", name, got.Senses, want)
			}
		}
	}
	check("en go", en["go|verb"], [][]string{{"(intransitive) To move from one place to another."}})
	check("en colour", en["colour|noun"], [][]string{{"(uncountable) The spectral composition of visible light."}})
	check("en color", en["color|noun"], [][]string{{"US spelling of colour."}})
	check("de colour", de["colour|noun"], [][]string{{"die Farbe"}})
	check("de color", de["color|noun"], [][]string{{"amerikanische Schreibung von colour"}})
	check("de go", de["go|verb"], [][]string{{"(to move) gehen, fahren"}, {"(to walk) gehen"}})
	check("de house (table before German Wiktionary)", de["house|noun"], [][]string{{"das Haus"}})
	check("de species (German Wiktionary, no table)", de["species|noun"], [][]string{{"die Spezies, die Art"}})
	check("en storey (one sense of story)", en["storey|noun"], [][]string{{"A floor of a building."}})
	check("de storey", de["storey|noun"], [][]string{{"das Stockwerk"}})
	check("en story keeps its meanings", en["story|noun"], [][]string{{"A sequence of real or fictional events."}, {"(US) A floor of a building."}})
	check("en draught (no one headword: its own entry)", en["draught|noun"], [][]string{{"A piece in the game of draughts."}})
	check("en plaintiff (historical is no dated sense)", en["plaintiff|noun"], [][]string{{"A party bringing a suit in civil law."}})
	check("en grey (gray's first page only)", en["grey|noun"], [][]string{{"An achromatic colour between black and white."}})
	check("en gray keeps the SI unit", en["gray|noun"], [][]string{{"US spelling of grey."}, {"The SI unit of absorbed radiation."}})
	check("de gray", de["gray|noun"], [][]string{{"amerikanische Schreibung von grey"}, {"das Gray"}})
	check("de January (a name a learner needs)", de["January|name"], [][]string{{"Januar"}})
	check("de tire (joined: the spelling line, then its own)", de["tire|noun"], [][]string{{"amerikanische Schreibung von tyre"}, {"die Reihe"}})
	check("en realise", en["realise|verb"], [][]string{{"To become aware of a fact."}})
	check("en realize keeps its meanings", en["realize|verb"], [][]string{{"To become aware of a fact."}})
	check("en tire", en["tire|noun"], [][]string{{"US spelling of tyre."}, {"A tier, row, or rank."}, {"A child's apron."}})
	check("en anaesthetise (second British spelling)", en["anaesthetise|verb"], [][]string{{"To make insensible to pain."}})
	check("de anaesthetise", de["anaesthetise|verb"], [][]string{{"betäuben"}})
	check("de sidewalk", de["sidewalk|noun"], [][]string{{"der Bürgersteig"}})
	check("hr house", hr["house|noun"], [][]string{{"(human abode) kuća"}, {"(debating chamber) komora"}})
	check("hr colour", hr["colour|noun"], [][]string{{"boja"}})
	check("hr go", hr["go|verb"], [][]string{{"ići"}})
	check("hr favourite", hr["favourite|adjective"], [][]string{{"omiljen"}})
	if _, ok := hr["sidewalk|noun"]; ok {
		t.Error("sidewalk has no Croatian line")
	}
	m, err := os.ReadFile(filepath.Join(out, idMeaningEN, "manifest.json"))
	if err != nil || strings.Contains(string(m), "glossLanguage") {
		t.Errorf("the English pack states no glossLanguage: %s %v", m, err)
	}
	m, err = os.ReadFile(filepath.Join(out, idMeaningHR, "manifest.json"))
	if err != nil || !strings.Contains(string(m), `"glossLanguage": "hr"`) {
		t.Errorf("hr manifest %s %v", m, err)
	}
}

// The form index: head-line forms and form pages, archaic forms left out.
func TestForms(t *testing.T) {
	out := buildFixture(t)
	f, err := packkit.Open(filepath.Join(out, idForms, "forms.tsv.gz"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	b, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}
	text := string(b)
	for _, want := range []string{"went\tgo\tverb\tpast\n", "gone\tgo\tverb\tpast,participle\n", "goes\tgo\tverb\tsingular,third-person,present\n",
		"colours\tcolour\tnoun\tplural\n", "colors\tcolor\tnoun\tplural\n", "houses\thouse\tnoun\tplural\n"} {
		if !strings.Contains(text, want) {
			t.Errorf("forms lack %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "goeth") || strings.Contains(text, "wend") {
		t.Errorf("archaic forms indexed:\n%s", text)
	}
}

func TestStripToneMarks(t *testing.T) {
	for in, want := range map[string]string{"kȕća": "kuća", "tr̀čati": "trčati", "ćȅvap": "ćevap", "žèna": "žena", "Đȍrđe": "Đorđe", "bȍja": "boja"} {
		if got := stripToneMarks(in); got != want {
			t.Errorf("%s: %s, want %s", in, got, want)
		}
	}
}

func TestGermanWord(t *testing.T) {
	for in, want := range map[string]string{
		"Milchprodukt: Käse": "Käse",
		"der Krieger: Person, deren Berufung es ist zu kämpfen": "der Krieger",
		"die Spezies, die Art": "die Spezies, die Art",
		"zwischen schwarz und weiß: von ähnlicher Farbe wie dunkle Regenwolken": "zwischen schwarz und weiß: von ähnlicher Farbe wie dunkle Regenwolken",
	} {
		if got := germanWord(in); got != want {
			t.Errorf("germanWord(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDropEkavian(t *testing.T) {
	got := dropEkavian([]string{"smer", "smjer", "poverenstvo", "povjerenstvo", "komisija", "mleko", "mlijeko", "vreme"})
	if want := []string{"smjer", "povjerenstvo", "komisija", "mlijeko", "vreme"}; !slices.Equal(got, want) {
		t.Errorf("dropEkavian = %q, want %q", got, want)
	}
}

func TestPickIPA(t *testing.T) {
	s := func(ipa string, tags ...string) kSound { return kSound{IPA: ipa, Tags: tags} }
	for _, c := range []struct {
		name    string
		sounds  []kSound
		rp, gaE string
	}{
		{"RP shared with Australia", []kSound{s("/bɹiːð/", "Australia", "New-Zealand", "Received-Pronunciation"), s("/bɹið/", "Canada", "General-American"), s("/bɹiːv/")}, "/bɹiːð/", "/bɹið/"},
		{"phonemic before phonetic", []kSound{s("/θɹɪl/"), s("[θɾ̪̊ɪɫ]", "Received-Pronunciation", "US")}, "/θɹɪl/", ""},
		{"regional only and Standard Southern British skipped", []kSound{s("/sawˈθɪjst/", "British", "Southern", "Standard"), s("/lʉk/", "Scotland")}, "", ""},
		{"RP also tagged Standard Southern British", []kSound{s("/ˌsʌʊθ.ˈɪjst/", "British", "Southern", "Standard"), s("/bəˈnɑːnə/", "British", "Received-Pronunciation", "Southern", "Standard"), s("/bəˈnænə/", "General-American")}, "/bəˈnɑːnə/", "/bəˈnænə/"},
		{"an untagged American line is no British reading", []kSound{s("/ˈbɹiːdɚ/")}, "", "/ˈbɹiːdɚ/"},
		{"dialect and regional lines are never picked", []kSound{s("/sɪn/", "UK", "dialectal"), s("/ˈuːt/", "Northumbria", "UK"), s("/siːn/"), s("/dɹiːn/", "US", "dialectal")}, "/siːn/", ""},
		{"UK shared with other countries", []kSound{s("/ɪz/", "Australia", "Canada", "UK", "US")}, "/ɪz/", ""},
		{"ä is IPA", []kSound{s("/ˈäʊ̯t/", "Received-Pronunciation")}, "/ˈäʊ̯t/", ""},
		{"UK and US line is both", []kSound{s("/ˈɛv.ɪ.dəns/", "UK", "US"), s("[ˈɛv.ɪ.ɾɪns]", "US")}, "/ˈɛv.ɪ.dəns/", ""},
	} {
		rp, us := pickIPA(c.sounds)
		if rp != c.rp || us != c.gaE {
			t.Errorf("%s: %q %q, want %q %q", c.name, rp, us, c.rp, c.gaE)
		}
	}
}

func TestSpellingSense(t *testing.T) {
	g := func(gloss string, tags ...string) kSense { return kSense{Glosses: []string{gloss}, Tags: tags} }
	alt := g("Alternative spelling of center.", "UK", "Canada", "alt-of", "alternative")
	alt.AltOf = []kLink{{Word: "center"}}
	for _, c := range []struct {
		s       kSense
		target  string
		british bool
		ok      bool
	}{
		{g("Commonwealth and Ireland standard spelling of color."), "color", true, true},
		{g("Australia, UK, Canada, Ireland, New Zealand, and South Africa standard spelling of center."), "center", true, true},
		{g("Commonwealth spelling of mold (“loose soil”)."), "mold", true, true},
		{g("US standard spelling of favourite."), "favourite", false, true},
		{g("American spelling of grey"), "grey", false, true},
		{g("Non-Oxford British standard spelling of realize."), "realize", true, true},
		{alt, "center", true, true},
		{g("Alternative spelling of judgement."), "", false, false},
		{g("UK standard form of pajamas."), "pajamas", true, true},
		{func() kSense {
			k := g("Alternative form of strong.", "UK", "Northern-England", "dialectal", "alt-of")
			k.AltOf = []kLink{{Word: "strong"}}
			return k
		}(), "", false, false},
		{g("UK and US spelling of whatever."), "", false, false},
		{g("To move from one place to another."), "", false, false},
	} {
		sp, ok := spellingSense(c.s)
		if sp.target != c.target || sp.british != c.british || ok != c.ok {
			t.Errorf("%q: %+v %v, want %q %v %v", c.s.Glosses[0], sp, ok, c.target, c.british, c.ok)
		}
	}
	if sp, _ := spellingSense(g("Commonwealth spelling of mold (“loose soil”).")); sp.sense != "loose soil" || sp.shared {
		t.Errorf("mold: %+v", sp)
	}
	if sp, _ := spellingSense(g("US and Canada spelling of tyre: The rubber covering on a wheel.")); sp.target != "tyre" || sp.sense != "The rubber covering on a wheel" || sp.british {
		t.Errorf("tire: %+v", sp)
	}
	if sp, _ := spellingSense(g("Non-Oxford British English standard spelling of realize.")); !sp.shared || !sp.british {
		t.Errorf("realise: %+v", sp)
	}
	got := britishSenses([]enSense{{gloss: "(Canada, US) The point in the middle.", tags: []string{"Canada", "US", "alternative"}}, {gloss: "(US, figuratively) A focus."}})
	if got[0].gloss != "The point in the middle." || len(got[0].tags) != 0 || got[1].gloss != "(figuratively) A focus." {
		t.Errorf("britishSenses = %+v", got)
	}
}

func TestWholeIPA(t *testing.T) {
	for ipa, want := range map[string]bool{"/ˈkʌl.ə(ɹ)/": true, "[θɾ̪̊ɪɫ]": true, "/ˈd͡ʒʊ-/": false, "/ə-/": false, "/di-ˈbär-mənt/": false, "/ˈdôr-ˌkē-pər/": false} {
		if got := wholeIPA(ipa); got != want {
			t.Errorf("wholeIPA(%q) = %v", ipa, got)
		}
	}
}

func TestLooksAmerican(t *testing.T) {
	for ipa, want := range map[string]bool{"/boʊθ/": true, "/foɹ/": true, "/ˈtɹɛʒəɹ/": true, "/ˈbɹiːdɚ/": true,
		"/bəʊθ/": false, "/fɔː/": false, "/ˈvɛɹi/": false, "/ˈkʌl.ə(ɹ)/": false, "/ˈɹʌn/": false} {
		if got := looksAmerican(ipa); got != want {
			t.Errorf("looksAmerican(%q) = %v", ipa, got)
		}
	}
}

func TestFitGlossCutsLongSenses(t *testing.T) {
	var st meaningStats
	long := "The third season of the year. " + strings.Repeat("It comes after summer and before winter in the temperate zones ", 6)
	if g, ok := fitGloss(long, &st); !ok || g != "The third season of the year." || st.cutLong != 1 {
		t.Errorf("fitGloss = %q %v %+v", g, ok, st)
	}
}

func TestLatinOnly(t *testing.T) {
	for w, want := range map[string]bool{"kuća": true, "voda": true, "вода": false, "وۉدا": false, "ⱑⱍⰻⰴⰰ": false} {
		if latinOnly(w) != want {
			t.Errorf("latinOnly(%q)", w)
		}
	}
}

func TestFormsLead(t *testing.T) {
	for _, c := range []struct {
		l    lemma
		want bool
	}{
		{lemma{word: "i", pos: "numeral", senses: []enSense{{gloss: "One."}}}, false},
		{lemma{word: "cum", pos: "verb", senses: []enSense{{gloss: "x", tags: []string{"slang", "vulgar"}}}}, false},
		{lemma{word: "come", pos: "verb", senses: []enSense{{gloss: "To move nearer."}, {gloss: "x", tags: []string{"slang"}}}}, true},
	} {
		if got := formsLead(&c.l); got != c.want {
			t.Errorf("formsLead(%s) = %v", c.l.word, got)
		}
	}
}

func TestTargetWordGerman(t *testing.T) {
	for _, c := range []struct {
		t    kTranslation
		want string
	}{
		{kTranslation{Code: "de", Lang: "German", Word: "Haus", Tags: []string{"neuter"}}, "das Haus"},
		{kTranslation{Code: "de", Lang: "German", Word: "Huus", Tags: []string{"Alemannic-German", "neuter"}}, ""},
		{kTranslation{Code: "de", Lang: "Bavarian German", Word: "Haus"}, ""},
		{kTranslation{Code: "de", Lang: "German", Word: "Katze", Tags: []string{"masculine", "feminine"}}, "Katze"},
	} {
		if got, _ := targetWord(c.t, "de", "noun"); got != c.want {
			t.Errorf("targetWord(%+v) = %q, want %q", c.t, got, c.want)
		}
	}
	var st meaningStats
	if g, ok := fitGloss("(colour, see also dark-skinned\n) schwarz", &st); !ok || g != "(colour, see also dark-skinned ) schwarz" {
		t.Errorf("fitGloss with a newline = %q %v", g, ok)
	}
}

func TestFormTargets(t *testing.T) {
	lx := newLexicon()
	lx.byKey["bread and butter|noun"] = &lemma{word: "bread and butter", pos: "noun"}
	for in, want := range map[string][]string{"good and well": {"good", "well"}, "go": {"go"}, "bread and butter": {"bread and butter"}, "": nil} {
		if got := lx.formTargets(in, "noun"); !slices.Equal(got, want) {
			t.Errorf("formTargets(%q) = %q", in, got)
		}
	}
}

func TestReadFormPageNeedsAnInflection(t *testing.T) {
	agent := kEntry{Word: "drawer", Pos: "noun", Senses: []kSense{{Glosses: []string{"Agent noun of draw."}, Tags: []string{"form-of"}, FormOf: []kLink{{Word: "draw"}}}}}
	if _, ok := readFormPage(agent, "noun"); ok {
		t.Error("drawer: an agent noun is no form of draw")
	}
	plural := kEntry{Word: "keys", Pos: "noun", Senses: []kSense{{Glosses: []string{"plural of key"}, Tags: []string{"form-of", "plural"}, FormOf: []kLink{{Word: "key"}}}}}
	if p, ok := readFormPage(plural, "noun"); !ok || p.of[0].lemma != "key" {
		t.Errorf("keys: %+v %v", p, ok)
	}
}

func TestPickIPANotes(t *testing.T) {
	n := func(ipa, note string) kSound { return kSound{IPA: ipa, Note: note} }
	would := []kSound{n("/wəd/", "weak form"), n("/əd/", "weak form"), n("/(w)ʊ(l)d/", "Early Modern, weak form"),
		n("/wʊd/", "Received Pronunciation, General American, Australia, strong form"), n("/wɵd/", "Standard Southern British, strong form"),
		n("/wʉd/", "Scotland, Northern Ireland, strong form")}
	if rp, us := pickIPA(would); rp != "/wʊd/" || us != "" {
		t.Errorf("would: %q %q", rp, us)
	}
	if rp, _ := pickIPA([]kSound{n("/ən/", "weak form")}); rp != "/ən/" {
		t.Errorf("a weak form alone stays: %q", rp)
	}
	if rp, _ := pickIPA([]kSound{n("/ən/", "weak form"), n("/ɪn/", "")}); rp != "/ɪn/" {
		t.Errorf("in: %q", rp)
	}
}

func TestPlainAltAndNotes(t *testing.T) {
	okay := kEntry{Word: "okay", Senses: []kSense{{Glosses: []string{"Alternative spelling of OK."}, Tags: []string{"alt-of"}, AltOf: []kLink{{Word: "OK"}}}}}
	if tg, ok := plainAlt(okay); !ok || tg != "OK" {
		t.Errorf("okay: %q %v", tg, ok)
	}
	miss := kEntry{Word: "recieve", Senses: []kSense{{Glosses: []string{"Misspelling of receive."}, Tags: []string{"misspelling", "alt-of"}, AltOf: []kLink{{Word: "receive"}}}}}
	if _, ok := plainAlt(miss); ok {
		t.Error("a misspelling is no entry")
	}
	why := []kSound{{IPA: "/waɪ/", Note: "wine–whine merger"}, {IPA: "/ʍaɪ/", Note: "Scotland"}}
	if rp, _ := pickIPA(why); rp != "/waɪ/" {
		t.Errorf("why: a sound-change note is no accent: %q", rp)
	}
}

func TestSenseOrder(t *testing.T) {
	e := kEntry{
		Senses: []kSense{
			{Glosses: []string{"An adult male human."}},
			{Glosses: []string{"A piece in board games."}, Translations: []kTranslation{{Code: "de", Word: "Stein"}}},
		},
		Translations: []kTranslation{
			{Code: "de", Word: "Gerede", Sense: "idle talk"},
			{Code: "de", Word: "Mann", Sense: "adult male human"},
		},
	}
	var got []string
	for _, tr := range senseOrder(e) {
		got = append(got, tr.Word)
	}
	if want := []string{"Mann", "Stein", "Gerede"}; !slices.Equal(got, want) {
		t.Errorf("senseOrder = %v, want %v", got, want)
	}
	order := func(e kEntry) []string {
		var out []string
		for _, tr := range senseOrder(e) {
			out = append(out, tr.Word)
		}
		return out
	}
	// son: the adopted son's table is the second sense's own, and the everyday table's label shares too few words with
	// the first sense to stand there by itself; as the page-level label closest to the first sense, which has no table,
	// it moves there. A label naming no word of the first sense stays last.
	son := kEntry{
		Senses: []kSense{
			{Glosses: []string{"One's male offspring."}},
			{Glosses: []string{"A male adopted person in relation to his adoptive parents."}, Translations: []kTranslation{{Code: "de", Word: "Adoptivsohn", Sense: "an adopted son"}}},
		},
		Translations: []kTranslation{
			{Code: "de", Word: "Wortspiel", Sense: "pun"},
			{Code: "de", Word: "Sohn", Sense: "a male person in relation to his parents"},
		},
	}
	if got, want := order(son), []string{"Sohn", "Adoptivsohn", "Wortspiel"}; !slices.Equal(got, want) {
		t.Errorf("son: senseOrder = %v, want %v", got, want)
	}
	for _, c := range []struct {
		name string
		e    kEntry
		want []string
	}{
		{"a label already at the first sense: nothing moves", kEntry{
			Senses:       []kSense{{Glosses: []string{"A female child."}}, {Glosses: []string{"A young woman."}, Translations: []kTranslation{{Code: "de", Word: "junge Frau"}}}},
			Translations: []kTranslation{{Code: "de", Word: "Frau", Sense: "woman"}, {Code: "de", Word: "Mädchen", Sense: "female child"}},
		}, []string{"Mädchen", "junge Frau", "Frau"}},
		{"the first sense has its own table: nothing moves", kEntry{
			Senses:       []kSense{{Glosses: []string{"A female child."}, Translations: []kTranslation{{Code: "de", Word: "Mädchen"}}}},
			Translations: []kTranslation{{Code: "de", Word: "Kind", Sense: "child (colloquial)"}},
		}, []string{"Mädchen", "Kind"}},
		{"a tie: the first label in page order moves", kEntry{
			Senses: []kSense{
				{Glosses: []string{"A small, bright light."}},
				{Glosses: []string{"A lamp post."}, Translations: []kTranslation{{Code: "de", Word: "Laterne"}}},
			},
			// both labels name too few of the first sense's words to be matched there, and each shares one word with it
			Translations: []kTranslation{{Code: "de", Word: "Licht", Sense: "light source lamp"}, {Code: "de", Word: "Glanz", Sense: "bright shine glow"}},
		}, []string{"Licht", "Laterne", "Glanz"}},
		{"a table without a German or Croatian line neither wins nor blocks the move", kEntry{
			Senses: []kSense{
				{Glosses: []string{"One's male offspring."}},
				{Glosses: []string{"A male adopted person in relation to his adoptive parents."}, Translations: []kTranslation{{Code: "de", Word: "Adoptivsohn"}}},
			},
			Translations: []kTranslation{{Code: "fr", Word: "rejeton", Sense: "offspring, scion"}, {Code: "de", Word: "Sohn", Sense: "a male person in relation to his parents"}},
		}, []string{"Sohn", "rejeton", "Adoptivsohn"}},
		{"a table without a German or Croatian line does not win the move", kEntry{
			Senses: []kSense{
				{Glosses: []string{"One's male offspring child."}},
				{Glosses: []string{"A male adopted person in relation to his adoptive parents."}, Translations: []kTranslation{{Code: "de", Word: "Adoptivsohn"}}},
			},
			Translations: []kTranslation{{Code: "fr", Word: "fiston", Sense: "male offspring child kid boy lad sonny junior"}, {Code: "de", Word: "Sohn", Sense: "a male person in relation to his parents"}},
		}, []string{"Sohn", "Adoptivsohn", "fiston"}},
		{"a first sense with only a French table of its own takes the German one", kEntry{
			Senses: []kSense{
				{Glosses: []string{"One's male offspring."}, Translations: []kTranslation{{Code: "fr", Word: "fils"}}},
				{Glosses: []string{"A male adopted person in relation to his adoptive parents."}, Translations: []kTranslation{{Code: "de", Word: "Adoptivsohn"}}},
			},
			Translations: []kTranslation{{Code: "de", Word: "Sohn", Sense: "a male person in relation to his parents"}},
		}, []string{"fils", "Sohn", "Adoptivsohn"}},
		{"a Croatian line makes a sense's own table", kEntry{
			Senses:       []kSense{{Glosses: []string{"A female child."}, Translations: []kTranslation{{Code: "sh", Word: "djevojčica"}}}, {Glosses: []string{"A young woman."}}},
			Translations: []kTranslation{{Code: "de", Word: "Kind", Sense: "(informal) a colloquial child"}, {Code: "de", Word: "Mädchen", Sense: "young woman"}},
		}, []string{"djevojčica", "Mädchen", "Kind"}},
		{"another label sharing a word does not displace the one at the first sense", kEntry{
			Senses:       []kSense{{Glosses: []string{"A female child."}}, {Glosses: []string{"A young female adult."}, Translations: []kTranslation{{Code: "de", Word: "junge Frau"}}}},
			Translations: []kTranslation{{Code: "de", Word: "Frau", Sense: "young female adult"}, {Code: "de", Word: "Mädchen", Sense: "female child"}},
		}, []string{"Mädchen", "junge Frau", "Frau"}},
		{"a label the match put at a later sense moves to the first", kEntry{
			Senses: []kSense{
				{Glosses: []string{"Of a green hue."}},
				{Glosses: []string{"Having green as part of its colour; greenish."}},
				{Glosses: []string{"(of fruit) Unripe."}, Translations: []kTranslation{{Code: "de", Word: "unreif"}}},
			},
			Translations: []kTranslation{{Code: "de", Word: "grün", Sense: "having green as its colour"}},
		}, []string{"grün", "unreif"}},
		{"a label that named no sense moves with one shared word", kEntry{
			Senses: []kSense{
				{Glosses: []string{"A seller of fresh fish."}},
				{Glosses: []string{"A dog."}, Translations: []kTranslation{{Code: "de", Word: "Hund"}}},
			},
			Translations: []kTranslation{{Code: "de", Word: "Spieler", Sense: "(card games) fish who plays poorly"}},
		}, []string{"Spieler", "Hund"}},
		{"a dated first sense is not the first", kEntry{
			Senses: []kSense{
				{Glosses: []string{"A young unmarried male servant."}, Tags: []string{"obsolete"}},
				{Glosses: []string{"A male child."}, Translations: []kTranslation{{Code: "de", Word: "Junge"}}},
				{Glosses: []string{"A waiter or servant."}},
			},
			Translations: []kTranslation{{Code: "de", Word: "Kellner", Sense: "waiter or servant at table"}},
		}, []string{"Junge", "Kellner"}},
		{"a dated sense's table comes after the first sense's", kEntry{
			Senses: []kSense{
				{Glosses: []string{"A young unmarried male servant."}, Tags: []string{"obsolete"}, Translations: []kTranslation{{Code: "de", Word: "Knappe"}}},
				{Glosses: []string{"A male child."}},
			},
			Translations: []kTranslation{{Code: "de", Word: "Junge", Sense: "male child, young male"}},
		}, []string{"Junge", "Knappe"}},
		{"a generic head noun is no shared word", kEntry{
			Senses:       []kSense{{Glosses: []string{"A person who fishes."}}, {Glosses: []string{"(slang) A gullible person."}, Translations: []kTranslation{{Code: "de", Word: "Trottel"}}}},
			Translations: []kTranslation{{Code: "de", Word: "Gimpel", Sense: "gullible person"}},
		}, []string{"Trottel", "Gimpel"}},
		{"the first sense is the first the words keep", kEntry{
			Senses: []kSense{
				{Glosses: []string{"plural of son"}, Tags: []string{"form-of"}},
				{Glosses: []string{"One's male offspring."}},
				{Glosses: []string{"A male adopted person in relation to his adoptive parents."}, Translations: []kTranslation{{Code: "de", Word: "Adoptivsohn"}}},
			},
			Translations: []kTranslation{{Code: "de", Word: "Sohn", Sense: "a male person in relation to his parents"}},
		}, []string{"Sohn", "Adoptivsohn"}},
	} {
		if got := order(c.e); !slices.Equal(got, c.want) {
			t.Errorf("%s: senseOrder = %v, want %v", c.name, got, c.want)
		}
	}
	// Only a label loses its tail: a gloss keeps "see", and "see-through" is no cross-reference.
	if w := labelWords("To look; see with the eyes."); !w["see"] || !w["eyes"] {
		t.Errorf("a gloss keeps its words: %v", w)
	}
	if w := tableLabelWords("(see-through) transparent fabric"); !w["transparent"] || !w["through"] {
		t.Errorf("see-through: %v", w)
	}
	if w := tableLabelWords("blue (dark; see also navy) colour"); !w["colour"] || w["navy"] {
		t.Errorf("a see-also inside a bracket: %v", w)
	}
	if w := tableLabelWords("(see also navy) blue-coloured"); !w["blue"] || w["navy"] {
		t.Errorf("a leading (see also ...): %v", w)
	}
	for _, label := range []string{"blue-coloured—see also navy", "blue-coloured, see also navy", "blue-coloured — See also navy blue", "blue-coloured – see also navy", "blue-coloured - see also navy", "blue-coloured (see also navy)", "blue-coloured; see also navy"} {
		if w := tableLabelWords(label); w["see"] || w["navy"] || !w["blue"] || !w["coloured"] {
			t.Errorf("%q: label words %v", label, w)
		}
	}
	// blue: a label's "see also" names other entries, not the sense, so the label is matched without it.
	if i, _ := labelSense([]kSense{{Glosses: []string{"Depressed, sad."}}, {Glosses: []string{"Of a blue hue."}}}, "blue-coloured — see also dark blue, light blue, navy blue, sky blue"); i != 1 {
		t.Errorf("blue: label at sense %d, want 1", i)
	}
}

func TestMarginal(t *testing.T) {
	for _, c := range []struct {
		s    enSense
		want bool
	}{
		{enSense{gloss: "A woman's breasts.", tags: []string{"slang"}}, true},
		{enSense{gloss: "simple subjunctive of be"}, true},
		{enSense{gloss: "(Southern US or African-American Vernacular) remote past form of be."}, true},
		{enSense{gloss: "The circumstances of a certain time.", tags: []string{"plural-only"}}, false},
		{enSense{gloss: "To improve.", tags: []string{"transitive"}}, false},
	} {
		if got := marginal(c.s); got != c.want {
			t.Errorf("marginal(%q) = %v, want %v", c.s.gloss, got, c.want)
		}
	}
}

func TestMarginalKeepsBritishAndAmericanMeanings(t *testing.T) {
	for _, s := range []enSense{
		{gloss: "The cinema.", tags: []string{"UK", "Ireland"}},
		{gloss: "Courgettes.", tags: []string{"US", "Canada"}},
	} {
		if marginal(s) {
			t.Errorf("marginal(%q, %v) = true, want false", s.gloss, s.tags)
		}
	}
}

func TestFrequency(t *testing.T) {
	out := buildFixture(t)
	b, err := os.ReadFile(filepath.Join(out, "en-frequency", "freq.csv"))
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(b)), "\n")
	if rows[0] != "term,reading,rank" {
		t.Fatalf("header %q", rows[0])
	}
	var terms []string
	for _, r := range rows[1:] {
		terms = append(terms, strings.Split(r, ",")[0])
	}
	if slices.Contains(terms, "color") || !slices.Contains(terms, "colour") {
		t.Errorf("terms %v: color's count goes to colour", terms)
	}
	if !slices.Contains(terms, "go") {
		t.Errorf("terms %v: go missing", terms)
	}
}

func TestBestSpelling(t *testing.T) {
	for _, c := range []struct {
		sp     []string
		weight map[string]int
		want   string
	}{
		{[]string{"death", "Death"}, map[string]int{"death": 18, "Death": 17}, "death"},
		{[]string{"china", "China"}, map[string]int{"china": 7, "China": 22}, "China"},
		{[]string{"to", "TO"}, map[string]int{"to": 1, "TO": 50}, "to"},
		{[]string{"ok", "OK"}, map[string]int{"OK": 9}, "OK"},
		{[]string{"MET"}, map[string]int{}, ""},
	} {
		if got := bestSpelling(c.sp, c.weight); got != c.want {
			t.Errorf("bestSpelling(%v) = %q, want %q", c.sp, got, c.want)
		}
	}
}

func TestMainPartOfSpeechFirst(t *testing.T) {
	out := buildFixture(t)
	b, err := os.ReadFile(filepath.Join(out, idWords, "dictionary.json"))
	if err != nil {
		t.Fatal(err)
	}
	first := map[string]string{}
	for _, m := range regexp.MustCompile(`"key":\s*"([^"|]+)\|([^"]+)"`).FindAllStringSubmatch(string(b), -1) {
		if _, ok := first[m[1]]; !ok {
			first[m[1]] = m[2]
		}
	}
	if first["go"] != "verb" || first["well"] != "adverb" {
		t.Errorf("first entries go %q, well %q: want the verb (more senses) and the adverb (firstPos)", first["go"], first["well"])
	}
}

func TestAIMeanings(t *testing.T) {
	out := buildFixture(t)
	lines := readLines[glossLine](t, filepath.Join(out, idAI, "glosses.json"))
	want := [][]string{{"(A hole sunk into the ground to reach water.) bunar, zdenac"}, {"(A spring of water.) izvor"}}
	if got := lines["well|noun"].Senses; !reflect.DeepEqual(got, want) {
		t.Errorf("well|noun = %v, want %v (an answer naming no definition is left out)", got, want)
	}
	if len(lines) != 1 {
		t.Errorf("en-hr-ai has %d words, want only well|noun (nothere is no entry)", len(lines))
	}
	b, err := os.ReadFile(filepath.Join(out, "gaps.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "\twell|noun\twell\tnoun\t1) A hole sunk into the ground to reach water. ¦ 2) A spring of water.\t") {
		t.Errorf("gaps.tsv lacks well|noun with its numbered definitions:\n%s", b)
	}
}

func TestLevels(t *testing.T) {
	out := buildFixture(t)
	place := filepath.Join(t.TempDir(), "placements.tsv")
	if err := os.WriteFile(place, []byte("# test\nhouse\tA2\ngo\tA1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := run([]string{"levels", "--frequency", filepath.Join(out, idFrequency), "--words", filepath.Join(out, idWords),
		"--placements", place, "--version", "2026-12-25", "--out", dir}, io.Discard); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, idLevels, "levels.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"go"`) || !strings.Contains(string(b), `"house"`) {
		t.Errorf("levels.json lacks go or house: %s", b)
	}
	if err := os.WriteFile(place, []byte("zorblefluxes\tB1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"levels", "--frequency", filepath.Join(out, idFrequency), "--words", filepath.Join(out, idWords),
		"--placements", place, "--version", "2026-12-25", "--out", dir}, io.Discard); err == nil {
		t.Error("a placement naming no en-words word was accepted")
	}
}

// TestCapSenses: a long first page keeps its first meanings, and the first meaning of a later page (flat, an
// apartment) stays in place of its last ones; one page is cut as it comes.
func TestCapSenses(t *testing.T) {
	var senses [][]string
	var pages []int
	for i := range maxSenses + 5 {
		senses = append(senses, []string{fmt.Sprint("level ", i)})
		pages = append(pages, 0)
	}
	senses = append(senses, []string{"apartment"}, []string{"rooms"})
	pages = append(pages, 1, 1)
	st := &meaningStats{dropped: map[string]int{}}
	got := capSenses(senses, pages, st)
	if len(got) != maxSenses || got[0][0] != "level 0" || got[maxSenses-2][0] != fmt.Sprint("level ", maxSenses-2) || got[maxSenses-1][0] != "apartment" {
		t.Errorf("capSenses kept %v", got)
	}
	if st.cut != 7 {
		t.Errorf("cut = %d, want 7", st.cut)
	}
	if got := capSenses(senses, nil, &meaningStats{}); len(got) != maxSenses || got[maxSenses-1][0] != fmt.Sprint("level ", maxSenses-1) {
		t.Errorf("one page: kept %v", got)
	}
	// three pages: the second page's first meaning sits just inside the cap, the third's past it; both stay
	var three [][]string
	var threePages []int
	for i := range 31 {
		three = append(three, []string{fmt.Sprint("p0-", i)})
		threePages = append(threePages, 0)
	}
	for i := range 9 {
		three = append(three, []string{fmt.Sprint("p1-", i)})
		threePages = append(threePages, 1)
	}
	for i := range 3 {
		three = append(three, []string{fmt.Sprint("p2-", i)})
		threePages = append(threePages, 2)
	}
	got = capSenses(three, threePages, &meaningStats{})
	has := func(s string) bool { return slices.ContainsFunc(got, func(g []string) bool { return g[0] == s }) }
	if len(got) != maxSenses || !has("p1-0") || !has("p2-0") || got[0][0] != "p0-0" || got[len(got)-1][0] != "p2-0" {
		t.Errorf("three pages: kept %v", got)
	}
	if got := capSenses(senses[:3], pages[:3], &meaningStats{}); len(got) != 3 {
		t.Errorf("short list cut to %v", got)
	}
}

// TestDecks: the decks check accepts entries keyed by en-words entries with their written word, and refuses a key
// en-words lacks and a form that is not the entry's word.
func TestDecks(t *testing.T) {
	out := buildFixture(t)
	words := filepath.Join(out, idWords)
	decks := filepath.Join(t.TempDir(), "decks.json")
	write := func(entries string) {
		t.Helper()
		if err := os.WriteFile(decks, []byte(`{"version":1,"language":"en","decks":[{"id":"home","entries":[`+entries+`]}]}`), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"key":"house|noun","form":"house"}`)
	if err := run([]string{"decks", "--words", words, "--decks", decks}, io.Discard); err != nil {
		t.Errorf("a deck of en-words entries: %v", err)
	}
	for _, bad := range []string{`{"key":"zorblefluxes|noun","form":"zorblefluxes"}`, `{"key":"house|noun","form":"houses"}`} {
		write(bad)
		if err := run([]string{"decks", "--words", words, "--decks", decks}, io.Discard); err == nil {
			t.Errorf("%s was accepted", bad)
		}
	}
}

// TestFormalLabel: only the whole word "formal" in the opening label names a register; "informal" (howdy, math) does
// not, and a label later in the gloss does not either.
func TestFormalLabel(t *testing.T) {
	for _, c := range []struct {
		gloss string
		want  bool
	}{
		{"(generally formal in US, Canada) Used as a greeting in the evening.", true},
		{"(Canada, US, informal) Hello.", false},
		{"(US) Mathematics.", false},
		{"A greeting (formal in US).", false},
		{"(formal", false},
	} {
		if got := formalLabel(c.gloss); got != c.want {
			t.Errorf("formalLabel(%q) = %v, want %v", c.gloss, got, c.want)
		}
	}
}
