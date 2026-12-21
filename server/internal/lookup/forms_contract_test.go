package lookup_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/lemmaforms"
	"qinqin/internal/pack"
)

// formsLookups is the index part of docs/contracts/lemma/forms.json.
type formsLookups struct {
	Language string `json:"language"`
	Index    string `json:"index"`
	Lexicon  []struct {
		Written string   `json:"written"`
		Key     string   `json:"key"`
		POS     []string `json:"pos"`
		Gloss   string   `json:"gloss"`
	} `json:"lexicon"`
	Lookups []struct {
		Name    string `json:"name"`
		Text    string `json:"text"`
		Offset  int    `json:"offset"`
		Results []struct {
			Term     string   `json:"term"`
			Gloss    string   `json:"gloss"`
			Reasons  []string `json:"reasons"`
			Stressed []struct {
				Text   string `json:"text"`
				Reason string `json:"reason"`
			} `json:"stressed"`
		} `json:"results"`
	} `json:"lookups"`
}

// TestContractFormsLookups runs the lookups of forms.json: a word of a
// language with a live form index leads to every lemma the index lists for
// it, kept by part of speech, named by its forms, ranked as the README says.
func TestContractFormsLookups(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/lemma/forms.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx formsLookups
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	sqlDB := dbtest.Open(t)
	type entry struct {
		Written string   `json:"written"`
		Key     string   `json:"key,omitempty"`
		Kind    string   `json:"kind"`
		POS     []string `json:"pos,omitempty"`
		Glosses []string `json:"glosses"`
	}
	var entries []entry
	for _, w := range fx.Lexicon {
		entries = append(entries, entry{Written: w.Written, Key: w.Key, Kind: "word", POS: w.POS, Glosses: []string{w.Gloss}})
	}
	body, err := json.Marshal(map[string]any{"entries": entries})
	if err != nil {
		t.Fatal(err)
	}
	importPack(t, sqlDB, pack.Manifest{ID: "xf-words", Name: "words", Version: "1", Type: "dictionary", Language: fx.Language,
		License: "CC0-1.0", Attribution: "test", Format: "json"}, "dictionary.json", string(body))
	installForms(t, sqlDB, "xf-forms", fx.Language, fx.Index)

	s := service(sqlDB)
	for _, c := range fx.Lookups {
		rs := run(t, s, fx.Language, c.Text, c.Offset)
		var got, want []string
		for _, r := range rs {
			gloss := ""
			if len(r.Senses) > 0 && len(r.Senses[0].Glosses) > 0 {
				gloss = r.Senses[0].Glosses[0]
			}
			var stressed []string
			for _, f := range r.Stressed {
				stressed = append(stressed, f.Text+": "+f.Reason)
			}
			got = append(got, r.Term+" ("+gloss+") ["+strings.Join(r.Reasons, "; ")+"] {"+strings.Join(stressed, "; ")+"}")
		}
		for _, w := range c.Results {
			var stressed []string
			for _, f := range w.Stressed {
				stressed = append(stressed, f.Text+": "+f.Reason)
			}
			want = append(want, w.Term+" ("+w.Gloss+") ["+strings.Join(w.Reasons, "; ")+"] {"+strings.Join(stressed, "; ")+"}")
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: Lookup(%q, %d) =\n  %s\nwant\n  %s", c.Name, c.Text, c.Offset, strings.Join(got, "\n  "), strings.Join(want, "\n  "))
		}
	}
}

// installForms imports a lemma-forms pack of language whose forms.tsv is
// body.
func installForms(t testing.TB, sqlDB *sql.DB, id, language, body string) {
	t.Helper()
	dir := t.TempDir()
	m, err := json.Marshal(pack.Manifest{ID: id, Name: "forms", Version: "1", Type: lemmaforms.Type, Language: language,
		License: "CC0-1.0", Attribution: "test", Format: lemmaforms.Format})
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
	if _, err := lemmaforms.Import(context.Background(), sqlDB, p); err != nil {
		t.Fatal(err)
	}
}
