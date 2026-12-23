package api_test

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/internal/lemma"
	"qinqin/internal/pack"
)

// An older spelling is looked up in the viewer's dictionaries only: another
// user's personal dictionary neither adds spellings nor crowds out the shared
// ones (#318, #752).
func TestOlderSpellingLookupReadsOnlyVisibleDictionaries(t *testing.T) {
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
	e := newScopeEnv(t)
	lookupImport(t, e.db, pack.Manifest{ID: "pt-test", Name: "Portuguese", Version: "1", Type: "dictionary", Language: "pt",
		License: "CC0-1.0", Attribution: "test", Format: "json"}, "dictionary.json",
		`{"entries": [{"written": "farmácia", "kind": "word", "pos": ["noun"], "glosses": ["pharmacy"]}]}`)
	look := func() string {
		_, b := e.get(t, "/api/lookup?"+url.Values{"lang": {"pt"}, "text": {"A pharmacia."}, "offset": {"2"}}.Encode(), e.ann)
		return b
	}
	if b := look(); !strings.Contains(b, "pharmacy") {
		t.Fatalf("before: ann's lookup of pharmacia = %s", b)
	}
	// cat (no group with ann) uploads a personal pt dictionary of four spellings
	// that fold like farmacia and sort before farmácia.
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	zip := yomitanZip(t, func(dir string) {
		for _, f := range []string{"term_bank_2.json", "kanji_bank_1.json", "kanji_meta_bank_1.json", "term_meta_bank_1.json"} {
			_ = os.Remove(filepath.Join(dir, f)) // some test zips lack one
		}
		idx, err := os.ReadFile(filepath.Join(dir, "index.json"))
		must(err)
		must(os.WriteFile(filepath.Join(dir, "index.json"), bytes.ReplaceAll(idx, []byte(`"sourceLanguage": "ja"`), []byte(`"sourceLanguage": "pt"`)), 0o644))
		must(os.WriteFile(filepath.Join(dir, "term_bank_1.json"), []byte(`[
 ["FARMACIA", "", "", "", 0, ["x1"], 1, ""],
 ["Farmacia", "", "", "", 0, ["x2"], 2, ""],
 ["fARMACIA", "", "", "", 0, ["x3"], 3, ""],
 ["farmacia", "", "", "", 0, ["x4"], 4, ""]]`), 0o644))
	})
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	must(mw.WriteField("language", "pt"))
	part, err := mw.CreateFormFile("pack", "dict.zip")
	must(err)
	_, err = part.Write(zip)
	must(err)
	must(mw.Close())
	req, _ := http.NewRequest(http.MethodPost, e.ts.URL+"/api/account/dictionaries", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+e.cat)
	resp, err2 := http.DefaultClient.Do(req)
	if err2 != nil {
		t.Fatal(err2)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 201 {
		t.Fatalf("cat's personal import = %d %s", resp.StatusCode, b)
	}
	if b := look(); !strings.Contains(b, "pharmacy") {
		t.Errorf("after cat's personal dictionary, ann's lookup of pharmacia lost farmácia: %s", b)
	}
}
