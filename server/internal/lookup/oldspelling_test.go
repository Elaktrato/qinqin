package lookup_test

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/lookup"
	"qinqin/internal/pack"
)

// A Portuguese word of a book written before the spelling reforms (#752) that
// no entry matches as written is read through the spelling it stands for:
// ph, th, y and doubled consonants (pharmacia, theatro, estylo, elle), a
// silent c (acção), accents the older spelling wrote otherwise or left out
// (pharmacia is farmácia, pharmacias the form farmácias; êle is ele with the reason "other accents"). A word
// written as today is never rewritten (pacto stays pacto, not pato), and a
// word matching nothing stays unmatched.
func TestPortugueseOlderSpellings(t *testing.T) {
	ptRules(t)
	sqlDB := dbtest.Open(t)
	type entry struct {
		Written string   `json:"written"`
		Kind    string   `json:"kind"`
		Glosses []string `json:"glosses"`
	}
	var entries []entry
	for w, g := range map[string]string{"farmácia": "pharmacy", "teatro": "theatre", "estilo": "style", "ele": "he",
		"ação": "action", "pacto": "pact", "pato": "duck", "ano": "year"} {
		entries = append(entries, entry{Written: w, Kind: "word", Glosses: []string{g}})
	}
	body, err := json.Marshal(map[string]any{"entries": entries})
	if err != nil {
		t.Fatal(err)
	}
	importPack(t, sqlDB, pack.Manifest{ID: "xp-words", Name: "words", Version: "1", Type: "dictionary", Language: "pt",
		License: "CC0-1.0", Attribution: "test", Format: "json"}, "dictionary.json", string(body))
	installForms(t, sqlDB, "xp-forms", "pt", "farmácias\tfarmácia\tnoun\tNOUN,plur\n")
	s := service(sqlDB)
	for text, want := range map[string][]string{
		"A pharmacia fechou.": {"farmácia (pharmacy) [older spelling]"},
		"No theatro.":         {"teatro (theatre) [older spelling]"},
		"Um estylo novo.":     {"estilo (style) [older spelling]"},
		"E elle disse.":       {"ele (he) [older spelling]"},
		"E êle disse.":        {"ele (he) [other accents]"},
		"O anno.":             {"ano (year) [older spelling]"},
		"A acção.":            {"ação (action) [older spelling]"},
		"As pharmacias.":      {"farmácia (pharmacy) [older spelling; plural]"},
		"Um pacto.":           {"pacto (pact) []"},
		"Uma xyzzy.":          nil,
	} {
		word := strings.Fields(text)[1]
		offset := len([]rune(text[:strings.Index(text, word)]))
		got := describe(run(t, s, "pt", text, offset))
		if !slices.Equal(got, want) {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
	// A word capitalised at a sentence's start is read: Elle disse.
	if got := describe(run(t, s, "pt", "verso,\nElle disse.", 7)); !slices.Equal(got, []string{"ele (he) [older spelling]"}) {
		t.Errorf("Elle at a line's start: %q", got)
	}
	if got := describe(run(t, s, "pt", "Fim. Elle disse.", 5)); !slices.Equal(got, []string{"ele (he) [older spelling]"}) {
		t.Errorf("Elle at a sentence start: %q", got)
	}
	// A word capitalised inside a sentence is a name; at a sentence's start it is read.
	if got := describe(run(t, s, "pt", "Disse que Elle veio.", 10)); got != nil {
		t.Errorf("Elle inside a sentence: %q", got)
	}
	if got := describe(run(t, s, "pt", "verso,\nElle disse.", 7)); !slices.Equal(got, []string{"ele (he) [older spelling]"}) {
		t.Errorf("Elle at a line's start: %q", got)
	}
	if got := describe(run(t, s, "pt", "Fim. Elle disse.", 5)); !slices.Equal(got, []string{"ele (he) [older spelling]"}) {
		t.Errorf("Elle at a sentence start: %q", got)
	}
	// A request's cache reads each word once, and at most MaxOlderWords words.
	l := lookup.LangOf("pt")
	l.Cache = lookup.NewCache()
	for i := 0; i < 2; i++ {
		parts, err := s.Parts(context.Background(), l, []rune("A pharmacia."), 2, 11, nil)
		if err != nil || len(parts) != 1 || parts[0].Start != 2 || parts[0].End != 11 {
			t.Fatalf("cached pharmacia %d: %+v %v", i, parts, err)
		}
	}
	lookup.SetOlderLeft(l.Cache, 0)
	if parts, err := s.Parts(context.Background(), l, []rune("O theatro."), 2, 9, nil); err != nil || parts != nil {
		t.Fatalf("past the cap: %+v %v", parts, err)
	}
	// The results span the word as written.
	rs := run(t, s, "pt", "A pharmacia.", 2)
	if len(rs) == 0 || rs[0].Start != 2 || rs[0].End != 11 || rs[0].Matched != "pharmacia" {
		t.Fatalf("%+v", rs)
	}
}
