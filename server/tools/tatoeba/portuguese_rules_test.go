package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The rules of the teachers' review of the variety filter and the context
// rule (REVIEW-pt.md, rules round 1), unit by unit.

// TestPortugueseContext: a verb form spelled like another word is told by
// the word right before it, agreeing in gender, number or person; in every
// other case it is not filed.
func TestPortugueseContext(t *testing.T) {
	r, err := loadRules("rules.json")
	if err != nil {
		t.Fatal(err)
	}
	words := &wordIndex{byLemma: map[string][]entryWord{}, headwords: map[string][]formRow{}, nominal: map[string]nominal{}, language: "pt"}
	entry := func(written, pos, gender string) {
		k := written + "\t" + pos
		words.byLemma[k] = []entryWord{{key: written + "|" + pos, written: written, pos: pos}}
		words.headwords[written] = append(words.headwords[written], formRow{form: written, lemma: written, pos: pos})
		if gender != "" {
			words.nominal[k] = nominal{gender: gender}
		}
	}
	for _, e := range [][3]string{
		{"casa", "noun", "f"}, {"casar", "verb", ""}, {"gosto", "noun", "m"}, {"gostar", "verb", ""}, {"jantar", "noun", "m"},
		{"jantar", "verb", ""}, {"como", "adverb", ""}, {"comer", "verb", ""}, {"pão", "noun", "m"},
		{"seguro", "noun", "m"}, {"seguro", "adjective", ""}, {"segurar", "verb", ""},
	} {
		entry(e[0], e[1], e[2])
	}
	forms := &formIndex{byKey: map[string][]formRow{
		"casa":   {{form: "casa", lemma: "casar", pos: "verb", tags: "VERB,pres,3per,sing"}},
		"casas":  {{form: "casas", lemma: "casa", pos: "noun", tags: "NOUN,plur"}, {form: "casas", lemma: "casar", pos: "verb", tags: "VERB,pres,2per,sing"}},
		"gosto":  {{form: "gosto", lemma: "gostar", pos: "verb", tags: "VERB,pres,1per,sing"}},
		"como":   {{form: "como", lemma: "comer", pos: "verb", tags: "VERB,pres,1per,sing"}},
		"seguro": {{form: "seguro", lemma: "segurar", pos: "verb", tags: "VERB,pres,1per,sing"}},
	}}
	l := &wordLinker{forms: forms, words: words, names: newNameCounts(), rules: r.Portuguese, headwords: true,
		context: newContextLinker(r.Portuguese.Context, words)}
	for _, tc := range []struct {
		text, word, want, why string
	}{
		{"Esta casa é nova.", "casa", "casa|noun", "esta: feminine singular, like casa"},
		{"As casas são novas.", "casas", "casa|noun", "as: feminine plural"},
		{"Os casas.", "casas", "", "os is masculine; casa is feminine"},
		{"Uma casa.", "casa", "casa|noun", ""},
		{"Cada uma casa.", "casa", "", "uma after cada says nothing"},
		{"Ele casa amanhã.", "casa", "casar|verb", "ele: third person singular"},
		{"Eu casa.", "casa", "", "eu wants the first person"},
		{"Tu casas.", "casas", "casar|verb", "tu: second person singular"},
		{"Falei com ele casa.", "casa", "", "a pronoun after a preposition says nothing"},
		{"Não a casa.", "casa", "", "a after não is the pronoun"},
		{"Vou para casa.", "casa", "casa|noun", "para needs no agreement"},
		{"O jantar.", "jantar", "jantar|noun", ""},
		{"Para jantar.", "jantar", "", "an infinitive is never the noun after para"},
		{"Sem o jantar.", "jantar", "", "nor after a preposition and an article"},
		{"Gosto de pão.", "gosto", "gostar|verb", "Gosto de first in a sentence"},
		{"Gosto muito de pão.", "gosto", "gostar|verb", "Gosto muito de first in a sentence"},
		{"O gosto.", "gosto", "gosto|noun", ""},
		{"Já gosto.", "gosto", "gostar|verb", "já first in a sentence"},
		{"Eu já gosto.", "gosto", "gostar|verb", "já after a subject"},
		{"Hoje já gosto.", "gosto", "", "já after anything else says nothing"},
		{"Gosto, sim.", "gosto", "", "nothing tells"},
		{"Eu, gosto.", "gosto", "", "a comma between them"},
		{"Eu como pão.", "como", "", "como is never told by the word before it"},
		{"Hoje gosto de pão.", "gosto", "", "Gosto de tells only first in a sentence"},
		{"Dá-me gosto.", "gosto", "", "a pronoun joined by a hyphen is no signal"},
		{"O seguro.", "seguro", "", "two non-verb readings agree: neither is filed"},
	} {
		toks := splitWords(tc.text, ptLangForTest())
		i := slices.IndexFunc(toks, func(w wordToken) bool { return strings.EqualFold(w.text, tc.word) })
		w, how, _ := l.link(toks, i)
		got := ""
		if how == linkFiled {
			got = w.key
		}
		if got != tc.want {
			t.Errorf("%s: %s filed under %q (%v), want %q (%s)", tc.text, tc.word, got, how, tc.want, tc.why)
		}
	}
}

func ptLangForTest() *filedLang { return portugueseLang }

// TestSplitWordsStart: a sentence starts at the text's start, or at a word
// with a capital after . ! ? … : or an opening quotation mark.
func TestSplitWordsStart(t *testing.T) {
	for text, want := range map[string][]string{
		"Me diga.":                 {"Me"},
		"O Dr. me disse.":          {"O"},
		"Ele chegou. Me diga!":     {"Ele", "Me"},
		"Ele disse: «Me ajuda».":   {"Ele", "Me"},
		"Ele disse: — Te amo.":     {"Ele", "Te"},
		"Ele gritou \"Me ajuda!\"": {"Ele", "Me"},
	} {
		var got []string
		for _, tok := range splitWords(text, ptLangForTest()) {
			if tok.start {
				got = append(got, tok.text)
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: sentence starts %v, want %v", text, got, want)
		}
	}
}

// TestSentenceParts: the phrases see each sentence of a text, its final
// punctuation kept, quotation marks and dashes before it gone.
func TestSentenceParts(t *testing.T) {
	for text, want := range map[string][]string{
		"Ele chegou. Meu nome é Rita.":      {"Ele chegou.", "Meu nome é Rita."},
		"O Dr. me disse.":                   {"O Dr. me disse."},
		"Onde? Onde você mora?":             {"Onde?", "Onde você mora?"},
		"Ele disse: «Por favor, me ajude!»": {"Ele disse:", "Por favor, me ajude!»"},
		"— De fato, sim.":                   {"De fato, sim."},
	} {
		if got := sentenceParts(text); !slices.Equal(got, want) {
			t.Errorf("sentenceParts(%q) = %q, want %q", text, got, want)
		}
	}
}

// TestVarietyPhrases: each phrase is bounded by non-letters (RE2's \b knows
// ASCII only), ^ is a sentence's start, and a neverMarker matches no phrase.
func TestVarietyPhrases(t *testing.T) {
	r, err := loadRules("rules.json")
	if err != nil {
		t.Fatal(err)
	}
	f := newVarietyFilter(r.Portuguese.Variety, portugueseVariety, &wordLinker{forms: &formIndex{byKey: map[string][]formRow{}},
		words: &wordIndex{byLemma: map[string][]entryWord{}, headwords: map[string][]formRow{}}, names: newNameCounts(), rules: r.Portuguese})
	for text, want := range map[string]bool{
		"Todo mundo sabe.":             true,
		"Ele vem com você.":            true,
		"Ele vem com vocês.":           false, // com vocês is European too
		"Isto é para você.":            true,
		"Isto é para você ver.":        false, // not at a clause's end
		"Ele chegou. Meu nome é Rita.": true,  // the second sentence's start
		"O meu nome é Rita.":           false,
		"É um problema econômico.":     true,
		"Tenho dor de estômago.":       false, // a neverMarker
		"De facto, sim.":               false,
		"De fato, sim.":                true,
		"O fato é novo.":               false, // the suit: no phrase
		"O fato é que ele mente.":      true,
		"Tomamos o café da manhã.":     true,
		"Ele usa o celular.":           true,
		"A divisão celular.":           false,
		"Por que você não vem?":        true,
		"Bebo suco de abacaxi.":        true, // abacaxi is a neverMarker for the words, not for this phrase
		"Porque não vem?":              false,
		// Rules round 3 (the real data).
		"O que tu me deste?":                  false, // tu with its own verb: European
		"O que você me deu?":                  true,
		"Meus colegas me receberam.":          true,
		"Eu preciso estudar mais.":            true,
		"É preciso ter paciência.":            false,
		"Eu preciso de estudar.":              false,
		"Oi, Tom!":                            true,
		"Oi?":                                 false, // pardon?
		"Vire na rotatória.":                  true,
		"A força rotatória.":                  false,
		"Estou muito brava com ele.":          true,
		"O mar está bravo.":                   false,
		"Ele não dá a mínima.":                true,
		"Ele não dá a mínima para isso.":      true,
		"Não dá a mínima importância.":        false,
		"Ele pode se safar.":                  true,
		"Ela vai se chegar a tempo, não sei.": false, // se = if: not on the closed list
	} {
		got := len(f.check(nil, text, splitWords(text, ptLangForTest())).phrases) > 0
		if got != want {
			t.Errorf("%s: a phrase marker %v, want %v", text, got, want)
		}
	}
}

// TestVarietyTag: the report lists every tag that may name a variety or a
// check, compared as the tag lists are (normTag).
func TestVarietyTag(t *testing.T) {
	for tag, want := range map[string]bool{
		"ptbr": true, "pt_PT": true, "PT-BR": true, "Português europeu": true, "@needs native check": true, "check": true,
		"angolano": true, "moçambicano": true, "Brasil": true, "music": false, "pt": false, "opt-out": false,
	} {
		if got := portugueseVariety.varietyTag(tag); got != want {
			t.Errorf("varietyTag(%q) = %v, want %v", tag, got, want)
		}
	}
}

// TestNormTag: tags are compared without case, accents and brackets, with
// hyphen, underscore and space equal.
func TestNormTag(t *testing.T) {
	for in, want := range map[string]string{
		"Portuguese (Brazil)": "portuguese brazil", "pt_BR": "pt br", "pt-BR": "pt br", "Português  europeu": "portugues europeu",
	} {
		if got := normTag(in); got != want {
			t.Errorf("normTag(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestPortugueseHeldWords: a word on heldWords (a Brazilian meaning: fato is
// the suit in Portugal, the fact in Brazil) gets no sentence in the packs;
// the review sample lists its sentences under rank 0, for the teachers.
func TestPortugueseHeldWords(t *testing.T) {
	c := buildPtFixture(t, nil)
	for _, id := range []string{"pt-sentences-tatoeba-en", "pt-sentences-tatoeba-de"} {
		if got := ruGroups(t, filepath.Join(c.OutDir, id))["fato|noun"]; got != nil {
			t.Errorf("%s: fato|noun = %v, want nothing (held for the review)", id, got)
		}
	}
	raw, err := os.ReadFile(filepath.Join(c.ReportDir, "review-pt.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "\n0\tfato|noun\tfato\t9500019\tO fato é novo.\t") {
		t.Errorf("review-pt.tsv does not list 9500019 under the held fato (rank 0):\n%s", raw)
	}
	// A sentence with a held word goes to the review only, under every word
	// it is filed under, never into a pack (rules round 3: Gato de luvas não
	// pega rato reached the pack under its other words).
	for _, id := range []string{"pt-sentences-tatoeba-en", "pt-sentences-tatoeba-de"} {
		for key, ids := range ruGroups(t, filepath.Join(c.OutDir, id)) {
			for _, s := range ids {
				if s == 9500019 || s == 9500102 || s == 9500088 {
					t.Errorf("%s: %d under %s; a sentence with a held word goes into no pack", id, s, key)
				}
			}
		}
	}
	for _, line := range []string{
		"\n0\tpegar|verb\tpegar\t9500102\tEle não pega o livro.\t",
		"\n0\tlivro|noun\tlivro\t9500102\tEle não pega o livro.\t",
		"\n0\tser|verb\tser\t9500019\tO fato é novo.\t",
		"\n0\tnovo|adjective\tnovo\t9500019\tO fato é novo.\t",
	} {
		if !strings.Contains(string(raw), line) {
			t.Errorf("review-pt.tsv lacks %q (rank 0: under every word of a sentence with a held word)", line)
		}
	}
	if strings.Contains(string(raw), "\n2\tser|verb\tser\t9500019\t") {
		t.Errorf("review-pt.tsv lists 9500019 under a ranked word; it is in no pack")
	}
	report, err := os.ReadFile(filepath.Join(c.ReportDir, "report-pt.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"\n  fato: 1\n", "\n  pegar: 1\n", "\n  trem: 1\n", "\n  propina: 0 (no sentence to review: hand-pick its examples)\n"} {
		if !strings.Contains(string(report), line) {
			t.Errorf("report-pt.txt lacks the held word line %q", line)
		}
	}
}

// TestPortugueseCheckSample: check-pt.tsv holds what the teachers read
// before a release (REVIEW-pt.md, blocking checks): the words the
// dictionary rule drops most, with one example; up to 10 sentences per
// phrase; a sample of kept and dropped sentences of the words past the
// review sample's.
func TestPortugueseCheckSample(t *testing.T) {
	// The fixture has fewer words than a review sample: 20 here.
	c := buildPtFixture(t, func(c *filedConfig) { x := *c.Rules.Portuguese; x.ReviewWords = 20; c.Rules.Portuguese = &x })
	raw, err := os.ReadFile(filepath.Join(c.ReportDir, "check-pt.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if lines[0] != "part\twhat\tcount\tid\ttext" {
		t.Fatalf("check-pt.tsv header = %q", lines[0])
	}
	parts := map[string][]string{}
	for _, l := range lines[1:] {
		cols := strings.Split(l, "\t")
		if len(cols) != 5 {
			t.Fatalf("check-pt.tsv line %q: %d columns, want 5", l, len(cols))
		}
		parts[cols[0]] = append(parts[cols[0]], cols[1]+"\t"+cols[2]+"\t"+cols[3])
	}
	for _, want := range []struct{ part, line string }{
		{"word", "ônibus (" + markBrazilianWord + ")\t2\t9500041"},
		{"word", "óptimo (" + markPre1990 + ")\t2\t9500062"},
		{"phrase", "todo mundo\t1\t9500086"},
		{"phrase", "^meu nome é\t1\t9500094"},
	} {
		if !slices.Contains(parts[want.part], want.line) {
			t.Errorf("check-pt.tsv %s lacks %q; has %q", want.part, want.line, parts[want.part])
		}
	}
	if len(parts["kept"]) == 0 || len(parts["dropped"]) == 0 {
		t.Errorf("check-pt.tsv: kept %d, dropped %d sentences; want some of each", len(parts["kept"]), len(parts["dropped"]))
	}
}

// TestVarietyMarkers: the progressive, the pronoun before the verb and the
// dictionary rule, word by word (the teachers' conditions of rules round 2).
func TestVarietyMarkers(t *testing.T) {
	r, err := loadRules("rules.json")
	if err != nil {
		t.Fatal(err)
	}
	words := &wordIndex{byLemma: map[string][]entryWord{}, headwords: map[string][]formRow{}, nominal: map[string]nominal{}, language: "pt"}
	for _, e := range [][3]string{
		{"estar", "verb", ""}, {"trabalhar", "verb", ""}, {"ouvir", "verb", ""}, {"vir", "verb", ""}, {"chover", "verb", ""},
		{"música", "noun", ""}, {"bem-estar", "noun", ""}, {"melhorar", "verb", ""}, {"orlar", "verb", ""}, {"sábado", "noun", ""},
		{"ficar", "verb", ""}, {"ajudar", "verb", ""}, {"polonês", "adjective", ""}, {"polonesa", "noun", ""}, {"Orlando", "noun", ""},
	} {
		k := e[0] + "\t" + e[1]
		words.byLemma[k] = []entryWord{{key: e[0] + "|" + e[1], written: e[0], pos: e[1]}}
		words.headwords[strings.ToLower(e[0])] = append(words.headwords[strings.ToLower(e[0])], formRow{form: e[0], lemma: e[0], pos: e[1]})
	}
	row := func(form, lemma, pos, tags string) formRow {
		return formRow{form: form, lemma: lemma, pos: pos, tags: tags}
	}
	forms := &formIndex{byKey: map[string][]formRow{
		"está":       {row("está", "estar", "verb", "VERB,pres,3per,sing")},
		"estando":    {row("estando", "estar", "verb", "GER")},
		"ouvindo":    {row("ouvindo", "ouvir", "verb", "GER")},
		"vindo":      {row("vindo", "vir", "verb", "GER")},
		"vem":        {row("vem", "vir", "verb", "VERB,pres,3per,sing")},
		"chovendo":   {row("chovendo", "chover", "verb", "GER")},
		"orlando":    {row("orlando", "orlar", "verb", "GER")},
		"melhorando": {row("melhorando", "melhorar", "verb", "GER")},
		"fico":       {row("fico", "ficar", "verb", "VERB,pres,1per,sing")},
		"sábados":    {row("sábados", "sábado", "noun", "NOUN,plur")},
		"ajudou":     {row("ajudou", "ajudar", "verb", "VERB,pret,3per,sing")},
		"ajudando":   {row("ajudando", "ajudar", "verb", "GER")},
		"polonesas":  {row("polonesas", "polonês", "adjective", "ADJ,femn,plur"), row("polonesas", "polonesa", "noun", "NOUN,plur")},
		"poloneses":  {row("poloneses", "polonês", "adjective", "ADJ,plur")},
	}}
	// A month capitalised as before 1990 (rules round 3): pt-words' Janeiro.
	words.byLemma["Janeiro\tnoun"] = []entryWord{{key: "Janeiro|noun", written: "Janeiro", pos: "noun", variety: varietyPre1990}}
	words.headwords["janeiro"] = []formRow{{form: "Janeiro", lemma: "Janeiro", pos: "noun"}}
	names := newNameCounts()
	l := &wordLinker{forms: forms, words: words, names: names, rules: r.Portuguese, headwords: true}
	f := newVarietyFilter(r.Portuguese.Variety, portugueseVariety, l)
	for text, want := range map[string]string{
		"Está a trabalhar ouvindo música.":   "", // a + infinitive stops the search
		"Está vindo.":                        markProgressive,
		"Está e vem ouvindo música.":         "", // a stop word
		"Está vem ouvindo música.":           "", // a form of vir stops it
		"Estando ouvindo música.":            "", // estando never starts it
		"Está com Orlando.":                  "", // a capital: a name
		"O bem-estar melhorando.":            "", // bem-estar is no form of estar
		"Está nos ajudando.":                 markProgressive,
		"Fico ouvindo música.":               markProgressive,
		"Fico a trabalhar e ouvindo música.": "", // ficar wants the gerund next
		"Ele nos ajudou.":                    markProclisis,
		"Eu nos sábados fico.":               "", // sábados is no verb
		"Polonesas.":                         "", // polonesa is also the dance
		"Poloneses.":                         markBrazilianWord,
		"Janeiro é o primeiro mês do ano.":   "",          // a month first in a sentence: a capital for the start
		"Está frio. Janeiro é frio.":         "",          // the start of the second sentence too
		"Ele chegou em Janeiro.":             markPre1990, // a capitalised month inside a sentence
	} {
		toks := splitWords(text, ptLangForTest())
		if got := f.check(nil, text, toks).mark; got != want {
			t.Errorf("%s: marker %q, want %q", text, got, want)
		}
	}
}
