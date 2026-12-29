package lookup_test

import (
	"context"
	"slices"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/lemma"
	"qinqin/internal/lookup"
	"qinqin/internal/pack"
)

// deWords is a small German dictionary (as the German packs write it) for
// the word-mode tests, under its own language code xd so no other test sees
// its table.
const deWords = `{"entries": [
 {"written": "der", "kind": "word", "glosses": ["the"]},
 {"written": "Kind", "kind": "word", "glosses": ["child"]},
 {"written": "Kinder", "kind": "word", "glosses": ["children"]},
 {"written": "Hund", "kind": "word", "glosses": ["dog"]},
 {"written": "Hütte", "kind": "word", "glosses": ["hut"]},
 {"written": "Essen", "kind": "word", "glosses": ["food"]},
 {"written": "essen", "kind": "word", "glosses": ["to eat"]},
 {"written": "Bein", "kind": "word", "glosses": ["leg"]},
 {"written": "E-Mail", "kind": "word", "glosses": ["e-mail"]},
 {"written": "Adresse", "kind": "word", "glosses": ["address"]},
 {"written": "Arbeit", "kind": "word", "glosses": ["work"]},
 {"written": "Zimmer", "kind": "word", "glosses": ["room"]},
 {"written": "ich", "kind": "word", "glosses": ["I"]},
 {"written": "Ich", "kind": "word", "glosses": ["the self"]}
]}`

func deService(t *testing.T) lookup.Service {
	t.Helper()
	tb, err := lemma.Parse([]byte(`{"format": 2, "language": "xd", "version": "t", "maxDepth": 2,
	 "classes": {"w": {"any": true}},
	 "rules": [{"from": "e", "to": "", "reason": "ending -e", "in": ["w"], "out": "w"},
	           {"from": "n", "to": "", "reason": "ending -n", "in": ["w"], "out": "w"},
	           {"from": "s", "to": "", "reason": "ending -s", "in": ["w"], "out": "w"},
	           {"from": "ern", "to": "", "reason": "plural -ern", "in": ["w"], "out": "w"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	lemma.Register(tb)
	sqlDB := dbtest.Open(t)
	importPack(t, sqlDB, pack.Manifest{
		ID: "xd-test", Name: "xd", Version: "1", Type: "dictionary", Language: "xd",
		License: "CC0-1.0", Attribution: "test", Format: "json",
	}, "dictionary.json", deWords)
	return service(sqlDB)
}

// TestWordModeMatchesWholeWords: an alphabetic word matches only whole —
// never Kind or Kinder inside Kindergarten — from any offset in it.
func TestWordModeMatchesWholeWords(t *testing.T) {
	s := deService(t)
	if rs := run(t, s, "xd", "Der Kindergarten.", 6); len(rs) != 0 {
		t.Errorf("Kindergarten = %v, want nothing", terms(rs))
	}
	if rs := run(t, s, "xd", "Den Kindern", 7); len(rs) == 0 || rs[0].Term != "Kind" || rs[0].Start != 4 || rs[0].End != 11 || rs[0].Matched != "Kindern" {
		t.Errorf("Kindern at 7 = %+v, want Kind over [4,11)", rs)
	}
}

// TestWordModeCase: a capital at the start of a sentence finds the lower-case
// word, and in the middle of a sentence the spelling as written ranks first
// (Essen the noun before essen).
func TestWordModeCase(t *testing.T) {
	s := deService(t)
	if rs := run(t, s, "xd", "Der Hund", 0); len(rs) != 1 || rs[0].Term != "der" || rs[0].Matched != "Der" {
		t.Errorf("Der = %+v, want der", rs)
	}
	rs := run(t, s, "xd", "das Essen", 4)
	if got := terms(rs); len(got) != 2 || rs[0].Term != "Essen" || rs[1].Term != "essen" {
		t.Errorf("Essen = %v, want the noun first", got)
	}
	if rs := run(t, s, "xd", "ZIMMER", 2); len(rs) != 1 || rs[0].Term != "Zimmer" {
		t.Errorf("ZIMMER = %v, want Zimmer", terms(rs))
	}
}

// TestWordModeSentenceStart: at the start of a sentence the capital says nothing, so the lower-case word ranks first
// (Ich the pronoun before the noun das Ich, learner test 2026-12-29); in the middle of one the spelling as written
// still does. The start is read from the text before the word: a line break, an end of sentence or a colon, with
// quotes between.
func TestWordModeSentenceStart(t *testing.T) {
	s := deService(t)
	for _, c := range []struct {
		text   string
		offset int
		want   string
	}{
		{"Ich esse.", 0, "ich"},
		{"Gut. Ich esse.", 5, "ich"},
		{"Er sagt: „Ich esse.“", 10, "ich"},
		{"Hallo!\nIch esse.", 7, "ich"},
		{"Essen ist fertig.", 0, "essen"},
		{"das Ich", 4, "Ich"},
		{"das Essen", 4, "Essen"},
		{"Kinder essen.", 0, "Kinder"},
	} {
		rs := run(t, s, "xd", c.text, c.offset)
		if len(rs) == 0 || rs[0].Term != c.want {
			t.Errorf("%q at %d = %v, want %s first", c.text, c.offset, terms(rs), c.want)
		}
	}
}

// TestWordModeCompounds: a word no entry matches whole is read as parts of at
// least three letters that cover it; the part under the offset answers, and
// a word the parts do not cover (beinahe: Bein + ahe) finds nothing.
func TestWordModeCompounds(t *testing.T) {
	s := deService(t)
	ctx := context.Background()
	if rs := run(t, s, "xd", "Hundehütte", 2); len(rs) != 1 || rs[0].Term != "Hund" || rs[0].Start != 0 || rs[0].End != 5 {
		t.Errorf("Hundehütte at 2 = %+v, want Hund over [0,5)", rs)
	}
	if rs := run(t, s, "xd", "Hundehütte", 7); len(rs) != 1 || rs[0].Term != "Hütte" || rs[0].Start != 5 || rs[0].End != 10 {
		t.Errorf("Hundehütte at 7 = %+v, want Hütte over [5,10)", rs)
	}
	if rs := run(t, s, "xd", "Arbeitszimmer", 0); len(rs) != 1 || rs[0].Term != "Arbeit" || rs[0].End != 7 {
		t.Errorf("Arbeitszimmer = %+v, want Arbeit(s)", rs)
	}
	if rs := run(t, s, "xd", "beinahe", 0); len(rs) != 0 {
		t.Errorf("beinahe = %v, want nothing", terms(rs))
	}
	runes := []rune("die E-Mail-Adresse")
	start, end := lookup.WordSpan("xd", runes, 6)
	if start != 4 || end != 18 {
		t.Fatalf("WordSpan = %d,%d, want 4,18", start, end)
	}
	parts, err := s.Parts(ctx, lookup.LangOf("xd"), runes, start, end, nil)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range parts {
		got = append(got, p.Results[0].Term)
	}
	if !slices.Equal(got, []string{"E-Mail", "Adresse"}) {
		t.Errorf("E-Mail-Adresse parts = %v", got)
	}
}

// TestWordModeNoCompoundsInPortuguese (#735): the profile's compounds is off
// for Portuguese, so a word no entry matches whole stays unmatched instead of
// being cut into dictionary words (guarda-chuva is not guarda + chuva here;
// whole hyphenated words and clitics are the Portuguese plan's P3), while the
// whole word is still found.
func TestWordModeNoCompoundsInPortuguese(t *testing.T) {
	sqlDB := dbtest.Open(t)
	importPack(t, sqlDB, pack.Manifest{
		ID: "pt-test", Name: "pt", Version: "1", Type: "dictionary", Language: "pt",
		License: "CC0-1.0", Attribution: "test", Format: "json",
	}, "dictionary.json", `{"entries": [
	 {"written": "guarda", "kind": "word", "glosses": ["guard"]},
	 {"written": "chuva", "kind": "word", "glosses": ["rain"]},
	 {"written": "casa", "kind": "word", "glosses": ["house"]}
	]}`)
	s := service(sqlDB)
	if rs := run(t, s, "pt", "guarda-chuva", 8); len(rs) != 0 {
		t.Errorf("guarda-chuva at 8 = %v, want nothing (no compound cover in Portuguese)", terms(rs))
	}
	if rs := run(t, s, "pt", "guardachuva", 0); len(rs) != 0 {
		t.Errorf("guardachuva = %v, want nothing", terms(rs))
	}
	if rs := run(t, s, "pt", "a casa", 3); len(rs) != 1 || rs[0].Term != "casa" {
		t.Errorf("casa = %v, want casa", terms(rs))
	}
}

// TestWordModeOnlyForAlphabets: Han, kana and Hangul keep the prefix rules,
// and Chinese and Japanese never read Latin words whole.
func TestWordModeOnlyForAlphabets(t *testing.T) {
	for _, c := range []struct {
		lang, text string
		want       bool
	}{{"de", "Haus", true}, {"ru", "дом", true}, {"el", "σπίτι", true}, {"ko", "학교에", false}, {"ja", "Haus", false}, {"zh-tw", "abc", false}, {"de", "1990", false}} {
		if got := lookup.WordMode(c.lang, []rune(c.text), 0); got != c.want {
			t.Errorf("WordMode(%s, %q) = %v, want %v", c.lang, c.text, got, c.want)
		}
	}
}
