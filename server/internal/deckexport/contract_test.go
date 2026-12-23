package deckexport

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"qinqin/internal/lexicon"
	"qinqin/internal/study/rows"
)

// The fixture docs/contracts/export/cards.json (#141): the CSV columns, the
// Anki kinds, the limits, the schedule a client sends, every CSV row, the
// cloze note text and the revlog mapping.
type fixture struct {
	Columns   []string `json:"columns"`
	APKGKinds []string `json:"apkgKinds"`
	Limits    struct {
		MaxCards      int   `json:"maxCards"`
		MaxBodyBytes  int64 `json:"maxBodyBytes"`
		MaxReviews    int   `json:"maxReviews"`
		TicketSeconds int   `json:"ticketSeconds"`
	} `json:"limits"`
	Schedule []struct {
		Name  string          `json:"name"`
		Value json.RawMessage `json:"value"`
		Valid bool            `json:"valid"`
	} `json:"schedule"`
	CSV []struct {
		Name         string                      `json:"name"`
		Scheduling   bool                        `json:"scheduling"`
		GeneralDeck  string                      `json:"generalDeck"`
		Decks        []struct{ ID, Name string } `json:"decks"`
		Dictionaries []struct {
			ID      int64  `json:"id"`
			Name    string `json:"name"`
			License string `json:"license"`
			Local   bool   `json:"local"`
		} `json:"dictionaries"`
		Entries []struct {
			ID          int64    `json:"id"`
			Key         string   `json:"key"`
			Written     string   `json:"written"`
			Readings    []string `json:"readings"`
			OwnReadings []string `json:"ownReadings"`
			Senses      []struct {
				Dictionary int64    `json:"dictionary"`
				Glosses    []string `json:"glosses"`
			} `json:"senses"`
		} `json:"entries"`
		Sentences []struct {
			ID          int64  `json:"id"`
			EntryID     int64  `json:"entryId"`
			Text        string `json:"text"`
			Translation string `json:"translation"`
			Credit      string `json:"credit"`
		} `json:"sentences"`
		Cards     []json.RawMessage          `json:"cards"`
		Schedules map[string]json.RawMessage `json:"schedules"`
		Expect    [][]string                 `json:"expect"`
	} `json:"csv"`
	Cloze []struct {
		Name      string   `json:"name"`
		Written   string   `json:"written"`
		Meaning   string   `json:"meaning"`
		Sentences []string `json:"sentences"`
		Expect    string   `json:"expect"`
	} `json:"cloze"`
	Revlog []struct {
		Name    string `json:"name"`
		Reviews []struct {
			TS         time.Time `json:"ts"`
			Grade      int       `json:"grade"`
			DurationMs int       `json:"durationMs"`
		} `json:"reviews"`
		Due    *time.Time    `json:"due"`
		Expect []RevlogEntry `json:"expect"`
	} `json:"revlog"`
}

func loadFixture(t *testing.T) fixture {
	t.Helper()
	b, err := os.ReadFile("../../../docs/contracts/export/cards.json")
	if err != nil {
		t.Fatal(err)
	}
	var f fixture
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestContractConstants(t *testing.T) {
	f := loadFixture(t)
	if !slices.Equal(f.Columns, Columns) {
		t.Errorf("Columns = %v, fixture %v", Columns, f.Columns)
	}
	if !slices.Equal(f.APKGKinds, APKGKinds) {
		t.Errorf("APKGKinds = %v, fixture %v", APKGKinds, f.APKGKinds)
	}
	if f.Limits.MaxCards != MaxCards || f.Limits.MaxBodyBytes != MaxBodyBytes || f.Limits.MaxReviews != MaxReviews ||
		f.Limits.TicketSeconds != 60 {
		t.Errorf("limits %+v differ from the package's", f.Limits)
	}
}

func TestContractSchedule(t *testing.T) {
	for _, c := range loadFixture(t).Schedule {
		_, ok := ParseSchedule(c.Value)
		if ok != c.Valid {
			t.Errorf("%s: valid = %v, want %v", c.Name, ok, c.Valid)
		}
	}
}

func TestContractCSVRows(t *testing.T) {
	for _, c := range loadFixture(t).CSV {
		t.Run(c.Name, func(t *testing.T) {
			dicts := map[int64]Dictionary{}
			for _, d := range c.Dictionaries {
				dicts[d.ID] = Dictionary{ID: d.ID, Name: d.Name, License: d.License, Local: d.Local}
			}
			book := Book{Entries: map[int64]Entry{}, Sentences: map[int64]Sentence{}, EntrySentences: map[int64][]Sentence{}}
			for _, e := range c.Entries {
				le := lexicon.Entry{ID: e.ID, Language: "zh", Kind: "word", Key: e.Key, Forms: []lexicon.Form{{Text: e.Written}}}
				for i, r := range e.Readings {
					le.Readings = append(le.Readings, lexicon.Reading{Type: "pinyin", Value: r, Plain: r, Ord: i})
				}
				for i, s := range e.Senses {
					le.Senses = append(le.Senses, lexicon.Sense{DictionaryID: s.Dictionary, Ord: i, Glosses: s.Glosses})
				}
				book.Entries[e.ID] = Exportable(le, dicts, nil, e.OwnReadings, "en")
			}
			for _, s := range c.Sentences {
				sn := Sentence{ID: s.ID, EntryID: s.EntryID, Text: s.Text, Translation: s.Translation, Credit: s.Credit}
				book.Sentences[s.ID] = sn
				book.EntrySentences[s.EntryID] = append(book.EntrySentences[s.EntryID], sn)
			}
			opts := Options{Scheduling: c.Scheduling, GeneralDeck: c.GeneralDeck, Decks: map[string]string{}, Schedules: map[string]*Schedule{}}
			for _, d := range c.Decks {
				opts.Decks[d.ID] = d.Name
			}
			for id, raw := range c.Schedules {
				s, ok := ParseSchedule(raw)
				if !ok {
					t.Fatalf("schedule of %s does not parse", id)
				}
				opts.Schedules[id] = s
			}
			if len(c.Cards) != len(c.Expect) {
				t.Fatalf("%d cards, %d expected rows", len(c.Cards), len(c.Expect))
			}
			for i, raw := range c.Cards {
				var card rows.Card
				if err := json.Unmarshal(raw, &card); err != nil {
					t.Fatal(err)
				}
				got := Row(card, book, opts)
				if !slices.Equal(got, c.Expect[i]) {
					t.Errorf("row %d\n got  %q\n want %q", i, got, c.Expect[i])
				}
				if len(got) != len(Columns) {
					t.Errorf("row %d has %d cells, want %d", i, len(got), len(Columns))
				}
			}
		})
	}
}

func TestContractClozeText(t *testing.T) {
	for _, c := range loadFixture(t).Cloze {
		if got := ClozeText(c.Written, c.Meaning, c.Sentences); got != c.Expect {
			t.Errorf("%s: %q, want %q", c.Name, got, c.Expect)
		}
	}
}

func TestContractRevlog(t *testing.T) {
	for _, c := range loadFixture(t).Revlog {
		in := make([]Review, len(c.Reviews))
		for i, r := range c.Reviews {
			in[i] = Review{TS: r.TS, Grade: r.Grade, DurationMs: r.DurationMs}
		}
		got := Revlog(in, c.Due)
		if !slices.Equal(got, c.Expect) {
			t.Errorf("%s:\n got  %+v\n want %+v", c.Name, got, c.Expect)
		}
	}
}

// The tags, the suspension and the reset are read by their contract rules
// (study/card-browser.json, study/suspend.json): every parse case agrees.
func TestCardMembersFollowTheStudyContracts(t *testing.T) {
	var browser struct {
		Tags struct {
			Parse []struct {
				Name   string          `json:"name"`
				Value  json.RawMessage `json:"value"`
				Expect []string        `json:"expect"`
			} `json:"parse"`
		} `json:"tags"`
		Reset struct {
			Parse []struct {
				Name   string          `json:"name"`
				Value  json.RawMessage `json:"value"`
				Expect *struct {
					At string `json:"at"`
				} `json:"expect"`
			} `json:"parse"`
		} `json:"reset"`
	}
	readJSON(t, "../../../docs/contracts/study/card-browser.json", &browser)
	for _, c := range browser.Tags.Parse {
		got := parseTags(c.Value)
		if !slices.Equal(got, c.Expect) && !(len(got) == 0 && len(c.Expect) == 0) {
			t.Errorf("tags %s: %q, want %q", c.Name, got, c.Expect)
		}
	}
	for _, c := range browser.Reset.Parse {
		at, ok := parseInstant(c.Value)
		if ok != (c.Expect != nil) {
			t.Errorf("reset %s: ok = %v", c.Name, ok)
			continue
		}
		if ok {
			want, _ := time.Parse(time.RFC3339, c.Expect.At)
			if !at.Equal(want) {
				t.Errorf("reset %s: %v, want %v", c.Name, at, want)
			}
		}
	}
	var suspend struct {
		Parse []struct {
			Name   string          `json:"name"`
			Value  json.RawMessage `json:"value"`
			Expect json.RawMessage `json:"expect"`
		} `json:"parse"`
	}
	readJSON(t, "../../../docs/contracts/study/suspend.json", &suspend)
	for _, c := range suspend.Parse {
		_, got := parseInstant(c.Value)
		want := strings.TrimSpace(string(c.Expect)) != "null"
		if got != want {
			t.Errorf("suspended %s: %v, want %v", c.Name, got, want)
		}
	}
}

func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatal(err)
	}
}
