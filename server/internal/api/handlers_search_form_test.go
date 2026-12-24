package api_test

import (
	"net/http"
	"net/url"
	"slices"
	"testing"

	"qinqin/internal/lemma"
	"qinqin/internal/pack"
)

// A search for a query the lookup reads whole as an inflected form also
// finds the word it is a form of, source "form" (먹었어요 finds 먹다, as the
// Reader's lookup does): after the entries written as typed, before a prefix
// match; a query the lookup reads only in part, a character search and a
// level filter keep their hits.
func TestSearchFindsTheWordOfAnInflectedForm(t *testing.T) {
	tb, err := lemma.Parse([]byte(`{"format": 1, "language": "ko", "version": "1", "maxDepth": 2,
 "classes": {"n": {"tags": ["noun"]}, "v": {"tags": ["verb"]}},
 "rules": [
  {"from": "에서", "to": "", "reason": "at, from", "out": "n"},
  {"from": "었어요", "to": "다", "reason": "polite past", "out": "v"},
  {"from": "었", "to": "다", "reason": "past", "out": "v"}
 ]}`))
	if err != nil {
		t.Fatal(err)
	}
	es, err := lemma.Parse([]byte(`{"format": 1, "language": "es", "version": "1", "maxDepth": 1,
 "classes": {"n": {"tags": ["noun"]}, "v": {"tags": ["verb"]}},
 "rules": [{"from": "s", "to": "", "reason": "plural", "out": "n"},
  {"from": "a", "to": "ar", "reason": "present 3rd person singular", "out": "v"},
  {"from": "o", "to": "er", "reason": "present 1st person singular", "out": "v"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	lemma.SetInstalled(map[string]*lemma.Table{"ko": tb, "es": es})
	t.Cleanup(func() { lemma.SetInstalled(nil) })
	ts, sqlDB := newServer(t)
	lookupImport(t, sqlDB, pack.Manifest{ID: "ko-test", Name: "Korean", Version: "1", Type: "dictionary", Language: "ko",
		License: "CC0-1.0", Attribution: "test", Format: "json"}, "dictionary.json",
		`{"entries": [
 {"written": "먹다", "kind": "word", "pos": ["verb"], "glosses": ["eat"]},
 {"written": "학교", "kind": "word", "pos": ["noun"], "glosses": ["school"]},
 {"written": "학교에서는", "kind": "word", "pos": ["noun"], "glosses": ["a test word that starts with a form"]},
 {"written": "먹었", "kind": "word", "pos": ["noun"], "glosses": ["a test word written as a form"]}
]}`)
	lookupImport(t, sqlDB, pack.Manifest{ID: "es-test", Name: "Spanish", Version: "1", Type: "dictionary", Language: "es",
		License: "CC0-1.0", Attribution: "test", Format: "json"}, "dictionary.json",
		`{"entries": [
 {"written": "casa", "kind": "word", "pos": ["noun"], "glosses": ["house"]},
 {"written": "Casas", "kind": "word", "pos": ["name"], "glosses": ["a surname"]},
 {"written": "hablar", "kind": "word", "pos": ["verb"], "glosses": ["speak"]},
 {"written": "hablador", "kind": "word", "pos": ["adj"], "glosses": ["talkative"]},
 {"written": "como", "kind": "word", "pos": ["adv"], "glosses": ["how"]},
 {"written": "comer", "kind": "word", "pos": ["verb"], "glosses": ["eat"]}
]}`)
	token := readerToken(t, ts.URL)
	searchIn := func(language, text string, more ...string) []string {
		t.Helper()
		v := url.Values{"q": {text}, "lang": {language}}
		for i := 0; i+1 < len(more); i += 2 {
			v.Set(more[i], more[i+1])
		}
		resp := doJSON(t, http.MethodGet, ts.URL, "/api/search?"+v.Encode(), token, nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: status %d", v.Encode(), resp.StatusCode)
		}
		var hits []searchHitBody
		decodeJSON(t, resp, &hits)
		out := []string{}
		for _, h := range hits {
			out = append(out, h.Written+":"+h.Source)
		}
		return out
	}
	search := func(text string, more ...string) []string { t.Helper(); return searchIn("ko", text, more...) }
	// Written exactly means with its capitals: casas is the plural of casa before the surname Casas.
	// The lang parameter's case does not matter.
	if got := searchIn("ES", "casas"); len(got) == 0 || got[0] != "casa:form" {
		t.Errorf("casas = %v, want casa:form first", got)
	}
	// An entry written as typed keeps its place before the form's word, also typed with a capital.
	for _, text := range []string{"como", "Como"} {
		if got := searchIn("es", text); !slices.Equal(got, []string{"como:written", "comer:form"}) {
			t.Errorf("%s = %v, want [como:written comer:form]", text, got)
		}
	}
	// A word the search found as a prefix moves up as the form's word, once: habla finds hablar, then hablador.
	if got := searchIn("es", "habla"); !slices.Equal(got, []string{"hablar:form", "hablador:written"}) {
		t.Errorf("habla = %v, want [hablar:form hablador:written]", got)
	}
	for text, want := range map[string][]string{
		"먹었어요": {"먹다:form"},
		"학교에서": {"학교:form", "학교에서는:written"}, // the word before the prefix match
		"먹었":   {"먹었:written", "먹다:form"},    // the entry written as typed first
		"학교":   {"학교:written", "학교에서는:written"},
	} {
		if got := search(text); !slices.Equal(got, want) {
			t.Errorf("%s = %v, want %v", text, got, want)
		}
	}
	// 학교가요 is read only in part (학교); a character search, a level filter and two words add nothing.
	for _, q := range [][]string{{"학교가요"}, {"학교에서", "kind", "character"}, {"학교에서", "scheme", "ko-levels"}, {"학교에서 먹었어요"}} {
		if got := search(q[0], q[1:]...); slices.Contains(got, "학교:form") {
			t.Errorf("%v = %v, want no form hit", q, got)
		}
	}
	if got := search("학교에서", "limit", "1"); !slices.Equal(got, []string{"학교:form"}) {
		t.Errorf("limit 1 = %v, want [학교:form]", got)
	}
}
