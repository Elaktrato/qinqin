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
{"written":"caro","key":"caro|adjective","pos":["adjective"],"attrs":{"grammar":"{\"pos\":\"adjective\",\"feminine\":[\"cara\"]}"}},
{"written":"cara","key":"cara|noun","pos":["noun"],"attrs":{"grammar":"{\"pos\":\"noun\",\"plural\":[\"caras\"]}"}},
{"written":"nadar","key":"nadar|verb","pos":["verb"],"attrs":{"conjugation":"{\"indicative\":{\"present\":[\"nado\",\"nada\"]}}"}},
{"written":"nada","key":"nada|pronoun","pos":["pronoun"]},
{"written":"músico","key":"músico|noun","pos":["noun"],"attrs":{"grammar":"{\"pos\":\"noun\",\"feminine\":[\"música\"]}"}},
{"written":"música","key":"música|noun","pos":["noun"]},
{"written":"mente","key":"mente|noun","pos":["noun"],"attrs":{"grammar":"{\"pos\":\"noun\",\"plural\":[\"mentes\"]}"}},
{"written":"mentir","key":"mentir|verb","pos":["verb"],"attrs":{"conjugation":"{\"indicative\":{\"present\":[\"minto\",\"mente\"],\"preterite\":[\"mentiu\"]}}"}},
{"written":"minto","key":"minto|verb","pos":["verb"]},
{"written":"mentiu","key":"mentiu|verb","pos":["verb"]},
{"written":"todo","key":"todo|adjective","pos":["adjective"],"attrs":{"grammar":"{\"pos\":\"adjective\",\"plural\":[\"todos\"],\"feminine\":[\"toda\"]}"}},
{"written":"todo","key":"todo|determiner","pos":["determiner"],"attrs":{"grammar":"{\"pos\":\"determiner\",\"plural\":[\"todos\"],\"feminine\":[\"toda\"]}"}},
{"written":"toda","key":"toda|noun","pos":["noun"],"attrs":{"grammar":"{\"pos\":\"noun\",\"plural\":[\"todas\"]}"}},
{"written":"toda","key":"toda|adjective","pos":["adjective"],"attrs":{"grammar":"{\"pos\":\"adjective\",\"plural\":[\"todas\"]}"}},
{"written":"rapaz","key":"rapaz|noun","pos":["noun"],"attrs":{"grammar":"{\"pos\":\"noun\",\"plural\":[\"rapazes\"],\"feminine\":[\"rapariga\"]}"}},
{"written":"rapariga","key":"rapariga|noun","pos":["noun"],"attrs":{"grammar":"{\"pos\":\"noun\",\"plural\":[\"raparigas\"]}"}},
{"written":"ter","key":"ter|verb","pos":["verb"],"attrs":{"conjugation":"{\"indicative\":{\"present\":[\"tenho\"],\"imperfect\":[\"tinha\"]}}"}},
{"written":"tinha","key":"tinha|noun","pos":["noun"],"attrs":{"grammar":"{\"pos\":\"noun\",\"plural\":[\"tinhas\"]}"}},
{"written":"ajudar","key":"ajudar|verb","pos":["verb"],"attrs":{"conjugation":"{\"indicative\":{\"present\":[\"ajudo\",\"ajuda\"]}}"}},
{"written":"ajuda","key":"ajuda|noun","pos":["noun"],"attrs":{"grammar":"{\"pos\":\"noun\",\"plural\":[\"ajudas\"]}"}},
{"written":"ajuda","key":"ajuda|interjection","pos":["interjection"]},
{"written":"amigo","key":"amigo|noun","pos":["noun"],"attrs":{"grammar":"{\"pos\":\"noun\",\"feminine\":[\"amiga\"]}"}},
{"written":"amiga","key":"amiga|noun","pos":["noun"]},
{"written":"merda","key":"merda|noun","pos":["noun"]},
{"written":"esquisito","key":"esquisito|adjective","pos":["adjective"]},
{"written":"esquisito","key":"esquisito|noun","pos":["noun"]},
{"written":"anão","key":"anão|noun","pos":["noun"]},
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
{"word":"música","key":"música|noun","senses":[["music"],["female equivalent of músico"]]},
{"word":"amiga","key":"amiga|noun","senses":[["female equivalent of amigo"]]},
{"word":"merda","key":"merda|noun","senses":[["(vulgar) shit"],["a mess"]]},
{"word":"esquisito","key":"esquisito|adjective","senses":[["strange; weird"]]},
{"word":"esquisito","key":"esquisito|noun","senses":[["(derogatory) weirdo"]]},
{"word":"anão","key":"anão|noun","senses":[["(sometimes offensive) short person"]]},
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
pai 500
o 140
faria 120
casou 100
paro 90
faço 80
merda 70
cara 1000
caro 50
nada 2000
nado 10
música 900
rapaz 300
rapazes 200
rapariga 150
tenho 1000
tinha 150
ajudo 1000
ajuda 300
amigo 500
amiga 300
toda 1000
todo 300
todos 200
músico 20
mentiu 300
minto 200
mente 100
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
// word gets no rank of its own (é, vamos, pais, velha, os), nor does an obsolete form (far); a rare verb whose forms
// are common words is not established by them (quartar keeps only quartei's count), nor are entries written as a
// word's form when that word has evidence of its own (toda, the noun and the adjective, of todo); a preposition, a noun and a
// plural-only noun keep their counts (para, casa, férias), and so do a noun that is an adjective's form (clara, cara:
// the counts cannot tell them from casa; stoplist.tsv names such entries), a pronoun that is a verb's form (nada
// beside nadar), a noun a sense calls the feminine of a rarer word (música beside músico), and a noun whose headword
// is a verb's form (mente, the mind, of mentir): the pages of minto and mentiu take no count, and that leaves the
// verb no more evidence than before; a headword with a fifth of the best evidence counts for its word (rapariga
// beside rapaz, whose feminine it is; not tinha, ringworm, beside ter); and an interjection that is a use of its own
// headword's noun keeps its count (ajuda!, not a form of ajudar), and so does a female noun (amiga, "female
// equivalent of amigo": velha counts for velho because velho is an adjective).
func TestFormsCountForTheirRealLemma(t *testing.T) {
	ix := formWordsIndex(t)
	rows := formWordsRows(t, ix, stoplist{words: map[string]string{}, forms: map[string]string{}, matched: map[string]bool{}})
	for _, w := range []string{"é", "vamos", "pais", "velha", "os", "far", "toda", "tinha"} {
		if n, ok := rows[w]; ok {
			t.Errorf("%s has its own row (count %d), want none", w, n)
		}
	}
	for w, want := range map[string]int64{
		"quartar": 1, "ser": 6000, "ir": 3900, "pai": 1300, "velho": 800, "claro": 600, "o": 840, "fazer": 200, "música": 900, "mente": 100, "mentir": 500, "todo": 1500, "rapariga": 150, "rapaz": 650, "ter": 1150, "ajuda": 300, "amiga": 300,
		"quarto": 600, "para": 4000, "casa": 400, "férias": 200, "cara": 1000, "nada": 2000,
	} {
		if rows[w] != want {
			t.Errorf("%s: count %d, want %d", w, rows[w], want)
		}
	}
}

// Without the glosses the rules that need no gloss still hold (vamos, os, quartar).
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
	for _, w := range []string{"vamos", "os"} {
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

// A rude word (the first sense of each of its entries labelled vulgar, offensive or a slur) is never filled into a
// level: it stays in the dictionary, and only a placement line gives it a level (#743; owner, 2026-12-21). A word
// with a neutral entry (esquisito, "strange", beside the derogatory noun) or "sometimes offensive" (anão) is not.
func TestRudeWordsAreNotFilled(t *testing.T) {
	ix := formWordsIndex(t)
	if !ix.rude("merda") {
		t.Error("merda is not rude")
	}
	for _, w := range []string{"gato", "casa", "esquisito", "anão"} {
		if ix.rude(w) {
			t.Errorf("%s is rude", w)
		}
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

// round4Index reads a pt-words sample and its glosses as build does, with the pt-lemma clitic rules.
func round4Index(t *testing.T, dict, glosses string) *index {
	t.Helper()
	dir := t.TempDir()
	for name, body := range map[string]string{"pt-words/dictionary.json": dict, "en/glosses.json": glosses} {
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
	if lg.rules != "" { // the run's language's clitic rules, from server/ (Portuguese's; Italian has none)
		var err error
		if ix.rules, err = readRules(filepath.Join("../..", lg.rules)); err != nil {
			t.Fatal(err)
		}
	}
	ix.markFormEntries()
	return ix
}

func round4Rows(t *testing.T, ix *index, list string, sp spellings) map[string]int64 {
	t.Helper()
	var st freqStats
	rows, err := ix.rank(strings.NewReader(list), stoplist{words: map[string]string{}, forms: map[string]string{}, matched: map[string]bool{}}, sp, brazilian{}, &st)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]int64{}
	for _, r := range rows {
		out[r.written] = r.count
	}
	return out
}

// Round 4 of the pt-levels review (#743): an inflected contraction counts for its masculine singular (daquelas and
// dessas for daquele and desse, as os for o), whatever their counts; a word written as a verb with a clitic pronoun
// counts for the verb (amo-te for amar, as the clitic forms no entry has); a verb's personal infinitive is its form
// (ires and irem of ir, not of the rare irar, whose present subjunctive they are too).
func TestRound4FormsCountForTheirWord(t *testing.T) {
	const dict = `{"entries":[
{"written":"daquele","key":"daquele|contraction","pos":["contraction"]},
{"written":"daquelas","key":"daquelas|contraction","pos":["contraction"]},
{"written":"desse","key":"desse|contraction","pos":["contraction"]},
{"written":"dessas","key":"dessas|contraction","pos":["contraction"]},
{"written":"amar","key":"amar|verb","pos":["verb"],"attrs":{"conjugation":"{\"present\":{\"1s\":[\"amo\"],\"3s\":[\"ama\"]}}"}},
{"written":"amo-te","key":"amo-te|phrase","pos":["phrase"],"attrs":{"variety":"PT"}},
{"written":"ir","key":"ir|verb","pos":["verb"],"attrs":{"conjugation":"{\"present\":{\"1s\":[\"vou\"]}}"}},
{"written":"irar","key":"irar|verb","pos":["verb"],"attrs":{"conjugation":"{\"present\":{\"3s\":[\"ira\"]},\"present-subjunctive\":{\"2s\":[\"ires\"],\"3p\":[\"irem\"]}}"}},
{"written":"bem-vindo","key":"bem-vindo|adjective","pos":["adjective"]}
]}`
	const glosses = `{"entries":[
{"key":"daquele|contraction","senses":[["contraction of de + aquele, literally “of/from that (masculine)”"]]},
{"key":"daquelas|contraction","senses":[["contraction of de + aquelas, literally “of/from those (feminine)”: feminine plural of daquele"]]},
{"key":"desse|contraction","senses":[["contraction of de + esse, literally “of/from that (masculine, near you)”"]]},
{"key":"dessas|contraction","senses":[["contraction of de + essas, literally “of/from those (feminine, near you)”: feminine plural of desse"]]},
{"key":"amo-te|phrase","senses":[["(Portugal) I love you"]]},
{"key":"irar|verb","senses":[["to anger"]]},
{"key":"bem-vindo|adjective","senses":[["welcome"]]}
]}`
	const list = "ir 1000\nvou 500\nires 70\nirem 30\nira 5\namo-te 60\namar 10\namo 5\ndaquelas 300\ndaquele 100\ndessas 50\ndesse 200\nbem-vindo 40\n"
	ix := round4Index(t, dict, glosses)
	rows := round4Rows(t, ix, list, spellings{})
	for _, w := range []string{"daquelas", "dessas", "amo-te"} {
		if n, ok := rows[w]; ok {
			t.Errorf("%s has its own row (count %d), want none", w, n)
		}
	}
	for w, want := range map[string]int64{"daquele": 400, "desse": 250, "amar": 75, "ir": 1600, "irar": 5, "bem-vindo": 40} {
		if rows[w] != want {
			t.Errorf("%s: count %d, want %d", w, rows[w], want)
		}
	}
}

// A card that leads with a vulgar sense is rude for the fill (round 4, puto): the server shows a written form's first
// entry, and puto's is the Brazilian adjective "(Brazil, vulgar) furious", whatever the pt-PT noun "kid" after it.
func TestCardLedByAVulgarSenseIsRude(t *testing.T) {
	const dict = `{"entries":[
{"written":"puto","key":"puto|adjective","pos":["adjective"],"attrs":{"variety":"BR"}},
{"written":"puto","key":"puto|noun","pos":["noun"]},
{"written":"cabra","key":"cabra|noun","pos":["noun"]},
{"written":"cabra","key":"cabra|noun|2","pos":["noun"]}
]}`
	const glosses = `{"entries":[
{"key":"puto|adjective","senses":[["(Brazil, informal, vulgar, colloquial) furious, angry"]]},
{"key":"puto|noun","senses":[["(Portugal, informal) kid"]]},
{"key":"cabra|noun","senses":[["goat"]]},
{"key":"cabra|noun|2","senses":[["(vulgar, derogatory) bitch"]]}
]}`
	ix := round4Index(t, dict, glosses)
	if !ix.rude("puto") {
		t.Error("puto is not rude, but its card leads with the Brazilian vulgar sense")
	}
	if ix.rude("cabra") {
		t.Error("cabra is rude, but its card leads with goat")
	}
}

// grave is the adjective (serious), not gravar's present subjunctive (round 4): the committed spellings.tsv leads the
// listed forms grave and graves to the adjective, so gravar takes none of their count.
func TestGraveCountsForTheAdjective(t *testing.T) {
	sp, err := readSpellings("spellings.tsv")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"grave", "graves"} {
		if sp[f] != "grave|adjective" {
			t.Errorf("spellings.tsv leads %s to %q, want grave|adjective", f, sp[f])
		}
	}
	const dict = `{"entries":[
{"written":"grave","key":"grave|adjective","pos":["adjective"],"attrs":{"grammar":"{\"pos\":\"adjective\",\"plural\":[\"graves\"]}"}},
{"written":"grave","key":"grave|noun","pos":["noun"],"attrs":{"grammar":"{\"pos\":\"noun\",\"plural\":[\"graves\"]}"}},
{"written":"gravar","key":"gravar|verb","pos":["verb"],"attrs":{"conjugation":"{\"present-subjunctive\":{\"2s\":[\"graves\"],\"3s\":[\"grave\"]}}"}}
]}`
	ix := round4Index(t, dict, `{"entries":[]}`)
	rows := round4Rows(t, ix, "grave 8000\ngravar 4000\ngraves 3000\n", sp)
	if rows["grave"] != 11000 || rows["gravar"] != 4000 {
		t.Errorf("grave %d, gravar %d; want 11000 and 4000", rows["grave"], rows["gravar"])
	}
}
