package lookup_test

import (
	"context"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/lang"
	"qinqin/internal/lemma"
	"qinqin/internal/lookup"
	"qinqin/internal/pack"
)

// ptRules installs the committed clitic rule table (plugins/data/pt-lemma,
// #741) as the Portuguese table for the test.
func ptRules(t testing.TB) *lemma.Table {
	t.Helper()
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
	return tb
}

// TestContractPortugueseLookups runs the lookups of pt-forms.json: with the
// form index live and the clitic rules in effect, an inflected word leads to
// every lemma, a verb with its pronouns joined by hyphens to the verb and
// then the pronoun's entry, a contraction to itself and then its parts.
func TestContractPortugueseLookups(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/lemma/pt-forms.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx formsLookups
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	ptRules(t)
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
	importPack(t, sqlDB, pack.Manifest{ID: "xp-words", Name: "words", Version: "1", Type: "dictionary", Language: fx.Language,
		License: "CC0-1.0", Attribution: "test", Format: "json"}, "dictionary.json", string(body))
	installForms(t, sqlDB, "xp-forms", fx.Language, fx.Index)

	s := service(sqlDB)
	for _, c := range fx.Lookups {
		got := describe(run(t, s, fx.Language, c.Text, c.Offset))
		var want []string
		for _, w := range c.Results {
			want = append(want, w.Term+" ("+w.Gloss+") ["+strings.Join(w.Reasons, "; ")+"]")
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: Lookup(%q, %d) =\n  %s\nwant\n  %s", c.Name, c.Text, c.Offset, strings.Join(got, "\n  "), strings.Join(want, "\n  "))
		}
		// A segmentation reads the same: the prefetched lookups of the whole
		// text give each word the same results.
		l := lookup.LangOf(fx.Language)
		l.Cache = lookup.NewCache()
		l.Budget = lookup.NewBudget(lookup.MaxRequestWork)
		if err := s.Prefetch(context.Background(), l, c.Text); err != nil {
			t.Fatal(err)
		}
		rs, err := s.LookupIn(context.Background(), l, c.Text, startOf(c.Text, c.Offset), nil)
		if err != nil {
			t.Fatal(err)
		}
		if p := describe(wholeWord(rs, c.Text, c.Offset)); !slices.Equal(p, want) {
			t.Errorf("%s: prefetched Lookup =\n  %s\nwant\n  %s", c.Name, strings.Join(p, "\n  "), strings.Join(want, "\n  "))
		}
	}
}

func describe(rs []lookup.Result) []string {
	var out []string
	for _, r := range rs {
		gloss := ""
		if len(r.Senses) > 0 && len(r.Senses[0].Glosses) > 0 {
			gloss = r.Senses[0].Glosses[0]
		}
		out = append(out, r.Term+" ("+gloss+") ["+strings.Join(r.Reasons, "; ")+"]")
	}
	return out
}

// startOf is the code-point offset where the word holding offset starts.
func startOf(text string, offset int) int {
	start, _ := lookup.WordSpan("pt", []rune(text), offset)
	return start
}

// wholeWord keeps the results that matched the whole word holding offset.
func wholeWord(rs []lookup.Result, text string, offset int) []lookup.Result {
	start, end := lookup.WordSpan("pt", []rune(text), offset)
	var out []lookup.Result
	for _, r := range rs {
		if r.Start == start && r.End == end {
			out = append(out, r)
		}
	}
	return out
}

// A Portuguese word is probed whole only (its profile reads no compounds, so
// a prefix can never match): the work of a word is the Deinflect work of its
// spellings (as written, in lower case, capitalised) and ProbeCost for each
// probe beyond them, never anything for a prefix.
func TestPortugueseProbesTheWholeWordOnly(t *testing.T) {
	tb := ptRules(t)
	for _, c := range []struct {
		word      string
		spellings []string
	}{
		{"Chama-se", []string{"Chama-se", "chama-se"}},
		{"amá-los-íamos", []string{"amá-los-íamos", "Amá-los-íamos"}},
		{"casa", []string{"casa", "Casa"}},
	} {
		ps, work := lookup.WordProbes("pt", tb, c.word)
		want := 0
		for _, v := range c.spellings {
			_, n := tb.DeinflectBudget(v, lemma.MaxWork)
			want += n
		}
		for _, p := range ps {
			if !p.Part && (p.Reasons != nil || p.Folded) {
				want += lookup.ProbeCost
			}
			if p.Length != len([]rune(c.word)) {
				t.Errorf("%s: a probe of %d code points (%s)", c.word, p.Length, p.Term)
			}
		}
		if work != want {
			t.Errorf("%s: %d units of work, want %d (the whole word's spellings)", c.word, work, want)
		}
	}
	// German still probes its prefixes (compounds).
	if ps, _ := lookup.WordProbes("de", nil, "Hundehütte"); len(ps) < 2 {
		t.Errorf("de: %d probes, want the prefixes too", len(ps))
	}
}

// FuzzPortugueseWordProbes: no word makes the probes of a Portuguese word
// with the clitic rules panic or pass the window's bounds; a clitic pronoun
// is one of the profile's, a part probe of the whole word.
func FuzzPortugueseWordProbes(f *testing.F) {
	for _, s := range []string{"chama-se", "dar-lhe-ei", "dá-no-lo", "amá-los-íamos", "--se", "a-a-a-a", "Xyzzy-se", "guarda-chuva", ""} {
		f.Add(s)
	}
	raw, err := os.ReadFile("../../../plugins/data/pt-lemma/rules.json")
	if err != nil {
		f.Fatal(err)
	}
	tb, err := lemma.Parse(raw)
	if err != nil {
		f.Fatal(err)
	}
	f.Fuzz(func(t *testing.T, s string) {
		runes := []rune(s)
		start, end := lookup.WordSpan("pt", runes, 0)
		if start == end {
			return
		}
		window := string(runes[start:end])
		ps, work := lookup.WordProbes("pt", tb, window)
		if len(ps) > lookup.MaxProbes || work > lookup.MaxWindowWork {
			t.Fatalf("%q: %d probes, %d units", window, len(ps), work)
		}
		for _, p := range ps {
			if _, ok := lang.ProfileOf("pt").Clitics[p.Term]; p.Part && (p.Length != end-start || !ok) {
				t.Fatalf("%q: part %+v", window, p)
			}
		}
	})
}
