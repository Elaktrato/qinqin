package offlinedict

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"qinqin/internal/corrections"
	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
)

type fxReading struct {
	Type  string `json:"type"`
	Value string `json:"value"`
	Plain string `json:"plain"`
}

type fxSense struct {
	DictionaryID int64    `json:"dictionaryId"`
	Ord          int      `json:"ord"`
	POS          []string `json:"pos"`
	Glosses      []string `json:"glosses"`
	Rich         string   `json:"rich"`
}

// TestCorrectionsLayerFixture: the device's layer cases equal corrections.Apply on the same entry, with each item's
// base the pack value (the overlay only carries corrections that apply now).
func TestCorrectionsLayerFixture(t *testing.T) {
	var fx struct {
		Entry struct {
			ID       int64       `json:"id"`
			Readings []fxReading `json:"readings"`
			Senses   []fxSense   `json:"senses"`
		} `json:"entry"`
		Layer []struct {
			Name  string        `json:"name"`
			Items []OverlayItem `json:"items"`
			Want  struct {
				Readings []fxReading `json:"readings"`
				Senses   []fxSense   `json:"senses"`
				Applied  []int64     `json:"applied"`
			} `json:"want"`
		} `json:"layer"`
	}
	readFixture(t, "corrections.json", &fx)
	e := lexicon.Entry{ID: fx.Entry.ID}
	for i, r := range fx.Entry.Readings {
		e.Readings = append(e.Readings, lexicon.Reading{Type: r.Type, Value: r.Value, Plain: r.Plain, Ord: i})
	}
	for _, s := range fx.Entry.Senses {
		e.Senses = append(e.Senses, lexicon.Sense{DictionaryID: s.DictionaryID, Ord: s.Ord, POS: s.POS, Glosses: s.Glosses, Rich: s.Rich})
	}
	for _, c := range fx.Layer {
		t.Run(c.Name, func(t *testing.T) {
			var list []corrections.Correction
			for _, it := range c.Items {
				base, _ := corrections.BaseOf(e, it.Kind, it.Patch)
				list = append(list, corrections.Correction{ID: it.ID, EntryID: it.EntryID, Kind: it.Kind, GroupID: it.GroupID, Patch: it.Patch,
					Base: base, DecidedAt: it.DecidedAt})
			}
			out, applied, _ := corrections.Apply(e, list)
			var gotR []fxReading
			for _, r := range out.Readings {
				gotR = append(gotR, fxReading{r.Type, r.Value, r.Plain})
			}
			var gotS []fxSense
			for _, s := range out.Senses {
				gotS = append(gotS, fxSense{s.DictionaryID, s.Ord, s.POS, s.Glosses, s.Rich})
			}
			var ids []int64
			for _, a := range applied {
				ids = append(ids, a.ID)
			}
			g, _ := json.Marshal([]any{gotR, gotS, ids})
			w, _ := json.Marshal([]any{c.Want.Readings, c.Want.Senses, c.Want.Applied})
			if string(g) != string(w) {
				t.Errorf("got  %s\nwant %s", g, w)
			}
		})
	}
}

func TestBuildOverlayAppliesNowForTheViewer(t *testing.T) {
	w := newWorld(t)
	alice := w.user("alice")
	w.exec(`INSERT INTO user_groups (id, name, name_norm, created_at, updated_at) VALUES (7, 'Class', 'class', 't', 't')`)
	w.dictionary(1, "zh-a", "zh", pack.ScopeServer, 0)
	w.entry(10, "zh", "a", "好", "hao3", 1, "good")
	w.entry(11, "zh", "b", "猫", "mao1", 1, "cat")
	fix := func(id, entry int64, group any, patch, base, decided string) {
		w.exec(`INSERT INTO dictionary_corrections (id, entry_id, group_id, kind, dictionary_id, patch, base, reason, license, status, created_at, decided_at)
			VALUES (?, ?, ?, 'meaning', 1, ?, ?, 'r', 'CC0-1.0', 'approved', 't', ?)`, id, entry, group, patch, base, decided)
	}
	fix(1, 10, nil, `{"sense":{"dictionaryId":1,"ord":0,"pos":[],"glosses":["fine"]}}`, `{"sense":{"pos":[],"glosses":["good"]}}`, "2026-12-01T00:00:00Z")
	fix(2, 10, 7, `{"sense":{"dictionaryId":1,"ord":0,"pos":[],"glosses":["great"]}}`, `{"sense":{"pos":[],"glosses":["good"]}}`, "2026-11-01T00:00:00Z")
	fix(3, 11, nil, `{"sense":{"dictionaryId":1,"ord":0,"pos":[],"glosses":["kitty"]}}`, `{"sense":{"pos":[],"glosses":["dog"]}}`, "2026-12-01T00:00:00Z") // a conflict
	ids := func(ctx context.Context) []int64 {
		o, err := BuildOverlay(ctx, w.db, "zh")
		if err != nil {
			t.Fatal(err)
		}
		var out []int64
		for _, it := range o.Corrections {
			out = append(out, it.ID)
			if (it.GroupID == nil) != (it.GroupName == nil) {
				t.Errorf("item %d: groupId and groupName disagree", it.ID)
			}
		}
		return out
	}
	if got := ids(viewer(alice, 7)); !slices.Equal(got, []int64{1, 2}) {
		t.Errorf("a member of group 7: %v, want [1 2] (server first, then the group; the conflict left out)", got)
	}
	if got := ids(viewer(alice)); !slices.Equal(got, []int64{1}) {
		t.Errorf("not a member: %v, want [1]", got)
	}
	if o, _ := BuildOverlay(viewer(alice), w.db, "ja"); len(o.Corrections) != 0 || o.ETag == "" {
		t.Errorf("another language: %+v", o)
	}
}
