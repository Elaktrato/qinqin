package rows

import (
	"encoding/json"
	"reflect"
	"testing"
)

// docs/contracts/study/leeches.json (#66): the leech mark is the client member
// extra.leech of a card row (beside extra.tags and extra.suspended). The
// server never reads it; what it owes is that every card a client writes
// decodes strictly and keeps extra.leech exactly through the wire form and
// the keyed form of backups.
func TestLeechContractRowsDecodeAndSurviveTheBackupCodec(t *testing.T) {
	var fx struct {
		Version int    `json:"version"`
		Rule    string `json:"rule"`
		Mark    struct {
			Member string `json:"member"`
			Write  []struct {
				Name   string          `json:"name"`
				Stored json.RawMessage `json:"stored"`
				Expect json.RawMessage `json:"expect"`
			} `json:"write"`
		} `json:"mark"`
	}
	readFixture(t, "leeches.json", &fx)
	if fx.Version != 1 || fx.Rule != "study/leeches" || fx.Mark.Member != "extra.leech" {
		t.Fatalf("fixture header %d %q %q", fx.Version, fx.Rule, fx.Mark.Member)
	}
	if len(fx.Mark.Write) == 0 {
		t.Fatal("no write cases")
	}
	for _, c := range fx.Mark.Write {
		t.Run(c.Name, func(t *testing.T) {
			var body map[string]json.RawMessage
			if err := json.Unmarshal(c.Expect, &body); err != nil {
				t.Fatal(err)
			}
			body["workspaceId"] = json.RawMessage(`7`)
			body["version"] = json.RawMessage(`2`)
			body["updatedAt"] = json.RawMessage(`"2026-11-30T10:00:01Z"`)
			body["deletedAt"] = json.RawMessage(`null`)
			raw, _ := json.Marshal(body)
			r, err := Decode(Cards, raw)
			if err != nil {
				t.Fatalf("Decode: %v", err)
			}
			back, _ := json.Marshal(r)
			if got, want := jsonValue(t, back), jsonValue(t, raw); !reflect.DeepEqual(got, want) {
				t.Errorf("wire round trip:\n got %s\nwant %s", back, raw)
			}
			key, data := ToLegacy(r)
			again, err := FromLegacy(key, data)
			if err != nil {
				t.Fatalf("FromLegacy(ToLegacy): %v", err)
			}
			if !Equal(again, r) {
				t.Errorf("backup round trip differs: %s", data)
			}
			card := again.(*Card)
			if got, want := jsonValue(t, extraOrEmpty(card.Extra)), jsonValue(t, body["extra"]); !reflect.DeepEqual(got, want) {
				t.Errorf("extra after restore %s, want %s", card.Extra, body["extra"])
			}
		})
	}
}
