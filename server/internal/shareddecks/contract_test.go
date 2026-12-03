package shareddecks_test

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"

	"qinqin/internal/dbtest"
	"qinqin/internal/shareddecks"
)

// docs/contracts/shared-decks/ratings.json (#336) against the store.
func TestRatingsContract(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/shared-decks/ratings.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Stars        struct{ Min, Max int } `json:"stars"`
		CommentRunes int                    `json:"commentRunes"`
		Sorts        []string               `json:"sorts"`
		SortCases    []struct {
			Name  string `json:"name"`
			Decks []struct {
				Name      string `json:"name"`
				Ratings   []int  `json:"ratings"`
				Importers int    `json:"importers"`
			} `json:"decks"`
			Want map[string][]string `json:"want"`
		} `json:"sortCases"`
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	if f.CommentRunes != shareddecks.MaxCommentRunes || !slices.Equal(f.Sorts, shareddecks.Sorts) || f.Stars.Min != 1 || f.Stars.Max != 5 {
		t.Errorf("limits %+v", f)
	}
	for _, c := range f.SortCases {
		w := newWorld(t)
		names := map[int64]string{}
		people := []int64{}
		for i := 0; i < 5; i++ {
			people = append(people, dbtest.User(t, w.db, fmt.Sprint("p", i)))
		}
		for _, d := range c.Decks {
			w.now = w.now.Add(time.Minute)
			deck := w.publish(t, "d-"+d.Name, nil, "猫")
			names[deck.ID] = d.Name
			for i := 0; i < d.Importers; i++ {
				w.s.RecordImport(ctx, deck.ID, people[i])
			}
			for i, stars := range d.Ratings {
				if _, err := w.s.Rate(ctx, deck, people[i], stars); err != nil {
					t.Fatal(err)
				}
			}
		}
		for sort, want := range c.Want {
			list, err := w.s.List(ctx, w.root, shareddecks.ListQuery{Sort: sort})
			if err != nil {
				t.Fatal(err)
			}
			got := []string{}
			for _, d := range list {
				got = append(got, names[d.ID])
			}
			if !slices.Equal(got, want) {
				t.Errorf("%s: sort %s = %v, want %v", c.Name, sort, got, want)
			}
		}
	}
}
