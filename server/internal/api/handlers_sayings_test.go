package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/lexicon"
	"qinqin/internal/packs"
)

// sayingsAnswerFixture is docs/contracts/sayings/answer.json.
type sayingsAnswerFixture struct {
	Packs []struct {
		ID       string   `json:"id"`
		Name     string   `json:"name"`
		Language string   `json:"language"`
		Lines    []string `json:"lines"`
	} `json:"packs"`
	Entries []struct {
		Written string `json:"written"`
		Kind    string `json:"kind"`
		Gloss   string `json:"gloss"`
	} `json:"entries"`
	Cases []struct {
		Name   string          `json:"name"`
		Path   string          `json:"path"`
		Answer json.RawMessage `json:"answer"`
	} `json:"cases"`
	Errors []struct {
		Name   string `json:"name"`
		Path   string `json:"path"`
		Status int    `json:"status"`
	} `json:"errors"`
}

// withEntryIDs replaces every "entryId" written as an entry's text by the
// stored entry's id.
func withEntryIDs(t *testing.T, v any, ids map[string]int64) any {
	t.Helper()
	switch x := v.(type) {
	case map[string]any:
		for k, val := range x {
			if s, ok := val.(string); ok && k == "entryId" {
				id, found := ids[s]
				if !found {
					t.Fatalf("fixture entryId %q names no entry", s)
				}
				x[k] = float64(id)
				continue
			}
			x[k] = withEntryIDs(t, val, ids)
		}
	case []any:
		for i := range x {
			x[i] = withEntryIDs(t, x[i], ids)
		}
	}
	return v
}

func TestSayingsFollowTheContract(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/sayings/answer.json")
	if err != nil {
		t.Fatal(err)
	}
	var f sayingsAnswerFixture
	if err := json.Unmarshal(raw, &f); err != nil || len(f.Cases) == 0 {
		t.Fatalf("fixture: %v", err)
	}
	ctx := context.Background()
	ts, sqlDB := newServer(t)
	for _, p := range f.Packs {
		pk := writeTestPack(t, map[string]string{"id": p.ID, "name": p.Name, "version": "1", "type": "sayings",
			"language": p.Language, "license": "CC BY-SA 4.0", "attribution": "Test fixture", "format": "sayings-jsonl"},
			map[string]string{"sayings.jsonl": strings.Join(p.Lines, "\n") + "\n"})
		if _, err := packs.Import(ctx, sqlDB, pk); err != nil {
			t.Fatal(err)
		}
	}
	var dict int64
	if err := sqlDB.QueryRow(`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at)
		VALUES ('d', 'd', '1', 'x', 'x', '2026-01-01T00:00:00Z') RETURNING id`).Scan(&dict); err != nil {
		t.Fatal(err)
	}
	ids := map[string]int64{}
	for _, en := range f.Entries {
		e := lexicon.Entry{Language: "zh", Kind: en.Kind, Key: "zh:" + en.Kind + ":" + en.Written, Forms: []lexicon.Form{{Text: en.Written}},
			Senses: []lexicon.Sense{{Glosses: []string{en.Gloss}}}}
		id, err := lexicon.Store{DB: sqlDB}.Put(ctx, &e, dict)
		if err != nil {
			t.Fatal(err)
		}
		ids[en.Written] = id
	}
	alice := registerUser(t, ts.URL, "alice", "")
	for _, c := range f.Cases {
		t.Run(c.Name, func(t *testing.T) {
			path := c.Path
			if i := strings.Index(path, "{"); i >= 0 {
				j := strings.Index(path, "}")
				path = path[:i] + strconv.FormatInt(ids[path[i+1:j]], 10) + path[j+1:]
			}
			code, body := getStarter(t, ts.URL, path, alice)
			if code != http.StatusOK {
				t.Fatalf("%d %s", code, body)
			}
			var got, want any
			if err := json.Unmarshal(body, &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(c.Answer, &want); err != nil {
				t.Fatal(err)
			}
			want = withEntryIDs(t, want, ids)
			if !reflect.DeepEqual(got, want) {
				g, _ := json.MarshalIndent(got, "", " ")
				w, _ := json.MarshalIndent(want, "", " ")
				t.Fatalf("answer\n got %s\nwant %s", g, w)
			}
		})
	}
	for _, c := range f.Errors {
		if code, body := getStarter(t, ts.URL, c.Path, alice); code != c.Status {
			t.Errorf("%s: %d %s, want %d", c.Name, code, body, c.Status)
		}
	}
	if code, _ := getStarter(t, ts.URL, "/api/sayings?language=zh", ""); code != http.StatusUnauthorized {
		t.Errorf("signed out: %d, want 401", code)
	}
	// The credits, public.
	code, body := getStarter(t, ts.URL, "/api/saying-packs", "")
	var list []struct{ PackID, Language, License string }
	if err := json.Unmarshal(body, &list); code != http.StatusOK || err != nil || len(list) != 1 || list[0].PackID != "zh-sayings" ||
		list[0].Language != "zh" || list[0].License != "CC BY-SA 4.0" {
		t.Fatalf("saying packs: %d %s", code, body)
	}
}
