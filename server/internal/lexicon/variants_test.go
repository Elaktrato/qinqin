package lexicon_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"qinqin/internal/lemmaforms"
	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
)

// A gloss that only points at another word as one of its spellings or forms,
// in English and German, its label notes aside (#835); a meaning is none.
func TestVariantPointer(t *testing.T) {
	for g, want := range map[string]bool{
		"(Brazil) nonstandard form of acabado":                                  true,
		"alternative form of louro":                                             true,
		"(Portugal, uncommon) alternative form of Madrid":                       true,
		"obsolete spelling of táxi":                                             true,
		"former spelling of caráter (before the 1990 spelling reform)":          true,
		"European Portuguese standard spelling of econômico":                    true,
		"eye dialect spelling of bem, representing Portugal Portuguese":         true,
		"misspelling of companhia":                                              true,
		"Misspelling of companhia":                                              true,
		"alte Schreibweise von ação (vor der Rechtschreibreform von 1990)":      true,
		"Nebenform von louro":                                                   true,
		"to finish, to end":                                                     false,
		"a form of government":                                                  false,
		"(politics) the form of a state":                                        false,
		"eine Form von Regierung":                                               false,
		"spelling":                                                              false,
		"form of":                                                               false,
		"first-person singular present indicative of acabar, used as a meaning": false,
	} {
		if got := lexicon.VariantPointer(g); got != want {
			t.Errorf("VariantPointer(%q) = %v, want %v", g, got, want)
		}
	}
}

// An entry is variant-only when every gloss of every sense points at another
// word; one meaning of its own, a sense without glosses or no sense makes it
// none.
func TestVariantOnly(t *testing.T) {
	sense := func(gs ...string) lexicon.Sense { return lexicon.Sense{Glosses: gs} }
	for _, c := range []struct {
		name   string
		senses []lexicon.Sense
		want   bool
	}{
		{"one pointer", []lexicon.Sense{sense("(Brazil) nonstandard form of acabado")}, true},
		{"two pointers", []lexicon.Sense{sense("alternative form of os"), sense("obsolete spelling of nós")}, true},
		{"a meaning beside a pointer", []lexicon.Sense{sense("alternative form of os"), sense("us")}, false},
		{"a gloss of its own in the sense", []lexicon.Sense{sense("alternative form of louro", "laurel")}, false},
		{"a sense without glosses", []lexicon.Sense{sense("alternative form of louro"), {Rich: "<b>x</b>"}}, false},
		{"no sense", nil, false},
	} {
		if got := lexicon.VariantOnly(lexicon.Entry{Senses: c.senses}); got != c.want {
			t.Errorf("%s: VariantOnly = %v, want %v", c.name, got, c.want)
		}
	}
}

// installForms installs a form index pack of language with the forms-tsv
// body and puts the live set back afterwards.
func installForms(t *testing.T, st lexicon.Store, language, body string) {
	t.Helper()
	dir := t.TempDir()
	m, err := json.Marshal(pack.Manifest{ID: language + "-forms", Name: "Forms", Version: "1", Type: lemmaforms.Type,
		Language: language, License: "CC0-1.0", Attribution: "test", Format: lemmaforms.Format})
	if err != nil {
		t.Fatal(err)
	}
	for name, b := range map[string]string{"manifest.json": string(m), lemmaforms.File: body} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(b), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { lemmaforms.SetLive() })
	if _, err := lemmaforms.Import(context.Background(), st.DB, p); err != nil {
		t.Fatal(err)
	}
}

func ptWord(form, pos string, gloss ...string) *lexicon.Entry {
	return &lexicon.Entry{Language: "pt", Kind: "word", Key: form + "|" + pos, Forms: []lexicon.Form{{Text: form}},
		Senses: []lexicon.Sense{{POS: []string{pos}, Glosses: gloss}}}
}

// Searching a form that is both an entry with no meaning of its own and an
// inflected form of a word finds the word first (#835): acabo is "(Brazil)
// nonstandard form of acabado" and acabar's present 1st person singular. A
// query written as an entry with a meaning of its own keeps its order (como:
// how, before comer); the form index's word of another part of speech, a
// variant-only word of the index and a language without an index add nothing.
func TestSearchPutsTheWordOfAVariantOnlyFormFirst(t *testing.T) {
	st := newStore(t)
	d := addDictionary(t, st, "pt-dict")
	acabar := mustPut(t, st, ptWord("acabar", "verb", "to finish, to end"), d)
	mustPut(t, st, ptWord("acabado", "adjective", "finished"), d)
	acabo := mustPut(t, st, ptWord("acabo", "adjective", "(Brazil) nonstandard form of acabado"), d)
	como := mustPut(t, st, ptWord("como", "adverb", "how"), d)
	mustPut(t, st, ptWord("comer", "verb", "to eat"), d)
	fora := mustPut(t, st, ptWord("fora", "adverb", "alternative form of afora"), d)
	mustPut(t, st, ptWord("ser", "noun", "being"), d)
	ir := mustPut(t, st, ptWord("ir", "verb", "to go"), d)
	irado := mustPut(t, st, ptWord("irado", "adjective", "angry (gloss names acabo)"), d)
	q := func(text string) []hitView { return mustSearch(t, st, lexicon.SearchQuery{Text: text, Lang: "pt"}) }

	// Without a form index, the search is as before.
	if got, want := q("acabo"), []hitView{{acabo, "written"}, {irado, "gloss"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("acabo without an index = %+v, want %+v", got, want)
	}
	installForms(t, st, "pt", "acabo\tacabar\tverb\tVERB,pres,1per,sing\n"+
		"como\tcomer\tverb\tVERB,pres,1per,sing\n"+
		"fora\tser\tverb\tVERB,plupf,3per,sing\n"+
		"fora\tir\tverb\tVERB,plupf,3per,sing\n")
	for _, c := range []struct {
		text string
		want []hitView
	}{
		{"acabo", []hitView{{acabar, "form"}, {acabo, "written"}, {irado, "gloss"}}},
		{"como", []hitView{{como, "written"}}},
		// ser is a noun here, not the verb the index names.
		{"fora", []hitView{{ir, "form"}, {fora, "written"}}},
	} {
		if got := q(c.text); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s = %+v, want %+v", c.text, got, c.want)
		}
	}
	// A characters-only search adds no word.
	if got := mustSearch(t, st, lexicon.SearchQuery{Text: "acabo", Lang: "pt", Kind: "character"}); len(got) != 0 {
		t.Errorf("acabo, characters = %+v, want none", got)
	}
	// The cap holds.
	if got := mustSearch(t, st, lexicon.SearchQuery{Text: "acabo", Lang: "pt", Limit: 1}); !reflect.DeepEqual(got, []hitView{{acabar, "form"}}) {
		t.Errorf("acabo, limit 1 = %+v", got)
	}
}
