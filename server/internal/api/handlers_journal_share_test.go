package api_test

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/lang"
)

func shareAtoi(t *testing.T, s string) int64 {
	t.Helper()
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// Journal sharing (#59, docs/contracts/journal-sharing/). groupEnv: ann
// leads Class 3B, ben is a member, cat is in no group.

const shareText = "Ich habe gestern ins Kino gegangen."

var shareRoutes = []struct{ method, path string }{
	{"GET", "/api/journal/entries/e1/share?workspace=1"}, {"PUT", "/api/journal/entries/e1/share?workspace=1"},
	{"DELETE", "/api/journal/entries/e1/share?workspace=1"}, {"GET", "/api/journal/shared"}, {"GET", "/api/journal/shared/1"},
	{"POST", "/api/journal/shared/1/comments"}, {"POST", "/api/journal/shared/1/corrections"},
	{"PUT", "/api/journal/shared/1/corrections/1"}, {"DELETE", "/api/journal/shared/1/comments/1"},
	{"GET", "/api/journal/shared/notices"}, {"POST", "/api/journal/shared/notices/seen"},
}

func TestJournalShareRoutesNeedASession(t *testing.T) {
	e := newGroupEnv(t)
	for _, rt := range shareRoutes {
		e.want(rt.method, rt.path, "", nil, 401)
	}
}

// writeEntry writes e1 into token's first workspace; answers the workspace.
func (e *groupEnv) writeEntry(token string) string {
	e.t.Helper()
	var ws string
	if list := listWorkspaces(e.t, e.url, token); len(list) > 0 {
		ws = itoa(list[0].ID)
	} else {
		lang.Register(lang.Zh{})
		ws = itoa(newWorkspace(e.t, e.url, token, "zh", "Chinesisch"))
	}
	e.want("PUT", "/api/journal/entries/e1?workspace="+ws, token, map[string]any{"date": "2026-12-01", "title": "Kino", "text": shareText, "source": "typed"}, 200)
	return ws
}

type shareAnswer struct {
	Share *struct {
		ID     int64 `json:"id"`
		People []struct {
			Username string `json:"username"`
		} `json:"people"`
		Groups []struct {
			Name string `json:"name"`
		} `json:"groups"`
	} `json:"share"`
}

func (e *groupEnv) shareEntry(token, ws string, people []int64, groups []string, status int) shareAnswer {
	e.t.Helper()
	g := []int64{}
	if people == nil {
		people = []int64{}
	}
	for _, id := range groups {
		g = append(g, shareAtoi(e.t, id))
	}
	var out shareAnswer
	body := e.want("PUT", "/api/journal/entries/e1/share?workspace="+ws, token, map[string]any{"people": people, "groups": g}, status)
	if status == 200 {
		if err := json.Unmarshal([]byte(body), &out); err != nil {
			e.t.Fatal(err)
		}
	}
	return out
}

type sharedView struct {
	ID          int64  `json:"id"`
	Mine        bool   `json:"mine"`
	Text        string `json:"text"`
	TextHash    string `json:"textHash"`
	Corrections []struct {
		ID         int64  `json:"id"`
		Status     string `json:"status"`
		Annotation struct {
			ID, Quote, Prefix, Suffix, Correction, Explanation, Kind string
		} `json:"annotation"`
		Replies []struct {
			Text string `json:"text"`
		} `json:"replies"`
	} `json:"corrections"`
	Comments []struct {
		ID     int64  `json:"id"`
		Text   string `json:"text"`
		Author struct {
			Username string `json:"username"`
		} `json:"author"`
	} `json:"comments"`
}

func (e *groupEnv) sharedEntry(token string, id int64) sharedView {
	e.t.Helper()
	var out sharedView
	if err := json.Unmarshal([]byte(e.want("GET", "/api/journal/shared/"+itoa(id), token, nil, 200)), &out); err != nil {
		e.t.Fatal(err)
	}
	return out
}

func TestSharingAnEntryWithTheGroupAndAFriend(t *testing.T) {
	e := newGroupEnv(t)
	ws := e.writeEntry(e.ann)
	// cat is nobody to ann: 404, like an unknown person.
	e.shareEntry(e.ann, ws, []int64{e.catID}, nil, 404)
	e.befriend(e.ann, e.cat, "cat")
	sh := e.shareEntry(e.ann, ws, []int64{e.catID}, []string{e.group}, 200).Share
	if sh == nil || len(sh.People) != 1 || sh.People[0].Username != "cat" || len(sh.Groups) != 1 {
		t.Fatalf("share = %+v", sh)
	}
	// ben (a group member) and cat (a friend) see it; root does not.
	for _, tok := range []string{e.ben, e.cat} {
		if got := e.want("GET", "/api/journal/shared", tok, nil, 200); !strings.Contains(got, `"title":"Kino"`) {
			t.Errorf("not listed: %s", got)
		}
	}
	e.want("GET", "/api/journal/shared/"+itoa(sh.ID), e.root, nil, 404)
	if v := e.sharedEntry(e.ben, sh.ID); v.Text != shareText || v.Mine {
		t.Errorf("ben's view = %+v", v)
	}
	// Both got a notice.
	if got := e.want("GET", "/api/journal/shared/notices", e.ben, nil, 200); !strings.Contains(got, `"what":"shared"`) || !strings.Contains(got, `"username":"ann"`) {
		t.Errorf("ben's notices: %s", got)
	}
	e.want("POST", "/api/journal/shared/notices/seen", e.ben, map[string]any{}, 204)
	if got := e.want("GET", "/api/journal/shared/notices", e.ben, nil, 200); got != `{"notices":[]}`+"\n" && got != `{"notices":[]}` {
		t.Errorf("after seen: %s", got)
	}
	// Revoking ends it for everyone.
	e.want("DELETE", "/api/journal/entries/e1/share?workspace="+ws, e.ann, nil, 204)
	e.want("GET", "/api/journal/shared/"+itoa(sh.ID), e.ben, nil, 404)
	e.want("DELETE", "/api/journal/entries/e1/share?workspace="+ws, e.ann, nil, 404)
}

func TestPeerCorrectionsCommentsAndDecisions(t *testing.T) {
	e := newGroupEnv(t)
	ws := e.writeEntry(e.ann)
	id := e.shareEntry(e.ann, ws, nil, []string{e.group}, 200).Share.ID
	v := e.sharedEntry(e.ben, id)
	corr := map[string]any{"start": 4, "end": 8, "textHash": v.TextHash, "correction": "bin", "explanation": "gehen takes sein", "kind": "mistake"}
	e.want("POST", "/api/journal/shared/"+itoa(id)+"/corrections", e.ben, corr, 201)
	stale := map[string]any{"start": 4, "end": 8, "textHash": "fnv1a64:0000000000000000", "correction": "bin", "explanation": "", "kind": "mistake"}
	if got := e.want("POST", "/api/journal/shared/"+itoa(id)+"/corrections", e.ben, stale, 409); !strings.Contains(got, "entry_changed") {
		t.Errorf("stale: %s", got)
	}
	e.want("POST", "/api/journal/shared/"+itoa(id)+"/corrections", e.ann, corr, 422) // not one's own
	e.want("POST", "/api/journal/shared/"+itoa(id)+"/comments", e.ben, map[string]any{"text": "Schön!"}, 201)
	v = e.sharedEntry(e.ann, id)
	if !v.Mine || len(v.Corrections) != 1 || len(v.Comments) != 1 {
		t.Fatalf("ann's view = %+v", v)
	}
	a := v.Corrections[0].Annotation
	if a.Quote != "habe" || a.Prefix != "Ich " || a.Suffix != " gestern" || a.Correction != "bin" || a.Kind != "mistake" || v.Corrections[0].Status != "open" {
		t.Errorf("annotation = %+v", a)
	}
	cid := itoa(v.Corrections[0].ID)
	// ann reports ben's comment (#329's registry knows the kind); a moderator sees it.
	e.want("POST", "/api/safety/reports", e.ann, map[string]any{"target": map[string]any{"kind": "journalComment", "id": v.Comments[0].ID}, "reason": "spam"}, 202)
	if got := e.want("GET", "/api/admin/reports", e.root, nil, 200); !strings.Contains(got, `"journalComment"`) {
		t.Errorf("report not queued: %s", got)
	}
	// ann replies, then accepts; ben cannot decide.
	e.want("POST", "/api/journal/shared/"+itoa(id)+"/comments", e.ann, map[string]any{"text": "Danke!", "replyTo": v.Corrections[0].ID}, 201)
	e.want("PUT", "/api/journal/shared/"+itoa(id)+"/corrections/"+cid, e.ben, map[string]any{"status": "accepted"}, 404)
	e.want("PUT", "/api/journal/shared/"+itoa(id)+"/corrections/"+cid, e.ann, map[string]any{"status": "accepted"}, 200)
	v = e.sharedEntry(e.ben, id)
	if v.Corrections[0].Status != "accepted" || len(v.Corrections[0].Replies) != 1 {
		t.Errorf("after decision: %+v", v.Corrections[0])
	}
	if got := e.want("GET", "/api/journal/shared/notices", e.ann, nil, 200); !strings.Contains(got, `"what":"correction"`) || !strings.Contains(got, `"what":"comment"`) {
		t.Errorf("ann's notices: %s", got)
	}
	if got := e.want("GET", "/api/journal/shared/notices", e.ben, nil, 200); !strings.Contains(got, `"what":"accepted"`) || !strings.Contains(got, `"what":"reply"`) {
		t.Errorf("ben's notices: %s", got)
	}
	// ben deletes his comment; cat (not in the audience) cannot touch it.
	comment := itoa(v.Comments[0].ID)
	e.want("DELETE", "/api/journal/shared/"+itoa(id)+"/comments/"+comment, e.cat, nil, 404)
	e.want("DELETE", "/api/journal/shared/"+itoa(id)+"/comments/"+comment, e.ben, nil, 204)
	// Deleting the entry ends the share.
	e.want("DELETE", "/api/journal/entries/e1?workspace="+ws, e.ann, nil, 204)
	e.want("GET", "/api/journal/shared/"+itoa(id), e.ben, nil, 404)
}

func TestJournalSharesAreIsolatedBetweenUsers(t *testing.T) {
	e := newGroupEnv(t)
	wsA := e.writeEntry(e.ann)
	id := e.shareEntry(e.ann, wsA, nil, []string{e.group}, 200).Share.ID
	// cat is in no group: every route about ann's share is 404.
	e.want("GET", "/api/journal/shared/"+itoa(id), e.cat, nil, 404)
	e.want("POST", "/api/journal/shared/"+itoa(id)+"/comments", e.cat, map[string]any{"text": "x"}, 404)
	// ann's workspace is not cat's; cat's own entry is not ann's.
	e.want("GET", "/api/journal/entries/e1/share?workspace="+wsA, e.cat, nil, 404)
	wsC := e.writeEntry(e.cat)
	e.want("GET", "/api/journal/entries/e1/share?workspace="+wsC, e.cat, nil, 200)
	e.want("PUT", "/api/journal/entries/e1/share?workspace="+wsC, e.cat, map[string]any{"people": []int64{}, "groups": []int64{shareAtoi(t, e.group)}}, 404) // not cat's group
	if got := e.want("GET", "/api/journal/shared", e.cat, nil, 200); strings.Contains(got, "Kino\",\"date\"") && strings.Contains(got, `"username":"ann"`) {
		t.Errorf("cat lists ann's share: %s", got)
	}
}

// The block probes of the journal sharing routes (handlers_safety_test.go
// blockProbes): ann has blocked ben. annShares lifts the block, makes sure
// ann shares e1 with the class (ben is a member) and puts the block back.
func init() {
	shares := map[*groupEnv]int64{}
	annShares := func(t *testing.T, e *groupEnv) int64 {
		if id, ok := shares[e]; ok {
			return id
		}
		e.want("DELETE", "/api/safety/blocks/"+itoa(e.benID), e.ann, nil, 204)
		ws := e.writeEntry(e.ann)
		id := e.shareEntry(e.ann, ws, nil, []string{e.group}, 200).Share.ID
		e.want("POST", "/api/safety/blocks", e.ann, map[string]any{"userId": e.benID}, 204)
		shares[e] = id
		return id
	}
	blockProbes["PUT /api/journal/entries/{id}/share"] = func(t *testing.T, e *groupEnv) {
		e.want("DELETE", "/api/safety/blocks/"+itoa(e.benID), e.ann, nil, 204)
		if f := e.friends(e.ben); len(f.Friends) == 0 {
			e.befriend(e.ben, e.ann, "ann")
		}
		e.want("POST", "/api/safety/blocks", e.ann, map[string]any{"userId": e.benID}, 204)
		ws := e.writeEntry(e.ben)
		e.shareEntry(e.ben, ws, []int64{e.annID}, nil, 404)
	}
	blockProbes["GET /api/journal/shared"] = func(t *testing.T, e *groupEnv) {
		annShares(t, e)
		if got := e.want("GET", "/api/journal/shared", e.ben, nil, 200); strings.Contains(got, `"withMe":[{`) {
			t.Errorf("ann's share listed across the block: %s", got)
		}
	}
	blockProbes["GET /api/journal/shared/{id}"] = func(t *testing.T, e *groupEnv) {
		e.want("GET", "/api/journal/shared/"+itoa(annShares(t, e)), e.ben, nil, 404)
	}
	blockProbes["POST /api/journal/shared/{id}/comments"] = func(t *testing.T, e *groupEnv) {
		e.want("POST", "/api/journal/shared/"+itoa(annShares(t, e))+"/comments", e.ben, map[string]any{"text": "hi"}, 404)
	}
	blockProbes["POST /api/journal/shared/{id}/corrections"] = func(t *testing.T, e *groupEnv) {
		body := map[string]any{"start": 4, "end": 8, "textHash": "fnv1a64:0000000000000000", "correction": "bin", "explanation": "", "kind": "mistake"}
		e.want("POST", "/api/journal/shared/"+itoa(annShares(t, e))+"/corrections", e.ben, body, 404)
	}
	blockProbes["GET /api/journal/shared/notices"] = func(t *testing.T, e *groupEnv) {
		annShares(t, e) // ben got a "shared" notice before the block
		if got := e.want("GET", "/api/journal/shared/notices", e.ben, nil, 200); strings.Contains(got, `"username":"ann"`) {
			t.Errorf("a notice crossed the block: %s", got)
		}
	}
}
