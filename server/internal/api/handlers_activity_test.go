package api_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// The group activity feed (#335, docs/contracts/activity-feed/).

type feedItem struct {
	ID        string `json:"id"`
	UserID    int64  `json:"userId"`
	Kind      string `json:"kind"`
	Reactions int    `json:"reactions"`
	Reacted   bool   `json:"reacted"`
}

// seenMilestone writes a seen milestone row of user's (reached today, by
// the real clock: the feed's window follows the server's date).
func (e *groupEnv) seenMilestone(user int64, id string) string {
	e.t.Helper()
	var ws int64
	if err := e.db.QueryRow(`SELECT id FROM workspaces WHERE user_id = ? ORDER BY id LIMIT 1`, user).Scan(&ws); err != nil {
		res, err := e.db.Exec(`INSERT INTO workspaces (user_id, language, name, settings, updated_at) VALUES (?, 'ja', '', '{}', '2026-01-01T00:00:00Z')`, user)
		if err != nil {
			e.t.Fatal(err)
		}
		ws, _ = res.LastInsertId()
	}
	day := time.Now().UTC().Format(time.DateOnly)
	data, _ := json.Marshal(map[string]any{"version": 1, "id": id, "seenAt": day + "T00:00:00Z", "reachedDay": day})
	if _, err := e.db.Exec(`INSERT OR REPLACE INTO keyed_rows (user_id, workspace_id, key, data, version, updated_at, modified_at) VALUES (?, ?, ?, ?, 1, 't', 't')`,
		user, ws, "milestone:"+id, string(data)); err != nil {
		e.t.Fatal(err)
	}
	return "m:" + itoa(ws) + ":" + id
}

func (e *groupEnv) shareActivity(token string, kinds map[string]bool, groups ...string) {
	e.t.Helper()
	ids := []int64{}
	for _, g := range groups {
		ids = append(ids, shareAtoi(e.t, g))
	}
	e.want("PUT", "/api/activity/sharing", token, map[string]any{"kinds": kinds, "groups": ids}, 200)
}

func (e *groupEnv) feed(token string) []feedItem {
	e.t.Helper()
	var out struct {
		Items []feedItem `json:"items"`
	}
	if err := json.Unmarshal([]byte(e.want("GET", "/api/groups/"+e.group+"/activity", token, nil, 200)), &out); err != nil {
		e.t.Fatal(err)
	}
	return out.Items
}

func hasItem(items []feedItem, id string) bool {
	for _, it := range items {
		if it.ID == id {
			return true
		}
	}
	return false
}

func TestActivityRoutesNeedASession(t *testing.T) {
	e := newGroupEnv(t)
	for _, r := range [][2]string{
		{"GET", "/api/activity/sharing"}, {"PUT", "/api/activity/sharing"},
		{"GET", "/api/groups/" + e.group + "/activity"}, {"GET", "/api/groups/" + e.group + "/activity/preview"},
		{"PUT", "/api/groups/" + e.group + "/activity/reaction"},
	} {
		e.want(r[0], r[1], "", nil, 401)
	}
}

func TestActivityFeedOptInAndTwoUsers(t *testing.T) {
	e := newGroupEnv(t)
	item := e.seenMilestone(e.benID, "streak:7")
	// Defaults: everything off, nothing in the feed.
	if got := e.want("GET", "/api/activity/sharing", e.ben, nil, 200); !strings.Contains(got, `"streak":false`) || !strings.Contains(got, `"groups":[]`) {
		t.Errorf("default sharing %s", got)
	}
	if hasItem(e.feed(e.ann), item) {
		t.Fatal("listed before opting in")
	}
	// The preview shows it to ben anyway (every kind, as the group would see it).
	if got := e.want("GET", "/api/groups/"+e.group+"/activity/preview", e.ben, nil, 200); !strings.Contains(got, item) {
		t.Errorf("preview %s", got)
	}
	e.shareActivity(e.ben, map[string]bool{"streak": true}, e.group)
	if !hasItem(e.feed(e.ann), item) {
		t.Fatal("not listed after opting in")
	}
	// cat is in no group and cannot share with this one or read it.
	e.want("PUT", "/api/activity/sharing", e.cat, map[string]any{"kinds": map[string]bool{"streak": true}, "groups": []int64{shareAtoi(t, e.group)}}, 422)
	e.want("GET", "/api/groups/"+e.group+"/activity", e.cat, nil, 404)
	e.want("PUT", "/api/groups/"+e.group+"/activity/reaction", e.cat, map[string]any{"userId": e.benID, "item": item, "reacted": true}, 404)
	// One reaction per person; not on one's own; unknown items are 404.
	for i := 0; i < 2; i++ {
		if got := e.want("PUT", "/api/groups/"+e.group+"/activity/reaction", e.ann, map[string]any{"userId": e.benID, "item": item, "reacted": true}, 200); !strings.Contains(got, `"reactions":1`) || !strings.Contains(got, `"reacted":true`) {
			t.Errorf("react %s", got)
		}
	}
	e.want("PUT", "/api/groups/"+e.group+"/activity/reaction", e.ben, map[string]any{"userId": e.benID, "item": item, "reacted": true}, 422)
	e.want("PUT", "/api/groups/"+e.group+"/activity/reaction", e.ann, map[string]any{"userId": e.benID, "item": "m:1:streak:100", "reacted": true}, 404)
	e.want("PUT", "/api/groups/"+e.group+"/activity/reaction", e.ann, map[string]any{"userId": e.benID, "item": item}, 400)
	// Switched off again: gone.
	e.shareActivity(e.ben, map[string]bool{"streak": false}, e.group)
	if hasItem(e.feed(e.ann), item) {
		t.Fatal("listed after switching off")
	}
}

func TestActivityFeedNeedsTheShareActivityPermission(t *testing.T) {
	e := newGroupEnv(t)
	item := e.seenMilestone(e.annID, "streak:30")
	e.shareActivity(e.ann, map[string]bool{"streak": true}, e.group)
	// A second group denies shareActivity for ann: her items leave ben's feed.
	other := e.want("POST", "/api/admin/groups", e.root, map[string]any{"name": "Denied"}, 201)
	var g struct {
		Group struct {
			ID int64 `json:"id"`
		} `json:"group"`
	}
	json.Unmarshal([]byte(other), &g)
	e.want("PUT", "/api/admin/groups/"+itoa(g.Group.ID)+"/members/"+itoa(e.annID), e.root, map[string]any{"role": "member"}, 201)
	e.want("PUT", "/api/admin/groups/"+itoa(g.Group.ID)+"/permissions", e.root, map[string]any{"values": map[string]string{"shareActivity": "deny"}}, 200)
	e.want("GET", "/api/activity/sharing", e.ann, nil, 403)
	if hasItem(e.feed(e.ben), item) {
		t.Error("a denied author's item is listed")
	}
}

func init() {
	items := map[*groupEnv]string{}
	// ann has blocked ben; annItem is ann's shared streak in the group.
	annItem := func(t *testing.T, e *groupEnv) string {
		if id, ok := items[e]; ok {
			return id
		}
		id := e.seenMilestone(e.annID, "streak:14")
		e.shareActivity(e.ann, map[string]bool{"streak": true}, e.group)
		items[e] = id
		return id
	}
	blockProbes["GET /api/groups/{id}/activity"] = func(t *testing.T, e *groupEnv) {
		id := annItem(t, e)
		if hasItem(e.feed(e.ben), id) {
			t.Errorf("ann's item listed for ben across the block")
		}
	}
	blockProbes["PUT /api/groups/{id}/activity/reaction"] = func(t *testing.T, e *groupEnv) {
		e.want("PUT", "/api/groups/"+e.group+"/activity/reaction", e.ben, map[string]any{"userId": e.annID, "item": annItem(t, e), "reacted": true}, 404)
	}
}
