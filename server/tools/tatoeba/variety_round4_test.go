package main

import (
	"slices"
	"strings"
	"testing"
)

// round4Filter is the variety filter of rules.json over a small dictionary
// for the rules of round 4 (#837): names, pre1990Words, a missing accent,
// the noun subject and the ranking.
func round4Filter(t *testing.T) *varietyFilter {
	t.Helper()
	r, err := loadRules("rules.json")
	if err != nil {
		t.Fatal(err)
	}
	words := &wordIndex{byLemma: map[string][]entryWord{}, headwords: map[string][]formRow{}, nominal: map[string]nominal{}, language: "pt"}
	entry := func(written, pos, variety, spelling string) {
		k := written + "\t" + pos
		words.byLemma[k] = append(words.byLemma[k], entryWord{key: written + "|" + pos, written: written, pos: pos, variety: variety, spelling: spelling})
		hk := strings.ToLower(written)
		words.headwords[hk] = append(words.headwords[hk], formRow{form: written, lemma: written, pos: pos})
	}
	for _, e := range [][4]string{
		{"van", "noun", varietyBR, "carrinha"}, {"Oscar", "name", varietyBR, ""}, {"Oscar", "noun", varietyBR, "óscar"},
		{"Antonio", "name", varietyPre1990, "Antônio"}, {"Magdalena", "name", varietyPre1990, "Madalena"},
		{"lingua", "noun", varietyPre1990, "língua"}, {"Havaí", "name", varietyBR, "Havai"}, {"Egipto", "name", varietyPre1990, "Egito"},
		{"taxi", "noun", varietyPre1990, "táxi"}, {"idéia", "noun", varietyPre1990, "ideia"},
		{"recepção", "noun", varietyBR, "receção"}, {"espectador", "noun", varietyBR, "espetador"}, {"ônibus", "noun", varietyBR, "autocarro"},
		{"Buren", "name", "", ""}, {"Wilde", "name", "", ""}, {"Gogh", "name", "", ""}, {"Franca", "name", "", ""}, {"Nova", "name", "", ""},
		{"filme", "noun", "", ""}, {"ganhar", "verb", "", ""}, {"ir", "verb", "", ""}, {"ser", "verb", "", ""}, {"coisa", "noun", "", ""},
		{"acalmar", "verb", "", ""}, {"casa", "noun", "", ""}, {"saúde", "noun", "", ""}, {"mental", "adjective", "", ""},
		{"deteriorar", "verb", "", ""}, {"livro", "noun", "", ""}, {"vender", "verb", "", ""}, {"calhar", "verb", "", ""},
		{"vir", "verb", "", ""}, {"carro", "noun", "", ""}, {"chover", "verb", "", ""}, {"ficar", "verb", "", ""},
	} {
		entry(e[0], e[1], e[2], e[3])
	}
	row := func(form, lemma, pos, tags string) formRow {
		return formRow{form: form, lemma: lemma, pos: pos, tags: tags}
	}
	forms := &formIndex{byKey: map[string][]formRow{
		"ganhou":       {row("ganhou", "ganhar", "verb", "VERB,pret,3per,sing")},
		"coisas":       {row("coisas", "coisa", "noun", "NOUN,plur")},
		"acalmaram":    {row("acalmaram", "acalmar", "verb", "VERB,pret,3per,plur"), row("acalmaram", "acalmar", "verb", "VERB,plupf,3per,plur")},
		"deteriorou":   {row("deteriorou", "deteriorar", "verb", "VERB,pret,3per,sing")},
		"fosse":        {row("fosse", "ser", "verb", "VERB,imperf,subj,3per,sing"), row("fosse", "ir", "verb", "VERB,imperf,subj,3per,sing")},
		"vendeu":       {row("vendeu", "vender", "verb", "VERB,pret,3per,sing")},
		"vendesse":     {row("vendesse", "vender", "verb", "VERB,imperf,subj,3per,sing")},
		"vem":          {row("vem", "vir", "verb", "VERB,pres,3per,sing")},
		"chover":       {row("chover", "chover", "verb", "VERB,futr,subj,3per,sing")},
		"ficou":        {row("ficou", "ficar", "verb", "VERB,pret,3per,sing")},
		"recepções":    {row("recepções", "recepção", "noun", "NOUN,plur")},
		"espectadores": {row("espectadores", "espectador", "noun", "NOUN,plur")},
	}}
	l := &wordLinker{forms: forms, words: words, names: newNameCounts(), rules: r.Portuguese, headwords: true}
	return newVarietyFilter(r.Portuguese.Variety, portugueseVariety, l)
}

// TestVarietyNames: a name is no marker by pt-words' labels (rules round
// 4): a run of names, a particle between two, a word with a capital whose
// entries are all names from before 1990. The award Oscar, a van, a
// Brazilian name after an article and the two lists still are.
func TestVarietyNames(t *testing.T) {
	f := round4Filter(t)
	for text, want := range map[string]string{
		"Van Buren ganhou.":                "",
		"O Oscar Wilde ganhou.":            "",
		"Vincent van Gogh ganhou.":         "",
		"Lingua Franca Nova é uma língua.": "",
		"Antonio ganhou.":                  "", // a name from before 1990, alone
		"Ganhou Magdalena.":                "",
		"O filme ganhou o Oscar.":          markBrazilianWord, // the award (Portugal: Óscar)
		"Ganhou uma van.":                  markBrazilianWord,
		"O Havaí é grande.":                markBrazilianWord, // a first word is no name before a name
		"Ganhou no Egipto.":                markPre1990,       // on pre1990Words
		"Ganhou em Moscou.":                markBrazilianWord, // on brazilianWords
		"O ônibus Van Buren ganhou.":       markBrazilianWord,
		"Comi uma Pizza Havaí.":            markBrazilianWord, // on brazilianWords, even in a name (Portugal: Havai)
		"Estou na India.":                  markPre1990,       // on pre1990Words (Portugal: Índia)
		"Borneo é uma ilha.":               markPre1990,       // on pre1990Words (Portugal: Bornéu)
		"O espectro é largo.":              "",                // espectro or espetro, both today's Portugal
	} {
		if got := f.check(nil, text, splitWords(text, portugueseLang)).mark; got != want {
			t.Errorf("%s: marker %q, want %q", text, got, want)
		}
	}
}

// TestVarietySpellings: the silent consonants of pre1990Words are spellings
// from before 1990 whatever pt-words says (a European tag no longer keeps
// them), a pre1990 entry that only lacks an accent is a missing accent, one
// whose accent went (idéia) stays before 1990.
func TestVarietySpellings(t *testing.T) {
	f := round4Filter(t)
	european := []string{"Portuguese from Portugal"}
	for _, c := range []struct {
		text string
		tags []string
		want string
	}{
		{"A recepção ficou.", nil, markPre1990},
		{"As recepções ficou.", nil, markPre1990},
		{"A recepção ficou.", european, markPre1990},
		{"Os espectadores ficou.", nil, markPre1990},
		{"O taxi ficou.", nil, markAccent},
		{"O taxi ficou.", european, markAccent},
		{"A lingua ficou.", nil, markAccent},
		{"A idéia ficou.", nil, markPre1990},
		{"O ônibus ficou.", european, ""}, // a European tag keeps a Brazilian word
	} {
		if got := f.check(c.tags, c.text, splitWords(c.text, portugueseLang)).mark; got != c.want {
			t.Errorf("%s %v: marker %q, want %q", c.text, c.tags, got, c.want)
		}
	}
	for _, c := range []struct {
		written, spelling string
		want              bool
	}{{"taxi", "táxi", true}, {"Antonio", "Antônio", true}, {"idéia", "ideia", false}, {"acção", "ação", false}, {"taxi", "", false}} {
		if got := missingAccent(c.written, c.spelling); got != c.want {
			t.Errorf("missingAccent(%s, %s) = %v", c.written, c.spelling, got)
		}
	}
	r, err := loadRules("rules.json")
	if err != nil {
		t.Fatal(err)
	}
	v := r.Portuguese.Variety
	for _, w := range []string{"recepção", "aspecto", "perspectiva", "excepcional", "respectivamente", "decepção", "detectar", "percepção", "espectador"} {
		if !slices.Contains(v.Pre1990Words, w) || slices.Contains(v.BrazilianWords, w) || slices.Contains(v.NeverMarkers, w) {
			t.Errorf("rules.json: %s must be on pre1990Words only", w)
		}
	}
	for _, w := range []string{"Bahia", "Antonio", "Magdalena", "Lingua Franca Nova", "Van Buren", "Van Gogh", "Oscar", "espectadores", "telespectador"} {
		if slices.Contains(v.NeverMarkers, w) {
			t.Errorf("rules.json: %s left neverMarkers in rules round 4", w)
		}
	}
}

// TestNounSubjectProclisis: an article, a noun phrase, se and a past tense
// at the start of a sentence (As coisas se acalmaram); never a
// subjunctive or another tense (se = "if"), se calhar, an attractor, a
// comma, or a sentence that does not start with an article.
func TestNounSubjectProclisis(t *testing.T) {
	f := round4Filter(t)
	for text, want := range map[string]string{
		"As coisas se acalmaram.":               "As coisas se acalmaram",
		"A saúde mental de Tom se deteriorou.":  "A saúde mental de Tom se deteriorou",
		"Ganhou. O livro se vendeu.":            "O livro se vendeu",
		"A casa se fosse minha, ficou.":         "", // se = "if"
		"O livro se vendesse, ganhou.":          "", // se = "if"
		"O carro se chover ficou.":              "", // se = "if", no past tense
		"O carro se calhar vem.":                "",
		"O livro não se vendeu.":                "", // an attractor
		"O livro, se vendeu, ganhou.":           "",
		"Livro se vendeu.":                      "",
		"O de livro se vendeu.":                 "", // a link is no noun
		"A saúde mental de um livro se vendeu.": "", // more than maxWords words
	} {
		res := f.check(nil, text, splitWords(text, portugueseLang))
		switch {
		case want == "" && res.mark == markProclisis:
			t.Errorf("%s: %s (%s), want none", text, res.mark, res.detail)
		case want != "" && (res.mark != markProclisis || res.detail != want):
			t.Errorf("%s: %q (%s), want %s", text, res.mark, res.detail, want)
		}
	}
}

// TestRankLower: the ranking phrases match, drop nothing, and put a
// sentence after the others of its word, before the cap.
func TestRankLower(t *testing.T) {
	f := round4Filter(t)
	why := func(k int) string { return f.rules.RankLower[k].Why }
	for text, want := range map[string]int{
		"Você ganhou.":                          1,
		"Ganhou em um filme.":                   1,
		"Ganhou ao invés de ficar.":             1,
		"É tão bom quanto o filme.":             1,
		"Coloquei o livro na casa.":             1,
		"Leva duas horas para chegar.":          1,
		"Quanto tempo leva para ficar?":         1,
		"Minha casa ficou.":                     1,
		"Ganhou com minha casa.":                1,
		"Meu Deus!":                             0, // an exclamation, not a possessive
		"A minha casa ficou.":                   0,
		"Ganhou num filme.":                     0,
		"Leva o livro para casa.":               0,
		"Você ganhou em um filme com sua casa.": 3,
	} {
		res := f.check(nil, text, splitWords(text, portugueseLang))
		if res.mark != "" || len(res.lower) != want {
			var got []string
			for _, k := range res.lower {
				got = append(got, why(k))
			}
			t.Errorf("%s: marker %q, ranked lower by %d %q, want %d", text, res.mark, len(res.lower), got, want)
		}
	}

	r := &filedRun{cfg: filedConfig{Rules: Rules{MaxPerWord: 2}}, sentences: map[int64]*filedSentence{}, byKey: map[string]entryWord{"filme|noun": {key: "filme|noun"}}}
	var cs []*candidate
	for i, text := range []string{"Você viu o filme?", "Vi o filme com a minha mãe ontem.", "Gostei do filme."} {
		id := int64(i + 1)
		r.sentences[id] = &filedSentence{variety: f.check(nil, text, splitWords(text, portugueseLang))}
		cs = append(cs, &candidate{s: &sentence{ID: id, Text: text}, runes: len([]rune(text))})
	}
	g := r.groups(map[string][]*candidate{"filme|noun": cs})
	var got []int64
	for _, c := range g[0].sentences {
		got = append(got, c.s.ID)
	}
	if !slices.Equal(got, []int64{3, 2}) {
		t.Errorf("filme: sentences %v, want [3 2] (você last, past the cap of 2)", got)
	}
}
