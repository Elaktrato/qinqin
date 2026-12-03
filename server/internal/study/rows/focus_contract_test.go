package rows

import (
	"encoding/json"
	"testing"
)

// docs/contracts/study/focus.json (#76): focus sessions are planned by the
// client from cards it already holds; the server stores nothing new. What it
// owes is that every card of the fixture (written forms, tags, suspensions:
// the members the planner reads) is a card row the server accepts strictly
// and carries through the backup codec.
func TestFocusContractCardsAreValidCardRows(t *testing.T) {
	var fx struct {
		Version int    `json:"version"`
		Rule    string `json:"rule"`
		Sources []string
		Cards   []struct {
			ID        string          `json:"id"`
			Kind      string          `json:"kind"`
			EntryID   int64           `json:"entryId"`
			DeckIDs   []string        `json:"deckIds"`
			CreatedAt string          `json:"createdAt"`
			Written   string          `json:"written"`
			Tags      json.RawMessage `json:"tags"`
			Suspended json.RawMessage `json:"suspended"`
		} `json:"cards"`
	}
	readFixture(t, "focus.json", &fx)
	if fx.Version != 1 || fx.Rule != "study/focus" || len(fx.Sources) != 2 {
		t.Fatalf("fixture header %d %q %v", fx.Version, fx.Rule, fx.Sources)
	}
	if len(fx.Cards) == 0 {
		t.Fatal("no cards")
	}
	for _, c := range fx.Cards {
		t.Run(c.ID, func(t *testing.T) {
			extra := map[string]json.RawMessage{}
			if c.Tags != nil {
				extra["tags"] = c.Tags
			}
			if c.Suspended != nil {
				extra["suspended"] = c.Suspended
			}
			body := map[string]any{
				"workspaceId": 7, "id": c.ID, "kind": c.Kind, "entryId": c.EntryID, "written": c.Written,
				"entryKind": nil, "sentenceId": nil, "skipKinds": []string{}, "deckIds": c.DeckIDs,
				"createdAt": c.CreatedAt, "extra": extra, "version": 1, "updatedAt": "2026-03-14T10:00:00Z", "deletedAt": nil,
			}
			raw, _ := json.Marshal(body)
			r, err := Decode(Cards, raw)
			if err != nil {
				t.Fatalf("Decode: %v", err)
			}
			key, data := ToLegacy(r)
			again, err := FromLegacy(key, data)
			if err != nil {
				t.Fatalf("FromLegacy(ToLegacy): %v", err)
			}
			if !Equal(again, r) {
				t.Errorf("backup round trip differs: %s", data)
			}
		})
	}
}
