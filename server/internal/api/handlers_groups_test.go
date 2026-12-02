package api_test

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// The group routes end to end (#313): the server admin's, the group
// admin's and a member's, with the invite and re-authentication rules. The
// permission table per role is replayed in contract_groups_test.go and the
// cross-group refusals in the authorization matrix.

type groupEnv struct {
	url                 string
	root, ann, ben, cat string
	annID, benID, catID int64
	group               string
	t                   *testing.T
	db                  *sql.DB // #142's block probes seed through it
}

func newGroupEnv(t *testing.T) *groupEnv {
	t.Helper()
	ts, sqlDB := newLooseServer(t)
	e := &groupEnv{url: ts.URL, t: t, db: sqlDB}
	e.root = registerUser(t, ts.URL, "root", "")
	e.ann = registerUser(t, ts.URL, "ann", e.root)
	e.ben = registerUser(t, ts.URL, "ben", e.root)
	e.cat = registerUser(t, ts.URL, "cat", e.root)
	e.annID, e.benID, e.catID = userID(t, sqlDB, "ann"), userID(t, sqlDB, "ben"), userID(t, sqlDB, "cat")
	var out struct {
		Group struct {
			ID int64 `json:"id"`
		} `json:"group"`
	}
	r := doJSON(t, "POST", e.url, "/api/admin/groups", e.root, map[string]any{"name": "Class 3B", "description": "Thursdays"})
	decodeJSON(t, r, &out)
	if r.StatusCode != 201 {
		t.Fatalf("create group = %d", r.StatusCode)
	}
	e.group = itoa(out.Group.ID)
	e.want("PUT", "/api/admin/groups/"+e.group+"/members/"+itoa(e.annID), e.root, map[string]any{"role": "groupAdmin", "currentPassword": "Secret-pass-1-root"}, 201)
	e.want("PUT", "/api/admin/groups/"+e.group+"/members/"+itoa(e.benID), e.root, map[string]any{"role": "member"}, 201)
	return e
}

func (e *groupEnv) want(method, path, token string, body any, status int) string {
	e.t.Helper()
	r := doJSON(e.t, method, e.url, path, token, body)
	b := readAll(e.t, r)
	if r.StatusCode != status {
		e.t.Errorf("%s %s = %d %s, want %d", method, path, r.StatusCode, b, status)
	}
	return b
}

func TestGroupRoutesNeedASession(t *testing.T) {
	e := newGroupEnv(t)
	for _, p := range []string{"/api/groups", "/api/groups/" + e.group, "/api/groups/" + e.group + "/members"} {
		if got := e.want("GET", p, "", nil, 401); !strings.Contains(got, `"unauthorized"`) {
			t.Errorf("GET %s anonymous: %s", p, got)
		}
	}
}

func TestServerAdminManagesGroups(t *testing.T) {
	e := newGroupEnv(t)
	got := e.want("GET", "/api/admin/groups", e.root, nil, 200)
	if !strings.Contains(got, `"memberCount":2`) || !strings.Contains(got, `"adminCount":1`) {
		t.Errorf("list %s", got)
	}
	e.want("POST", "/api/admin/groups", e.root, map[string]any{"name": "class 3b"}, 409)
	e.want("POST", "/api/admin/groups", e.root, map[string]any{"name": ""}, 422)
	e.want("POST", "/api/admin/groups", e.root, map[string]any{"name": "x", "owner": 1}, 400) // strict body
	// Granting group admin, allowing new accounts and deleting re-authenticate.
	e.want("PUT", "/api/admin/groups/"+e.group+"/members/"+itoa(e.catID), e.root, map[string]any{"role": "groupAdmin"}, 422)
	e.want("PUT", "/api/admin/groups/"+e.group+"/members/"+itoa(e.catID), e.root, map[string]any{"role": "groupAdmin", "currentPassword": "wrong"}, 403)
	e.want("PUT", "/api/admin/groups/"+e.group+"/members/"+itoa(e.catID), e.root, map[string]any{"role": "owner"}, 422)
	e.want("PUT", "/api/admin/groups/"+e.group+"/members/999", e.root, map[string]any{"role": "member"}, 404)
	e.want("PATCH", "/api/admin/groups/"+e.group, e.root, map[string]any{"allowNewAccounts": true}, 422)
	e.want("PATCH", "/api/admin/groups/"+e.group, e.root, map[string]any{"allowNewAccounts": true, "currentPassword": "Secret-pass-1-root"}, 200)
	e.want("PATCH", "/api/admin/groups/"+e.group, e.root, map[string]any{"allowNewAccounts": false, "name": "Class 3C"}, 200)
	e.want("DELETE", "/api/admin/groups/"+e.group, e.root, map[string]any{"confirm": "Class 3B", "currentPassword": "Secret-pass-1-root"}, 422)
	e.want("DELETE", "/api/admin/groups/"+e.group, e.root, map[string]any{"confirm": "Class 3C"}, 422)
	got = e.want("GET", "/api/admin/users/"+itoa(e.annID)+"/groups", e.root, nil, 200)
	if !strings.Contains(got, `"role":"groupAdmin"`) || !strings.Contains(got, `"name":"Class 3C"`) {
		t.Errorf("ann's groups %s", got)
	}
	e.want("DELETE", "/api/admin/groups/"+e.group, e.root, map[string]any{"confirm": "Class 3C", "currentPassword": "Secret-pass-1-root"}, 204)
	e.want("GET", "/api/groups/"+e.group, e.ann, nil, 404)
	if got := e.want("GET", "/api/groups", e.ben, nil, 200); strings.TrimSpace(got) != `{"groups":[]}` {
		t.Errorf("ben's groups after the delete: %s", got)
	}
	got = e.want("GET", "/api/admin/audit?limit=50", e.root, nil, 200)
	for _, action := range []string{"group_created", "group_member_added", "group_updated", "group_deleted"} {
		if !strings.Contains(got, `"`+action+`"`) {
			t.Errorf("audit lacks %s", action)
		}
	}
}

func TestGroupAdminAndMembers(t *testing.T) {
	e := newGroupEnv(t)
	g := "/api/groups/" + e.group
	// A member sees the group, not its members.
	got := e.want("GET", g, e.ben, nil, 200)
	if !strings.Contains(got, `"admins":[{"id":`+itoa(e.annID)+`,"name":"ann"}]`) || !strings.Contains(got, `"memberCount":2`) || strings.Contains(got, "ben\"") && strings.Contains(got, "members") {
		t.Errorf("member view %s", got)
	}
	e.want("GET", g+"/members", e.ben, nil, 403)
	// The group admin asks cat; cat sees the request, accepts it.
	if got := e.want("POST", g+"/members", e.ann, map[string]any{"username": "CAT"}, 201); !strings.Contains(got, `"status":"pending"`) {
		t.Errorf("request %s", got)
	}
	e.want("POST", g+"/members", e.ann, map[string]any{"username": "cat"}, 200)
	e.want("POST", g+"/members", e.ann, map[string]any{"username": "nobody"}, 404)
	e.want("GET", g+"/members", e.cat, nil, 404) // pending is no member
	if got := e.want("GET", "/api/groups", e.cat, nil, 200); !strings.Contains(got, `"status":"pending"`) {
		t.Errorf("cat's list %s", got)
	}
	e.want("POST", g+"/accept", e.cat, nil, 200)
	// The group admin locks the group; a member cannot leave, the group admin
	// cannot remove another group admin or themselves, and is the last one.
	e.want("PATCH", g, e.ann, map[string]any{"locked": true, "description": "Fridays"}, 200)
	e.want("PATCH", g, e.ann, map[string]any{"name": "Mine"}, 400) // renaming is the server admin's
	if got := e.want("POST", g+"/leave", e.ben, nil, 409); !strings.Contains(got, "group_locked") {
		t.Errorf("leave locked %s", got)
	}
	if got := e.want("POST", g+"/leave", e.ann, nil, 409); !strings.Contains(got, "last_group_admin") {
		t.Errorf("leave last %s", got)
	}
	e.want("DELETE", g+"/members/"+itoa(e.annID), e.ann, nil, 409)
	e.want("PUT", "/api/admin/groups/"+e.group+"/members/"+itoa(e.catID), e.root, map[string]any{"role": "groupAdmin", "currentPassword": "Secret-pass-1-root"}, 200)
	e.want("DELETE", g+"/members/"+itoa(e.catID), e.ann, nil, 403)
	// Removing a member.
	e.want("DELETE", g+"/members/"+itoa(e.benID), e.ann, nil, 204)
	e.want("GET", g, e.ben, nil, 404)
	e.want("DELETE", g+"/members/"+itoa(e.benID), e.ann, nil, 404)
	// With a second group admin, ann may leave the locked group.
	e.want("POST", g+"/leave", e.ann, nil, 204)
	e.want("GET", g+"/members", e.ann, nil, 404)
}

func TestGroupInvites(t *testing.T) {
	e := newGroupEnv(t)
	g := "/api/groups/" + e.group
	// A group admin's invite must expire.
	e.want("POST", g+"/invites", e.ann, map[string]any{"expiresInDays": nil}, 422)
	e.want("POST", g+"/invites", e.ann, map[string]any{"expiresInDays": 91}, 422)
	var inv struct {
		Token        string  `json:"token"`
		JoinPath     string  `json:"joinPath"`
		RegisterPath *string `json:"registerPath"`
		Invite       struct {
			ID    int64 `json:"id"`
			Group *struct {
				ID int64 `json:"id"`
			} `json:"group"`
		} `json:"invite"`
	}
	r := doJSON(t, "POST", e.url, g+"/invites", e.ann, map[string]any{"maxUses": 2})
	decodeJSON(t, r, &inv)
	if r.StatusCode != 201 || inv.JoinPath != "/groups#join="+inv.Token || inv.RegisterPath != nil || inv.Invite.Group == nil {
		t.Fatalf("create = %d %+v", r.StatusCode, inv)
	}
	// It joins an existing account, not a new one (the group does not allow it).
	if got := e.want("POST", "/api/groups/join/check", e.cat, map[string]any{"invite": inv.Token}, 200); !strings.Contains(got, `"name":"Class 3B"`) {
		t.Errorf("check %s", got)
	}
	doJSON(t, "PATCH", e.url, "/api/admin/settings/auth", e.root, map[string]any{"registration": "invite", "currentPassword": "Secret-pass-1-root"})
	e.want("POST", "/api/auth/invite/check", "", map[string]any{"invite": inv.Token}, 403)
	e.want("POST", "/api/auth/register", "", map[string]any{"username": "dan", "password": "Secret-pass-1-dan", "invite": inv.Token}, 403)
	if got := e.want("POST", "/api/groups/join", e.cat, map[string]any{"invite": inv.Token}, 200); !strings.Contains(got, `"joined":true`) || !strings.Contains(got, `"status":"active"`) {
		t.Errorf("join %s", got)
	}
	e.want("POST", "/api/groups/join", e.cat, map[string]any{"invite": inv.Token}, 200) // again: nothing spent
	// The server admin allows new accounts: the same link registers dan into the group.
	e.want("PATCH", "/api/admin/groups/"+e.group, e.root, map[string]any{"allowNewAccounts": true, "currentPassword": "Secret-pass-1-root"}, 200)
	e.want("POST", "/api/auth/invite/check", "", map[string]any{"invite": inv.Token}, 200)
	e.want("POST", "/api/auth/register", "", map[string]any{"username": "dan", "password": "Secret-pass-1-dan", "invite": inv.Token}, 201)
	dan := login(t, e.url, "dan")
	if got := e.want("GET", "/api/groups", dan, nil, 200); !strings.Contains(got, `"name":"Class 3B"`) || !strings.Contains(got, `"status":"active"`) {
		t.Errorf("dan's groups %s", got)
	}
	// Used up now (2 uses: cat, dan).
	e.want("POST", "/api/groups/join", e.ben, map[string]any{"invite": inv.Token}, 403)
	// A plain invite joins no group.
	var plain inviteCreated
	decodeJSON(t, doJSON(t, "POST", e.url, "/api/admin/invites", e.root, map[string]any{}), &plain)
	e.want("POST", "/api/groups/join", e.ben, map[string]any{"invite": plain.Token}, 403)
	e.want("POST", "/api/groups/join/check", e.ben, map[string]any{"invite": plain.Token}, 403)
	// A group admin who steps down ends their links.
	r = doJSON(t, "POST", e.url, g+"/invites", e.ann, map[string]any{})
	decodeJSON(t, r, &inv)
	e.want("PUT", "/api/admin/groups/"+e.group+"/members/"+itoa(e.annID), e.root, map[string]any{"role": "member"}, 200)
	e.want("POST", "/api/groups/join/check", e.ben, map[string]any{"invite": inv.Token}, 403)
	if got := e.want("GET", "/api/admin/invites", e.root, nil, 200); !strings.Contains(got, `"state":"inactive"`) {
		t.Errorf("admin list %s", got)
	}
	// The server admin's group invite may create accounts whatever the group allows.
	e.want("PATCH", "/api/admin/groups/"+e.group, e.root, map[string]any{"allowNewAccounts": false}, 200)
	var adm struct {
		Token        string  `json:"token"`
		RegisterPath *string `json:"registerPath"`
	}
	decodeJSON(t, doJSON(t, "POST", e.url, "/api/admin/invites", e.root, map[string]any{"groupId": json.Number(e.group)}), &adm)
	if adm.RegisterPath == nil {
		t.Errorf("server admin's group invite has no registration link")
	}
	e.want("POST", "/api/auth/invite/check", "", map[string]any{"invite": adm.Token}, 200)
	e.want("POST", "/api/admin/invites", e.root, map[string]any{"groupId": 999}, 404)
	e.want("POST", "/api/admin/invites", e.root, map[string]any{"groupId": json.Number(e.group), "expiresInDays": nil}, 422)
}

func TestGroupInviteRevokeStaysInItsGroup(t *testing.T) {
	e := newGroupEnv(t)
	var other struct {
		Group struct {
			ID int64 `json:"id"`
		} `json:"group"`
	}
	decodeJSON(t, doJSON(t, "POST", e.url, "/api/admin/groups", e.root, map[string]any{"name": "Other"}), &other)
	var inv struct {
		Invite struct {
			ID int64 `json:"id"`
		} `json:"invite"`
	}
	decodeJSON(t, doJSON(t, "POST", e.url, "/api/admin/invites", e.root, map[string]any{"groupId": other.Group.ID}), &inv)
	// ann is group admin of Class 3B only: the other group's invite is no invite of hers.
	e.want("DELETE", "/api/groups/"+e.group+"/invites/"+itoa(inv.Invite.ID), e.ann, nil, 404)
	if got := e.want("GET", "/api/groups/"+e.group+"/invites", e.ann, nil, 200); strings.TrimSpace(got) != `{"invites":[]}` {
		t.Errorf("ann's invites %s", got)
	}
}

func TestGroupRoutesRefuseAccessTokens(t *testing.T) {
	e := newGroupEnv(t)
	var tok struct {
		Token string `json:"token"`
	}
	decodeJSON(t, doJSON(t, "POST", e.url, "/api/account/tokens", e.ann, map[string]any{"name": "t", "scope": "write", "expiresInDays": 1, "currentPassword": "Secret-pass-1-ann"}), &tok)
	if tok.Token == "" {
		t.Fatal("no token")
	}
	for _, p := range []string{"/api/groups", "/api/groups/" + e.group, "/api/groups/" + e.group + "/members"} {
		r := doJSON(t, http.MethodGet, e.url, p, tok.Token, nil)
		if b := readAll(t, r); r.StatusCode != 403 || !strings.Contains(b, "token_not_allowed") {
			t.Errorf("GET %s with a token = %d %s", p, r.StatusCode, b)
		}
	}
}
