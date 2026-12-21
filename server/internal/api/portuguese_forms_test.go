package api_test

import (
	"net/http"
	"net/url"
	"os"
	"slices"
	"testing"

	"qinqin/internal/lemma"
	"qinqin/internal/lemmaforms"
	"qinqin/internal/pack"
)

// Portuguese (#741): with pt-forms and the clitic rules, /api/lookup, /api/segment/at and /api/segment lead a
// conjugated verb and a verb with its pronouns to the verb; GET /api/lemma-forms/others gives the inflected forms a
// typed answer could mean instead, only those of frequent lemmas.
func TestPortugueseFormsAndClitics(t *testing.T) {
	t.Cleanup(func() { lemmaforms.SetLive() })
	raw, err := os.ReadFile("../../../plugins/data/pt-lemma/rules.json")
	if err != nil {
		t.Fatal(err)
	}
	tb, err := lemma.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	lemma.SetInstalled(map[string]*lemma.Table{"pt": tb})
	t.Cleanup(func() { lemma.SetInstalled(nil) })
	ts, sqlDB := newServer(t)
	lookupImport(t, sqlDB, pack.Manifest{ID: "pt-test", Name: "Portuguese", Version: "1", Type: "dictionary", Language: "pt",
		License: "CC0-1.0", Attribution: "test", Format: "json"}, "dictionary.json", `{"entries": [
	 {"written": "chamar", "kind": "word", "pos": ["verb"], "glosses": ["to call"]},
	 {"written": "se", "kind": "word", "pos": ["pronoun"], "glosses": ["oneself"]},
	 {"written": "prática", "kind": "word", "pos": ["noun"], "glosses": ["practice"]},
	 {"written": "número", "kind": "word", "pos": ["noun"], "glosses": ["number"]},
	 {"written": "praticar", "kind": "word", "pos": ["verb"], "glosses": ["to practise"]},
	 {"written": "numerar", "kind": "word", "pos": ["verb"], "glosses": ["to number"]}]}`)
	lookupImport(t, sqlDB, pack.Manifest{ID: "pt-forms", Name: "Forms", Version: "1", Type: lemmaforms.Type, Language: "pt",
		License: "CC BY-SA 4.0", Attribution: "test", Format: lemmaforms.Format}, lemmaforms.File,
		"chama\tchamar\tverb\tVERB,pres,3per,sing\npratica\tpraticar\tverb\tVERB,pres,3per,sing\nnumero\tnumerar\tverb\tVERB,pres,1per,sing\n")
	tok := readerToken(t, ts.URL)

	resp := doJSON(t, http.MethodGet, ts.URL, "/api/lookup?"+url.Values{"lang": {"pt"}, "text": {"Ele chama-se Rui."}, "offset": {"6"}}.Encode(), tok, nil)
	var lk struct {
		Results []struct {
			Term    string   `json:"term"`
			Reasons []string `json:"reasons"`
			Start   int      `json:"start"`
			End     int      `json:"end"`
		} `json:"results"`
	}
	decodeJSON(t, resp, &lk)
	if len(lk.Results) != 2 || lk.Results[0].Term != "chamar" || lk.Results[1].Term != "se" || lk.Results[0].Start != 4 || lk.Results[0].End != 12 ||
		!slices.Equal(lk.Results[0].Reasons, []string{"pronoun se", "present 3rd person singular"}) {
		t.Errorf("lookup chama-se = %+v, want chamar [pronoun se, present 3rd person singular] then se", lk.Results)
	}
	resp = doJSON(t, http.MethodPost, ts.URL, "/api/segment", tok, map[string]string{"lang": "pt", "text": "Ele chama-se Rui."})
	var seg struct {
		Matches []segmentMatchBody `json:"matches"`
	}
	decodeJSON(t, resp, &seg)
	if len(seg.Matches) != 1 || seg.Matches[0].Surface != "chama-se" || seg.Matches[0].Lemma != "chamar" {
		t.Errorf("segment = %+v, want chama-se (chamar)", seg.Matches)
	}

	others := func(q string) []string {
		t.Helper()
		resp := doJSON(t, http.MethodGet, ts.URL, "/api/lemma-forms/others?"+url.Values{"lang": {"pt"}, "q": {q}}.Encode(), tok, nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("others(%s) = %d", q, resp.StatusCode)
		}
		var body struct {
			Others []string `json:"others"`
		}
		decodeJSON(t, resp, &body)
		return body.Others
	}
	// Without a frequency pack of the language no inflected form counts.
	if got := others("prática"); len(got) != 0 {
		t.Errorf("others(prática) without frequencies = %v, want none", got)
	}
	lookupImport(t, sqlDB, pack.Manifest{ID: "pt-freq", Name: "Frequency", Version: "1", Type: "frequency", Language: "pt",
		License: "CC BY-SA 4.0", Attribution: "test", Format: "freq-csv"}, "freq.csv",
		"term,reading,rank\npraticar,,1800\nnumerar,,9000\n")
	if got := others("prática"); !slices.Equal(got, []string{"pratica"}) {
		t.Errorf("others(prática) = %v, want [pratica] (praticar is frequent)", got)
	}
	if got := others("número"); len(got) != 0 {
		t.Errorf("others(número) = %v, want none (numerar is rare)", got)
	}
	if got := others("Rui"); len(got) != 0 {
		t.Errorf("others(Rui) = %v", got)
	}
	for _, c := range []struct {
		path string
		code int
	}{
		{"/api/lemma-forms/others?lang=pt", http.StatusBadRequest},
		{"/api/lemma-forms/others?q=x", http.StatusBadRequest},
		{"/api/lemma-forms/others?" + url.Values{"lang": {"pt"}, "q": {string(make([]rune, 65))}}.Encode(), http.StatusRequestEntityTooLarge},
	} {
		if resp := doJSON(t, http.MethodGet, ts.URL, c.path, tok, nil); resp.StatusCode != c.code {
			t.Errorf("GET %s = %d, want %d", c.path, resp.StatusCode, c.code)
		}
	}
}
