package rows

import (
	"encoding/json"
	"reflect"
	"testing"
)

// docs/contracts/study/card-browser.json (#305): tags and the reset mark are
// client members of a card row's extra (extra.tags, extra.reset). The server
// never reads them; what it owes is that every card a client writes decodes
// strictly and keeps both members exactly through the wire form and the
// keyed form of backups.
func TestCardBrowserContractRowsDecodeAndSurviveTheBackupCodec(t *testing.T) {
	type writeCase struct {
		Name   string          `json:"name"`
		Expect json.RawMessage `json:"expect"`
	}
	var fx struct {
		Version int               `json:"version"`
		Rule    string            `json:"rule"`
		Members map[string]string `json:"members"`
		Tags    struct {
			Write []writeCase `json:"write"`
		} `json:"tags"`
		Reset struct {
			Write []writeCase `json:"write"`
		} `json:"reset"`
	}
	readFixture(t, "card-browser.json", &fx)
	if fx.Version != 1 || fx.Rule != "study/card-browser" || fx.Members["tags"] != "extra.tags" || fx.Members["reset"] != "extra.reset" {
		t.Fatalf("fixture header %d %q %v", fx.Version, fx.Rule, fx.Members)
	}
	cases := append(append([]writeCase{}, fx.Tags.Write...), fx.Reset.Write...)
	if len(cases) == 0 {
		t.Fatal("no write cases")
	}
	for _, c := range cases {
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
