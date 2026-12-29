package segment_test

import (
	"context"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/lemma"
	"qinqin/internal/pack"
)

// TestSegmentGermanWords: an alphabetic text is read word by word — a whole
// word, its lower-case or deinflected form, a compound's parts — and a word
// the dictionary does not cover stays unmatched instead of matching a prefix.
func TestSegmentGermanWords(t *testing.T) {
	tb, err := lemma.Parse([]byte(`{"format": 2, "language": "xg", "version": "t", "maxDepth": 2,
	 "classes": {"w": {"any": true}},
	 "rules": [{"from": "e", "to": "", "reason": "ending -e", "in": ["w"], "out": "w"},
	           {"from": "ern", "to": "", "reason": "plural -ern", "in": ["w"], "out": "w"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	lemma.Register(tb)
	sqlDB := dbtest.Open(t)
	importPack(t, sqlDB, pack.Manifest{
		ID: "xg-test", Name: "xg", Version: "1", Type: "dictionary", Language: "xg",
		License: "CC0-1.0", Attribution: "test", Format: "json",
	}, "dictionary.json", `{"entries": [
	 {"written": "die", "kind": "word", "glosses": ["the"]},
	 {"written": "Kind", "kind": "word", "glosses": ["child"]},
	 {"written": "Hund", "kind": "word", "glosses": ["dog"]},
	 {"written": "Hütte", "kind": "word", "glosses": ["hut"]},
	 {"written": "Bein", "kind": "word", "glosses": ["leg"]}]}`)
	svc := service(sqlDB)
	got, err := svc.Segment(context.Background(), "xg", "Die Kindern beinahe in der Hundehütte.")
	if err != nil {
		t.Fatal(err)
	}
	type tok struct {
		surface, lemma string
		start, end     int
	}
	want := []tok{{"Die", "die", 0, 3}, {"Kindern", "Kind", 4, 11}, {"Hunde", "Hund", 27, 32}, {"hütte", "Hütte", 32, 37}}
	if len(got) != len(want) {
		t.Fatalf("Segment = %+v, want %v", got, want)
	}
	for i, m := range got {
		if w := want[i]; m.Surface != w.surface || m.Lemma != w.lemma || m.Start != w.start || m.End != w.end {
			t.Errorf("token %d = %+v, want %+v", i, m, w)
		}
	}
	m, err := svc.MatchAt(context.Background(), "xg", "Die Hundehütte", 10)
	if err != nil || m == nil || m.Lemma != "Hütte" || m.Start != 9 {
		t.Errorf("MatchAt(hütte) = %+v, %v", m, err)
	}
}

// TestSegmentElidedWords: in a language with elision (Italian, French) a word with an
// apostrophe is a token per piece the dictionary has (l' and uomo, dell' and
// acqua), a whole word when the dictionary has it with its apostrophe (po'),
// and the batched path reads it alike.
func TestSegmentElidedWords(t *testing.T) {
	sqlDB := dbtest.Open(t)
	importPack(t, sqlDB, pack.Manifest{
		ID: "it-test", Name: "it", Version: "1", Type: "dictionary", Language: "it",
		License: "CC0-1.0", Attribution: "test", Format: "json",
	}, "dictionary.json", `{"entries": [
	 {"written": "l'", "kind": "word", "glosses": ["the"]},
	 {"written": "dell'", "kind": "word", "glosses": ["of the"]},
	 {"written": "po'", "kind": "word", "glosses": ["a bit"]},
	 {"written": "uomo", "kind": "word", "glosses": ["man"]},
	 {"written": "acqua", "kind": "word", "glosses": ["water"]},
	 {"written": "un", "kind": "word", "glosses": ["a"]}]}`)
	svc := service(sqlDB)
	text := "L’uomo beve un po' dell'acqua."
	got, err := svc.Segment(context.Background(), "it", text)
	if err != nil {
		t.Fatal(err)
	}
	type tok struct {
		surface, lemma string
		start, end     int
	}
	want := []tok{{"L’", "l'", 0, 2}, {"uomo", "uomo", 2, 6}, {"un", "un", 12, 14}, {"po'", "po'", 15, 18}, {"dell'", "dell'", 19, 24}, {"acqua", "acqua", 24, 29}}
	if len(got) != len(want) {
		t.Fatalf("Segment = %+v, want %v", got, want)
	}
	for i, m := range got {
		if w := want[i]; m.Surface != w.surface || m.Lemma != w.lemma || m.Start != w.start || m.End != w.end {
			t.Errorf("token %d = %+v, want %+v", i, m, w)
		}
	}
	m, err := svc.MatchAt(context.Background(), "it", text, 3)
	if err != nil || m == nil || m.Lemma != "uomo" || m.Start != 2 {
		t.Errorf("MatchAt(uomo) = %+v, %v", m, err)
	}
	if m, err := svc.MatchAt(context.Background(), "it", "parola' l'uomo", 6); err != nil || m != nil {
		t.Errorf("MatchAt at a closing apostrophe with no entry = %+v, %v", m, err)
	}
	if m, err := svc.MatchAt(context.Background(), "it", text, 1); err != nil || m == nil || m.Lemma != "l'" {
		t.Errorf("MatchAt at the apostrophe of L’uomo = %+v, %v", m, err)
	}
	sameSegments(t, svc, "it", []string{text, "l'xyzzy parola' 'acqua'"})
}

// TestSegmentHyphenatedWords: in a language with elision (French) a word with
// a hyphen no entry has whole is a token per piece the dictionary has (dit
// and il; qu', est and ce), the hyphen in neither; peut-être stays one.
func TestSegmentHyphenatedWords(t *testing.T) {
	sqlDB := dbtest.Open(t)
	importPack(t, sqlDB, pack.Manifest{
		ID: "fr-test", Name: "fr", Version: "1", Type: "dictionary", Language: "fr",
		License: "CC0-1.0", Attribution: "test", Format: "json",
	}, "dictionary.json", `{"entries": [
	 {"written": "qu'", "kind": "word", "glosses": ["that"]},
	 {"written": "dit", "kind": "word", "glosses": ["said"]},
	 {"written": "il", "kind": "word", "glosses": ["he"]},
	 {"written": "est", "kind": "word", "glosses": ["is"]},
	 {"written": "ce", "kind": "word", "glosses": ["this"]},
	 {"written": "peut-être", "kind": "word", "glosses": ["perhaps"]},
	 {"written": "mange", "kind": "word", "glosses": ["eats"]},
	 {"written": "t", "kind": "word", "glosses": ["you"]},
	 {"written": "t'", "kind": "word", "glosses": ["you"]},
	 {"written": "va", "kind": "word", "glosses": ["go"]},
	 {"written": "en", "kind": "word", "glosses": ["of it"]}]}`)
	got, err := service(sqlDB).Segment(context.Background(), "fr", "Qu'est-ce, dit-il, peut-être ? Mange-t-il ? Va-t'en.")
	if err != nil {
		t.Fatal(err)
	}
	var lemmas []string
	for _, m := range got {
		lemmas = append(lemmas, m.Lemma)
	}
	if want := "qu' est ce dit il peut-être mange il va t' en"; strings.Join(lemmas, " ") != want {
		t.Errorf("Segment lemmas = %v, want %s", lemmas, want)
	}
}

// TestSegmentEnglishContractions: an English contraction is a token per piece,
// and a clitic no entry is written as reads as its full word (didn't: did and
// not; you're: you and are; I'd: I and would), the same with and without the
// batched path.
func TestSegmentEnglishContractions(t *testing.T) {
	sqlDB := dbtest.Open(t)
	importPack(t, sqlDB, pack.Manifest{
		ID: "en-test", Name: "en", Version: "1", Type: "dictionary", Language: "en",
		License: "CC0-1.0", Attribution: "test", Format: "json",
	}, "dictionary.json", `{"entries": [
	 {"written": "did", "kind": "word", "glosses": ["past of do"]},
	 {"written": "not", "kind": "word", "glosses": ["negation"]},
	 {"written": "you", "kind": "word", "glosses": ["you"]},
	 {"written": "are", "kind": "word", "glosses": ["present of be"]},
	 {"written": "I", "kind": "word", "glosses": ["me"]},
	 {"written": "would", "kind": "word", "glosses": ["past of will"]},
	 {"written": "had", "kind": "word", "glosses": ["past of have"]},
	 {"written": "go", "kind": "word", "glosses": ["to move"]},
	 {"written": "re", "kind": "word", "glosses": ["about"]},
	 {"written": "d", "kind": "word", "glosses": ["the letter d"]}]}`)
	svc := service(sqlDB)
	text := "I didn't go. You’re late. I'd go."
	got, err := svc.Segment(context.Background(), "en", text)
	if err != nil {
		t.Fatal(err)
	}
	var tokens []string
	for _, m := range got {
		tokens = append(tokens, m.Surface+"="+m.Lemma)
	}
	if want := "I=I did=did n't=not go=go You=you ’re=are I=I 'd=would go=go"; strings.Join(tokens, " ") != want {
		t.Errorf("Segment = %s, want %s", strings.Join(tokens, " "), want)
	}
	sameSegments(t, svc, "en", []string{text, "They weren't sure we'd come, but they're here."})
}
