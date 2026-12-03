package api_test

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// docs/contracts/groups/ (#313): roles.json replayed per action and role,
// groups.json's answers against a running server.

const groupsContractDir = "../../../docs/contracts/groups"

func readGroupsFixture(t *testing.T, name string, v any) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(groupsContractDir, name))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

type rolesDoc struct {
	Roles   map[string]string `json:"roles"`
	Order   []string          `json:"order"`
	Actions []struct {
		ID      string         `json:"id"`
		Setup   string         `json:"setup"`
		Method  string         `json:"method"`
		Path    string         `json:"path"`
		Body    map[string]any `json:"body"`
		Answers map[string]int `json:"answers"`
	} `json:"actions"`
}

// rolesWorld is roles.json's world: a group with two group admins, two
// members, a pending person, an outsider, a server administrator who is
// not in it, an account zed in no group, and an invite of the group.
type rolesWorld struct {
	ts     *httptest.Server
	tokens map[string]string
	vars   map[string]string
}

func newRolesWorld(t *testing.T, locked bool) rolesWorld {
	t.Helper()
	ts, sqlDB := newLooseServer(t)
	w := rolesWorld{ts: ts, tokens: map[string]string{}, vars: map[string]string{}}
	sa := registerUser(t, ts.URL, "sadmin", "")
	w.tokens["serverAdmin"] = sa
	for _, n := range []string{"gadmin", "gadmin2", "memb", "memb2", "pend", "outs", "zedd"} {
		w.tokens[n] = registerUser(t, ts.URL, n, sa)
	}
	w.tokens["groupAdmin"], w.tokens["member"], w.tokens["pending"], w.tokens["outsider"] = w.tokens["gadmin"], w.tokens["memb"], w.tokens["pend"], w.tokens["outs"]
	st, body := callJSON(t, ts, "POST", "/api/admin/groups", sa, map[string]any{"name": "Class 3B"})
	if st != 201 {
		t.Fatalf("create group: %d %v", st, body)
	}
	g := strconv.FormatInt(int64(body.(map[string]any)["group"].(map[string]any)["id"].(float64)), 10)
	w.vars["group"] = g
	put := func(name, role string) {
		t.Helper()
		b := map[string]any{"role": role}
		if role == "groupAdmin" {
			b["currentPassword"] = "Secret-pass-1-sadmin"
		}
		if st, body := callJSON(t, ts, "PUT", "/api/admin/groups/"+g+"/members/"+itoa(userID(t, sqlDB, name)), sa, b); st != 201 {
			t.Fatalf("put %s: %d %v", name, st, body)
		}
	}
	put("gadmin", "groupAdmin")
	put("gadmin2", "groupAdmin")
	put("memb", "member")
	put("memb2", "member")
	if st, body := callJSON(t, ts, "POST", "/api/groups/"+g+"/members", w.tokens["gadmin"], map[string]any{"username": "pend"}); st != 201 {
		t.Fatalf("request pen: %d %v", st, body)
	}
	st, body = callJSON(t, ts, "POST", "/api/groups/"+g+"/invites", w.tokens["gadmin2"], map[string]any{})
	if st != 201 {
		t.Fatalf("invite: %d %v", st, body)
	}
	w.vars["invite"] = strconv.FormatInt(int64(body.(map[string]any)["invite"].(map[string]any)["id"].(float64)), 10)
	w.vars["member2"] = itoa(userID(t, sqlDB, "memb2"))
	w.vars["groupAdmin2"] = itoa(userID(t, sqlDB, "gadmin2"))
	if locked {
		if st, _ := callJSON(t, ts, "PATCH", "/api/admin/groups/"+g, sa, map[string]any{"locked": true}); st != 200 {
			t.Fatalf("lock: %d", st)
		}
	}
	return w
}

func (w rolesWorld) path(p string) string {
	for k, v := range w.vars {
		p = strings.ReplaceAll(p, "{"+k+"}", v)
	}
	return p
}

func TestGroupRolesContract(t *testing.T) {
	var doc rolesDoc
	readGroupsFixture(t, "roles.json", &doc)
	if len(doc.Order) != len(doc.Roles) {
		t.Fatalf("order %v does not name every role of %v", doc.Order, doc.Roles)
	}
	seen := map[string]bool{}
	for _, a := range doc.Actions {
		if seen[a.ID] {
			t.Errorf("action %s twice", a.ID)
		}
		seen[a.ID] = true
		w := newRolesWorld(t, a.Setup == "locked")
		for _, role := range doc.Order {
			want, ok := a.Answers[role]
			if !ok {
				t.Errorf("%s: no answer for %s", a.ID, role)
				continue
			}
			var body any
			if a.Body != nil {
				body = a.Body
			}
			got, resp := callJSON(t, w.ts, a.Method, w.path(a.Path), w.tokens[role], body)
			if got != want {
				t.Errorf("%s (%s %s) as %s = %d %v, roles.json says %d", a.ID, a.Method, a.Path, role, got, resp, want)
			}
		}
	}
}

func TestGroupReauthContract(t *testing.T) {
	var doc struct {
		GroupPatch []struct {
			Name    string         `json:"name"`
			Current map[string]any `json:"current"`
			Patch   map[string]any `json:"patch"`
			Reauth  bool           `json:"reauth"`
		} `json:"groupPatch"`
		MemberRole []struct {
			Name   string `json:"name"`
			Role   string `json:"role"`
			Reauth bool   `json:"reauth"`
		} `json:"memberRole"`
		DeleteGroup struct {
			Reauth bool `json:"reauth"`
		} `json:"deleteGroup"`
	}
	readGroupsFixture(t, "reauth.json", &doc)
	// Each case against the server: without a password it must answer 422
	// password_required exactly when reauth is true.
	for _, c := range doc.GroupPatch {
		w := newRolesWorld(t, false)
		sa := w.tokens["serverAdmin"]
		if c.Current["allowNewAccounts"] == true {
			callJSON(t, w.ts, "PATCH", w.path("/api/admin/groups/{group}"), sa, map[string]any{"allowNewAccounts": true, "currentPassword": "Secret-pass-1-sadmin"})
		}
		st, body := callJSON(t, w.ts, "PATCH", w.path("/api/admin/groups/{group}"), sa, c.Patch)
		asked := st == 422 && body.(map[string]any)["error"] == "password_required"
		if asked != c.Reauth || (!c.Reauth && st != 200) {
			t.Errorf("groupPatch %q: %d %v, reauth.json says reauth %v", c.Name, st, body, c.Reauth)
		}
	}
	w := newRolesWorld(t, false)
	for _, c := range doc.MemberRole {
		st, body := callJSON(t, w.ts, "PUT", w.path("/api/admin/groups/{group}/members/{member2}"), w.tokens["serverAdmin"], map[string]any{"role": c.Role})
		asked := st == 422 && body.(map[string]any)["error"] == "password_required"
		if asked != c.Reauth || (!c.Reauth && st != 200) {
			t.Errorf("memberRole %q: %d %v, reauth.json says reauth %v", c.Name, st, body, c.Reauth)
		}
	}
	st, body := callJSON(t, w.ts, "DELETE", w.path("/api/admin/groups/{group}"), w.tokens["serverAdmin"], map[string]any{"confirm": "Class 3B"})
	if asked := st == 422 && body.(map[string]any)["error"] == "password_required"; asked != doc.DeleteGroup.Reauth {
		t.Errorf("deleteGroup: %d %v, reauth.json says reauth %v", st, body, doc.DeleteGroup.Reauth)
	}
}

func TestGroupAnswersContract(t *testing.T) {
	var fx map[string]json.RawMessage
	readGroupsFixture(t, "groups.json", &fx)
	w := newRolesWorld(t, false)
	ts, sa, ga, mem, pen := w.ts, w.tokens["serverAdmin"], w.tokens["gadmin"], w.tokens["memb"], w.tokens["pend"]
	g := "/api/groups/" + w.vars["group"]
	var token string
	var groupID2 string
	fake := func(st int, body any) (int, any) {
		if m, ok := body.(map[string]any); ok {
			if tok, ok := m["token"].(string); ok {
				token = tok
				m["token"] = "tok_example"
			}
		}
		return st, body
	}
	cases := map[string]func() (int, any){
		"my_groups": func() (int, any) { return callJSON(t, ts, "GET", "/api/groups", pen, nil) },
		"view":      func() (int, any) { return callJSON(t, ts, "GET", g, mem, nil) },
		"create_invite": func() (int, any) {
			return fake(callJSON(t, ts, "POST", g+"/invites", ga, map[string]any{"maxUses": 30, "expiresInDays": 7, "note": "spring term"}))
		},
		"invites": func() (int, any) { return callJSON(t, ts, "GET", g+"/invites", ga, nil) },
		"join_check": func() (int, any) {
			return callJSON(t, ts, "POST", "/api/groups/join/check", w.tokens["zedd"], map[string]any{"invite": token})
		},
		"join": func() (int, any) {
			return callJSON(t, ts, "POST", "/api/groups/join", w.tokens["zedd"], map[string]any{"invite": token})
		},
		"join_invalid": func() (int, any) {
			return callJSON(t, ts, "POST", "/api/groups/join", w.tokens["outs"], map[string]any{"invite": "not-a-token"})
		},
		"members": func() (int, any) {
			// The fixture shows an active member, then a pending one (joinedAt null).
			st, body := callJSON(t, ts, "GET", g+"/members", ga, nil)
			if m, ok := body.(map[string]any); ok {
				l := m["members"].([]any)
				m["members"] = []any{l[0]}
				if last := l[len(l)-1].(map[string]any); last["status"] != "pending" || last["joinedAt"] != nil {
					t.Errorf("the last member is %v, want a pending one with joinedAt null", last)
				}
			}
			return st, body
		},
		"add_member": func() (int, any) {
			return callJSON(t, ts, "POST", g+"/members", ga, map[string]any{"username": "outs"})
		},
		"edit": func() (int, any) {
			return callJSON(t, ts, "PATCH", g, ga, map[string]any{"description": "Thursdays, 5 pm", "locked": true})
		},
		"leave_locked": func() (int, any) { return callJSON(t, ts, "POST", g+"/leave", mem, nil) },
		"invite_must_expire": func() (int, any) {
			return callJSON(t, ts, "POST", g+"/invites", ga, map[string]any{"expiresInDays": nil})
		},
		"admin_create": func() (int, any) {
			st, body := callJSON(t, ts, "POST", "/api/admin/groups", sa, map[string]any{"name": "Book club", "description": "Thursdays, 5 pm"})
			if m, ok := body.(map[string]any); ok {
				groupID2 = strconv.FormatInt(int64(m["group"].(map[string]any)["id"].(float64)), 10)
			}
			return st, body
		},
		"admin_name_taken": func() (int, any) {
			return callJSON(t, ts, "POST", "/api/admin/groups", sa, map[string]any{"name": "class 3b"})
		},
		"admin_set_member": func() (int, any) {
			return callJSON(t, ts, "PUT", "/api/admin/groups/"+groupID2+"/members/"+w.vars["groupAdmin2"], sa, map[string]any{"role": "groupAdmin", "currentPassword": "Secret-pass-1-sadmin"})
		},
		"leave_last_group_admin": func() (int, any) {
			return callJSON(t, ts, "POST", "/api/groups/"+groupID2+"/leave", w.tokens["gadmin2"], nil)
		},
		"admin_list": func() (int, any) { return callJSON(t, ts, "GET", "/api/admin/groups", sa, nil) },
		"admin_get":  func() (int, any) { return callJSON(t, ts, "GET", "/api/admin/groups/"+groupID2, sa, nil) },
		"admin_user_groups": func() (int, any) {
			return callJSON(t, ts, "GET", "/api/admin/users/"+w.vars["groupAdmin2"]+"/groups", sa, nil)
		},
		"admin_delete": func() (int, any) {
			return callJSON(t, ts, "DELETE", "/api/admin/groups/"+groupID2, sa, map[string]any{"confirm": "Book club", "currentPassword": "Secret-pass-1-sadmin"})
		},
	}
	order := []string{"my_groups", "view", "create_invite", "invites", "join_check", "join", "join_invalid", "members", "add_member",
		"edit", "leave_locked", "invite_must_expire", "admin_create", "admin_name_taken", "admin_set_member", "leave_last_group_admin",
		"admin_list", "admin_get", "admin_user_groups", "admin_delete"}
	for _, name := range order {
		raw, ok := fx[name]
		if !ok {
			t.Errorf("groups.json has no case %q", name)
			continue
		}
		var c fixtureCase
		if err := json.Unmarshal(raw, &c); err != nil {
			t.Fatalf("groups.json/%s: %v", name, err)
		}
		secretFree(t, "groups.json/"+name, c.Body)
		st, body := cases[name]()
		if st != c.Status {
			t.Errorf("groups.json/%s: status %d, fixture says %d (%v)", name, st, c.Status, body)
		}
		if c.Body == nil {
			if body != nil {
				t.Errorf("groups.json/%s: expected no body, got %v", name, body)
			}
			continue
		}
		sameShape(t, "groups.json/"+name, c.Body, body)
		if want := c.Body.(map[string]any); want["error"] != nil {
			if got := body.(map[string]any); got["error"] != want["error"] || got["message"] != want["message"] {
				t.Errorf("groups.json/%s: %v %v, fixture says %v %v", name, got["error"], got["message"], want["error"], want["message"])
			}
		}
	}
	for n := range fx {
		if _, ok := cases[n]; !ok && !strings.HasPrefix(n, "_") {
			t.Errorf("groups.json: case %q is not exercised", n)
		}
	}
}
