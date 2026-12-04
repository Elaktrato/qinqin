package ankiimport

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

// The fixtures of docs/contracts/anki-import/.

func readFixture(t *testing.T, name string, v any) {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/contracts/anki-import/" + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

func TestContractFields(t *testing.T) {
	var fx struct {
		Limits struct {
			MaxWordRunes int `json:"maxWordRunes"`
		} `json:"limits"`
		Clean []struct {
			Name, Input, Expect string
			HTML                bool `json:"html"`
		} `json:"clean"`
		Furigana []struct {
			Name, Input, Written string
			Reading              *string
		} `json:"furigana"`
		Cloze []struct {
			Name, Input string
			Answer      *string
		} `json:"cloze"`
		Guess []struct {
			Name      string
			Fields    []string
			SortField int `json:"sortField"`
			Cloze     bool
			Written   int
			Reading   *int
		} `json:"guess"`
		WrittenNames []string `json:"writtenNames"`
		ReadingNames []string `json:"readingNames"`
	}
	readFixture(t, "fields.json", &fx)
	if fx.Limits.MaxWordRunes != MaxWordRunes {
		t.Errorf("maxWordRunes = %d, code %d", fx.Limits.MaxWordRunes, MaxWordRunes)
	}
	for _, c := range fx.Clean {
		if got := CleanField(c.Input, c.HTML); got != c.Expect {
			t.Errorf("clean %q: %q, want %q", c.Name, got, c.Expect)
		}
	}
	for _, c := range fx.Furigana {
		w, r, ok := SplitFurigana(c.Input)
		if w != c.Written || ok != (c.Reading != nil) || (ok && r != *c.Reading) {
			t.Errorf("furigana %q: %q %q %v", c.Name, w, r, ok)
		}
	}
	for _, c := range fx.Cloze {
		a, ok := ClozeAnswer(c.Input)
		if ok != (c.Answer != nil) || (ok && a != *c.Answer) {
			t.Errorf("cloze %q: %q %v", c.Name, a, ok)
		}
	}
	for _, c := range fx.Guess {
		m := GuessMapping(c.Fields, c.SortField, c.Cloze)
		want := -1
		if c.Reading != nil {
			want = *c.Reading
		}
		if m.Written != c.Written || m.Reading != want {
			t.Errorf("guess %q: %+v", c.Name, m)
		}
	}
	if !reflect.DeepEqual(fx.WrittenNames, writtenNames) || !reflect.DeepEqual(fx.ReadingNames, readingNames) {
		t.Errorf("name lists differ from the code")
	}
}

func TestContractCSV(t *testing.T) {
	var fx struct {
		Limits struct {
			MaxRows      int `json:"maxRows"`
			MaxColumns   int `json:"maxColumns"`
			MaxCellBytes int `json:"maxCellBytes"`
		} `json:"limits"`
		Cases []struct {
			Name, Input string
			InputBase64 string `json:"inputBase64"`
			Error       string
			Expect      struct {
				HTML   bool `json:"html"`
				Fields []string
				Notes  []struct {
					Fields     []string
					Deck, GUID string
					Tags       []string
				}
			}
		} `json:"cases"`
	}
	readFixture(t, "csv.json", &fx)
	if fx.Limits.MaxRows != MaxNotes || fx.Limits.MaxColumns != MaxColumns || fx.Limits.MaxCellBytes != MaxFieldsBytes {
		t.Errorf("limits differ: %+v", fx.Limits)
	}
	for _, c := range fx.Cases {
		in := c.Input
		if c.InputBase64 != "" {
			raw, err := base64.StdEncoding.DecodeString(c.InputBase64)
			if err != nil {
				t.Fatal(err)
			}
			in = string(raw)
		}
		col, err := ReadText(strings.NewReader(in))
		if c.Error != "" {
			var ie *Error
			if !errors.As(err, &ie) || ie.Code != c.Error {
				t.Errorf("%s: err %v, want %s", c.Name, err, c.Error)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", c.Name, err)
			continue
		}
		if len(col.NoteTypes) != 1 {
			t.Fatalf("%s: %d note types", c.Name, len(col.NoteTypes))
		}
		nt := col.NoteTypes[0]
		if col.HTML != c.Expect.HTML || !reflect.DeepEqual(nt.Fields, c.Expect.Fields) || len(col.Notes) != len(c.Expect.Notes) {
			t.Errorf("%s: html %v fields %q notes %d", c.Name, col.HTML, nt.Fields, len(col.Notes))
			continue
		}
		for i, n := range col.Notes {
			w := c.Expect.Notes[i]
			deck := ""
			if len(n.Cards) == 1 {
				deck = col.DeckName(n.Cards[0].DeckID)
			}
			if !reflect.DeepEqual(n.Fields, w.Fields) || deck != w.Deck || !reflect.DeepEqual(orEmpty(n.Tags), w.Tags) || n.GUID != w.GUID {
				t.Errorf("%s: note %d = %q deck %q tags %q guid %q", c.Name, i, n.Fields, deck, n.Tags, n.GUID)
			}
		}
	}
}

func orEmpty(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func TestContractReviews(t *testing.T) {
	var fx struct {
		Earliest      time.Time `json:"earliest"`
		MaxDurationMs int       `json:"maxDurationMs"`
		Cases         []struct {
			Name    string
			SchedV1 bool      `json:"schedV1"`
			CardNew bool      `json:"cardNew"`
			Now     time.Time `json:"now"`
			Rows    []Revlog
			Expect  struct {
				Reviews []struct {
					At         string `json:"at"`
					Grade      int    `json:"grade"`
					DurationMs int    `json:"durationMs"`
					RevlogID   int64  `json:"revlogId"`
				}
				Reset *string
			}
		} `json:"cases"`
	}
	readFixture(t, "reviews.json", &fx)
	if !fx.Earliest.Equal(earliest) || fx.MaxDurationMs != maxDurationMs {
		t.Errorf("constants differ")
	}
	for _, c := range fx.Cases {
		h := MapRevlog(c.Rows, c.SchedV1, c.CardNew, c.Now)
		if len(h.Reviews) != len(c.Expect.Reviews) {
			t.Errorf("%s: %d reviews, want %d: %+v", c.Name, len(h.Reviews), len(c.Expect.Reviews), h.Reviews)
			continue
		}
		for i, r := range h.Reviews {
			w := c.Expect.Reviews[i]
			if stampMs(r.At) != w.At || r.Grade != w.Grade || r.DurationMs != w.DurationMs || r.RevlogID != w.RevlogID {
				t.Errorf("%s: review %d = %+v, want %+v", c.Name, i, r, w)
			}
		}
		got := ""
		if h.Reset != nil {
			got = stampMs(*h.Reset)
		}
		want := ""
		if c.Expect.Reset != nil {
			want = *c.Expect.Reset
		}
		if got != want {
			t.Errorf("%s: reset %q, want %q", c.Name, got, want)
		}
	}
}

func TestContractEventIDs(t *testing.T) {
	var fx struct {
		Cases []struct {
			Name                string
			UserID              int64 `json:"userId"`
			WS                  int64 `json:"workspaceId"`
			GUID                string
			Ord                 int
			RevlogID            int64 `json:"revlogId"`
			ID                  string
		} `json:"cases"`
	}
	readFixture(t, "event-ids.json", &fx)
	for _, c := range fx.Cases {
		if got := EventID(c.UserID, c.WS, c.GUID, c.Ord, c.RevlogID); got != c.ID {
			t.Errorf("%s: %s, want %s", c.Name, got, c.ID)
		}
	}
}
