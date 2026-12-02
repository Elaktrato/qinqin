package api_test

import (
	"encoding/json"
	"strings"
	"testing"
)

// Defaults for new users and groups (#314) end to end: who may read, set
// and apply which profile, and what a new account, a new member and an
// explicit apply get. The precedence and "never a user's choice" rules
// are tested in internal/defaults against the contract.

func TestDefaultsRoutesNeedASession(t *testing.T) {
	e := newGroupEnv(t)
	for _, rt := range []struct{ method, path string }{
		{"GET", "/api/admin/defaults"}, {"PUT", "/api/admin/defaults"}, {"POST", "/api/admin/defaults/apply"},
		{"GET", "/api/admin/groups/" + e.group + "/defaults"}, {"PUT", "/api/admin/groups/" + e.group + "/defaults"},
		{"POST", "/api/admin/groups/" + e.group + "/defaults/apply"},
		{"GET", "/api/groups/" + e.group + "/defaults"}, {"PUT", "/api/groups/" + e.group + "/defaults"},
		{"POST", "/api/groups/" + e.group + "/defaults/apply"},
		{"GET", "/api/account/default-decks"}, {"POST", "/api/account/default-decks/done"},
	} {
		// The admin gate answers anonymous callers 403 forbidden, as on every admin route.
		want, code := 401, `"unauthorized"`
		if strings.HasPrefix(rt.path, "/api/admin/") {
			want, code = 403, `"forbidden"`
		}
		if got := e.want(rt.method, rt.path, "", nil, want); !strings.Contains(got, code) {
			t.Errorf("%s %s anonymous: %s", rt.method, rt.path, got)
		}
	}
}

func TestDefaultsWhoMayDoWhat(t *testing.T) {
	e := newGroupEnv(t)
	g := "/api/groups/" + e.group + "/defaults"
	profile := map[string]any{"profile": map[string]any{"version": 1, "interfaceLanguage": "de"}}
	// Members and outsiders: a plain member is refused, an outsider learns nothing.
	e.want("GET", g, e.ben, nil, 403)
	e.want("PUT", g, e.ben, profile, 403)
	e.want("GET", g, e.cat, nil, 404)
	e.want("POST", g+"/apply", e.cat, map[string]any{"fields": []string{"interfaceLanguage"}}, 404)
	// The server profile is the server admin's alone.
	e.want("GET", "/api/admin/defaults", e.ann, nil, 403)
	e.want("PUT", "/api/admin/defaults", e.ann, profile, 403)
	e.want("POST", "/api/admin/defaults/apply", e.ann, map[string]any{"fields": []string{"interfaceLanguage"}}, 403)
	// The group admin edits their group's profile; the server admin too.
	if got := e.want("PUT", g, e.ann, profile, 200); !strings.Contains(got, `"interfaceLanguage":"de"`) || !strings.Contains(got, `"settingsKeys"`) {
		t.Errorf("put %s", got)
	}
	if got := e.want("GET", "/api/admin/groups/"+e.group+"/defaults", e.root, nil, 200); !strings.Contains(got, `"interfaceLanguage":"de"`) {
		t.Errorf("admin view %s", got)
	}
	e.want("GET", "/api/admin/groups/999/defaults", e.root, nil, 404)
	// An invalid profile names its problem; a malformed body is 400.
	bad := map[string]any{"profile": map[string]any{"version": 1, "appearance": map[string]any{"version": 1, "light": map[string]any{"theme": "own-mine"}}}}
	if got := e.want("PUT", g, e.ann, bad, 422); !strings.Contains(got, `"problem":"ownTheme"`) {
		t.Errorf("own theme %s", got)
	}
	e.want("PUT", g, e.ann, map[string]any{"profile": map[string]any{"version": 1}, "extra": 1}, 400)
	e.want("POST", g+"/apply", e.ann, map[string]any{"fields": []string{}}, 422)
	e.want("POST", g+"/apply", e.ann, map[string]any{"fields": []string{"password"}}, 422)
	got := e.want("GET", "/api/admin/audit?limit=50", e.root, nil, 200)
	if !strings.Contains(got, `"defaults_changed"`) {
		t.Error("audit lacks defaults_changed")
	}
}

func TestDefaultsReachNewAccountsMembersAndExistingMembers(t *testing.T) {
	e := newGroupEnv(t)
	// A language the server offers (the admin opens it; data only).
	e.want("POST", "/api/workspaces", e.root, map[string]any{"language": "eo", "name": ""}, 201)
	e.want("PUT", "/api/admin/defaults", e.root, map[string]any{"profile": map[string]any{"version": 1, "interfaceLanguage": "fr"}}, 200)
	e.want("PUT", "/api/groups/"+e.group+"/defaults", e.ann, map[string]any{"profile": map[string]any{
		"version": 1, "interfaceLanguage": "de",
		"appearance": map[string]any{"version": 1, "mode": "dark"},
		"workspaces": []any{map[string]any{"language": "eo", "name": "Class", "decks": []any{map[string]any{"type": "starter"}}}},
	}}, 200)

	// A new account without a group: the server's default.
	eve := registerUser(t, e.url, "eve", e.root)
	if got := meInterfaceLanguage(t, e.url, eve); got != "fr" {
		t.Errorf("eve's language = %q, want fr", got)
	}

	// A new account through the group's invite: the group beats the server.
	doJSON(t, "PATCH", e.url, "/api/admin/settings/auth", e.root, map[string]any{"registration": "invite", "currentPassword": "Secret-pass-1-root"})
	e.want("PATCH", "/api/admin/groups/"+e.group, e.root, map[string]any{"allowNewAccounts": true, "currentPassword": "Secret-pass-1-root"}, 200)
	var inv struct {
		Token string `json:"token"`
	}
	decodeJSON(t, doJSON(t, "POST", e.url, "/api/groups/"+e.group+"/invites", e.ann, map[string]any{"maxUses": 5}), &inv)
	e.want("POST", "/api/auth/register", "", map[string]any{"username": "dan", "password": "Secret-pass-1-dan", "invite": inv.Token}, 201)
	dan := login(t, e.url, "dan")
	if got := meInterfaceLanguage(t, e.url, dan); got != "de" {
		t.Errorf("dan's language = %q, want de (the group's)", got)
	}
	if got := e.want("GET", "/api/rows/appearance", dan, nil, 200); !strings.Contains(got, `"mode":"dark"`) {
		t.Errorf("dan's appearance %s", got)
	}
	var wss []struct {
		ID       int64  `json:"id"`
		Language string `json:"language"`
		Name     string `json:"name"`
	}
	decodeJSON(t, doJSON(t, "GET", e.url, "/api/workspaces", dan, nil), &wss)
	if len(wss) != 1 || wss[0].Language != "eo" || wss[0].Name != "Class" {
		t.Fatalf("dan's workspaces %+v, want the group's", wss)
	}
	var decks struct {
		Decks []struct {
			WorkspaceID int64  `json:"workspaceId"`
			Key         string `json:"key"`
		} `json:"decks"`
	}
	decodeJSON(t, doJSON(t, "GET", e.url, "/api/account/default-decks", dan, nil), &decks)
	if len(decks.Decks) != 1 || decks.Decks[0].WorkspaceID != wss[0].ID || decks.Decks[0].Key != "starter" {
		t.Fatalf("dan's pending decks %+v", decks)
	}
	done := map[string]any{"workspaceId": wss[0].ID, "key": "starter"}
	e.want("POST", "/api/account/default-decks/done", e.ben, done, 404) // not ben's
	e.want("POST", "/api/account/default-decks/done", dan, done, 204)
	e.want("POST", "/api/account/default-decks/done", dan, done, 404)

	// Joining with the code: cat gets the group's defaults, never over her own choice.
	e.want("PUT", "/api/me/interface-language", e.cat, map[string]any{"language": "ja"}, 200)
	e.want("POST", "/api/groups/join", e.cat, map[string]any{"invite": inv.Token}, 200)
	if got := meInterfaceLanguage(t, e.url, e.cat); got != "ja" {
		t.Errorf("cat's language = %q, want her own ja", got)
	}
	if got := e.want("GET", "/api/rows/appearance", e.cat, nil, 200); !strings.Contains(got, `"mode":"dark"`) {
		t.Errorf("cat's appearance %s (she had none)", got)
	}

	// Existing members (ann and ben joined before the defaults): a preview, then the write.
	apply := map[string]any{"fields": []string{"interfaceLanguage"}, "preview": true}
	var res struct {
		Users   int  `json:"users"`
		Applied bool `json:"applied"`
	}
	decodeJSON(t, doJSON(t, "POST", e.url, "/api/groups/"+e.group+"/defaults/apply", e.ann, apply), &res)
	if res.Users != 2 || res.Applied {
		t.Errorf("preview %+v, want ann and ben, not applied", res)
	}
	if got := meInterfaceLanguage(t, e.url, e.ben); got != "" {
		t.Errorf("a preview wrote ben's language %q", got)
	}
	apply["preview"] = false
	decodeJSON(t, doJSON(t, "POST", e.url, "/api/groups/"+e.group+"/defaults/apply", e.ann, apply), &res)
	if res.Users != 2 || !res.Applied {
		t.Errorf("apply %+v", res)
	}
	if got := meInterfaceLanguage(t, e.url, e.ben); got != "de" {
		t.Errorf("ben's language = %q, want de", got)
	}
	got := e.want("GET", "/api/admin/audit?limit=50", e.root, nil, 200)
	var audit struct {
		Entries []struct {
			Action string          `json:"action"`
			Detail json.RawMessage `json:"detail"`
		} `json:"entries"`
	}
	_ = json.Unmarshal([]byte(got), &audit)
	if !strings.Contains(got, `"defaults_applied"`) {
		t.Errorf("audit lacks defaults_applied: %s", got)
	}
}
