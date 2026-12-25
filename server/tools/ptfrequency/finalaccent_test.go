package main

import (
	"slices"
	"strings"
	"testing"
)

// italianDict: words whose forms subtitles write without their last accent or with the wrong one (più, perché, è),
// a rare word that has such a form (perca, plural perche), headwords that keep their count (da beside dà, la beside
// là), a pronominal verb that shares its verb's table (esserci, essere), a name (Allà) and a capitalised twin (Suo).
const italianDict = `{"entries":[
{"written":"più","key":"più|adverb","pos":["adverb"]},
{"written":"perché","key":"perché|conjunction","pos":["conjunction"]},
{"written":"perca","key":"perca|noun","pos":["noun"],"attrs":{"grammar":"{\"pos\":\"noun\",\"plural\":[\"perche\"]}"}},
{"written":"e","key":"e|conjunction","pos":["conjunction"]},
{"written":"essere","key":"essere|verb","pos":["verb"],"attrs":{"conjugation":"{\"present\":{\"3s\":[\"è\"],\"3p\":[\"sono\"]}}"}},
{"written":"esserci","key":"esserci|verb","pos":["verb"],"attrs":{"conjugation":"{\"present\":{\"3s\":[\"è\"],\"3p\":[\"sono\"]}}"}},
{"written":"da","key":"da|preposition","pos":["preposition"]},
{"written":"dare","key":"dare|verb","pos":["verb"],"attrs":{"conjugation":"{\"present\":{\"3s\":[\"dà\"]}}"}},
{"written":"la","key":"la|article","pos":["article"]},
{"written":"là","key":"là|adverb","pos":["adverb"]},
{"written":"Allà","key":"Allà|name","pos":["name"]},
{"written":"alla","key":"alla|preposition","pos":["preposition"]},
{"written":"suo","key":"suo|determiner","pos":["determiner"],"attrs":{"grammar":"{\"pos\":\"determiner\",\"feminine\":[\"sua\"]}"}},
{"written":"Suo","key":"Suo|determiner","pos":["determiner"],"attrs":{"grammar":"{\"pos\":\"determiner\",\"feminine\":[\"Sua\"]}"}}
]}`

const italianList = `e 7000
perche 4800
più 4200
perché 4100
piu 3900
suo 3800
la 3000
è 2500
sono 2000
sua 2000
da 1300
alla 900
perchè 700
é 400
là 400
piu' 300
dà 100
esserci 50
perca 1
`

// TestItalianFinalAccent: a form written without its last accent (piu, perche) or with the wrong one (perchè, é)
// counts for the accented word, even when it is more frequent than the accented form (perche) and a rare word's form
// (perca's plural); a headword keeps its count (da, la, alla), a form ending in an accent keeps its word (è stays
// essere's, not e's), names take none (Allà, Suo), and a pronominal verb takes no count of its verb's forms.
func TestItalianFinalAccent(t *testing.T) {
	old := lg
	lg = italian
	t.Cleanup(func() { lg = old })
	ix := round4Index(t, italianDict, `{"entries":[]}`)
	var st freqStats
	rows, err := ix.rank(strings.NewReader(italianList), stoplist{words: map[string]string{}, forms: map[string]string{}, matched: map[string]bool{}}, spellings{}, brazilian{}, &st)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int64{}
	for _, r := range rows {
		got[r.written] = r.count
	}
	for w, want := range map[string]int64{
		"più": 8400, "perché": 9600, "perca": 1, "e": 7000, "essere": 4900, "esserci": 50, "da": 1300, "dare": 100,
		"la": 3000, "là": 400, "alla": 900, "Allà": 0, "suo": 5800, "Suo": 0,
	} {
		if got[w] != want {
			t.Errorf("%s: count %d, want %d", w, got[w], want)
		}
	}
	if want := []string{"perche 4800 → perché", "piu 3900 → più", "perchè 700 → perché", "é 400 → è", "piu' 300 → più"}; !slices.Equal(st.finalAccent, want) {
		t.Errorf("forms moved: %v, want %v", st.finalAccent, want)
	}
}

// TestAccentVariants: the spellings a form may stand for, in the order they are tried.
func TestAccentVariants(t *testing.T) {
	for form, want := range map[string][][]string{
		"piu":    {{"più", "piú"}},
		"piu'":   {{"più", "piú"}, {"piu"}},
		"perchè": {{"perché"}, {"perche"}},
		"é":      {{"è"}, {"e"}},
		"casa'":  {{"casà", "casá"}, {"casa"}},
		"pan":    nil,
		"po'":    {{"pò", "pó"}, {"po"}},
	} {
		if got := accentVariants(form); !slices.EqualFunc(got, want, slices.Equal) {
			t.Errorf("accentVariants(%q) = %q, want %q", form, got, want)
		}
	}
}
