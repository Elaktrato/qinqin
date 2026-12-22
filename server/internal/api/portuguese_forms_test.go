package api_test

import (
	"net/http"
	"net/url"
	"os"
	"slices"
	"testing"

	"qinqin/internal/api"
	"qinqin/internal/lemma"
	"qinqin/internal/lemmaforms"
	"qinqin/internal/pack"
)

// Portuguese (#741): with pt-forms and the clitic rules, /api/lookup, /api/segment/at and /api/segment lead a
// conjugated verb and a verb with its pronouns to the verb; GET /api/lemma-forms/others gives the inflected forms a
// typed answer could mean instead, only those of frequent lemmas.
func TestPortugueseFormsAndClitics(t *testing.T) {
	// pt-frequency counts the forms written without their marks for the word they are (#812): the check reads it.
	if !api.OthersFrequencyPacks["pt-frequency"] {
		t.Error("pt-frequency is not in OthersFrequencyPacks")
	}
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
	 {"written": "numerar", "kind": "word", "pos": ["verb"], "glosses": ["to number"]},
	 {"written": "cópia", "kind": "word", "pos": ["noun"], "glosses": ["copy"]},
	 {"written": "aliás", "kind": "word", "pos": ["adverb"], "glosses": ["by the way"]},
	 {"written": "copiar", "kind": "word", "pos": ["verb"], "glosses": ["to copy"]},
	 {"written": "aliar", "kind": "word", "pos": ["verb"], "glosses": ["to ally"]}]}`)
	lookupImport(t, sqlDB, pack.Manifest{ID: "pt-forms", Name: "Forms", Version: "1", Type: lemmaforms.Type, Language: "pt",
		License: "CC BY-SA 4.0", Attribution: "test", Format: lemmaforms.Format}, lemmaforms.File,
		"chama\tchamar\tverb\tVERB,pres,3per,sing\npratica\tpraticar\tverb\tVERB,pres,3per,sing\nnumero\tnumerar\tverb\tVERB,pres,1per,sing\n"+
			"mantém\tmanter\tverb\tVERB,pres,3per,sing\nmantêm\tmanter\tverb\tVERB,pres,3per,plur\npedia\tpedir\tverb\tVERB,imperf,1per,sing\n"+
			"leem\tler\tverb\tVERB,pres,3per,plur\nlêem\tler\tverb\tVERB,pres,3per,plur\n"+
			"copia\tcopiar\tverb\tVERB,pres,3per,sing\nalias\taliar\tverb\tVERB,pres,2per,sing\n")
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

	others := func(q string) ([]string, bool) {
		t.Helper()
		resp := doJSON(t, http.MethodGet, ts.URL, "/api/lemma-forms/others?"+url.Values{"lang": {"pt"}, "q": {q}}.Encode(), tok, nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("others(%s) = %d", q, resp.StatusCode)
		}
		var body struct {
			Others []string `json:"others"`
			Known  bool     `json:"known"`
		}
		decodeJSON(t, resp, &body)
		return body.Others, body.Known
	}
	// Another form of the answer's own word always counts; a form of another word does not without a frequency pack.
	if got, _ := others("mantêm"); !slices.Equal(got, []string{"mantém"}) {
		t.Errorf("others(mantêm) = %v, want [mantém] (the same word)", got)
	}
	// The same form spelled with other marks (lêem, before 1990, for leem) is no other word.
	if got, _ := others("leem"); len(got) != 0 {
		t.Errorf("others(leem) = %v, want none (lêem is the same form)", got)
	}
	if got, _ := others("prática"); len(got) != 0 {
		t.Errorf("others(prática) without frequencies = %v, want none", got)
	}
	if _, known := others("pedia"); !known {
		t.Error("pedia is a form of the index: known")
	}
	if _, known := others("chamase"); known {
		t.Error("chamase is no form: not known")
	}
	lookupImport(t, sqlDB, pack.Manifest{ID: "pt-freq", Name: "Frequency", Version: "1", Type: "frequency", Language: "pt",
		License: "CC BY-SA 4.0", Attribution: "test", Format: "freq-csv"}, "freq.csv",
		"term,reading,rank\npraticar,,1800\nnumerar,,9000\naliar,,2105\ncopiar,,6000\n")
	// A pack not known to leave out the forms of other words without their marks is not read.
	if got, _ := others("prática"); len(got) != 0 {
		t.Errorf("others(prática) with a pack not marked decontaminated = %v, want none", got)
	}
	api.OthersFrequencyPacks["pt-freq"] = true
	t.Cleanup(func() { delete(api.OthersFrequencyPacks, "pt-freq") })
	if got, _ := others("prática"); !slices.Equal(got, []string{"pratica"}) {
		t.Errorf("others(prática) = %v, want [pratica] (praticar is frequent)", got)
	}
	if got, _ := others("número"); len(got) != 0 {
		t.Errorf("others(número) = %v, want none (numerar is rare)", got)
	}
	// The teachers' verdicts on the pairs ranked 2,000 to 8,000 (#812) stand over the rank: alias of aliar (2,105) is a
	// slip for aliás, copia of copiar (6,000) blocks cópia. Without a verdict the rank decides.
	committed := api.OthersReviewed["pt"]
	t.Cleanup(func() { api.OthersReviewed["pt"] = committed })
	api.OthersReviewed["pt"] = map[lemmaforms.ReviewedPair]bool{}
	if got, _ := others("aliás"); !slices.Equal(got, []string{"alias"}) {
		t.Errorf("others(aliás) unreviewed = %v, want [alias] (aliar is among the 5,000)", got)
	}
	if got, _ := others("cópia"); len(got) != 0 {
		t.Errorf("others(cópia) unreviewed = %v, want none (copiar is not among the 5,000)", got)
	}
	api.OthersReviewed["pt"] = map[lemmaforms.ReviewedPair]bool{
		{Answer: "aliás", Form: "alias", Lemma: "aliar"}:  false,
		{Answer: "cópia", Form: "copia", Lemma: "copiar"}: true,
	}
	if got, _ := others("aliás"); len(got) != 0 {
		t.Errorf("others(aliás) = %v, want none (reviewed: a slip)", got)
	}
	if got, _ := others("cópia"); !slices.Equal(got, []string{"copia"}) {
		t.Errorf("others(cópia) = %v, want [copia] (reviewed: blocks)", got)
	}
	if got, _ := others("Rui"); len(got) != 0 {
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
