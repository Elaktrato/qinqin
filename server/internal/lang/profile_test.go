package lang_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	. "qinqin/internal/lang"
)

// docs/contracts/languages/profiles.json: the Go table equals the fixture,
// and every code resolves as listed (#199). The web table reads the same file.
func TestProfilesFixture(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "contracts", "languages", "profiles.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fx struct {
		Profiles []Profile `json:"profiles"`
		Resolve  []struct {
			Code    string `json:"code"`
			Profile string `json:"profile"`
		} `json:"resolve"`
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	// Every member of a fixture profile is a field of the table (#709: the
	// new members are not silently dropped).
	var strict struct {
		Profiles []json.RawMessage `json:"profiles"`
	}
	if err := json.Unmarshal(raw, &strict); err != nil {
		t.Fatal(err)
	}
	for _, p := range strict.Profiles {
		dec := json.NewDecoder(bytes.NewReader(p))
		dec.DisallowUnknownFields()
		var one Profile
		if err := dec.Decode(&one); err != nil {
			t.Errorf("fixture profile %s: %v", p, err)
		}
	}
	if !reflect.DeepEqual(Profiles, fx.Profiles) {
		t.Errorf("Profiles = %+v\nfixture %+v", Profiles, fx.Profiles)
	}
	for _, c := range fx.Resolve {
		if got := ProfileOf(c.Code).Code; got != c.Profile {
			t.Errorf("ProfileOf(%q) = %s, want %s", c.Code, got, c.Profile)
		}
	}
	if zh, es := ProfileOf("zh-TW"), ProfileOf("es"); !zh.Tones || zh.Script != ScriptHan || es.Script != ScriptLatin || es.HasCardKind("tone") {
		t.Errorf("zh %+v, es %+v", zh, es)
	}
	if !ProfileOf("ja").Kana || ProfileOf("ja").Tones {
		t.Errorf("ja %+v", ProfileOf("ja"))
	}
	// The writing-system trainer (#204) appears for these languages only.
	for code, want := range map[string][]string{
		"ja-JP": {"hiragana", "katakana"}, "ko": {"hangul"}, "RU_ru": {"cyrillic"}, "zh": {"bopomofo"}, "es": {}, "pt": {}, "": {},
	} {
		if got := ProfileOf(code).WritingSystems; !reflect.DeepEqual(got, want) {
			t.Errorf("WritingSystems of %q = %v, want %v", code, got, want)
		}
	}
}

// The Russian profile (#709): stress is its reading, typed answers and
// search fold stress marks and ё, and its nouns' gender comes from the
// grammar attr (#721); German keeps its umlaut spelling, its article gender
// aid and its whole-word reading.
func TestRussianAndGermanProfiles(t *testing.T) {
	ru, de := ProfileOf("ru-RU"), ProfileOf("de")
	if !reflect.DeepEqual(ru.Readings, []string{"stress"}) || !ru.Folds(FoldStress) || !ru.Folds(FoldYo) || ru.Folds(FoldUmlauts) {
		t.Errorf("ru %+v", ru)
	}
	if ru.GenderAid != GenderGrammar {
		t.Errorf("ru gender aid = %q, want %q", ru.GenderAid, GenderGrammar)
	}
	if !ru.WordCounts || !ru.Translation {
		t.Errorf("ru reads whole words through ru-forms and has translation exercises (#728): %+v", ru)
	}
	if !de.Folds(FoldUmlauts) || de.Folds(FoldYo) || de.GenderAid != GenderArticle || !de.WordCounts || !de.Translation {
		t.Errorf("de %+v", de)
	}
}

// The Portuguese word page and cards (#745): a noun's gender comes from the
// grammar attr pt-words writes, and its IPA readings follow the workspace's
// Show IPA on cards setting; German keeps its IPA as a reading hint.
func TestPortugueseWordPageProfile(t *testing.T) {
	pt, de := ProfileOf("pt-PT"), ProfileOf("de")
	if pt.GenderAid != GenderGrammar {
		t.Errorf("pt gender aid = %q, want %q", pt.GenderAid, GenderGrammar)
	}
	if !pt.WordCounts || !pt.Translation {
		t.Errorf("pt reads whole words through pt-forms and pt-lemma and has translation exercises (#752): %+v", pt)
	}
	if !pt.IPA || de.IPA || ProfileOf("ru").IPA {
		t.Errorf("ipa: pt %v, de %v", pt.IPA, de.IPA)
	}
}

// The Spanish word page, cards and drills (#207, Spanish plan S6): as
// Portuguese, the gender from es-words' grammar attr, IPA readings that
// follow the Show IPA on cards setting and the three grammar drills; the
// Reader reads whole words through es-forms and the pronouns joined to a
// verb (S8).
func TestSpanishWordPageProfile(t *testing.T) {
	es := ProfileOf("es-ES")
	if es.GenderAid != GenderGrammar || !es.IPA || !es.WordCounts || !es.Translation || es.Clitics["lo"] != "pronoun" {
		t.Errorf("es profile: %+v", es)
	}
	if !slices.Equal(es.GrammarDrills, []string{"genders", "plurals", "verb-forms"}) {
		t.Errorf("es grammar drills = %v", es.GrammarDrills)
	}
}

// The Korean drills (#209, Korean plan K19): particles, polite forms and
// number readings, from the project's own drill data, no gender aid.
func TestKoreanDrillsProfile(t *testing.T) {
	ko := ProfileOf("ko-KR")
	if !slices.Equal(ko.GrammarDrills, []string{"particles", "polite-forms", "number-readings"}) || ko.GenderAid != "" {
		t.Errorf("ko grammar drills = %v, gender aid %q", ko.GrammarDrills, ko.GenderAid)
	}
}

// The Malay profile (#210): Latin script read word by word, translation
// exercises, no compounds (a glued word is an affix form, not two words), and
// Indonesian stays a separate language with the fallback profile.
func TestMalayProfile(t *testing.T) {
	ms := ProfileOf("ms-MY")
	if ms.Code != "ms" || ms.Script != ScriptLatin || !ms.WordCounts || !ms.Translation || ms.Compounds || ms.GenderAid != "" || ms.IPA {
		t.Errorf("ms %+v", ms)
	}
	if ProfileOf("id").Code != "*" {
		t.Errorf("Indonesian resolves to %s, want the fallback", ProfileOf("id").Code)
	}
	if !LatinLanguage("ms") || !FitsScript("ms", "Saya suka makan nasi lemak.") {
		t.Error("Malay is a Latin-script language")
	}
}

// The English profile: Latin script read word by word, IPA readings that
// follow the Show IPA on cards setting, accents folded (cafe finds café), no
// compounds (English writes most compounds apart, and a glued word that no
// entry matches is rarely two dictionary words), no gender. No translation
// exercises yet: their prompts are written in the explanation language, which
// is English by default, and the Tatoeba prompts are English sentences.
func TestEnglishProfile(t *testing.T) {
	for _, code := range []string{"en", "en-GB", "EN_us"} {
		en := ProfileOf(code)
		if en.Code != "en" || en.Script != ScriptLatin || !en.WordCounts || en.Translation || en.Compounds || en.GenderAid != "" || !en.IPA {
			t.Errorf("%s: %+v", code, en)
		}
		if !slices.Equal(en.Folding, []string{FoldDiacritics}) {
			t.Errorf("%s folding = %v", code, en.Folding)
		}
	}
}

// The Italian profile: Latin script read word by word, accents folded
// (perche finds perché), gender from the grammar attr, IPA, no compounds,
// and elision (l'uomo is read as l' and uomo). Elision is Italian's and
// French's alone.
func TestItalianProfile(t *testing.T) {
	for _, code := range []string{"it", "it-CH", "IT_it"} {
		it := ProfileOf(code)
		if it.Code != "it" || it.Script != ScriptLatin || !it.WordCounts || !it.Translation || it.Compounds || it.GenderAid != GenderGrammar || !it.IPA || !it.Elision {
			t.Errorf("%s: %+v", code, it)
		}
		if !slices.Equal(it.Folding, []string{FoldDiacritics}) {
			t.Errorf("%s folding = %v", code, it.Folding)
		}
	}
	// English cuts its contractions the other way (it + 's), but on the same switch (lookup.pieceBounds).
	for _, code := range []string{"fr", "en"} {
		if !ProfileOf(code).Elision {
			t.Errorf("%s: Elision = false", code)
		}
	}
	for _, code := range []string{"zh", "ja", "es", "de", "ko", "ru", "pt", "lt", "ms", "xx"} {
		if ProfileOf(code).Elision {
			t.Errorf("%s: Elision = true", code)
		}
	}
}

// The French profile (the French of France): Latin script read word by
// word, accents folded (ecole finds école), gender from the grammar attr,
// IPA, no compounds, and elision (l'homme is read as l' and homme).
func TestFrenchProfile(t *testing.T) {
	for _, code := range []string{"fr", "fr-CA", "FR_fr"} {
		fr := ProfileOf(code)
		if fr.Code != "fr" || fr.Script != ScriptLatin || !fr.WordCounts || !fr.Translation || fr.Compounds || fr.GenderAid != GenderGrammar || !fr.IPA || !fr.Elision {
			t.Errorf("%s: %+v", code, fr)
		}
		if !slices.Equal(fr.Folding, []string{FoldDiacritics}) {
			t.Errorf("%s folding = %v", code, fr.Folding)
		}
	}
}

// Korean alone keeps the Hanja of its words in their origin attr (#209, K9).
func TestHanjaProfile(t *testing.T) {
	for _, code := range []string{"zh", "ja", "es", "de", "ru", "pt", "ms", "xx"} {
		if ProfileOf(code).Hanja {
			t.Errorf("%s: Hanja = true", code)
		}
	}
	if !ProfileOf("ko").Hanja {
		t.Error("ko: Hanja = false")
	}
}

func TestPrimary(t *testing.T) {
	for in, want := range map[string]string{"zh-TW": "zh", "pt_PT": "pt", " KO ": "ko", "ja": "ja", "": "", "-x": ""} {
		if got := Primary(in); got != want {
			t.Errorf("Primary(%q) = %q, want %q", in, got, want)
		}
	}
}
