package main

import (
	"slices"
	"strings"
	"testing"
)

const frenchDict = `{"entries":[
{"written":"avoir","key":"avoir|verb","pos":["verb"],"attrs":{"conjugation":"{\"present\":{\"3s\":[\"a\"],\"2p\":[\"avez\"]}}"}},
{"written":"vous","key":"vous|pronoun","pos":["pronoun"]},
{"written":"il","key":"il|pronoun","pos":["pronoun"]},
{"written":"peut-être","key":"peut-être|adverb","pos":["adverb"]},
{"written":"aider","key":"aider|verb","pos":["verb"],"attrs":{"conjugation":"{\"imperative\":{\"2s\":[\"aide\"]}}"}},
{"written":"aide","key":"aide|noun","pos":["noun"]},
{"written":"excuser","key":"excuser|verb","pos":["verb"],"attrs":{"conjugation":"{\"imperative\":{\"2s\":[\"excuse\"]}}"}},
{"written":"excuse","key":"excuse|noun","pos":["noun"]},
{"written":"moi","key":"moi|pronoun","pos":["pronoun"]},
{"written":"nuire","key":"nuire|verb","pos":["verb"],"attrs":{"conjugation":"{\"present\":{\"3s\":[\"nuit\"]}}"}},
{"written":"nuit","key":"nuit|noun","pos":["noun"]},
{"written":"là","key":"là|adverb","pos":["adverb"]},
{"written":"dire","key":"dire|verb","pos":["verb"],"attrs":{"conjugation":"{\"imperative\":{\"2s\":[\"dis\"]}}"}},
{"written":"le","key":"le|article","pos":["article"]},
{"written":"le","key":"le|pronoun","pos":["pronoun"]},
{"written":"garder","key":"garder|verb","pos":["verb"],"attrs":{"conjugation":"{\"imperative\":{\"2s\":[\"garde\"]}}"}},
{"written":"garde","key":"garde|noun","pos":["noun"]},
{"written":"à","key":"à|preposition","pos":["preposition"]}
]}`

// TestFrenchHyphenPieces: a hyphenated form that is no word counts for the words of its pieces (avez-vous: avoir and
// vous), the t that joins a verb to its pronoun takes none (a-t-il, no headword here), a hyphenated headword keeps its own count
// (peut-être), a form with a piece that is no word counts for nothing (jean-claude), and the first piece counts for
// its verb, not for a noun written alike, even when spellings.tsv gives the lone form to the noun (aide-moi,
// excuse-moi), but only before a pronoun (nuit-là is the night's, not nuire's), and a pronoun after it counts for
// the pronoun, not the article written alike (dis-le).
func TestFrenchHyphenPieces(t *testing.T) {
	old := lg
	lg = french
	t.Cleanup(func() { lg = old })
	ix := round4Index(t, frenchDict, `{"entries":[]}`)
	var st freqStats
	list := "avez-vous 100\na-t-il 40\npeut-être 30\njean-claude 20\naide-moi 15\nvous 10\nexcuse-moi 8\naide 5\nnuit-là 4\ndis-le 3\n"
	rows, err := ix.rank(strings.NewReader(list), stoplist{words: map[string]string{}, forms: map[string]string{}, matched: map[string]bool{}}, spellings{"aide": "aide|noun"}, brazilian{}, &st)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int64{}
	for _, r := range rows {
		got[r.written] = r.count
	}
	for w, want := range map[string]int64{"avoir": 140, "vous": 110, "il": 40, "peut-être": 30, "aider": 15, "aide": 5, "excuser": 8, "excuse": 0, "moi": 23, "nuit": 4, "nuire": 0, "là": 4, "dire": 3} {
		if got[w] != want {
			t.Errorf("%s: count %d, want %d (rows %v)", w, got[w], want, got)
		}
	}
	// garde-à-vous: the pronoun is not right after garde, so garde keeps the noun.
	if g := ix.hyphenGroups("garde-à-vous", spellings{}); len(g) != 3 || !slices.ContainsFunc(g[0], func(i int) bool { return ix.words[i].key == "garde|noun" }) {
		t.Errorf("garde-à-vous: groups %v, want garde|noun in the first", g)
	}
	if g := ix.hyphenGroups("dis-le", spellings{}); len(g) != 2 || len(g[1]) != 1 || ix.words[g[1][0]].key != "le|pronoun" {
		t.Errorf("dis-le: groups %v, want le|pronoun alone in the second", g)
	}
	if st.pieces != 6 || st.unmapped != 1 {
		t.Errorf("pieces %d, unmapped %d; want 6 and 1 (jean-claude)", st.pieces, st.unmapped)
	}
}
