package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The native-teacher round 1 on the real build (2026-12-22, REVIEW.md): the adjudicator's decisions D1–D7 and
// D14–D16, on lines shaped like the real extract's.

type wantEntry struct{ key, variety, spelling, meaning string }

func checkEntries(t *testing.T, out string, cases []wantEntry) {
	t.Helper()
	keys, _ := words(t, out)
	en := meaningsOf(t, out, idMeaningEN)
	for _, c := range cases {
		l, ok := keys[c.key]
		if !ok {
			t.Errorf("no entry %s", c.key)
			continue
		}
		if l.Attrs["variety"] != c.variety || l.Attrs["spelling"] != c.spelling {
			t.Errorf("%s: variety %q spelling %q, want %q %q", c.key, l.Attrs["variety"], l.Attrs["spelling"], c.variety, c.spelling)
		}
		if got := en[c.key]; len(got) == 0 || got[0][0] != c.meaning {
			t.Errorf("%s (en) = %v, want %q first", c.key, got, c.meaning)
		}
	}
}

// D1: "(Portugal) alternative form of X" makes X a Brazilian spelling only when the pair is a spelling pair (accents,
// a silent c or p). Another pair is two words: when every sense of X is Brazilian, the European word takes a copy of
// them and PT (brócolos); otherwise it keeps Wiktionary's line with PT, and X keeps its meanings with no variety
// (terrar, friolento).
func TestPortugalAlternativeForms(t *testing.T) {
	out, _ := buildSample(t, sampleOverrides)
	checkEntries(t, out, []wantEntry{
		{"aspeto|noun", "", "", "aspect; look"},
		{"aspecto|noun", varietyBR, "aspeto", "Brazilian spelling of aspeto; in Portugal, the former spelling (before the 1990 spelling reform)"},
		{"brócolos|noun", varietyPT, "", "broccoli"},
		{"brócolis|noun", varietyBR, "", "(Brazil) broccoli"},
		{"terrar|verb", varietyPT, "", "(Portugal) alternative form of aterrar (“to fill or cover with earth”)"},
		{"aterrar|verb", "", "", "to land (of an aircraft)"},
		{"friorento|adjective", "", "", "easily feeling the cold (of a person)"},
	})
	// friolento by the rule, without the overrides; the teachers' override (second real build) makes it an
	// alternative form of friorento, used in both countries.
	noOverrides, _ := buildSample(t, "")
	checkEntries(t, noOverrides, []wantEntry{{"friolento|adjective", varietyPT, "", "(Portugal) alternative form of friorento"}})
	checkEntries(t, out, []wantEntry{{"friolento|adjective", "", "friorento", "alternative form of friorento"}})
	keys, _ := words(t, out)
	for _, k := range []string{"aterrar|verb|2", "friorento|adjective|2"} {
		if _, ok := keys[k]; ok {
			t.Errorf("entry %s: a word that is no spelling pair was split into a Brazilian spelling", k)
		}
	}
}

// D2, D7, D14: "former spelling … (before the 1990 spelling reform)" only when Wiktionary's line names 1990 for
// Portugal; an archaic or obsolete spelling, a reform before 1990 or the 1931 agreement's prescribed spelling is an
// "obsolete spelling"; an archaic, dated or obsolete form is a word of its own with Wiktionary's line and labels; a
// Brazilian pre-reform spelling of 1990 is a former Brazilian spelling.
func TestSpellingDates(t *testing.T) {
	out, _ := buildSample(t, sampleOverrides)
	checkEntries(t, out, []wantEntry{
		{"pera|noun", "", "", "pear"},
		{"pera|noun|2", "", "", "archaic form of pedra"},
		{"auga|noun", varietyPT, "", "(Northern Portugal) archaic form of água"},
		{"Mecca|name", varietyPre1990, "Meca", "obsolete spelling of Meca"},
		{"durmir|verb", "", "", "eye dialect spelling of dormir"},
		{"durmir|verb|2", "", "", "obsolete form of dormir"},
		{"traquéia|noun", varietyPre1990, "traqueia", "former Brazilian spelling of traqueia (before the 1990 spelling reform)"},
		{"sôbre|preposition", varietyPre1990, "sobre", "obsolete spelling of sobre"},
		{"dêem|verb", varietyPre1990, "deem", "former spelling of deem (before the 1990 spelling reform)"},
		{"taxi|noun", varietyPre1990, "táxi", "obsolete spelling of táxi"},
		{"lapis|noun", varietyPre1990, "lápis", "obsolete spelling of lápis"},
		// An obsolete "form of" link (form_of) is a word of its own too, not an inflected form.
		{"uaçu|noun", "", "", "rare form of babaçu"},
	})
	de := meaningsOf(t, out, idMeaningDE)
	if got, want := de["traquéia|noun"], "alte brasilianische Schreibweise von traqueia (vor der Rechtschreibreform von 1990)"; len(got) != 1 || got[0][0] != want {
		t.Errorf("traquéia (de) = %v, want %q", got, want)
	}
}

// D3: an obsolete spelling (or obsolete form: araçás) whose written form is a form of pt-forms with the same part of speech makes no entry (nos,
// a form of nós; darão, a form of dar); the form keeps its link to the lemma and REPORT.md names the dropped entries.
// A former spelling stays (dêem). The rule is read without the overrides: the teachers' override (second real build)
// keeps nos|pronoun a headword of its own.
func TestObsoleteSpellingsOfForms(t *testing.T) {
	out, report := buildSample(t, "")
	keys, byWord := words(t, out)
	for _, w := range []string{"nos", "darão", "araçás"} {
		if ls := byWord[w]; len(ls) > 0 {
			t.Errorf("%s: entries %v, want none (an obsolete spelling of a form)", w, ls)
		}
	}
	if _, ok := keys["dêem|verb"]; !ok {
		t.Error("dêem|verb dropped: a former spelling stays")
	}
	forms := string(gunzip(t, mustRead(t, filepath.Join(out, idForms, "forms.tsv.gz"))))
	for _, want := range []string{"nos\tnós\tpronoun\t", "darão\tdar\tverb\t", "araçás\taraçá\tnoun\t"} {
		if !strings.Contains(forms, want) {
			t.Errorf("forms.tsv lacks %q", want)
		}
	}
	if want := "- obsolete spellings and forms left out as forms of another word (pt-forms links them): 3: araçás|noun, darão|verb, nos|pronoun"; !strings.Contains(report, want) {
		t.Errorf("REPORT.md lacks %q:\n%s", want, report)
	}
	withOverrides, _ := buildSample(t, sampleOverrides)
	keys, _ = words(t, withOverrides)
	if l, ok := keys["nos|pronoun"]; !ok || l.Attrs["spelling"] != "" || l.Attrs["variety"] != "" {
		t.Errorf("nos|pronoun with the overrides = %+v, want a headword", l)
	}
}

// D4, D5, D15, D16: a region of Brazil or of Portugal is its country; a country inside a phrase ("proscribed in
// Portugal") is no label; a misspelling has no variety; an eye-dialect spelling takes the country it represents.
func TestVarietyLabels(t *testing.T) {
	out, _ := buildSample(t, sampleOverrides)
	checkEntries(t, out, []wantEntry{
		{"guri|noun", varietyBR, "", "(South Brazil) kid, boy"},
		{"bagual|adjective", varietyBR, "", "(Rio Grande do Sul) untamed (of a horse)"},
		{"caneco|noun", varietyPT, "", "(Azores) mug"},
		{"rapazio|noun", varietyPT, "", "(Trás-os-Montes, collective) a group of boys"},
		{"mandinga|noun", "", "", "(Madeira) trick"},
		{"anarcopunk|noun", "", "", "(prescriptive, proscribed in Portugal) alternative spelling of anarco-punk"},
		{"logar|verb", "", "", "(computing, informal, pronominal in Portugal) to log in"},
		{"Azerbeijão|name", "", "", "(Portugal) misspelling of Azerbaijão"},
		{"bãim|adverb", varietyPT, "", "eye dialect spelling of bem, representing Portugal Portuguese"},
		{"véio|adjective", varietyBR, "", "eye dialect spelling of velho, representing Caipira Portuguese"},
	})
	// A European spelling that takes a Brazilian page's meanings drops the label Brazil (it named the spelling), not
	// a region's: bidé "(South Brazil) bedside table" stays Brazilian.
	en := meaningsOf(t, out, idMeaningEN)
	if got := en["bidé|noun"]; len(got) != 2 || got[1][0] != "(South Brazil) bedside table" {
		t.Errorf("bidé (en) = %v, want the South Brazil sense labelled and last", got)
	}
}

// D6: the overrides make pêras and coadopção (misspellings to Wiktionary) Portugal's former spellings.
func TestOverrideOnVariantForm(t *testing.T) {
	out, _ := buildSample(t, sampleOverrides)
	checkEntries(t, out, []wantEntry{
		{"pêras|noun", varietyPre1990, "peras", "former spelling of peras (before the 1990 spelling reform)"},
		{"coadopção|noun", varietyPre1990, "coadoção", "former spelling of coadoção (before the 1990 spelling reform)"},
		{"coadoção|noun", "", "", "co-adoption"},
		// An override's pre1990 on a page Wiktionary does not date is a former spelling (D2: carácter).
		{"carácter|noun", varietyPre1990, "caráter", "former spelling of caráter (before the 1990 spelling reform)"},
	})
}

func TestPrescribedPointer(t *testing.T) {
	s := kSense{Glosses: []string{"prescribed spelling of pênis /pénis under the Orthographic Agreement of 1931, which was not effectively implemented"}}
	if l, ok := pointerOf(s); !ok || l.Word != "pênis" {
		t.Errorf("pointerOf = %q %v, want pênis", l.Word, ok)
	}
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
