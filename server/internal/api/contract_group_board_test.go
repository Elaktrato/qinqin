package api_test

import (
	"encoding/json"
	"os"
	"slices"
	"sort"
	"testing"
)

// TestGroupBoardAnswersMatchTheContract: live answers of the board (on it,
// off it) and of the switch have exactly the shapes of
// docs/contracts/group-board/api.json.
func TestGroupBoardAnswersMatchTheContract(t *testing.T) {
	e := newGroupEnv(t)
	var set, board, off map[string]any
	json.Unmarshal([]byte(e.want("PUT", "/api/groups/"+e.group+"/board/me", e.ann, map[string]any{"on": true}, 200)), &set)
	e.setBoard(e.ben, true)
	json.Unmarshal([]byte(e.want("GET", "/api/groups/"+e.group+"/board", e.ben, nil, 200)), &board)
	e.setBoard(e.ben, false)
	json.Unmarshal([]byte(e.want("GET", "/api/groups/"+e.group+"/board", e.ben, nil, 200)), &off)

	b, err := os.ReadFile("../../../docs/contracts/group-board/api.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Board    struct{ Answer map[string]any } `json:"board"`
		OffBoard struct{ Answer map[string]any } `json:"offBoard"`
		Set      struct{ Answer map[string]any } `json:"set"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	for name, pair := range map[string][2]map[string]any{"board": {board, f.Board.Answer}, "offBoard": {off, f.OffBoard.Answer}, "set": {set, f.Set.Answer}} {
		var a, w []string
		shapeOf("", pair[0], &a)
		shapeOf("", pair[1], &w)
		sort.Strings(a)
		sort.Strings(w)
		if !slices.Equal(a, w) {
			t.Errorf("%s: live shape\n %v\ncontract shape\n %v", name, a, w)
		}
	}
}
