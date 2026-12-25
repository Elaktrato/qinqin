package freq_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/freq"
	"qinqin/internal/lexicon"
)

// starterVariety is docs/contracts/frequency/starter-variety.json (#737).
type starterVariety struct {
	Language string `json:"language"`
	// PackLanguages names the language of a pack that is not Language.
	PackLanguages map[string]string `json:"packLanguages"`
	Lexicon       []struct {
		Key      string   `json:"key"`
		Language string   `json:"language"`
		Forms    []string `json:"forms"`
		Variety  string   `json:"variety"`
	} `json:"lexicon"`
	Packs map[string][]struct {
		Term string `json:"term"`
		Rank int    `json:"rank"`
	} `json:"packs"`
	Cases []struct {
		Name     string `json:"name"`
		Pack     string `json:"pack"`
		Size     int    `json:"size"`
		Expected []struct {
			Key  string `json:"key"`
			Rank int    `json:"rank"`
		} `json:"expected"`
	} `json:"cases"`
}

func TestTopSkipsWordsOfAVarietyNotTaught(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/frequency/starter-variety.json")
	if err != nil {
		t.Fatal(err)
	}
	var r starterVariety
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatal(err)
	}
	sqlDB := dbtest.Open(t)
	var dictID int64
	if err := sqlDB.QueryRow(`
		INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at)
		VALUES ('toy', 'toy', '1', 'CC0-1.0', 'test', '2026-01-01T00:00:00Z') RETURNING id`).Scan(&dictID); err != nil {
		t.Fatal(err)
	}
	lx := lexicon.Store{DB: sqlDB}
	ids := map[string]int64{}
	for _, e := range r.Lexicon {
		language := r.Language
		if e.Language != "" {
			language = e.Language
		}
		entry := &lexicon.Entry{Language: language, Kind: "word", Key: e.Key,
			Senses: []lexicon.Sense{{Tags: []string{}, Glosses: []string{e.Key}}}}
		if e.Variety != "" {
			entry.Attrs = map[string]string{"variety": e.Variety}
		}
		for _, f := range e.Forms {
			entry.Forms = append(entry.Forms, lexicon.Form{Text: f})
		}
		id, err := lx.Put(context.Background(), entry, dictID)
		if err != nil {
			t.Fatal(err)
		}
		ids[e.Key] = id
	}
	for name, rows := range r.Packs {
		language := r.Language
		if l, ok := r.PackLanguages[name]; ok {
			language = l
		}
		var b strings.Builder
		for _, row := range rows {
			fmt.Fprintf(&b, "%s,,%d\n", row.Term, row.Rank)
		}
		p := loadPack(t, writeFiles(t, map[string]string{
			"manifest.json": strings.Replace(manifest("toy-"+name, "freq-csv"), `"language":"ja"`, `"language":"`+language+`"`, 1),
			"freq.csv":      "term,reading,rank\n" + b.String(),
		}))
		mustImport(t, sqlDB, p)
	}
	packs := packsByName(t, sqlDB)
	st := freq.Store{DB: sqlDB}
	res := freq.StarterResolver{Lexicon: lx}
	var cache freq.TopCache
	for _, c := range r.Cases {
		want := []freq.TopEntry{}
		for _, e := range c.Expected {
			want = append(want, freq.TopEntry{EntryID: ids[e.Key], Rank: e.Rank})
		}
		got, err := st.Top(context.Background(), res, packs[c.Pack], c.Size)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(entriesOf(got), want) {
			t.Errorf("%s: Top = %v, want %v", c.Name, entriesOf(got), want)
		}
		cached, err := cache.Get(context.Background(), st, res, packs[c.Pack], "v1", c.Size)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(entriesOf(cached), want) {
			t.Errorf("%s: TopCache.Get = %v, want %v", c.Name, entriesOf(cached), want)
		}
	}
}
