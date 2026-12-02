package api_test

import (
	"encoding/json"
	"strings"
	"testing"
)

// The announcement routes end to end (#320): ann is the class's group admin,
// ben its member, cat in no group. The cross-group refusals per route are
// in the authorization matrix; the audience rules in
// internal/announcements and contract_announcements_test.go.

type announcementList struct {
	Announcements []struct {
		ID        int64  `json:"id"`
		Title     string `json:"title"`
		Active    bool   `json:"active"`
		Dismissed bool   `json:"dismissed"`
		Group     *struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
		} `json:"group"`
		Author any `json:"author"`
	} `json:"announcements"`
}

func (e *groupEnv) list(token, path string) announcementList {
	e.t.Helper()
	var out announcementList
	if err := json.Unmarshal([]byte(e.want("GET", path, token, nil, 200)), &out); err != nil {
		e.t.Fatal(err)
	}
	return out
}

func (l announcementList) titles() string {
	var out []string
	for _, a := range l.Announcements {
		s := a.Title
		if a.Dismissed {
			s += "*"
		}
		out = append(out, s)
	}
	return strings.Join(out, ",")
}

func idOf(t *testing.T, body, key string) string {
	t.Helper()
	var out map[string]struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal([]byte(body), &out); err != nil || out[key].ID == 0 {
		t.Fatalf("no %s id in %s", key, body)
	}
	return itoa(out[key].ID)
}

func TestAnnouncementRoutesNeedASession(t *testing.T) {
	e := newGroupEnv(t)
	for _, c := range []struct{ method, path string }{
		{"GET", "/api/announcements"},
		{"POST", "/api/announcements/1/dismiss"},
		{"GET", "/api/groups/" + e.group + "/announcements"},
		{"POST", "/api/groups/" + e.group + "/announcements"},
		{"PATCH", "/api/groups/" + e.group + "/announcements/1"},
		{"DELETE", "/api/groups/" + e.group + "/announcements/1"},
	} {
		if got := e.want(c.method, c.path, "", map[string]any{}, 401); !strings.Contains(got, `"unauthorized"`) {
			t.Errorf("%s %s anonymous: %s", c.method, c.path, got)
		}
	}
	// The admin routes refuse an anonymous caller like every admin route (403).
	e.want("GET", "/api/admin/announcements", "", nil, 403)
	e.want("POST", "/api/admin/announcements", "", map[string]any{}, 403)
	// The sign-in page's list is public.
	e.want("GET", "/api/announcements/public", "", nil, 200)
}

func TestAnnouncementsEndToEnd(t *testing.T) {
	e := newGroupEnv(t)
	everyone := e.want("POST", "/api/admin/announcements", e.root, map[string]any{"audience": "all", "severity": "important", "lang": "en", "title": "Maintenance", "body": "Sunday 8-9",
		"translations": []map[string]string{{"lang": "de", "title": "Wartung", "body": "Sonntag 8-9"}}}, 201)
	evID := idOf(t, everyone, "announcement")
	e.want("POST", "/api/admin/announcements", e.root, map[string]any{"audience": "groups", "groupIds": []int{int(atoi(t, e.group))}, "severity": "info", "lang": "en", "title": "Class", "body": "For the class"}, 201)
	own := e.want("POST", "/api/groups/"+e.group+"/announcements", e.ann, map[string]any{"severity": "info", "lang": "en", "title": "Homework", "body": "Page 12 https://example.org/p12"}, 201)
	ownID := idOf(t, own, "announcement")
	if !strings.Contains(own, `"author":{"id":`+itoa(e.annID)) || !strings.Contains(own, `"audience":"groups"`) {
		t.Errorf("a group's own: %s", own)
	}

	// Readers see their audience only; never the author.
	if got := e.list(e.ben, "/api/announcements"); got.titles() != "Homework,Class,Maintenance" {
		t.Errorf("ben sees %s", got.titles())
	} else if got.Announcements[0].Group == nil || got.Announcements[0].Group.Name != "Class 3B" || got.Announcements[2].Group != nil || got.Announcements[0].Author != nil {
		t.Errorf("ben's sources: %+v", got.Announcements)
	}
	if got := e.list(e.cat, "/api/announcements"); got.titles() != "Maintenance" {
		t.Errorf("cat sees %s", got.titles())
	}
	if strings.Contains(e.want("GET", "/api/announcements", e.ben, nil, 200), `"author"`) {
		t.Error("a reader's list names the author")
	}

	// Dismissal is per user; another group's answers 404.
	e.want("POST", "/api/announcements/"+evID+"/dismiss", e.ben, nil, 204)
	if got := e.list(e.ben, "/api/announcements"); got.titles() != "Homework,Class,Maintenance*" {
		t.Errorf("ben after dismissing: %s", got.titles())
	}
	if got := e.list(e.ann, "/api/announcements"); got.titles() != "Homework,Class,Maintenance" {
		t.Errorf("ann after ben dismissed: %s", got.titles())
	}
	e.want("POST", "/api/announcements/"+ownID+"/dismiss", e.cat, nil, 404)
	e.want("POST", "/api/announcements/abc/dismiss", e.cat, nil, 404)

	// The sign-in page: the important one to everyone.
	if got := e.want("GET", "/api/announcements/public", "", nil, 200); !strings.Contains(got, "Maintenance") || strings.Contains(got, "Homework") || strings.Contains(got, "Class") {
		t.Errorf("public: %s", got)
	}

	// The group admin manages the group's own, not the server's; a member
	// gets 403; email is the server admin's.
	e.want("PATCH", "/api/groups/"+e.group+"/announcements/"+ownID, e.ann, map[string]any{"title": "Homework (updated)"}, 200)
	e.want("PATCH", "/api/groups/"+e.group+"/announcements/"+evID, e.ann, map[string]any{"title": "x"}, 404)
	e.want("PATCH", "/api/groups/"+e.group+"/announcements/"+ownID, e.ben, map[string]any{"title": "x"}, 403)
	e.want("POST", "/api/groups/"+e.group+"/announcements", e.ann, map[string]any{"severity": "info", "lang": "en", "title": "t", "body": "b", "email": true}, 422)
	e.want("POST", "/api/groups/"+e.group+"/announcements", e.ann, map[string]any{"severity": "info", "lang": "en", "title": "t", "body": "b", "audience": "all"}, 422)
	e.want("POST", "/api/groups/"+e.group+"/announcements", e.ann, map[string]any{"severity": "info", "lang": "en", "title": "t", "body": "b", "html": "<b>"}, 400)
	if got := e.list(e.ann, "/api/groups/"+e.group+"/announcements"); got.titles() != "Homework (updated)" {
		t.Errorf("the group's own: %s", got.titles())
	}
	e.want("GET", "/api/admin/announcements", e.ann, nil, 403)

	// Email needs a mail server.
	e.want("POST", "/api/admin/announcements", e.root, map[string]any{"audience": "all", "severity": "info", "lang": "en", "title": "t", "body": "b", "email": true}, 409)

	// The server admin sees and deletes everything.
	all := e.want("GET", "/api/admin/announcements", e.root, nil, 200)
	if strings.Count(all, `"startsAt"`) != 3 || !strings.Contains(all, `"mail":false`) {
		t.Errorf("admin list: %s", all)
	}
	e.want("DELETE", "/api/admin/announcements/"+ownID, e.root, nil, 204)
	e.want("DELETE", "/api/groups/"+e.group+"/announcements/"+ownID, e.ann, nil, 404)
	if got := e.list(e.ben, "/api/announcements"); got.titles() != "Class,Maintenance*" {
		t.Errorf("ben after the delete: %s", got.titles())
	}

	// Deleting the group deletes the announcement to it only.
	e.want("DELETE", "/api/admin/groups/"+e.group, e.root, map[string]any{"confirm": "Class 3B", "currentPassword": "Secret-pass-1-root"}, 204)
	if got := e.list(e.root, "/api/admin/announcements"); got.titles() != "Maintenance" {
		t.Errorf("after the group's deletion: %s", got.titles())
	}
}

func atoi(t *testing.T, s string) int64 {
	t.Helper()
	var n int64
	for _, c := range s {
		if c < '0' || c > '9' {
			t.Fatalf("not a number: %q", s)
		}
		n = n*10 + int64(c-'0')
	}
	return n
}
