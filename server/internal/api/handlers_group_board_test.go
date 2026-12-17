package api_test

import (
	"encoding/json"
	"testing"
)

// The weekly group board (docs/contracts/group-board/). groupEnv: ann leads
// Class 3B, ben is a member, cat is in no group.

type boardAnswer struct {
	On     bool   `json:"on"`
	Week   string `json:"week"`
	Others int    `json:"others"`
	People []struct {
		Username   string `json:"username"`
		Me         bool   `json:"me"`
		From       string `json:"from"`
		To         string `json:"to"`
		DaysActive int    `json:"daysActive"`
		Ranks      struct {
			Days *int `json:"days"`
		} `json:"ranks"`
	} `json:"people"`
}

func (e *groupEnv) board(token, query string) boardAnswer {
	e.t.Helper()
	var out boardAnswer
	if err := json.Unmarshal([]byte(e.want("GET", "/api/groups/"+e.group+"/board"+query, token, nil, 200)), &out); err != nil {
		e.t.Fatal(err)
	}
	return out
}

func (e *groupEnv) setBoard(token string, on bool) {
	e.t.Helper()
	e.want("PUT", "/api/groups/"+e.group+"/board/me", token, map[string]any{"on": on}, 200)
}

func TestGroupBoardRoutesNeedASession(t *testing.T) {
	e := newGroupEnv(t)
	e.want("GET", "/api/groups/"+e.group+"/board", "", nil, 401)
	e.want("PUT", "/api/groups/"+e.group+"/board/me", "", map[string]any{"on": true}, 401)
}

func TestGroupBoardIsOptInAndMutual(t *testing.T) {
	e := newGroupEnv(t)
	// Nobody is on it at first.
	if b := e.board(e.ben, ""); b.On || b.Others != 0 || len(b.People) != 0 || b.Week != "current" {
		t.Fatalf("empty board %+v", b)
	}
	// ann joins: ben, not on it, sees only the count.
	e.setBoard(e.ann, true)
	if b := e.board(e.ben, ""); b.On || b.Others != 1 || len(b.People) != 0 {
		t.Errorf("ben off the board %+v", b)
	}
	// ann alone sees herself.
	if b := e.board(e.ann, ""); !b.On || b.Others != 0 || len(b.People) != 1 || !b.People[0].Me || b.People[0].From == "" {
		t.Errorf("ann alone %+v", b)
	}
	// ben joins: both see both; nobody studied, so nobody is ranked.
	e.setBoard(e.ben, true)
	b := e.board(e.ben, "?week=last")
	if !b.On || b.Others != 1 || len(b.People) != 2 || b.Week != "last" {
		t.Fatalf("both on %+v", b)
	}
	for _, p := range b.People {
		if p.Ranks.Days != nil || p.DaysActive != 0 {
			t.Errorf("a rank for nothing %+v", p)
		}
	}
	// A bad week is 400, a missing switch 422, an unknown field 400.
	e.want("GET", "/api/groups/"+e.group+"/board?week=next", e.ben, nil, 400)
	e.want("PUT", "/api/groups/"+e.group+"/board/me", e.ben, map[string]any{}, 422)
	e.want("PUT", "/api/groups/"+e.group+"/board/me", e.ben, map[string]any{"on": true, "x": 1}, 400)
	// cat is in no group: 404.
	e.want("GET", "/api/groups/"+e.group+"/board", e.cat, nil, 404)
	e.want("PUT", "/api/groups/"+e.group+"/board/me", e.cat, map[string]any{"on": true}, 404)
	// Leaving the group takes ben off the board.
	e.want("POST", "/api/groups/"+e.group+"/leave", e.ben, nil, 204)
	if b := e.board(e.ann, ""); len(b.People) != 1 || b.Others != 0 {
		t.Errorf("after ben left %+v", b)
	}
	// ann leaves the board.
	e.setBoard(e.ann, false)
	if b := e.board(e.ann, ""); b.On || len(b.People) != 0 {
		t.Errorf("ann off %+v", b)
	}
}

// A person whose social permission is denied (by another group of theirs)
// is left out of other people's boards and not counted.
func TestGroupBoardFollowsTheSocialSwitch(t *testing.T) {
	e := newGroupEnv(t)
	e.setBoard(e.ann, true)
	e.setBoard(e.ben, true)
	var g struct {
		Group struct {
			ID int64 `json:"id"`
		} `json:"group"`
	}
	if err := json.Unmarshal([]byte(e.want("POST", "/api/admin/groups", e.root, map[string]any{"name": "Kids"}, 201)), &g); err != nil {
		t.Fatal(err)
	}
	kids := itoa(g.Group.ID)
	e.want("PUT", "/api/admin/groups/"+kids+"/members/"+itoa(e.benID), e.root, map[string]any{"role": "member"}, 201)
	e.want("PUT", "/api/admin/groups/"+kids+"/permissions", e.root, map[string]any{"values": map[string]string{"social": "deny"}}, 200)
	e.want("GET", "/api/groups/"+e.group+"/board", e.ben, nil, 403)
	if b := e.board(e.ann, ""); b.Others != 0 || len(b.People) != 1 || b.People[0].Username != "ann" {
		t.Errorf("ann's board with ben switched off: %+v", b)
	}
}

// The block probe of the board (handlers_safety_test.go blockProbes): ann
// has blocked ben; both are on the board with the block lifted; ben's view
// across the block leaves ann out and does not count her.
func init() {
	blockProbes["GET /api/groups/{id}/board"] = func(t *testing.T, e *groupEnv) {
		e.want("DELETE", "/api/safety/blocks/"+itoa(e.benID), e.ann, nil, 204)
		e.setBoard(e.ann, true)
		e.setBoard(e.ben, true)
		e.want("POST", "/api/safety/blocks", e.ann, map[string]any{"userId": e.benID}, 204)
		b := e.board(e.ben, "")
		if b.Others != 0 {
			t.Errorf("ann counted across the block: %+v", b)
		}
		for _, p := range b.People {
			if p.Username == "ann" {
				t.Errorf("ann listed across the block: %+v", b.People)
			}
		}
	}
}
