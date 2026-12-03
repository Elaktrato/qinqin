package api_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// docs/contracts/announcements/announcements.json (#320): every answer
// replayed against a running server. The request bodies the fixture shows
// are examples; the times here are computed from now so the cases never go
// stale.
func TestAnnouncementsContract(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("../../../docs/contracts/announcements", "announcements.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fx map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	e := newGroupEnv(t)
	e2 := newGroupEnv(t) // a server with only the server's announcements
	g := "/api/groups/" + e.group + "/announcements"
	in := func(d time.Duration) string { return time.Now().UTC().Add(d).Format(time.RFC3339) }
	var ownID, adminID string
	idFrom := func(body any) string {
		if m, ok := body.(map[string]any); ok {
			if a, ok := m["announcement"].(map[string]any); ok {
				return strconv.FormatInt(int64(a["id"].(float64)), 10)
			}
		}
		return "0"
	}
	cases := map[string]func() (int, any){
		"group_create": func() (int, any) {
			st, body := callJSONURL(t, e.url, "POST", g, e.ann, map[string]any{"severity": "info", "lang": "en", "title": "Homework", "body": "Page 12, see https://example.org/p12",
				"endsAt": in(7 * 24 * time.Hour), "translations": []map[string]string{{"lang": "de", "title": "Hausaufgaben", "body": "Seite 12, siehe https://example.org/p12"}}})
			ownID = idFrom(body)
			return st, body
		},
		"list": func() (int, any) { return callJSONURL(t, e.url, "GET", "/api/announcements", e.ben, nil) },
		"dismiss": func() (int, any) {
			return callJSONURL(t, e.url, "POST", "/api/announcements/"+ownID+"/dismiss", e.ben, nil)
		},
		"dismiss_not_visible": func() (int, any) {
			return callJSONURL(t, e.url, "POST", "/api/announcements/"+ownID+"/dismiss", e.cat, nil)
		},
		"group_list": func() (int, any) { return callJSONURL(t, e.url, "GET", g, e.ann, nil) },
		"group_widen": func() (int, any) {
			return callJSONURL(t, e.url, "PATCH", g+"/"+ownID, e.ann, map[string]any{"audience": "all"})
		},
		"group_email": func() (int, any) {
			return callJSONURL(t, e.url, "POST", g, e.ann, map[string]any{"severity": "info", "lang": "en", "title": "Homework", "body": "Page 12", "email": true})
		},
		"public": func() (int, any) {
			if st, body := callJSONURL(t, e.url, "POST", "/api/admin/announcements", e.root, map[string]any{"audience": "all", "severity": "important", "lang": "en",
				"title": "Maintenance on Sunday", "body": "The server is down from 8 to 9 am.", "endsAt": in(5 * 24 * time.Hour),
				"translations": []map[string]string{{"lang": "ja", "title": "日曜日のメンテナンス", "body": "午前8時から9時まで停止します。"}}}); st != 201 {
				t.Fatalf("public setup: %d %v", st, body)
			}
			return callJSONURL(t, e.url, "GET", "/api/announcements/public", "", nil)
		},
		"admin_create": func() (int, any) {
			st, body := callJSONURL(t, e2.url, "POST", "/api/admin/announcements", e2.root, map[string]any{"audience": "all", "severity": "important", "lang": "en",
				"title": "Maintenance on Sunday", "body": "The server is down from 8 to 9 am."})
			adminID = idFrom(body)
			return st, body
		},
		"admin_list": func() (int, any) { return callJSONURL(t, e2.url, "GET", "/api/admin/announcements", e2.root, nil) },
		"admin_email_unavailable": func() (int, any) {
			return callJSONURL(t, e2.url, "POST", "/api/admin/announcements", e2.root, map[string]any{"audience": "all", "severity": "info", "lang": "en", "title": "New course", "body": "HSK 3 starts in January.", "email": true})
		},
		"admin_delete": func() (int, any) {
			return callJSONURL(t, e2.url, "DELETE", "/api/admin/announcements/"+adminID, e2.root, nil)
		},
	}
	order := []string{"group_create", "list", "dismiss", "dismiss_not_visible", "group_list", "group_widen", "group_email", "public",
		"admin_create", "admin_list", "admin_email_unavailable", "admin_delete"}
	for _, name := range order {
		rawCase, ok := fx[name]
		if !ok {
			t.Errorf("announcements.json has no case %q", name)
			continue
		}
		var c fixtureCase
		if err := json.Unmarshal(rawCase, &c); err != nil {
			t.Fatalf("announcements.json/%s: %v", name, err)
		}
		st, body := cases[name]()
		if st != c.Status {
			t.Errorf("announcements.json/%s: status %d, fixture says %d (%v)", name, st, c.Status, body)
		}
		if c.Body == nil {
			if body != nil {
				t.Errorf("announcements.json/%s: expected no body, got %v", name, body)
			}
			continue
		}
		sameShape(t, "announcements.json/"+name, c.Body, body)
		if want := c.Body.(map[string]any); want["error"] != nil {
			if got, _ := body.(map[string]any); got == nil || got["error"] != want["error"] || got["message"] != want["message"] {
				t.Errorf("announcements.json/%s: %v, fixture says %v %v", name, body, want["error"], want["message"])
			}
		}
	}
	for n := range fx {
		if _, ok := cases[n]; !ok && !strings.HasPrefix(n, "_") {
			t.Errorf("announcements.json: case %q is not exercised", n)
		}
	}
}

// callJSONURL is callJSON against a server URL: the status and the decoded
// body (nil for 204).
func callJSONURL(t *testing.T, url, method, path, token string, body any) (int, any) {
	t.Helper()
	resp := doJSON(t, method, url, path, token, body)
	var out any
	if resp.StatusCode != 204 {
		json.NewDecoder(resp.Body).Decode(&out)
	}
	return resp.StatusCode, out
}
