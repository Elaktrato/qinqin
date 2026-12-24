package lexicon_test

import (
	"context"
	"reflect"
	"testing"

	"qinqin/internal/lexicon"
)

// rudeView is a hit with the rude mark of its meaning match.
type rudeView struct {
	ID     int64
	Source string
	Mark   string
}

// #789: a search from a meaning ranks the words found only by a rude
// (a slur, vulgar, obscene, derogatory, offensive) meaning below the others
// of the gloss tier, whatever their rank, and marks them; a word found by a
// plain meaning too is not marked. Slang is a normal meaning.
func TestSearchRanksRudeMeaningsLast(t *testing.T) {
	st := newStore(t)
	en := addDictionary(t, st, "enwiktionary-ru-en")
	de := addDictionary(t, st, "dewiktionary-ru-de")
	word := func(key string, pri int) *lexicon.Entry {
		return &lexicon.Entry{Language: "ru", Kind: "word", Key: key, Forms: []lexicon.Form{{Text: key}}, Pri: pri}
	}
	put := func(e *lexicon.Entry, dict int64, senses ...lexicon.Sense) int64 {
		e.Senses = senses
		return mustPut(t, st, e, dict)
	}
	g := func(gloss ...string) lexicon.Sense { return lexicon.Sense{Glosses: gloss} }
	konchat := word("кончать", 50)
	konchatID := put(konchat, en, g("to finish, to end"), g("(vulgar, slang) to come, to cum"))
	put(konchat, de, g("beenden, aufhören"), g("(vulgär) kommen (einen Orgasmus haben)"))
	prihodit := word("приходить", 10)
	prihoditID := put(prihodit, en, g("to come, to arrive"))
	put(prihodit, de, g("kommen, ankommen"))
	moskal := put(word("москаль", 40), en, g("(derogatory, ethnic slur) Russian (person), Muscovite"))
	russkij := put(word("русский", 5), en, g("Russian"))
	chashka := put(word("чашка", 1), en, g("cup"))
	babki := put(word("бабки", 1), en, g("(slang) money, dough"))
	dengi := put(word("деньги", 0), en, g("money"))
	tagged := put(word("сволочь", 30), en, lexicon.Sense{Tags: []string{"derog"}, Glosses: []string{"scum"}})
	skum := put(word("пена", 0), en, g("foam, scum"))

	for _, c := range []struct {
		q    string
		want []rudeView
	}{
		{"come", []rudeView{{prihoditID, "gloss", ""}, {konchatID, "gloss", "vulg"}}},
		{"kommen", []rudeView{{prihoditID, "gloss", ""}, {konchatID, "gloss", "vulg"}}},
		{"russian", []rudeView{{russkij, "gloss", ""}, {moskal, "gloss", "slur"}}},
		// A plain meaning found too: not marked, ranked as before.
		{"end", []rudeView{{konchatID, "gloss", ""}}},
		// Slang is a normal meaning (owner, 2026-12-21), not marked; the
		// whole meaning "money" comes before the labelled one (glossFit).
		{"money", []rudeView{{dengi, "gloss", ""}, {babki, "gloss", ""}}},
		// A JMdict-style tag marks its sense's glosses.
		{"scum", []rudeView{{skum, "gloss", ""}, {tagged, "gloss", "derog"}}},
		// A text shorter than a trigram scans; the same order.
		{"cu", []rudeView{{chashka, "gloss", ""}, {skum, "gloss", ""}, {konchatID, "gloss", "vulg"}, {tagged, "gloss", "derog"}}},
	} {
		hits, err := st.Search(context.Background(), lexicon.SearchQuery{Text: c.q, Lang: "ru"})
		if err != nil {
			t.Fatal(err)
		}
		got := []rudeView{}
		for _, h := range hits {
			got = append(got, rudeView{h.Entry.ID, h.Source, h.Mark})
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q = %+v, want %+v", c.q, got, c.want)
		}
	}
}

// TestGlossFit checks how a gloss fits a meaning search (#207, new-learner
// test: hola before ese and sí for "hello").
func TestGlossFit(t *testing.T) {
	for _, c := range []struct {
		gloss, text string
		want        int
	}{
		{"hello, hi, hey", "hello", 0},
		{"Hello", "hello", 0},
		{"(Mexico, informal) hello", "hello", 1},
		{"hello? (used when answering a phone call)", "hello", 2},
		{"(Latin America) hello (commonly used when answering the telephone)", "hello", 2},
		{"to come, to arrive", "to come", 0},
		// Whole words before a mere substring (Korean new-learner test: 먹다
		// "eat" first, then 외식하다 "eat out", then 가열하다 "heat").
		{"eat out", "eat", 2},
		{"eat-in", "eat", 2},
		{"heat", "eat", 3},
		{"great eater", "eat", 3},
		{"seat, eat", "eat", 0},
		{"Größe", "größe", 0},
		{"übergröße", "größe", 3},
	} {
		if got := lexicon.GlossFit(c.gloss, c.text); got != c.want {
			t.Errorf("glossFit(%q, %q) = %d, want %d", c.gloss, c.text, got, c.want)
		}
	}
}
