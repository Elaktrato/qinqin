package api_test

import (
	"encoding/json"
	"strings"
	"testing"
)

// The profile routes (#364, docs/contracts/profiles/). groupEnv: ann leads
// Class 3B, ben is a member, cat is in no group.

var profileRoutes = []struct{ method, path string }{
	{"GET", "/api/profile"}, {"PUT", "/api/profile"}, {"PUT", "/api/profile/privacy"},
	{"GET", "/api/profile/preview?as=friend"}, {"GET", "/api/people/1"},
}

func TestProfileRoutesNeedASession(t *testing.T) {
	e := newGroupEnv(t)
	for _, rt := range profileRoutes {
		e.want(rt.method, rt.path, "", nil, 401)
	}
}

type profileAnswer struct {
	Profile struct {
		UserID       int64    `json:"userId"`
		Username     string   `json:"username"`
		Name         string   `json:"name"`
		About        string   `json:"about"`
		Languages    []string `json:"languages"`
		Tint         *int     `json:"tint"`
		Joined       string   `json:"joined"`
		Relation     string   `json:"relation"`
		FriendsSince *string  `json:"friendsSince"`
		Request      *struct {
			ID       int64
			Incoming bool
		} `json:"request"`
		Shared map[string]json.RawMessage `json:"shared"`
		Groups []struct {
			Name string `json:"name"`
		} `json:"groups"`
	} `json:"profile"`
	Privacy            map[string]any `json:"privacy"`
	WorkspaceLanguages []string       `json:"workspaceLanguages"`
}

func (e *groupEnv) profile(token, path string, status int) profileAnswer {
	e.t.Helper()
	var out profileAnswer
	got := e.want("GET", path, token, nil, status)
	if status == 200 {
		if err := json.Unmarshal([]byte(got), &out); err != nil {
			e.t.Fatal(err)
		}
	}
	return out
}

func privacyBody(about, streak, goal, week, course string, groupRequests bool) map[string]any {
	return map[string]any{"about": about, "streak": streak, "goal": goal, "week": week, "course": course, "groupRequests": groupRequests}
}

func TestOwnProfileAndItsFields(t *testing.T) {
	e := newGroupEnv(t)
	me := e.profile(e.ben, "/api/profile", 200)
	if me.Profile.Relation != "self" || me.Profile.Username != "ben" || me.Privacy["about"] != "me" || me.Privacy["groupRequests"] != true {
		t.Errorf("ben's own profile %+v", me)
	}
	if me.Profile.Shared["streak"] == nil || string(me.Profile.Shared["streak"]) == "null" {
		t.Errorf("ben does not see his own streak: %s", me.Profile.Shared["streak"])
	}
	if len(me.Profile.Groups) != 1 || me.Profile.Groups[0].Name != "Class 3B" {
		t.Errorf("ben's groups %+v", me.Profile.Groups)
	}
	langs := me.WorkspaceLanguages
	body := map[string]any{"name": " Ben ", "about": "Reading slowly.", "tint": 2, "languages": langs}
	got := e.want("PUT", "/api/profile", e.ben, body, 200)
	if !strings.Contains(got, `"name":"Ben"`) || !strings.Contains(got, `"tint":2`) {
		t.Errorf("saved %s", got)
	}
	e.want("PUT", "/api/profile", e.ben, map[string]any{"name": "x", "about": "", "languages": []string{"xx"}}, 422)
	e.want("PUT", "/api/profile", e.ben, map[string]any{"name": strings.Repeat("a", 41), "about": "", "languages": []string{}}, 422)
	e.want("PUT", "/api/profile", e.ben, map[string]any{"name": "x", "about": "", "tint": 4, "languages": []string{}}, 422)
	e.want("PUT", "/api/profile", e.ben, map[string]any{"name": "x"}, 422)
	e.want("PUT", "/api/profile", e.ben, map[string]any{"name": "x", "about": "", "languages": []string{}, "bio": ""}, 400)
	// The privacy table: every member, known audiences only.
	e.want("PUT", "/api/profile/privacy", e.ben, privacyBody("everyone", "friends", "me", "groups", "me", false), 200)
	e.want("PUT", "/api/profile/privacy", e.ben, privacyBody("all", "friends", "me", "groups", "me", false), 422)
	e.want("PUT", "/api/profile/privacy", e.ben, map[string]any{"about": "me"}, 422)
	if p := e.profile(e.ben, "/api/profile", 200).Privacy; p["about"] != "everyone" || p["week"] != "groups" || p["groupRequests"] != false {
		t.Errorf("privacy after save %+v", p)
	}
	e.want("GET", "/api/profile/preview?as=everyone", e.ben, nil, 400)
}

func TestAPersonSeesOnlyWhatTheAudienceAllows(t *testing.T) {
	e := newGroupEnv(t)
	e.want("PUT", "/api/profile", e.ben, map[string]any{"name": "Ben", "about": "Hi", "languages": []string{}}, 200)
	// Nobody can open a profile by an id alone: cat is not linked to ben.
	e.profile(e.cat, "/api/people/"+itoa(e.benID), 404)
	e.profile(e.cat, "/api/people/999999", 404)
	// ann leads ben's group: she opens his profile, and by default sees
	// nothing but his user name.
	p := e.profile(e.ann, "/api/people/"+itoa(e.benID), 200)
	if p.Profile.Relation != "group" || p.Profile.Name != "" || p.Profile.About != "" || p.Profile.Joined != "" ||
		string(p.Profile.Shared["streak"]) != "null" {
		t.Errorf("ann sees by default %+v", p.Profile)
	}
	if len(p.Profile.Groups) != 1 {
		t.Errorf("groups ann and ben share %+v", p.Profile.Groups)
	}
	// Friends and groups: ann sees the about part; friends only: the streak
	// stays hidden from her.
	e.want("PUT", "/api/profile/privacy", e.ben, privacyBody("groups", "friends", "me", "me", "me", true), 200)
	p = e.profile(e.ann, "/api/people/"+itoa(e.benID), 200)
	if p.Profile.Name != "Ben" || p.Profile.About != "Hi" || string(p.Profile.Shared["streak"]) != "null" {
		t.Errorf("ann with about groups, streak friends %+v", p.Profile)
	}
	// cat befriends ben: a friend sees the streak and the about part.
	e.befriend(e.cat, e.ben, "ben")
	p = e.profile(e.cat, "/api/people/"+itoa(e.benID), 200)
	if p.Profile.Relation != "friend" || p.Profile.FriendsSince == nil || string(p.Profile.Shared["streak"]) == "null" || p.Profile.Name != "Ben" {
		t.Errorf("cat as a friend %+v", p.Profile)
	}
	// The preview shows the owner what each relation sees.
	pv := e.profile(e.ben, "/api/profile/preview?as=requester", 200)
	if pv.Profile.Relation != "requester" || pv.Profile.Name != "" || string(pv.Profile.Shared["streak"]) != "null" || len(pv.Profile.Groups) != 0 {
		t.Errorf("preview as a requester %+v", pv.Profile)
	}
	pv = e.profile(e.ben, "/api/profile/preview?as=friend", 200)
	if pv.Profile.Name != "Ben" || string(pv.Profile.Shared["streak"]) == "null" {
		t.Errorf("preview as a friend %+v", pv.Profile)
	}
}

func TestARequesterSeesOnlyEveryoneParts(t *testing.T) {
	e := newGroupEnv(t)
	e.want("PUT", "/api/profile", e.cat, map[string]any{"name": "Cat", "about": "", "languages": []string{}}, 200)
	e.want("POST", "/api/friend-requests", e.cat, map[string]any{"name": "ben"}, 202)
	p := e.profile(e.ben, "/api/people/"+itoa(e.catID), 200)
	if p.Profile.Relation != "requester" || p.Profile.Request == nil || !p.Profile.Request.Incoming || p.Profile.Name != "" {
		t.Errorf("ben sees the requester %+v", p.Profile)
	}
	e.want("PUT", "/api/profile/privacy", e.cat, privacyBody("everyone", "groups", "me", "me", "me", true), 200)
	p = e.profile(e.ben, "/api/people/"+itoa(e.catID), 200)
	if p.Profile.Name != "Cat" || string(p.Profile.Shared["streak"]) != "null" {
		t.Errorf("ben sees with about everyone %+v", p.Profile)
	}
	// The sender sees the recipient's profile too, with the outgoing request.
	q := e.profile(e.cat, "/api/people/"+itoa(e.benID), 200)
	if q.Profile.Request == nil || q.Profile.Request.Incoming {
		t.Errorf("cat sees her own request %+v", q.Profile.Request)
	}
}

func TestFriendSharingSwitchesKeepTheWiderAudience(t *testing.T) {
	e := newGroupEnv(t)
	e.want("PUT", "/api/profile/privacy", e.ben, privacyBody("me", "everyone", "me", "me", "me", true), 200)
	e.want("PUT", "/api/friends/sharing", e.ben, map[string]any{"streak": true, "goal": true, "week": false, "course": false}, 200)
	p := e.profile(e.ben, "/api/profile", 200).Privacy
	if p["streak"] != "everyone" || p["goal"] != "friends" || p["week"] != "me" {
		t.Errorf("privacy after the switches %+v", p)
	}
	if f := e.friends(e.ben); f.Sharing["streak"] != true || f.Sharing["goal"] != true || f.Sharing["week"] != false {
		t.Errorf("friends sharing %+v", f.Sharing)
	}
}

func TestGroupRequestsOffHidesFromCandidates(t *testing.T) {
	e := newGroupEnv(t)
	if got := e.want("GET", "/api/friends/candidates", e.ann, nil, 200); !strings.Contains(got, `"ben"`) {
		t.Fatalf("ann's candidates %s", got)
	}
	e.want("PUT", "/api/profile/privacy", e.ben, privacyBody("me", "me", "me", "me", "me", false), 200)
	if got := e.want("GET", "/api/friends/candidates", e.ann, nil, 200); strings.Contains(got, `"ben"`) {
		t.Errorf("ben still offered: %s", got)
	}
	e.want("POST", "/api/friend-requests", e.ann, map[string]any{"userId": e.benID}, 404)
	// By exact user name he can still be asked.
	e.want("POST", "/api/friend-requests", e.ann, map[string]any{"name": "ben"}, 202)
	if in := e.friends(e.ben).Incoming; len(in) != 1 {
		t.Errorf("ben's incoming %+v", in)
	}
}

func init() {
	// ann has blocked ben; ben is a member of the group ann leads.
	blockProbes["GET /api/people/{id}"] = func(t *testing.T, e *groupEnv) {
		e.want("GET", "/api/people/"+itoa(e.annID), e.ben, nil, 404)
		e.want("GET", "/api/people/"+itoa(e.benID), e.ann, nil, 404)
	}
}
