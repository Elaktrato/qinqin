package api_test

import (
	"encoding/json"
	"strings"
	"testing"
)

// The friends routes (#236, docs/contracts/friends/). groupEnv: ann leads
// Class 3B, ben is a member, cat is in no group.

var friendRoutes = []struct{ method, path string }{
	{"GET", "/api/friends"}, {"PUT", "/api/friends/sharing"}, {"GET", "/api/friends/candidates"},
	{"POST", "/api/friend-requests"}, {"POST", "/api/friend-requests/1/accept"}, {"DELETE", "/api/friend-requests/1"},
	{"DELETE", "/api/friends/1"}, {"PUT", "/api/friends/1/mute"}, {"POST", "/api/friends/1/nudges"},
	{"GET", "/api/friends/nudges"}, {"POST", "/api/friends/nudges/1/seen"}, {"PUT", "/api/friends/1/goal"},
	{"DELETE", "/api/friends/1/goal"},
}

func TestFriendRoutesNeedASession(t *testing.T) {
	e := newGroupEnv(t)
	for _, rt := range friendRoutes {
		e.want(rt.method, rt.path, "", nil, 401)
	}
}

type friendsAnswer struct {
	Sharing map[string]bool `json:"sharing"`
	Friends []struct {
		UserID   int64           `json:"userId"`
		Username string          `json:"username"`
		Muted    bool            `json:"muted"`
		Shared   json.RawMessage `json:"shared"`
		Goal     *struct {
			Minutes      int  `json:"minutes"`
			ProposedByMe bool `json:"proposedByMe"`
			Accepted     bool `json:"accepted"`
			Me           *struct {
				Days int `json:"days"`
			} `json:"me"`
		} `json:"goal"`
	} `json:"friends"`
	Incoming []struct {
		ID       int64  `json:"id"`
		Username string `json:"username"`
	} `json:"incoming"`
	Outgoing []struct {
		ID    int64  `json:"id"`
		Label string `json:"label"`
	} `json:"outgoing"`
}

func (e *groupEnv) friends(token string) friendsAnswer {
	e.t.Helper()
	var out friendsAnswer
	if err := json.Unmarshal([]byte(e.want("GET", "/api/friends", token, nil, 200)), &out); err != nil {
		e.t.Fatal(err)
	}
	return out
}

// befriend makes a (asking by name) and b friends.
func (e *groupEnv) befriend(a, b, bName string) {
	e.t.Helper()
	e.want("POST", "/api/friend-requests", a, map[string]any{"name": bName}, 202)
	for _, f := range e.friends(a).Friends {
		if f.Username == bName {
			return // crossing requests: friends already
		}
	}
	in := e.friends(b).Incoming
	if len(in) == 0 {
		e.t.Fatalf("no incoming request for %s", bName)
	}
	e.want("POST", "/api/friend-requests/"+itoa(in[len(in)-1].ID)+"/accept", b, nil, 204)
}

func TestFriendRequestsAreNoOracle(t *testing.T) {
	e := newGroupEnv(t)
	// Unknown name, oneself and a real person all answer the same.
	for _, name := range []string{"nobody", "ben", "cat"} {
		if got := e.want("POST", "/api/friend-requests", e.ben, map[string]any{"name": name}, 202); got != "{}\n" && got != "{}" {
			t.Errorf("request to %s answered %q", name, got)
		}
	}
	f := e.friends(e.ben)
	if len(f.Outgoing) != 3 || f.Outgoing[0].Label != "nobody" {
		t.Errorf("outgoing %+v", f.Outgoing)
	}
	if in := e.friends(e.cat).Incoming; len(in) != 1 || in[0].Username != "ben" {
		t.Errorf("cat's incoming %+v", in)
	}
	// A request across a block reaches nobody, silently.
	e.want("POST", "/api/safety/blocks", e.ann, map[string]any{"userId": e.benID}, 204)
	e.want("POST", "/api/friend-requests", e.ben, map[string]any{"name": "ann"}, 202)
	if in := e.friends(e.ann).Incoming; len(in) != 0 {
		t.Errorf("a blocked person's request arrived: %+v", in)
	}
	// A userId must be a candidate (someone the caller's groups show): else 404.
	e.want("POST", "/api/friend-requests", e.cat, map[string]any{"userId": e.benID}, 404)
	e.want("POST", "/api/friend-requests", e.cat, map[string]any{"name": "x", "userId": e.benID}, 422)
	e.want("POST", "/api/friend-requests", e.cat, map[string]any{}, 422)
}

func TestCandidatesFollowGroupVisibility(t *testing.T) {
	e := newGroupEnv(t)
	if got := e.want("GET", "/api/friends/candidates", e.ben, nil, 200); !strings.Contains(got, `"username":"ann"`) {
		t.Errorf("ben's candidates %s, want ann (his group admin)", got)
	}
	if got := e.want("GET", "/api/friends/candidates", e.cat, nil, 200); got != `{"candidates":[]}`+"\n" && got != `{"candidates":[]}` {
		t.Errorf("cat (no group) sees %s", got)
	}
	e.want("POST", "/api/friend-requests", e.ben, map[string]any{"userId": e.annID}, 202)
	if in := e.friends(e.ann).Incoming; len(in) != 1 || in[0].Username != "ben" {
		t.Errorf("ann's incoming %+v", in)
	}
}

func TestFriendshipSharingNudgesGoal(t *testing.T) {
	e := newGroupEnv(t)
	e.befriend(e.ben, e.cat, "cat")
	f := e.friends(e.ben)
	if len(f.Friends) != 1 || f.Friends[0].Username != "cat" || string(f.Friends[0].Shared) != `{"streak":null,"goal":null,"week":null,"course":null}` {
		t.Fatalf("ben's friends %+v (nothing shared by default)", f.Friends)
	}
	// Two-user isolation: dan-like strangers cannot touch the pair.
	e.want("PUT", "/api/friends/sharing", e.cat, map[string]any{"streak": true, "goal": false, "week": true, "course": false}, 200)
	e.want("PUT", "/api/friends/sharing", e.cat, map[string]any{"streak": true}, 422)
	f = e.friends(e.ben)
	if s := string(f.Friends[0].Shared); !strings.Contains(s, `"streak":{"current":0,"todayDone":false}`) || !strings.Contains(s, `"goal":null`) || !strings.Contains(s, `"daysActive":0`) {
		t.Errorf("shared %s", s)
	}
	// Nudges: ann (not a friend) cannot nudge cat; ben can; cat sees it once.
	e.want("POST", "/api/friends/"+itoa(e.catID)+"/nudges", e.ann, map[string]any{"kind": "keepGoing"}, 404)
	e.want("POST", "/api/friends/"+itoa(e.catID)+"/nudges", e.ben, map[string]any{"kind": "poke"}, 422)
	e.want("POST", "/api/friends/"+itoa(e.catID)+"/nudges", e.ben, map[string]any{"kind": "keepGoing"}, 204)
	var nudges struct {
		Nudges []struct {
			ID       int64  `json:"id"`
			Username string `json:"username"`
			Kind     string `json:"kind"`
		} `json:"nudges"`
	}
	json.Unmarshal([]byte(e.want("GET", "/api/friends/nudges", e.cat, nil, 200)), &nudges)
	if len(nudges.Nudges) != 1 || nudges.Nudges[0].Username != "ben" {
		t.Fatalf("cat's nudges %+v", nudges)
	}
	id := itoa(nudges.Nudges[0].ID)
	e.want("POST", "/api/friends/nudges/"+id+"/seen", e.ben, nil, 404) // not ben's
	e.want("POST", "/api/friends/nudges/"+id+"/seen", e.cat, nil, 204)
	// Muting: the nudge is accepted and dropped.
	e.want("PUT", "/api/friends/"+itoa(e.benID)+"/mute", e.cat, map[string]any{"muted": true}, 204)
	e.want("PUT", "/api/friends/"+itoa(e.annID)+"/mute", e.cat, map[string]any{"muted": true}, 404)
	e.want("POST", "/api/friends/"+itoa(e.catID)+"/nudges", e.ben, map[string]any{"kind": "studyTogether"}, 204)
	if got := e.want("GET", "/api/friends/nudges", e.cat, nil, 200); strings.Contains(got, "ben") {
		t.Errorf("muted nudge arrived: %s", got)
	}
	// The shared goal: proposed by ben, accepted by cat with the same minutes.
	e.want("PUT", "/api/friends/"+itoa(e.catID)+"/goal", e.ben, map[string]any{"minutes": 3}, 422)
	e.want("PUT", "/api/friends/"+itoa(e.catID)+"/goal", e.ann, map[string]any{"minutes": 20}, 404)
	e.want("PUT", "/api/friends/"+itoa(e.catID)+"/goal", e.ben, map[string]any{"minutes": 20}, 204)
	if g := e.friends(e.cat).Friends[0].Goal; g == nil || g.Accepted || g.ProposedByMe || g.Minutes != 20 {
		t.Errorf("cat sees the proposal %+v", g)
	}
	e.want("PUT", "/api/friends/"+itoa(e.benID)+"/goal", e.cat, map[string]any{"minutes": 20}, 204)
	if g := e.friends(e.ben).Friends[0].Goal; g == nil || !g.Accepted || g.Me == nil || g.Me.Days != 0 {
		t.Errorf("accepted goal %+v", g)
	}
	e.want("DELETE", "/api/friends/"+itoa(e.catID)+"/goal", e.ann, nil, 404)
	e.want("DELETE", "/api/friends/"+itoa(e.catID)+"/goal", e.ben, nil, 204)
	// Unfriend: either side; the other side no longer sees it.
	e.want("DELETE", "/api/friends/"+itoa(e.benID), e.ann, nil, 404)
	e.want("DELETE", "/api/friends/"+itoa(e.benID), e.cat, nil, 204)
	if f := e.friends(e.ben); len(f.Friends) != 0 {
		t.Errorf("still friends: %+v", f.Friends)
	}
}

func TestFriendRequestIsolation(t *testing.T) {
	e := newGroupEnv(t)
	e.want("POST", "/api/friend-requests", e.ben, map[string]any{"name": "cat"}, 202)
	id := itoa(e.friends(e.cat).Incoming[0].ID)
	e.want("POST", "/api/friend-requests/"+id+"/accept", e.ann, nil, 404)
	e.want("POST", "/api/friend-requests/"+id+"/accept", e.ben, nil, 404) // the sender cannot accept
	e.want("DELETE", "/api/friend-requests/"+id, e.ann, nil, 404)
	e.want("DELETE", "/api/friend-requests/"+id, e.cat, nil, 204)
	e.want("POST", "/api/friend-requests/"+id+"/accept", e.cat, nil, 404)
}

func TestABlockHidesAFriend(t *testing.T) {
	e := newGroupEnv(t)
	e.befriend(e.ben, e.ann, "ann")
	e.want("POST", "/api/safety/blocks", e.ann, map[string]any{"userId": e.benID}, 204)
	if f := e.friends(e.ben); len(f.Friends) != 0 {
		t.Errorf("ben still sees ann: %+v", f.Friends)
	}
	if f := e.friends(e.ann); len(f.Friends) != 0 {
		t.Errorf("ann still sees ben: %+v", f.Friends)
	}
	e.want("POST", "/api/friends/"+itoa(e.annID)+"/nudges", e.ben, map[string]any{"kind": "keepGoing"}, 404)
	// Ending the friendship works across the block.
	e.want("DELETE", "/api/friends/"+itoa(e.annID), e.ben, nil, 204)
}

func TestSocialSwitchedOff(t *testing.T) {
	e := newGroupEnv(t)
	e.befriend(e.ben, e.cat, "cat")
	e.want("PUT", "/api/admin/permissions", e.root, map[string]any{"defaults": map[string]bool{"social": false}}, 200)
	for _, tok := range []string{e.ben, e.cat} {
		if got := e.want("GET", "/api/friends", tok, nil, 403); !strings.Contains(got, `"permission":"social"`) {
			t.Errorf("switched off: %s", got)
		}
	}
	// A server admin keeps the feature, but a switched-off friend is out of reach.
	e.want("PUT", "/api/admin/permissions", e.root, map[string]any{"defaults": map[string]bool{"social": true}}, 200)
	e.befriend(e.root, e.ben, "ben")
	e.want("PUT", "/api/admin/permissions", e.root, map[string]any{"defaults": map[string]bool{"social": false}}, 200)
	if f := e.friends(e.root); len(f.Friends) != 0 {
		t.Errorf("root still sees a switched-off friend: %+v", f.Friends)
	}
}

func TestNudgeBudget(t *testing.T) {
	e := newGroupEnv(t)
	e.befriend(e.ben, e.cat, "cat")
	for i := 0; i < 20; i++ {
		e.want("POST", "/api/friends/"+itoa(e.catID)+"/nudges", e.ben, map[string]any{"kind": "keepGoing"}, 204)
	}
	e.want("POST", "/api/friends/"+itoa(e.catID)+"/nudges", e.ben, map[string]any{"kind": "keepGoing"}, 429)
}

// The block probes of the friends routes (handlers_safety_test.go
// blockProbes): ann has blocked ben; each probe makes them friends (or
// asks) with the block lifted, puts it back and calls as ben toward ann.
func init() {
	befriendAcross := func(t *testing.T, e *groupEnv) {
		e.want("DELETE", "/api/safety/blocks/"+itoa(e.benID), e.ann, nil, 204)
		if f := e.friends(e.ben); len(f.Friends) == 0 {
			e.befriend(e.ben, e.ann, "ann")
		}
		e.want("POST", "/api/safety/blocks", e.ann, map[string]any{"userId": e.benID}, 204)
	}
	blockProbes["GET /api/friends"] = func(t *testing.T, e *groupEnv) {
		befriendAcross(t, e)
		if f := e.friends(e.ben); len(f.Friends) != 0 {
			t.Errorf("ann listed across the block: %+v", f.Friends)
		}
	}
	blockProbes["GET /api/friends/candidates"] = func(t *testing.T, e *groupEnv) {
		if got := e.want("GET", "/api/friends/candidates", e.ben, nil, 200); strings.Contains(got, `"ann"`) {
			t.Errorf("ann offered across the block: %s", got)
		}
	}
	blockProbes["POST /api/friend-requests"] = func(t *testing.T, e *groupEnv) {
		e.want("POST", "/api/friend-requests", e.ben, map[string]any{"name": "ann"}, 202)
		if f := e.friends(e.ann); len(f.Incoming) != 0 {
			t.Errorf("a request crossed the block: %+v", f.Incoming)
		}
	}
	blockProbes["POST /api/friend-requests/{id}/accept"] = func(t *testing.T, e *groupEnv) {
		e.want("DELETE", "/api/safety/blocks/"+itoa(e.benID), e.ann, nil, 204)
		readAll(t, doJSON(t, "DELETE", e.url, "/api/friends/"+itoa(e.annID), e.ben, nil)) // not friends yet: 204 or 404
		e.want("POST", "/api/friend-requests", e.ann, map[string]any{"name": "ben"}, 202)
		in := e.friends(e.ben).Incoming
		e.want("POST", "/api/safety/blocks", e.ann, map[string]any{"userId": e.benID}, 204)
		if len(in) == 0 {
			t.Fatal("no request to ben")
		}
		e.want("POST", "/api/friend-requests/"+itoa(in[len(in)-1].ID)+"/accept", e.ben, nil, 404)
	}
	blockProbes["POST /api/friends/{userId}/nudges"] = func(t *testing.T, e *groupEnv) {
		befriendAcross(t, e)
		e.want("POST", "/api/friends/"+itoa(e.annID)+"/nudges", e.ben, map[string]any{"kind": "keepGoing"}, 404)
	}
	blockProbes["GET /api/friends/nudges"] = func(t *testing.T, e *groupEnv) {
		e.want("DELETE", "/api/safety/blocks/"+itoa(e.benID), e.ann, nil, 204)
		if f := e.friends(e.ben); len(f.Friends) == 0 {
			e.befriend(e.ben, e.ann, "ann")
		}
		e.want("POST", "/api/friends/"+itoa(e.benID)+"/nudges", e.ann, map[string]any{"kind": "keepGoing"}, 204)
		e.want("POST", "/api/safety/blocks", e.ann, map[string]any{"userId": e.benID}, 204)
		if got := e.want("GET", "/api/friends/nudges", e.ben, nil, 200); strings.Contains(got, "ann") {
			t.Errorf("a nudge crossed the block: %s", got)
		}
	}
	blockProbes["PUT /api/friends/{userId}/goal"] = func(t *testing.T, e *groupEnv) {
		befriendAcross(t, e)
		e.want("PUT", "/api/friends/"+itoa(e.annID)+"/goal", e.ben, map[string]any{"minutes": 20}, 404)
	}
}
