package lexicon_test

import (
	"context"
	"reflect"
	"testing"

	"qinqin/internal/lexicon"
)

// A meaning search follows the caller's dictionary order: among the words
// a meaning finds equally well, those found in an earlier dictionary come
// first; a better fit still wins, and without an order the rank decides.
func TestSearchFollowsDictionaryOrder(t *testing.T) {
	st := newStore(t)
	a := addDictionary(t, st, "dict-a")
	b := addDictionary(t, st, "dict-b")
	word := func(key string, pri int) *lexicon.Entry {
		return &lexicon.Entry{Language: "ru", Kind: "word", Key: key, Forms: []lexicon.Form{{Text: key}}, Pri: pri}
	}
	g := func(gloss ...string) lexicon.Sense { return lexicon.Sense{Glosses: gloss} }
	put := func(e *lexicon.Entry, dict int64, senses ...lexicon.Sense) int64 {
		e.Senses = senses
		return mustPut(t, st, e, dict)
	}
	// Both "hotel" as a whole meaning, the first ranked higher, each in its own dictionary.
	inA := put(word("отель", 50), a, g("hotel"))
	inB := put(word("гостиница", 10), b, g("hotel"))
	// A labelled meaning in b: a worse fit, after both whatever the order.
	labelled := put(word("постоялый двор", 90), b, g("(dated) hotel, inn"))

	for _, c := range []struct {
		order []int64
		want  []int64
	}{
		{nil, []int64{inA, inB, labelled}},
		{[]int64{a, b}, []int64{inA, inB, labelled}},
		{[]int64{b, a}, []int64{inB, inA, labelled}},
		// A dictionary the order leaves out comes after those it names.
		{[]int64{b}, []int64{inB, inA, labelled}},
	} {
		hits, err := st.Search(context.Background(), lexicon.SearchQuery{Text: "hotel", Lang: "ru", DictOrder: c.order})
		if err != nil {
			t.Fatal(err)
		}
		got := []int64{}
		for _, h := range hits {
			got = append(got, h.Entry.ID)
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("order %v: %v, want %v", c.order, got, c.want)
		}
	}
}
