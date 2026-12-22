package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// formWordsDict is a pt-words sample of the ≈ B1 findings (#743): entries whose headword is a frequent form of another
// word (é, vamos, pais, velha, os), a rare verb whose forms are common words (quartar), an obsolete form (far), a
// lower-case homograph of a stoplisted name (jack), and the words that must keep their count (para, casa, férias).
const formWordsDict = `{"entries":[
{"written":"ser","key":"ser|verb","pos":["verb"],"attrs":{"conjugation":"{\"indicative\":{\"present\":[\"sou\",\"é\"]}}"}},
{"written":"é","key":"é|noun","pos":["noun"],"attrs":{"grammar":"{\"pos\":\"noun\",\"plural\":[\"és\"]}"}},
{"written":"é","key":"é|interjection","pos":["interjection"]},
{"written":"ir","key":"ir|verb","pos":["verb"],"attrs":{"conjugation":"{\"indicative\":{\"present\":[\"vou\",\"vamos\"]}}"}},
{"written":"vamos","key":"vamos|verb","pos":["verb"]},
{"written":"vamos","key":"vamos|interjection","pos":["interjection"]},
{"written":"quarto","key":"quarto|noun","pos":["noun"],"attrs":{"grammar":"{\"pos\":\"noun\",\"plural\":[\"quartos\"]}"}},
{"written":"quarto","key":"quarto|adjective","pos":["adjective"],"attrs":{"grammar":"{\"pos\":\"adjective\",\"plural\":[\"quartos\"],\"feminine\":[\"quarta\"]}"}},
{"written":"quartar","key":"quartar|verb","pos":["verb"],"attrs":{"conjugation":"{\"indicative\":{\"present\":[\"quarto\",\"quartas\",\"quarta\"],\"preterite\":[\"quartei\"]}}"}},
{"written":"fazer","key":"fazer|verb","pos":["verb"],"attrs":{"conjugation":"{\"indicative\":{\"present\":[\"faço\"]},\"conditional\":[\"faria\"]}"}},
{"written":"far","key":"far|verb","pos":["verb"],"attrs":{"conjugation":"{\"conditional\":[\"faria\"]}"}},
{"written":"pai","key":"pai|noun","pos":["noun"],"attrs":{"grammar":"{\"pos\":\"noun\",\"plural\":[\"pais\"]}"}},
{"written":"pais","key":"pais|noun","pos":["noun"]},
{"written":"velho","key":"velho|adjective","pos":["adjective"],"attrs":{"grammar":"{\"pos\":\"adjective\",\"plural\":[\"velhos\"],\"feminine\":[\"velha\"]}"}},
{"written":"velha","key":"velha|noun","pos":["noun"],"attrs":{"grammar":"{\"pos\":\"noun\",\"plural\":[\"velhas\"]}"}},
{"written":"claro","key":"claro|adjective","pos":["adjective"],"attrs":{"grammar":"{\"pos\":\"adjective\",\"feminine\":[\"clara\"]}"}},
{"written":"clara","key":"clara|noun","pos":["noun"],"attrs":{"grammar":"{\"pos\":\"noun\",\"plural\":[\"claras\"]}"}},
{"written":"o","key":"o|article","pos":["article"],"attrs":{"grammar":"{\"pos\":\"article\",\"plural\":[\"os\"],\"feminine\":[\"a\"]}"}},
{"written":"os","key":"os|pronoun","pos":["pronoun"]},
{"written":"para","key":"para|preposition","pos":["preposition"]},
{"written":"parar","key":"parar|verb","pos":["verb"],"attrs":{"conjugation":"{\"indicative\":{\"present\":[\"paro\",\"para\"]}}"}},
{"written":"casa","key":"casa|noun","pos":["noun"],"attrs":{"grammar":"{\"pos\":\"noun\",\"plural\":[\"casas\"]}"}},
{"written":"casar","key":"casar|verb","pos":["verb"],"attrs":{"conjugation":"{\"indicative\":{\"present\":[\"caso\",\"casas\",\"casa\"],\"preterite\":[\"casou\"]}}"}},
{"written":"féria","key":"féria|noun","pos":["noun"],"attrs":{"grammar":"{\"pos\":\"noun\",\"plural\":[\"férias\"]}"}},
{"written":"férias","key":"férias|noun","pos":["noun"]},
{"written":"jack","key":"jack|noun","pos":["noun"],"attrs":{"grammar":"{\"pos\":\"noun\",\"plural\":[\"jacks\"]}"}},
{"written":"merda","key":"merda|noun","pos":["noun"]},
{"written":"gato","key":"gato|noun","pos":["noun"]}
]}`

// formWordsGlosses is enwiktionary-pt-en's glosses.json for those entries (#743): the senses that say what an entry is.
const formWordsGlosses = `{"entries":[
{"word":"é","key":"é|noun","senses":[["The name of the Latin script letter E/e."]]},
{"word":"é","key":"é|interjection","senses":[["Indicates agreement; that's right; yes; yeah."]]},
{"word":"vamos","key":"vamos|verb","senses":[["first-person plural present indicative/subjunctive"],["(auxiliary) let's [with infinitive]"]]},
{"word":"vamos","key":"vamos|interjection","senses":[["let's go; come on!"]]},
{"word":"quarto","key":"quarto|noun","senses":[["room"]]},
{"word":"quartar","key":"quartar|verb","senses":[["to mix four flours in order to make bread"]]},
{"word":"far","key":"far|verb","senses":[["obsolete form of fazer"]]},
{"word":"pais","key":"pais|noun","senses":[["parents"],["plural of pai"]]},
{"word":"velha","key":"velha|noun","senses":[["female equivalent of velho"],["(endearing) mother"]]},
{"word":"clara","key":"clara|noun","senses":[["the white (of an egg)"]]},
{"word":"os","key":"os|pronoun","senses":[["third-person plural direct objective personal pronoun; them"]]},
{"word":"para","key":"para|preposition","senses":[["for"]]},
{"word":"casa","key":"casa|noun","senses":[["house"]]},
{"word":"férias","key":"férias|noun","senses":[["vacation (period taken off work or education)"]]},
{"word":"jack","key":"jack|noun","senses":[["(electronics) jack (switch for a jack plug)"]]},
{"word":"merda","key":"merda|noun","senses":[["(vulgar) shit"],["a mess"]]},
{"word":"gato","key":"gato|noun","senses":[["cat"]]}
]}`

const formWordsList = `é 5000
para 4000
vamos 3000
sou 1000
vou 900
pais 800
os 700
jack 650
quarto 600
velha 500
far 450
casa 400
clara 350
velho 300
claro 250
férias 200
pai 150
o 140
faria 120
casou 100
paro 90
faço 80
merda 70
gato 60
quartei 1
`

// formWordsIndex writes the sample packs and reads them as build does, with the glosses.
func formWordsIndex(t *testing.T) *index {
	t.Helper()
	dir := t.TempDir()
	for name, body := range map[string]string{"pt-words/dictionary.json": formWordsDict, "en/glosses.json": formWordsGlosses} {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ix := newIndex()
	if err := ix.addWords(filepath.Join(dir, "pt-words")); err != nil {
		t.Fatal(err)
	}
	if err := ix.addGlosses(filepath.Join(dir, "en")); err != nil {
		t.Fatal(err)
	}
	ix.markFormEntries()
	return ix
}

func formWordsRows(t *testing.T, ix *index, stop stoplist) map[string]int64 {
	t.Helper()
	var st freqStats
	rows, err := ix.rank(strings.NewReader(formWordsList), stop, spellings{}, brazilian{}, &st)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]int64{}
	for _, r := range rows {
		out[r.written] = r.count
	}
	return out
}

// A form counts toward its real lemma (#743, the ≈ B1 findings): an entry whose headword is a frequent form of another
// word gets no rank of its own (é, vamos, pais, velha, clara, os), nor does an obsolete form (far); a rare verb whose
// forms are common words is not established by them (quartar); a preposition, a noun and a plural-only noun keep
// their counts (para, casa, férias).
func TestFormsCountForTheirRealLemma(t *testing.T) {
	ix := formWordsIndex(t)
	rows := formWordsRows(t, ix, stoplist{words: map[string]string{}, forms: map[string]string{}, matched: map[string]bool{}})
	for _, w := range []string{"é", "vamos", "pais", "velha", "clara", "os", "far"} {
		if n, ok := rows[w]; ok {
			t.Errorf("%s has its own row (count %d), want none", w, n)
		}
	}
	for w, want := range map[string]int64{
		"quartar": 1, "ser": 6000, "ir": 3900, "pai": 950, "velho": 800, "claro": 600, "o": 840, "fazer": 200,
		"quarto": 600, "para": 4000, "casa": 400, "férias": 200,
	} {
		if rows[w] != want {
			t.Errorf("%s: count %d, want %d", w, rows[w], want)
		}
	}
}

// Without the glosses the rules that need no gloss still hold (vamos, os, quartar, velha and clara).
func TestFormRulesWithoutGlosses(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "dictionary.json"), []byte(formWordsDict), 0o644); err != nil {
		t.Fatal(err)
	}
	ix := newIndex()
	if err := ix.addWords(dir); err != nil {
		t.Fatal(err)
	}
	ix.markFormEntries()
	rows := formWordsRows(t, ix, stoplist{words: map[string]string{}, forms: map[string]string{}, matched: map[string]bool{}})
	for _, w := range []string{"vamos", "os", "velha", "clara"} {
		if _, ok := rows[w]; ok {
			t.Errorf("%s has its own row without the glosses", w)
		}
	}
	if rows["para"] != 4000 || rows["férias"] != 200 || rows["quartar"] != 1 || rows["quarto"] != 600 {
		t.Errorf("para %d, férias %d, quartar %d, quarto %d", rows["para"], rows["férias"], rows["quartar"], rows["quarto"])
	}
}

// A stoplisted name keeps its count out of a lower-case word written alike (Jack, jack the plug): the list writes
// every word in lower case, so the form's count is the name's.
func TestStoplistedNameStopsItsForm(t *testing.T) {
	ix := formWordsIndex(t)
	stop := stoplist{words: map[string]string{"Jack": "English given name"}, forms: map[string]string{}, matched: map[string]bool{}}
	rows := formWordsRows(t, ix, stop)
	if n, ok := rows["jack"]; ok {
		t.Errorf("jack has the count %d of the name Jack", n)
	}
	if !stop.matched["Jack"] {
		t.Error("the Jack line should count as matched")
	}
}

// A rude word (its first sense labelled vulgar, offensive, derogatory or a slur) is never filled into a level: it
// stays in the dictionary, and only a placement line gives it a level (#743; owner, 2026-12-21).
func TestRudeWordsAreNotFilled(t *testing.T) {
	ix := formWordsIndex(t)
	if !ix.rude("merda") || ix.rude("gato") || ix.rude("casa") {
		t.Errorf("rude: merda %v, gato %v, casa %v", ix.rude("merda"), ix.rude("gato"), ix.rude("casa"))
	}
	rows := []freqEntry{{"merda", 1}, {"gato", 2}}
	var st levelsStats
	got := placeWords(ix, rows, nil, brazilian{}, levelsConfig{b1: 1, b2: 1}, &st)
	if _, ok := got["merda"]; ok {
		t.Error("merda was filled into a level")
	}
	if got["gato"].level != 2 {
		t.Errorf("gato: %+v, want B1", got["gato"])
	}
	if len(st.rude) != 1 || st.rude[0] != "merda" {
		t.Errorf("rude passed over: %v", st.rude)
	}
}
