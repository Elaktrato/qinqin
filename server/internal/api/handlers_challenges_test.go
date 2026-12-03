package api_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// The challenge routes (#334, docs/contracts/challenges/). groupEnv: ann
// leads Class 3B, ben is a member, cat is in no group. The server's clock
// is the real one, so the dates are relative to today (a day of slack on
// each side).

var challengeRoutes = []struct{ method, path string }{
	{"GET", "/api/challenges"}, {"POST", "/api/groups/1/challenges"}, {"PUT", "/api/groups/1/challenge-settings"},
	{"GET", "/api/challenges/1"}, {"DELETE", "/api/challenges/1"}, {"PUT", "/api/challenges/1/me"},
	{"DELETE", "/api/challenges/1/me"}, {"POST", "/api/challenges/1/seen"},
}

func TestChallengeRoutesNeedASession(t *testing.T) {
	e := newGroupEnv(t)
	for _, rt := range challengeRoutes {
		e.want(rt.method, rt.path, "", nil, 401)
	}
}

func challengeDays(from, to int) (string, string) {
	today := time.Now().UTC()
	return today.AddDate(0, 0, from).Format("2006-01-02"), today.AddDate(0, 0, to).Format("2006-01-02")
}

type challengeAnswer struct {
	Challenge struct {
		ID           int64   `json:"id"`
		Participants int     `json:"participants"`
		CanDelete    bool    `json:"canDelete"`
		Notice       *string `json:"notice"`
		Me           *struct {
			Amount int  `json:"amount"`
			Met    bool `json:"met"`
		} `json:"me"`
	} `json:"challenge"`
	Total *struct {
		Amount int  `json:"amount"`
		Met    bool `json:"met"`
	} `json:"total"`
	CanSeePeople bool `json:"canSeePeople"`
	People       []struct {
		Username string `json:"username"`
		Amount   int    `json:"amount"`
		Rank     *int   `json:"rank"`
	} `json:"people"`
}

func (e *groupEnv) createChallenge(token string, body map[string]any, status int) int64 {
	e.t.Helper()
	var out challengeAnswer
	got := e.want("POST", "/api/groups/"+e.group+"/challenges", token, body, status)
	if status == 201 {
		if err := json.Unmarshal([]byte(got), &out); err != nil {
			e.t.Fatal(err)
		}
	}
	return out.Challenge.ID
}

func (e *groupEnv) challenge(token string, id int64) challengeAnswer {
	e.t.Helper()
	var out challengeAnswer
	if err := json.Unmarshal([]byte(e.want("GET", "/api/challenges/"+itoa(id), token, nil, 200)), &out); err != nil {
		e.t.Fatal(err)
	}
	return out
}

// joinChallenge joins token's Chinese workspace with a reviews target.
func (e *groupEnv) joinChallenge(token string, id int64, amount int) {
	e.t.Helper()
	ws := e.libraryWorkspace(token)
	e.want("PUT", "/api/challenges/"+itoa(id)+"/me", token, map[string]any{"workspaceId": ws, "kind": "reviews", "amount": amount}, 204)
}

func TestChallengesWhoCreatesAndWhoSees(t *testing.T) {
	e := newGroupEnv(t)
	start, end := challengeDays(-1, 5)
	body := map[string]any{"name": "Sprint", "start": start, "end": end, "total": map[string]any{"kind": "reviews", "amount": 50}, "ranking": true}
	// A member may not create until the group admins allow it; cat is not in the group.
	e.createChallenge(e.ben, body, 403)
	e.createChallenge(e.cat, body, 404)
	e.want("PUT", "/api/groups/"+e.group+"/challenge-settings", e.ben, map[string]any{"membersCreate": true}, 403)
	e.want("PUT", "/api/groups/"+e.group+"/challenge-settings", e.ann, map[string]any{"membersCreate": true}, 200)
	if got := e.want("GET", "/api/challenges", e.ben, nil, 200); !strings.Contains(got, `"canCreate":true`) {
		t.Errorf("ben's groups %s", got)
	}
	id := e.createChallenge(e.ben, body, 201)
	e.createChallenge(e.ben, map[string]any{"name": "", "start": start, "end": end}, 422)
	e.createChallenge(e.ben, map[string]any{"name": "x", "start": start, "end": end, "owner": 1}, 400)

	// ann (group admin, not joined) sees the people; ben before joining does not.
	if c := e.challenge(e.ben, id); c.CanSeePeople || len(c.People) != 0 || c.Challenge.Me != nil {
		t.Errorf("ben before joining: %+v", c)
	}
	e.joinChallenge(e.ben, id, 10)
	if c := e.challenge(e.ann, id); !c.CanSeePeople || len(c.People) != 1 || c.People[0].Username != "ben" || c.Total == nil || c.Total.Met {
		t.Errorf("ann's view %+v", c)
	}
	c := e.challenge(e.ben, id)
	if !c.CanSeePeople || c.Challenge.Me == nil || c.Challenge.Me.Amount != 0 || c.Challenge.Participants != 1 || !c.Challenge.CanDelete {
		t.Errorf("ben's view %+v", c)
	}
	// cat is not in the group: 404 everywhere.
	e.want("GET", "/api/challenges/"+itoa(id), e.cat, nil, 404)
	e.want("PUT", "/api/challenges/"+itoa(id)+"/me", e.cat, map[string]any{"workspaceId": 1, "kind": "reviews", "amount": 1}, 404)
	// ann joins too: two comparable targets rank.
	e.joinChallenge(e.ann, id, 10)
	if c := e.challenge(e.ben, id); len(c.People) != 2 || c.People[0].Rank == nil || *c.People[0].Rank != 1 {
		t.Errorf("ranking %+v", c.People)
	}
	// Another person's workspace answers 404, a bad target 422.
	annWS := e.libraryWorkspace(e.ann)
	e.want("PUT", "/api/challenges/"+itoa(id)+"/me", e.ben, map[string]any{"workspaceId": annWS, "kind": "reviews", "amount": 1}, 404)
	e.want("PUT", "/api/challenges/"+itoa(id)+"/me", e.ben, map[string]any{"workspaceId": e.libraryWorkspace(e.ben), "kind": "hugs", "amount": 1}, 422)
	// Notices: endsSoon is not due five days ahead; an unknown notice is 422.
	e.want("POST", "/api/challenges/"+itoa(id)+"/seen", e.ben, map[string]any{"notice": "other"}, 422)
	// Leaving, and deleting: only the creator or a group admin.
	e.want("DELETE", "/api/challenges/"+itoa(id)+"/me", e.ben, nil, 204)
	e.want("DELETE", "/api/challenges/"+itoa(id)+"/me", e.ben, nil, 404)
	other := e.createChallenge(e.ann, body, 201)
	e.want("DELETE", "/api/challenges/"+itoa(other), e.ben, nil, 403)
	e.want("DELETE", "/api/challenges/"+itoa(id), e.ann, nil, 204)
	e.want("GET", "/api/challenges/"+itoa(id), e.ben, nil, 404)
}

func TestChallengeNoticeNearTheEnd(t *testing.T) {
	e := newGroupEnv(t)
	start, end := challengeDays(-3, 1)
	id := e.createChallenge(e.ann, map[string]any{"name": "Short", "start": start, "end": end}, 201)
	e.joinChallenge(e.ben, id, 5)
	if c := e.challenge(e.ben, id); c.Challenge.Notice == nil || *c.Challenge.Notice != "endsSoon" {
		t.Fatalf("notice %+v", c.Challenge.Notice)
	}
	e.want("POST", "/api/challenges/"+itoa(id)+"/seen", e.ben, map[string]any{"notice": "endsSoon"}, 204)
	if c := e.challenge(e.ben, id); c.Challenge.Notice != nil {
		t.Errorf("dismissed notice %v", *c.Challenge.Notice)
	}
}

func TestChallengesFollowTheSocialSwitch(t *testing.T) {
	e := newGroupEnv(t)
	start, end := challengeDays(-1, 5)
	id := e.createChallenge(e.ann, map[string]any{"name": "Sprint", "start": start, "end": end}, 201)
	e.joinChallenge(e.ben, id, 5)
	e.joinChallenge(e.ann, id, 5)
	// A second group of ben's denies social: his routes answer 403 and he is out of ann's list.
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
	e.want("GET", "/api/challenges", e.ben, nil, 403)
	if c := e.challenge(e.ann, id); len(c.People) != 1 || c.People[0].Username != "ann" {
		t.Errorf("ann's view with ben switched off: %+v", c.People)
	}
}

// The block probe of the challenge routes (handlers_safety_test.go
// blockProbes): ann has blocked ben; both are in a challenge with the
// block lifted; ben's view across the block leaves ann out.
func init() {
	blockProbes["GET /api/challenges/{id}"] = func(t *testing.T, e *groupEnv) {
		e.want("DELETE", "/api/safety/blocks/"+itoa(e.benID), e.ann, nil, 204)
		start, end := challengeDays(-1, 5)
		id := e.createChallenge(e.ann, map[string]any{"name": "Probe", "start": start, "end": end, "total": map[string]any{"kind": "reviews", "amount": 5}}, 201)
		e.joinChallenge(e.ann, id, 5)
		e.joinChallenge(e.ben, id, 5)
		e.want("POST", "/api/safety/blocks", e.ann, map[string]any{"userId": e.benID}, 204)
		c := e.challenge(e.ben, id)
		for _, p := range c.People {
			if p.Username == "ann" {
				t.Errorf("ann listed across the block: %+v", c.People)
			}
		}
	}
}
