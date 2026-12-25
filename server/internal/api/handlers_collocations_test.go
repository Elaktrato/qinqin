package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/lexicon"
	"qinqin/internal/packs"
)

// collocationsAnswerFixture is docs/contracts/collocations/answer.json.
type collocationsAnswerFixture struct {
	Rows    [][5]string `json:"rows"`
	Entries []string    `json:"entries"`
	Cases   []struct {
		Name         string      `json:"name"`
		Entry        string      `json:"entry"`
		Collocations [][2]string `json:"collocations"`
		Total        int         `json:"total"`
		Source       *string     `json:"source"`
	} `json:"cases"`
	Drill struct {
		IDs   []string             `json:"ids"`
		Words [][2]json.RawMessage `json:"words"`
	} `json:"drill"`
}

// Every case of the contract, served by the routes for entries stored through the lexicon store.
func TestCollocationsFollowTheContract(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/collocations/answer.json")
	if err != nil {
		t.Fatal(err)
	}
	var f collocationsAnswerFixture
	if err := json.Unmarshal(raw, &f); err != nil || len(f.Cases) == 0 {
		t.Fatalf("fixture: %v", err)
	}
	ctx := context.Background()
	ts, sqlDB := newServer(t)
	var lines []string
	for _, r := range f.Rows {
		lines = append(lines, strings.Join(r[:], "\t"))
	}
	p := writeTestPack(t, map[string]string{"id": "de-collocations", "name": "German words that go together", "version": "1",
		"type": "collocations", "language": "de", "license": "CC BY-SA 4.0", "attribution": "Test fixture", "format": "collocations-tsv"},
		map[string]string{"collocations.tsv": strings.Join(lines, "\n") + "\n"})
	if _, err := packs.Import(ctx, sqlDB, p); err != nil {
		t.Fatal(err)
	}
	var dict int64
	if err := sqlDB.QueryRow(`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at)
		VALUES ('d', 'd', '1', 'x', 'x', '2026-01-01T00:00:00Z') RETURNING id`).Scan(&dict); err != nil {
		t.Fatal(err)
	}
	ids := map[string]int64{}
	for _, w := range f.Entries {
		e := lexicon.Entry{Language: "de", Kind: "word", Key: "de:" + w, Forms: []lexicon.Form{{Text: w}},
			Senses: []lexicon.Sense{{Glosses: []string{"x"}}}}
		id, err := lexicon.Store{DB: sqlDB}.Put(ctx, &e, dict)
		if err != nil {
			t.Fatal(err)
		}
		ids[w] = id
	}
	alice := registerUser(t, ts.URL, "alice", "")
	for _, c := range f.Cases {
		t.Run(c.Name, func(t *testing.T) {
			code, body := getStarter(t, ts.URL, "/api/entries/"+strconv.FormatInt(ids[c.Entry], 10)+"/collocations", alice)
			if code != http.StatusOK {
				t.Fatalf("%d %s", code, body)
			}
			var got struct {
				Collocations []struct{ Phrase, Partner, Reading, Meaning string } `json:"collocations"`
				Total        int                                                  `json:"total"`
				Source       *struct {
					PackID  string `json:"packId"`
					License string `json:"license"`
				} `json:"source"`
			}
			if err := json.Unmarshal(body, &got); err != nil || got.Collocations == nil {
				t.Fatalf("answer %s: %v", body, err)
			}
			have := [][2]string{}
			for _, c := range got.Collocations {
				have = append(have, [2]string{c.Phrase, c.Partner})
			}
			want := append([][2]string{}, c.Collocations...)
			if !reflect.DeepEqual(have, want) || got.Total != c.Total {
				t.Fatalf("collocations %v (total %d), want %v (total %d)", have, got.Total, want, c.Total)
			}
			switch {
			case c.Source == nil && got.Source != nil, c.Source != nil && (got.Source == nil || got.Source.PackID != *c.Source || got.Source.License != "CC BY-SA 4.0"):
				t.Fatalf("source %s", body)
			}
		})
	}
	t.Run("drill", func(t *testing.T) {
		var asked []int64
		for _, w := range f.Drill.IDs {
			asked = append(asked, ids[w])
		}
		resp := doJSON(t, http.MethodPost, ts.URL, "/api/drills/collocations/words", alice, map[string]any{"ids": asked})
		defer resp.Body.Close()
		var got struct {
			Words []struct {
				ID           int64  `json:"id"`
				Word         string `json:"word"`
				Language     string `json:"language"`
				Collocations []struct {
					Phrase, Partner string
					Choices         []string `json:"choices"`
				} `json:"collocations"`
			} `json:"words"`
		}
		if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&got) != nil {
			t.Fatalf("drill: %d", resp.StatusCode)
		}
		type word struct {
			Word    string
			Phrases []string
		}
		var have, want []word
		for _, w := range got.Words {
			h := word{Word: w.Word}
			if w.ID != ids[w.Word] || w.Language != "de" {
				t.Fatalf("word %+v", w)
			}
			for _, c := range w.Collocations {
				if len(c.Choices) != 4 || !slices.Contains(c.Choices, c.Partner) {
					t.Fatalf("%q: choices %v", c.Phrase, c.Choices)
				}
				h.Phrases = append(h.Phrases, c.Phrase)
			}
			have = append(have, h)
		}
		for _, w := range f.Drill.Words {
			var ww word
			if json.Unmarshal(w[0], &ww.Word) != nil || json.Unmarshal(w[1], &ww.Phrases) != nil {
				t.Fatal("fixture drill words")
			}
			want = append(want, ww)
		}
		if !reflect.DeepEqual(have, want) {
			t.Fatalf("drill words\n got %+v\nwant %+v", have, want)
		}
	})
	// The credits.
	code, body := getStarter(t, ts.URL, "/api/collocation-packs", "")
	var list []struct{ PackID, Language, License string }
	if err := json.Unmarshal(body, &list); code != http.StatusOK || err != nil || len(list) != 1 || list[0].PackID != "de-collocations" ||
		list[0].Language != "de" || list[0].License != "CC BY-SA 4.0" {
		t.Fatalf("collocation packs: %d %s", code, body)
	}
}
