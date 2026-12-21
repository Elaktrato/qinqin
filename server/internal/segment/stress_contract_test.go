package segment_test

import (
	"context"
	"encoding/json"
	"os"
	"slices"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/lemmaforms"
	"qinqin/internal/pack"
	"qinqin/internal/segment"
)

// TestContractStress runs docs/contracts/segment/stress.json (#719): with a
// live form index a Russian match's reading is its own stressed spelling
// when every entry that gives one agrees, none when they differ or none
// does. Segment and MatchAt give the same readings.
func TestContractStress(t *testing.T) {
	t.Cleanup(func() { lemmaforms.SetLive() })
	raw, err := os.ReadFile("../../../docs/contracts/segment/stress.json")
	if err != nil {
		t.Fatal(err)
	}
	type token struct {
		Surface string  `json:"surface"`
		Start   int     `json:"start"`
		End     int     `json:"end"`
		Reading *string `json:"reading"`
	}
	var fx struct {
		Lexicon []struct {
			Written string   `json:"written"`
			Key     string   `json:"key"`
			POS     []string `json:"pos"`
			Stress  string   `json:"stress"`
			Gloss   string   `json:"gloss"`
		} `json:"lexicon"`
		Index string `json:"index"`
		Cases []struct {
			Name   string  `json:"name"`
			Text   string  `json:"text"`
			Tokens []token `json:"tokens"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	type reading struct {
		Type  string `json:"type"`
		Value string `json:"value"`
	}
	type entry struct {
		Written  string    `json:"written"`
		Key      string    `json:"key,omitempty"`
		Kind     string    `json:"kind"`
		POS      []string  `json:"pos,omitempty"`
		Readings []reading `json:"readings"`
		Glosses  []string  `json:"glosses"`
	}
	var entries []entry
	for _, w := range fx.Lexicon {
		entries = append(entries, entry{Written: w.Written, Key: w.Key, Kind: "word", POS: w.POS,
			Readings: []reading{{Type: "stress", Value: w.Stress}}, Glosses: []string{w.Gloss}})
	}
	body, err := json.Marshal(map[string]any{"entries": entries})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB := dbtest.Open(t)
	importPack(t, sqlDB, pack.Manifest{ID: "xs-words", Name: "words", Version: "1", Type: "dictionary", Language: "ru",
		License: "CC0-1.0", Attribution: "test", Format: "json"}, "dictionary.json", string(body))
	importPack(t, sqlDB, pack.Manifest{ID: "xs-forms", Name: "forms", Version: "1", Type: lemmaforms.Type, Language: "ru",
		License: "CC0-1.0", Attribution: "test", Format: lemmaforms.Format}, lemmaforms.File, fx.Index)
	svc := service(sqlDB)
	svc.WithReadings = true
	if len(fx.Cases) == 0 {
		t.Fatal("no cases")
	}
	readingOf := func(m segment.Match) *string {
		if m.Reading == nil {
			return nil
		}
		if m.Reading.Type != "stress" {
			t.Errorf("%s: reading type %q, want stress", m.Surface, m.Reading.Type)
		}
		return &m.Reading.Value
	}
	for _, c := range fx.Cases {
		got, err := svc.Segment(context.Background(), "ru", c.Text)
		if err != nil {
			t.Fatal(err)
		}
		var toks []token
		for _, m := range got {
			toks = append(toks, token{m.Surface, m.Start, m.End, readingOf(m)})
		}
		eq := func(a, b token) bool {
			return a.Surface == b.Surface && a.Start == b.Start && a.End == b.End &&
				(a.Reading == nil) == (b.Reading == nil) && (a.Reading == nil || *a.Reading == *b.Reading)
		}
		if !slices.EqualFunc(toks, c.Tokens, eq) {
			t.Errorf("%s: Segment(%q) =\n  %s\nwant\n  %s", c.Name, c.Text, show(toks), show(c.Tokens))
			continue
		}
		for _, m := range got {
			at, err := svc.MatchAt(context.Background(), "ru", c.Text, m.Start)
			if err != nil || at == nil || !eq(token{at.Surface, at.Start, at.End, readingOf(*at)}, token{m.Surface, m.Start, m.End, readingOf(m)}) {
				t.Errorf("%s: MatchAt(%d) = %+v, %v; Segment gave %+v", c.Name, m.Start, at, err, m)
			}
		}
	}
}

func show[T any](toks []T) string {
	b, _ := json.Marshal(toks)
	return string(b)
}
