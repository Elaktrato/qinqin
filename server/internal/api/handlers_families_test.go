package api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
	"qinqin/internal/packs"
)

// familiesAnswerFixture is docs/contracts/families/answer.json.
type familiesAnswerFixture struct {
	Links   [][2]string `json:"links"`
	Ranks   [][2]any    `json:"ranks"`
	Entries []struct {
		Written string   `json:"written"`
		Glosses []string `json:"glosses"`
		Tags    []string `json:"tags"`
	} `json:"entries"`
	Cases []struct {
		Name     string `json:"name"`
		Entry    string `json:"entry"`
		Families []struct {
			Root      string      `json:"root"`
			RootEntry bool        `json:"rootEntry"`
			Words     [][3]string `json:"words"`
			Total     int         `json:"total"`
			Source    string      `json:"source"`
		} `json:"families"`
	} `json:"cases"`
}

// writeTestPack writes a pack directory (manifest fields plus files) and loads it.
func writeTestPack(t *testing.T, manifest map[string]string, files map[string]string) pack.Pack {
	t.Helper()
	dir := t.TempDir()
	m, _ := json.Marshal(manifest)
	files["manifest.json"] = string(m)
	for n, data := range files {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// Every case of the contract, served by the route for entries stored
// through the lexicon store.
func TestEntryFamiliesFollowsTheContract(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/families/answer.json")
	if err != nil {
		t.Fatal(err)
	}
	var f familiesAnswerFixture
	if err := json.Unmarshal(raw, &f); err != nil || len(f.Cases) == 0 {
		t.Fatalf("fixture: %v", err)
	}
	ctx := context.Background()
	ts, sqlDB := newServer(t)
	var links, ranks []string
	for _, l := range f.Links {
		links = append(links, l[0]+"\t"+l[1])
	}
	ranks = append(ranks, "term,reading,rank")
	for _, r := range f.Ranks {
		ranks = append(ranks, fmt.Sprintf("%s,,%v", r[0], r[1]))
	}
	for _, p := range []pack.Pack{
		writeTestPack(t, map[string]string{"id": "de-families", "name": "German word families", "version": "1", "type": "families",
			"language": "de", "license": "CC BY-SA 4.0", "attribution": "Test fixture", "format": "families-tsv"},
			map[string]string{"families.tsv": strings.Join(links, "\n") + "\n"}),
		writeTestPack(t, map[string]string{"id": "de-freq", "name": "German frequency", "version": "1", "type": "frequency",
			"language": "de", "license": "CC0-1.0", "attribution": "Test fixture", "format": "freq-csv"},
			map[string]string{"freq.csv": strings.Join(ranks, "\n") + "\n"}),
	} {
		if _, err := packs.Import(ctx, sqlDB, p); err != nil {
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
		e := lexicon.Entry{Language: "de", Kind: "word", Key: "de:" + en.Written, Forms: []lexicon.Form{{Text: en.Written}},
			Senses: []lexicon.Sense{{Glosses: en.Glosses, Tags: en.Tags}}}
		id, err := lexicon.Store{DB: sqlDB}.Put(ctx, &e, dict)
		if err != nil {
			t.Fatal(err)
		}
		ids[en.Written] = id
	}
	alice := registerUser(t, ts.URL, "alice", "")
	type word struct {
		Word  string `json:"word"`
		From  string `json:"from"`
		Entry *struct {
			ID      int64 `json:"id"`
			Written string
			Glosses []struct {
				Gloss string `json:"gloss"`
			} `json:"glosses"`
		} `json:"entry"`
	}
	for _, c := range f.Cases {
		t.Run(c.Name, func(t *testing.T) {
			code, body := getStarter(t, ts.URL, "/api/entries/"+strconv.FormatInt(ids[c.Entry], 10)+"/families", alice)
			if code != http.StatusOK {
				t.Fatalf("%d %s", code, body)
			}
			var got struct {
				Families []struct {
					Root   word   `json:"root"`
					Words  []word `json:"words"`
					Total  int    `json:"total"`
					Source struct {
						PackID  string `json:"packId"`
						License string `json:"license"`
					} `json:"source"`
				} `json:"families"`
			}
			if err := json.Unmarshal(body, &got); err != nil || got.Families == nil {
				t.Fatalf("answer %s: %v", body, err)
			}
			type fam struct {
				Root      string
				RootEntry bool
				Words     [][3]string
				Total     int
				Source    string
			}
			var have, want []fam
			for _, g := range got.Families {
				h := fam{Root: g.Root.Word, RootEntry: g.Root.Entry != nil, Words: [][3]string{}, Total: g.Total, Source: g.Source.PackID}
				for _, w := range g.Words {
					if w.Entry == nil || len(w.Entry.Glosses) == 0 {
						t.Fatalf("word %q without an entry or gloss: %s", w.Word, body)
					}
					h.Words = append(h.Words, [3]string{w.Word, w.From, w.Entry.Glosses[0].Gloss})
				}
				have = append(have, h)
			}
			for _, w := range c.Families {
				want = append(want, fam{Root: w.Root, RootEntry: w.RootEntry, Words: append([][3]string{}, w.Words...), Total: w.Total, Source: w.Source})
			}
			if !reflect.DeepEqual(have, want) {
				t.Fatalf("families\n got %+v\nwant %+v\n%s", have, want, body)
			}
		})
	}
	// The credits.
	code, body := getStarter(t, ts.URL, "/api/family-packs", "")
	var list []struct{ PackID, Language, License string }
	if err := json.Unmarshal(body, &list); code != http.StatusOK || err != nil || len(list) != 1 || list[0].PackID != "de-families" ||
		list[0].Language != "de" || list[0].License != "CC BY-SA 4.0" {
		t.Fatalf("family packs: %d %s", code, body)
	}
}
