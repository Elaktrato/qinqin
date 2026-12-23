package lexicon_test

import (
	"reflect"
	"testing"

	"qinqin/internal/lexicon"
)

// koWord is a Korean word with its Hanja origin attr ("" none).
func koWord(form, origin string, pri int) *lexicon.Entry {
	e := &lexicon.Entry{Language: "ko", Kind: "word", Key: "w:" + form, Pri: pri, Forms: []lexicon.Form{{Text: form}},
		Attrs: map[string]string{}}
	if origin != "" {
		e.Attrs["origin"] = origin
	}
	return e
}

// Korean (#209, K9): a Han query finds the words whose origin holds it, the
// origins that begin with it first, then by rank; never in another
// language, and never for a query that is not all Han.
func TestSearchKoreanOrigin(t *testing.T) {
	st := newStore(t)
	d := addDictionary(t, st, "ko-dict")
	hakgyo := mustPut(t, st, koWord("학교", "學校", 10), d)
	hakseng := mustPut(t, st, koWord("학생", "學生", 20), d)
	daehak := mustPut(t, st, koWord("대학", "大學", 30), d)
	mustPut(t, st, koWord("사람", "", 50), d)
	char := mustPut(t, st, &lexicon.Entry{Language: "ko", Kind: "character", Key: "學", Forms: []lexicon.Form{{Text: "學"}}}, d)

	got := mustSearch(t, st, lexicon.SearchQuery{Text: "學", Lang: "ko", Kind: "word"})
	want := []hitView{{hakseng, "origin"}, {hakgyo, "origin"}, {daehak, "origin"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("學 (words) = %+v, want %+v", got, want)
	}
	got = mustSearch(t, st, lexicon.SearchQuery{Text: "學校", Lang: "ko"})
	if want := []hitView{{hakgyo, "origin"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("學校 = %+v, want %+v", got, want)
	}
	// The character itself is a written match, before the words.
	got = mustSearch(t, st, lexicon.SearchQuery{Text: "學", Lang: "ko"})
	if len(got) != 4 || got[0] != (hitView{char, "written"}) {
		t.Errorf("學 = %+v, want the character first, then the three words", got)
	}
	if got := mustSearch(t, st, lexicon.SearchQuery{Text: "學x", Lang: "ko"}); len(got) != 0 {
		t.Errorf("學x = %+v, want none", got)
	}
	mustPut(t, st, &lexicon.Entry{Language: "zh", Kind: "word", Key: "zh:x", Forms: []lexicon.Form{{Text: "学校"}},
		Attrs: map[string]string{"origin": "學"}}, d)
	if got := mustSearch(t, st, lexicon.SearchQuery{Text: "學", Lang: "zh"}); len(got) != 0 {
		t.Errorf("學 in zh = %+v, want none (no origin tier)", got)
	}
}
