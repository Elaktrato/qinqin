package deckexport

import (
	"cmp"
	"errors"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/lexicon"
	"qinqin/internal/model"
	"qinqin/internal/sentences"
	"qinqin/internal/study/rows"
)

func TestCreditLine(t *testing.T) {
	packs := map[string]sentences.PackInfo{"tatoeba-zh": {PackID: "tatoeba-zh", Name: "Tatoeba (Chinese)", License: "CC BY 2.0 FR"}}
	uid := int64(3)
	cases := []struct {
		name string
		s    model.Sentence
		want string
	}{
		{"a credited pack sentence and its translation", model.Sentence{SourcePack: "tatoeba-zh", Translation: "Hi.",
			Credit: &model.SentenceCredit{Source: "Tatoeba", ID: 12, Owner: "ann", TranslationID: 34, TranslationOwner: "bo"}},
			"Tatoeba #12 by ann, translation #34 by bo (CC BY 2.0 FR)"},
		{"no translation, no translation credit", model.Sentence{SourcePack: "tatoeba-zh",
			Credit: &model.SentenceCredit{Source: "Tatoeba", ID: 12, Owner: "ann", TranslationID: 34, TranslationOwner: "bo"}},
			"Tatoeba #12 by ann (CC BY 2.0 FR)"},
		{"a pack sentence without a credit names the pack", model.Sentence{SourcePack: "tatoeba-zh"}, "Tatoeba (Chinese) (CC BY 2.0 FR)"},
		{"an unknown pack is named by its id", model.Sentence{SourcePack: "old"}, "old"},
		{"the learner's own sentence needs none", model.Sentence{UserID: &uid, Hanzi: "我的"}, ""},
	}
	for _, c := range cases {
		if got := CreditLine(c.s, packs); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func TestParseRequest(t *testing.T) {
	ok := `{"workspaceId":7,"format":"csv","scheduling":false,"generalDeck":"","cards":[{"id":"c-vocab-1","schedule":null}]}`
	r, err := ParseRequest([]byte(ok))
	if err != nil || r.GeneralDeck != "General" || len(r.Cards) != 1 {
		t.Fatalf("ParseRequest = %+v, %v", r, err)
	}
	bad := []string{
		`[]`,
		`{"workspaceId":7,"format":"xlsx","cards":[{"id":"a"}]}`,
		`{"workspaceId":0,"format":"csv","cards":[{"id":"a"}]}`,
		`{"workspaceId":7,"format":"apkg","cards":[]}`,
		`{"workspaceId":7,"format":"csv","cards":[{"id":""}]}`,
		`{"workspaceId":7,"format":"csv","cards":[{"id":"` + strings.Repeat("x", 129) + `"}]}`,
		`{"workspaceId":7,"format":"csv","generalDeck":"` + strings.Repeat("g", 101) + `","cards":[{"id":"a"}]}`,
	}
	for _, b := range bad {
		if _, err := ParseRequest([]byte(b)); !errors.Is(err, ErrBadRequest) {
			t.Errorf("%s: err = %v, want ErrBadRequest", b, err)
		}
	}
}

func TestCardKeyGroupsDuplicates(t *testing.T) {
	s1, s2 := int64(1), int64(2)
	a := rows.Card{Kind: "vocab", EntryID: 5, SentenceID: &s1}
	b := rows.Card{Kind: "vocab", EntryID: 5}
	c := rows.Card{Kind: "read", EntryID: 5, SentenceID: &s1}
	d := rows.Card{Kind: "read", EntryID: 5, SentenceID: &s2}
	if cardKey(a) != cardKey(b) || cardKey(c) == cardKey(d) || cardKey(a) == cardKey(c) {
		t.Errorf("keys %q %q %q %q", cardKey(a), cardKey(b), cardKey(c), cardKey(d))
	}
}

func TestExportableTakesGlossesInOneLanguage(t *testing.T) {
	for _, order := range []struct {
		name   string
		en, es int64
	}{{"English dictionary first", 1, 2}, {"Spanish dictionary first", 2, 1}} {
		dicts := map[int64]Dictionary{
			order.en: {ID: order.en, Name: "JMdict"},
			order.es: {ID: order.es, Name: "JMdict (es)"},
			9:        {ID: 9, Name: "Mine", Local: true},
		}
		senses := []lexicon.Sense{
			{DictionaryID: 9, GlossLanguage: "en", Glosses: []string{"local"}},
			{DictionaryID: order.es, GlossLanguage: "es", Glosses: []string{"comer"}},
			{DictionaryID: order.en, GlossLanguage: "en", Glosses: []string{"to eat"}},
			{DictionaryID: order.en, GlossLanguage: "", Glosses: []string{"to dine"}},
		}
		// Senses come in dictionary id order.
		slices.SortStableFunc(senses, func(a, b lexicon.Sense) int { return cmp.Compare(a.DictionaryID, b.DictionaryID) })
		e := lexicon.Entry{ID: 1, Language: "ja", Kind: "word", Key: "w:食べる", Forms: []lexicon.Form{{Text: "食べる"}}, Senses: senses}
		for _, c := range []struct {
			lang, glosses, sources string
		}{
			{"en", "to eat; to dine", "JMdict"},
			{"es", "comer", "JMdict (es)"},
			{"de", "to eat; to dine", "JMdict"},
		} {
			got := Exportable(e, dicts, nil, nil, c.lang)
			g, s := strings.Join(got.Glosses, "; "), strings.Join(got.Sources, "; ")
			if g != c.glosses || s != c.sources {
				t.Errorf("%s, %s: glosses %q sources %q, want %q from %q", order.name, c.lang, g, s, c.glosses, c.sources)
			}
		}
	}
}
