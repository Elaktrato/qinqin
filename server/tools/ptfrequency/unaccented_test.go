package main

import (
	"slices"
	"strings"
	"testing"
)

// unaccentedDict: words whose forms, written without their accents, are another word (#812): numero and historia
// are número and história as subtitles write them, and numerar's and historiar's forms too; historia is also an entry
// of its own, a spelling from before 1990 (pt-words keeps one for história), which takes no count from the form
// either; policia is policiar's form and an entry whose one sense is "obsolete spelling of polícia" (formentries.go:
// no count of its own); voce is no form of pt-words, and such a form is left alone (estas, este's feminine plural, is
// one where pt-words lacks it, and estás is estar's); pratica is praticar's form, which has evidence of its own; esta
// is este's form as well as está without its accent; pais is pai's plural, more frequent than país.
const unaccentedDict = `{"entries":[
{"written":"número","key":"número|noun","pos":["noun"],"attrs":{"grammar":"{\"pos\":\"noun\",\"plural\":[\"números\"]}"}},
{"written":"numerar","key":"numerar|verb","pos":["verb"],"attrs":{"conjugation":"{\"present\":{\"1s\":[\"numero\"]},\"preterite\":{\"3s\":[\"numerou\"]}}"}},
{"written":"história","key":"história|noun","pos":["noun"],"attrs":{"grammar":"{\"pos\":\"noun\",\"plural\":[\"histórias\"]}"}},
{"written":"historiar","key":"historiar|verb","pos":["verb"],"attrs":{"conjugation":"{\"present\":{\"3s\":[\"historia\"]},\"preterite\":{\"3s\":[\"historiou\"]}}"}},
{"written":"historia","key":"historia|noun","pos":["noun"],"attrs":{"variety":"pre1990"}},
{"written":"polícia","key":"polícia|noun","pos":["noun"]},
{"written":"policiar","key":"policiar|verb","pos":["verb"],"attrs":{"conjugation":"{\"present\":{\"3s\":[\"policia\"]},\"preterite\":{\"3s\":[\"policiou\"]}}"}},
{"written":"policia","key":"policia|noun","pos":["noun"]},
{"written":"você","key":"você|pronoun","pos":["pronoun"]},
{"written":"prática","key":"prática|noun","pos":["noun"],"attrs":{"grammar":"{\"pos\":\"noun\",\"plural\":[\"práticas\"]}"}},
{"written":"praticar","key":"praticar|verb","pos":["verb"],"attrs":{"conjugation":"{\"present\":{\"3s\":[\"pratica\"]},\"preterite\":{\"3s\":[\"praticou\"]}}"}},
{"written":"este","key":"este|determiner","pos":["determiner"],"attrs":{"grammar":"{\"pos\":\"determiner\",\"plural\":[\"estes\"],\"feminine\":[\"esta\"]}"}},
{"written":"estar","key":"estar|verb","pos":["verb"],"attrs":{"conjugation":"{\"present\":{\"1s\":[\"estou\"],\"3s\":[\"está\"]}}"}},
{"written":"pai","key":"pai|noun","pos":["noun"],"attrs":{"grammar":"{\"pos\":\"noun\",\"plural\":[\"pais\"]}"}},
{"written":"país","key":"país|noun","pos":["noun"],"attrs":{"grammar":"{\"pos\":\"noun\",\"plural\":[\"países\"]}"}},
{"written":"secretaria","key":"secretaria|noun","pos":["noun"]},
{"written":"secretária","key":"secretária|noun","pos":["noun"]}
]}`

const unaccentedList = `está 1700000
estou 500000
esta 350000
este 300000
história 75000
pai 50000
número 48000
você 40000
polícia 30000
pais 47000
país 35000
secretária 5000
prática 3400
numero 1500
historia 1200
policia 900
voce 800
praticar 900
pratica 650
praticou 300
secretaria 200
numerou 20
historiou 5
policiou 10
`

// A form that is another word written without its accents counts for that word (#812, the P3 adjudicator's
// decontaminated count): numero for número and historia for história, not for the rare numerar and historiar, whose
// evidence of their own is under a twentieth of the accented form's count. A form whose word is established by its
// other forms keeps its count (pratica for praticar, esta for este), and so does a form more frequent than the accented
// one (pais for pai) and a headword (secretaria, the noun).
func TestUnaccentedFormsCountForTheAccentedWord(t *testing.T) {
	ix := round4Index(t, unaccentedDict, `{"entries":[{"key":"policia|noun","senses":[["obsolete spelling of polícia"]]}]}`)
	var st freqStats
	rows, err := ix.rank(strings.NewReader(unaccentedList), stoplist{words: map[string]string{}, forms: map[string]string{}, matched: map[string]bool{}}, spellings{}, brazilian{}, &st)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int64{}
	for _, r := range rows {
		got[r.written] = r.count
	}
	for w, want := range map[string]int64{
		"número": 49500, "numerar": 20, "história": 76200, "historiar": 5, "historia": 0, "polícia": 30900, "policiar": 10, "você": 40000,
		"prática": 3400, "praticar": 1850, "este": 650000, "estar": 2200000,
		"pai": 97000, "país": 35000, "secretaria": 200, "secretária": 5000,
	} {
		if got[w] != want {
			t.Errorf("%s: count %d, want %d", w, got[w], want)
		}
	}
	if want := []string{"numero 1500 → número", "historia 1200 → história", "policia 900 → polícia"}; !slices.Equal(st.unaccented, want) {
		t.Errorf("unaccented forms moved: %v, want %v", st.unaccented, want)
	}
}
