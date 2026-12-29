package lookup_test

import (
	"context"
	"slices"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/lookup"
	"qinqin/internal/pack"
)

// itWords is a small Italian dictionary (lang.Profile.Elision): elided
// words as English Wiktionary writes them, with their apostrophe (l', dell',
// po'), and words written with one inside (aujourd'hui stands for a word an
// apostrophe does not cut).
const itWords = `{"entries": [
 {"written": "l'", "kind": "word", "glosses": ["the (before a vowel)"]},
 {"written": "dell'", "kind": "word", "glosses": ["of the (before a vowel)"]},
 {"written": "c'", "kind": "word", "glosses": ["there (before è)"]},
 {"written": "qu'", "kind": "word", "glosses": ["that (before a vowel)"]},
 {"written": "po'", "kind": "word", "glosses": ["a bit"]},
 {"written": "uomo", "kind": "word", "glosses": ["man"]},
 {"written": "acqua", "kind": "word", "glosses": ["water"]},
 {"written": "è", "kind": "word", "glosses": ["is"]},
 {"written": "parola", "kind": "word", "glosses": ["word"]},
 {"written": "aujourd'hui", "kind": "word", "glosses": ["today"]},
 {"written": "a", "kind": "word", "glosses": ["to"]}
]}`

func itService(t *testing.T) lookup.Service {
	t.Helper()
	sqlDB := dbtest.Open(t)
	importPack(t, sqlDB, pack.Manifest{
		ID: "it-test", Name: "it", Version: "1", Type: "dictionary", Language: "it",
		License: "CC0-1.0", Attribution: "test", Format: "json",
	}, "dictionary.json", itWords)
	return service(sqlDB)
}

// TestElisionWordSpan: in a language with elision an apostrophe after a
// letter is part of the word (l'uomo, po'), typographic or not; elsewhere it
// ends the word.
func TestElisionWordSpan(t *testing.T) {
	for _, c := range []struct {
		language, text string
		offset         int
		start, end     int
	}{
		{"it", "vedo l'uomo.", 7, 5, 11},
		{"it", "vedo l’uomo.", 5, 5, 11},
		{"it", "un po' di pane", 3, 3, 6},
		{"it", "'parola'", 1, 1, 8},
		{"it", "l''uomo", 0, 0, 2},
		{"de", "vedo l'uomo.", 7, 7, 11},
		{"xd", "Kaiser’s", 0, 0, 6},
		// The modifier letter apostrophe is a letter in every language.
		{"xd", "пʼять", 0, 0, 5},
		{"it", "ʼndrangheta", 1, 0, 11},
	} {
		runes := []rune(c.text)
		if start, end := lookup.WordSpan(c.language, runes, c.offset); start != c.start || end != c.end {
			t.Errorf("%s %q at %d = [%d,%d), want [%d,%d)", c.language, c.text, c.offset, start, end, c.start, c.end)
		}
	}
}

// TestElidedParts: a word with an apostrophe no entry matches whole is read
// as its pieces, the apostrophe kept with the piece before it (l' + uomo,
// dell' + acqua, c' + è), the typographic apostrophe as the typewriter one;
// the longest run of pieces an entry matches stays one part (qu' +
// aujourd'hui); a last apostrophe no entry keeps is dropped (parola'), one
// that an entry keeps is not (po').
func TestElidedParts(t *testing.T) {
	s := itService(t)
	ctx := context.Background()
	type part struct {
		start, end int
		term       string
	}
	for _, c := range []struct {
		text string
		want []part
	}{
		{"l'uomo", []part{{0, 2, "l'"}, {2, 6, "uomo"}}},
		{"L’uomo", []part{{0, 2, "l'"}, {2, 6, "uomo"}}},
		{"dell'acqua", []part{{0, 5, "dell'"}, {5, 10, "acqua"}}},
		{"c'è", []part{{0, 2, "c'"}, {2, 3, "è"}}},
		{"qu'aujourd'hui", []part{{0, 3, "qu'"}, {3, 14, "aujourd'hui"}}},
		{"aujourd'hui", []part{{0, 11, "aujourd'hui"}}},
		{"po'", []part{{0, 3, "po'"}}},
		{"parola'", []part{{0, 6, "parola"}}},
		{"l'xyzzy", []part{{0, 2, "l'"}}},
		{"xyzzy'acqua", []part{{6, 11, "acqua"}}},
	} {
		runes := []rune(c.text)
		start, end := lookup.WordSpan("it", runes, 0)
		parts, err := s.Parts(ctx, lookup.LangOf("it"), runes, start, end, nil)
		if err != nil {
			t.Fatal(err)
		}
		var got []part
		for _, p := range parts {
			got = append(got, part{p.Start, p.End, p.Results[0].Term})
		}
		if len(got) != len(c.want) {
			t.Errorf("%q = %v, want %v", c.text, got, c.want)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("%q = %v, want %v", c.text, got, c.want)
				break
			}
		}
	}
}

// TestElisionLookup: a lookup at either side of the apostrophe answers that
// piece; the web sends the whole word (lookupWindow.ts wordSpan).
func TestElisionLookup(t *testing.T) {
	s := itService(t)
	if rs := run(t, s, "it", "Vedo l'uomo.", 5); len(rs) == 0 || rs[0].Term != "l'" || rs[0].Start != 5 || rs[0].End != 7 {
		t.Errorf("l' of l'uomo = %+v", rs)
	}
	if rs := run(t, s, "it", "Vedo l’uomo.", 8); len(rs) == 0 || rs[0].Term != "uomo" || rs[0].Start != 7 || rs[0].End != 11 {
		t.Errorf("uomo of l’uomo = %+v", rs)
	}
	// At the apostrophe itself: the piece it ends.
	if rs := run(t, s, "it", "Vedo l'uomo.", 6); len(rs) == 0 || rs[0].Term != "l'" || rs[0].Start != 5 || rs[0].End != 7 {
		t.Errorf("at the apostrophe of l'uomo = %+v", rs)
	}
	if rs := run(t, s, "it", "'parola'", 7); len(rs) == 0 || rs[0].Term != "parola" || rs[0].Start != 1 || rs[0].End != 7 {
		t.Errorf("at a dropped closing apostrophe = %+v", rs)
	}
	if rs := run(t, s, "de", "Vedo l'uomo.", 6); len(rs) != 0 {
		t.Errorf("an apostrophe outside elision = %+v", rs)
	}
	if rs := run(t, s, "it", "un po' di pane", 4); len(rs) == 0 || rs[0].Term != "po'" {
		t.Errorf("po' = %+v", rs)
	}
}

// frWords is a small French dictionary: elided words with their apostrophe,
// and words written with a hyphen (peut-être) that a hyphen does not cut.
const frWords = `{"entries": [
 {"written": "qu'", "kind": "word", "glosses": ["that (before a vowel)"]},
 {"written": "dit", "kind": "word", "glosses": ["said"]},
 {"written": "il", "kind": "word", "glosses": ["he"]},
 {"written": "est", "kind": "word", "glosses": ["is"]},
 {"written": "ce", "kind": "word", "glosses": ["this"]},
 {"written": "a", "kind": "word", "glosses": ["has"]},
 {"written": "peut-être", "kind": "word", "glosses": ["perhaps"]},
 {"written": "donne", "kind": "word", "glosses": ["give"]},
 {"written": "moi", "kind": "word", "glosses": ["me"]},
 {"written": "t", "kind": "word", "glosses": ["you (elided te)"]},
 {"written": "t'", "kind": "word", "glosses": ["you (elided te)"]},
 {"written": "va", "kind": "word", "glosses": ["go"]},
 {"written": "en", "kind": "word", "glosses": ["of it"]},
 {"written": "mange", "kind": "word", "glosses": ["eats"]},
 {"written": "shirt", "kind": "word", "glosses": ["shirt"]}
]}`

// TestHyphenParts: in a language with elision a word with a hyphen no entry
// matches whole is read as its pieces, the hyphen in neither (dit + il, qu' +
// est + ce, a + il past the euphonic t, which is no piece even though fr-words has
// a t); a word an entry has
// with its hyphen stays one (peut-être), and so does the longest run of
// pieces an entry matches.
func TestHyphenParts(t *testing.T) {
	sqlDB := dbtest.Open(t)
	importPack(t, sqlDB, pack.Manifest{
		ID: "fr-test", Name: "fr", Version: "1", Type: "dictionary", Language: "fr",
		License: "CC0-1.0", Attribution: "test", Format: "json",
	}, "dictionary.json", frWords)
	s := service(sqlDB)
	type part struct {
		start, end int
		term       string
	}
	for _, c := range []struct {
		text string
		want []part
	}{
		{"dit-il", []part{{0, 3, "dit"}, {4, 6, "il"}}},
		{"qu'est-ce", []part{{0, 3, "qu'"}, {3, 6, "est"}, {7, 9, "ce"}}},
		{"a-t-il", []part{{0, 1, "a"}, {4, 6, "il"}}},
		{"peut-être", []part{{0, 9, "peut-être"}}},
		{"donne-moi", []part{{0, 5, "donne"}, {6, 9, "moi"}}},
		{"Mange-T-Il", []part{{0, 5, "mange"}, {8, 10, "il"}}},
		{"va-t'en", []part{{0, 2, "va"}, {3, 5, "t'"}, {5, 7, "en"}}},
		{"t-shirt", []part{{0, 1, "t"}, {2, 7, "shirt"}}},
		{"mange-t", []part{{0, 5, "mange"}, {6, 7, "t"}}},
	} {
		runes := []rune(c.text)
		start, end := lookup.WordSpan("fr", runes, 0)
		parts, err := s.Parts(context.Background(), lookup.LangOf("fr"), runes, start, end, nil)
		if err != nil {
			t.Fatal(err)
		}
		var got []part
		for _, p := range parts {
			got = append(got, part{p.Start, p.End, p.Results[0].Term})
		}
		if len(got) != len(c.want) {
			t.Errorf("%q = %v, want %v", c.text, got, c.want)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("%q = %v, want %v", c.text, got, c.want)
				break
			}
		}
	}
	// A lookup on the pronoun of dit-il answers il.
	if rs := run(t, s, "fr", "« Oui », dit-il.", 13); len(rs) == 0 || rs[0].Term != "il" {
		t.Errorf("il of dit-il = %+v", rs)
	}
}

// enWords is a small English dictionary: contractions en-words has whole
// (don't, o'clock), the clitics it writes with their apostrophe ('s, 'll),
// and plain words, among them the full words of the clitics it lacks (not,
// are, would, had).
const enWords = `{"entries": [
 {"written": "don't", "kind": "word", "glosses": ["do not"]},
 {"written": "o'clock", "kind": "word", "glosses": ["of the clock"]},
 {"written": "'s", "kind": "word", "glosses": ["is; has; of (possessive)"]},
 {"written": "'ll", "kind": "word", "glosses": ["will"]},
 {"written": "it", "kind": "word", "glosses": ["it"]},
 {"written": "we", "kind": "word", "glosses": ["we"]},
 {"written": "did", "kind": "word", "glosses": ["past of do"]},
 {"written": "don", "kind": "word", "glosses": ["to put on"]},
 {"written": "t", "kind": "word", "glosses": ["the letter t"]},
 {"written": "students", "kind": "word", "glosses": ["more than one student"]},
 {"written": "ai", "kind": "word", "glosses": ["a sloth"]},
 {"written": "rock", "kind": "word", "glosses": ["a stone"]},
 {"written": "roll", "kind": "word", "glosses": ["to turn over"]},
 {"written": "well", "kind": "word", "glosses": ["in a good way"]},
 {"written": "known", "kind": "word", "glosses": ["past participle of know"]},
 {"written": "you", "kind": "word", "glosses": ["you"]},
 {"written": "re", "kind": "word", "glosses": ["about"]},
 {"written": "d", "kind": "word", "glosses": ["the letter d"]},
 {"written": "n", "kind": "word", "glosses": ["the letter n"]},
 {"written": "cause", "kind": "word", "glosses": ["a reason"]},
 {"written": "o", "kind": "word", "glosses": ["oh"]},
 {"written": "ma", "kind": "word", "glosses": ["mother"]},
 {"written": "not", "kind": "word", "glosses": ["negation"]},
 {"written": "are", "kind": "word", "glosses": ["present of be"]},
 {"written": "would", "kind": "word", "glosses": ["past of will"]},
 {"written": "had", "kind": "word", "glosses": ["past of have"]},
 {"written": "i", "kind": "word", "glosses": ["me"]}
]}`

// TestContractionParts: English cuts a contraction before its apostrophe, the
// apostrophe kept with the clitic (it + 's, we + 'll), n't before its n (did +
// n't); a clitic en-words lacks reads as its full word (n't as not, 're as
// are, 'd as would and had); a contraction en-words has whole
// stays one (don't, never don + t), and a closing apostrophe is dropped
// (students'); n't comes off a verb only (no ai of ain't), an apostrophe
// before no clitic cuts nothing (O'Brien, ma'am, rock'n'roll), and a hyphen
// cuts nothing. A lookup at the apostrophe of it's answers 's.
func TestContractionParts(t *testing.T) {
	sqlDB := dbtest.Open(t)
	importPack(t, sqlDB, pack.Manifest{
		ID: "en-test", Name: "en", Version: "1", Type: "dictionary", Language: "en",
		License: "CC0-1.0", Attribution: "test", Format: "json",
	}, "dictionary.json", enWords)
	s := service(sqlDB)
	type part struct {
		start, end int
		term       string
	}
	for _, c := range []struct {
		text string
		want []part
	}{
		{"don't", []part{{0, 5, "don't"}}},
		{"Don’t", []part{{0, 5, "don't"}}},
		{"o'clock", []part{{0, 7, "o'clock"}}},
		{"it's", []part{{0, 2, "it"}, {2, 4, "'s"}}},
		{"We’ll", []part{{0, 2, "we"}, {2, 5, "'ll"}}},
		{"didn't", []part{{0, 3, "did"}, {3, 6, "not"}}},
		{"didn’t", []part{{0, 3, "did"}, {3, 6, "not"}}},
		{"students'", []part{{0, 8, "students"}}},
		// n't comes off a verb only: ain't is no ai + n't
		{"ain't", nil},
		// an apostrophe before no clitic cuts nothing: no rock, o or ma
		{"rock'n'roll", nil},
		{"O'Brien", nil},
		{"ma'am", nil},
		// English cuts at no hyphen
		{"well-known", nil},
		// a clitic en-words lacks reads as its full word ('re is never re, 'd never the letter d)
		{"you're", []part{{0, 3, "you"}, {3, 6, "are"}}},
		{"I'd", []part{{0, 1, "i"}, {1, 3, "would"}}},
	} {
		runes := []rune(c.text)
		start, end := lookup.WordSpan("en", runes, 0)
		parts, err := s.Parts(context.Background(), lookup.LangOf("en"), runes, start, end, nil)
		if err != nil {
			t.Fatal(err)
		}
		var got []part
		for _, p := range parts {
			got = append(got, part{p.Start, p.End, p.Results[0].Term})
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%q = %v, want %v", c.text, got, c.want)
		}
	}
	if rs := run(t, s, "en", "I think it's late.", 10); len(rs) == 0 || rs[0].Term != "'s" || rs[0].Start != 10 || rs[0].End != 12 {
		t.Errorf("at the apostrophe of it's = %+v", rs)
	}
	// A lookup at the n't of didn't answers not, matched as written.
	if rs := run(t, s, "en", "They didn't come.", 9); len(rs) == 0 || rs[0].Term != "not" || rs[0].Matched != "n't" || rs[0].Start != 8 || rs[0].End != 11 {
		t.Errorf("at the n't of didn't = %+v", rs)
	}
	if rs := run(t, s, "en", "I'd go.", 1); len(rs) != 2 || rs[0].Term != "would" || rs[1].Term != "had" {
		t.Errorf("at the 'd of I'd = %+v", rs)
	}
	if rs := run(t, s, "en", "I think it's late.", 8); len(rs) == 0 || rs[0].Term != "it" {
		t.Errorf("it of it's = %+v", rs)
	}
	// An apostrophe that opens a word is no clitic, wherever the window ends.
	for _, text := range []string{"'cause I said", "'cause"} {
		if rs, err := s.LookupIn(context.Background(), lookup.LangOf("en"), text, 0, nil); err != nil || len(rs) != 0 {
			t.Errorf("%q at the start of a window = %+v, %v", text, rs, err)
		}
	}
}
