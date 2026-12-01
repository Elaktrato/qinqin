package search_test

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/search"
)

type passagesFixture struct {
	Rule   string `json:"rule"`
	Limits struct {
		QueryMax        int `json:"queryMax"`
		Context         int `json:"context"`
		MaxTerms        int `json:"maxTerms"`
		MaxExpanded     int `json:"maxExpanded"`
		PageDefault     int `json:"pageDefault"`
		PageMax         int `json:"pageMax"`
		ReaderOffsetMax int `json:"readerOffsetMax"`
	} `json:"limits"`
	Query struct {
		Cases []struct {
			Raw       string  `json:"raw"`
			RawRepeat []any   `json:"rawRepeat"`
			Want      *string `json:"want"`
		} `json:"cases"`
	} `json:"query"`
	Terms struct {
		Cases []struct {
			Name string   `json:"name"`
			In   []string `json:"in"`
			Want []string `json:"want"`
		} `json:"cases"`
	} `json:"terms"`
	Passages struct {
		Cases []struct {
			Name  string   `json:"name"`
			Title string   `json:"title"`
			Body  string   `json:"body"`
			Terms []string `json:"terms"`
			Want  *struct {
				Snippet    string   `json:"snippet"`
				Highlights [][2]int `json:"highlights"`
				Hits       int      `json:"hits"`
				RawPlace   *struct {
					Line  int `json:"line"`
					Start int `json:"start"`
					End   int `json:"end"`
				} `json:"place"`
			} `json:"want"`
		} `json:"cases"`
	} `json:"passages"`
}

func loadPassages(t *testing.T) passagesFixture {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/contracts/search/passages.json")
	if err != nil {
		t.Fatal(err)
	}
	var f passagesFixture
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	if f.Rule != "search/passages" {
		t.Fatalf("rule = %q", f.Rule)
	}
	return f
}

func TestContractLimits(t *testing.T) {
	l := loadPassages(t).Limits
	got := []int{search.QueryMax, search.Context, search.MaxTerms, search.MaxExpanded, search.PageDefault, search.PageMax, search.ReaderOffsetMax}
	want := []int{l.QueryMax, l.Context, l.MaxTerms, l.MaxExpanded, l.PageDefault, l.PageMax, l.ReaderOffsetMax}
	if !slices.Equal(got, want) {
		t.Errorf("limits = %v, contract %v", got, want)
	}
}

func TestContractQueryRule(t *testing.T) {
	for _, c := range loadPassages(t).Query.Cases {
		raw := c.Raw
		if c.RawRepeat != nil {
			raw = strings.Repeat(c.RawRepeat[0].(string), int(c.RawRepeat[1].(float64)))
		}
		got, ok := search.NormalizeQuery(raw)
		switch {
		case c.Want == nil && ok:
			t.Errorf("%q accepted as %q, want refused", raw, got)
		case c.Want != nil && (!ok || got != *c.Want):
			t.Errorf("%q = %q, %v; want %q", raw, got, ok, *c.Want)
		}
	}
}

func TestContractTermRule(t *testing.T) {
	for _, c := range loadPassages(t).Terms.Cases {
		if got := search.Terms(c.In); !slices.Equal(got, c.Want) {
			t.Errorf("%s: %v, want %v", c.Name, got, c.Want)
		}
	}
}

func TestContractPassages(t *testing.T) {
	for _, c := range loadPassages(t).Passages.Cases {
		got, ok := search.PassageOf(c.Title, c.Body, c.Terms)
		if c.Want == nil {
			if ok {
				t.Errorf("%s: a passage %+v, want none", c.Name, got)
			}
			continue
		}
		if !ok {
			t.Errorf("%s: no passage", c.Name)
			continue
		}
		var place *search.Place
		if p := c.Want.RawPlace; p != nil {
			place = &search.Place{Line: p.Line, Start: p.Start, End: p.End}
		}
		want := search.Passage{Snippet: c.Want.Snippet, Highlights: c.Want.Highlights, Hits: c.Want.Hits, Place: place}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s:\n got %+v (place %+v)\nwant %+v (place %+v)", c.Name, got, got.Place, want, want.Place)
		}
	}
}

func TestNotesContract(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/notes/note-rows.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Cases []struct {
			Name  string `json:"name"`
			Op    string `json:"op"`
			Input struct {
				Key       string          `json:"key"`
				Data      json.RawMessage `json:"data"`
				DeletedAt *string         `json:"deletedAt"`
			} `json:"input"`
			Expect *struct {
				EntryID int64  `json:"entryId"`
				Text    string `json:"text"`
			} `json:"expect"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, c := range f.Cases {
		if c.Op != "note" {
			continue
		}
		n++
		id, text, ok := search.NoteText(c.Input.Key, string(c.Input.Data), c.Input.DeletedAt != nil)
		switch {
		case c.Expect == nil && ok:
			t.Errorf("%s: a note (%d, %q), want absent", c.Name, id, text)
		case c.Expect != nil && (!ok || id != c.Expect.EntryID || text != c.Expect.Text):
			t.Errorf("%s: (%d, %q, %v), want (%d, %q)", c.Name, id, text, ok, c.Expect.EntryID, c.Expect.Text)
		}
	}
	if n < 20 {
		t.Fatalf("only %d note cases read", n)
	}
}
