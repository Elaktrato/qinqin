package api_test

import (
	"encoding/json"
	"os"
	"slices"
	"sort"
	"strings"
	"testing"
)

// TestCorrectionAnswersMatchTheContract: live answers of suggest, mine, the
// queue and the export have exactly the shapes of
// docs/contracts/corrections/api.json (the queue's fixture is an approved,
// conflicting one with now; the live one is pending, so now is left out of
// the comparison).
func TestCorrectionAnswersMatchTheContract(t *testing.T) {
	e := newGroupEnv(t)
	entry, dict := e.correctionEntry()
	b, err := os.ReadFile("../../../docs/contracts/corrections/api.json")
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	f := map[string]map[string]any{}
	for _, k := range []string{"suggest", "mine", "queue", "export"} {
		var m map[string]any
		if err := json.Unmarshal(raw[k], &m); err != nil {
			t.Fatal(k, err)
		}
		f[k] = m
	}
	shape := func(v any, drop string) []string {
		var out []string
		shapeOf("", v, &out)
		out = slices.DeleteFunc(out, func(s string) bool { return drop != "" && strings.Contains(s, drop) })
		sort.Strings(out)
		return slices.Compact(out)
	}
	compare := func(name, live string, want any, drop string) {
		t.Helper()
		var v any
		json.Unmarshal([]byte(live), &v)
		if a, w := shape(v, drop), shape(want, drop); !slices.Equal(a, w) {
			t.Errorf("%s: live shape\n %v\ncontract shape\n %v", name, a, w)
		}
	}
	body := map[string]any{"kind": "meaning", "groupId": shareAtoi(t, e.group), "reason": "The second sense is wrong.", "source": "",
		"patch": map[string]any{"sense": map[string]any{"dictionaryId": dict, "ord": 1, "pos": []string{"n"}, "glosses": []string{"right sense"}}}}
	live := e.want("POST", "/api/entries/"+itoa(entry)+"/corrections", e.ben, body, 201)
	suggested := map[string]any{}
	json.Unmarshal([]byte(live), &suggested)
	// The fixture's suggestion is a server one (group null): compare without group.
	compare("suggest", live, f["suggest"]["answer"], "group")
	compare("queue", e.want("GET", "/api/groups/"+e.group+"/corrections", e.ann, nil, 200), f["queue"]["answer"], "corrections[].now")
	e.want("POST", "/api/groups/"+e.group+"/corrections/"+itoa(int64(suggested["id"].(float64)))+"/decision", e.ann, map[string]any{"action": "approve", "note": "Thanks, fixed."}, 200)
	compare("mine", e.want("GET", "/api/corrections/mine", e.ben, nil, 200), f["mine"]["answer"], "")
	compare("export", e.want("GET", "/api/groups/"+e.group+"/corrections/export", e.ann, nil, 200), f["export"]["answer"], "")
}
