package api_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"maps"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"qinqin/internal/api"
	"qinqin/internal/auth"
	"qinqin/internal/dbtest"
)

// Permissions per group (#319, docs/contracts/group-permissions/): every
// gated route walked with a user a group denies, the parts of routes, the
// routes of the server admin and the group admin.

type permEnv struct {
	url                 string
	db                  *sql.DB
	root, ann, ben, cat string // root: server admin; ann: group admin of Class; ben: member; cat: no group
	annID, benID, catID int64
	class               string
	t                   *testing.T
}

func newPermEnv(t *testing.T) *permEnv {
	t.Helper()
	ts, sqlDB := newLooseServer(t)
	e := &permEnv{url: ts.URL, db: sqlDB, t: t}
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
	r := doJSON(t, "POST", e.url, "/api/admin/groups", e.root, map[string]any{"name": "Class"})
	decodeJSON(t, r, &out)
	e.class = itoa(out.Group.ID)
	e.want("PUT", "/api/admin/groups/"+e.class+"/members/"+itoa(e.annID), e.root, map[string]any{"role": "groupAdmin", "currentPassword": "Secret-pass-1-root"}, 201)
	e.want("PUT", "/api/admin/groups/"+e.class+"/members/"+itoa(e.benID), e.root, map[string]any{"role": "member"}, 201)
	return e
}

func (e *permEnv) want(method, path, token string, body any, status int) string {
	e.t.Helper()
	r := doJSON(e.t, method, e.url, path, token, body)
	b := readAll(e.t, r)
	if r.StatusCode != status {
		e.t.Errorf("%s %s = %d %s, want %d", method, path, r.StatusCode, b, status)
	}
	return b
}

// denyAll makes the Class deny every key.
func (e *permEnv) denyAll() {
	e.t.Helper()
	vals := map[string]string{}
	for _, k := range permKeys(e.t) {
		vals[k] = "deny"
	}
	e.want("PUT", "/api/admin/groups/"+e.class+"/permissions", e.root, map[string]any{"values": vals}, 200)
}

type keysFile struct {
	Keys []struct {
		Key    string   `json:"key"`
		Routes []string `json:"routes"`
	} `json:"keys"`
	Reserved []struct {
		Key string `json:"key"`
	} `json:"reserved"`
}

func readKeys(t *testing.T) keysFile {
	t.Helper()
	b, err := os.ReadFile("../../../docs/contracts/group-permissions/keys.json")
	if err != nil {
		t.Fatal(err)
	}
	var f keysFile
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

func permKeys(t *testing.T) []string {
	var out []string
	for _, k := range readKeys(t).Keys {
		out = append(out, k.Key)
	}
	return out
}

// TestGatedRoutesMatchTheContract: keys.json lists exactly the routes the
// server gates as a whole, and each is a mounted route.
func TestGatedRoutesMatchTheContract(t *testing.T) {
	want := map[string]string{}
	for _, k := range readKeys(t).Keys {
		for _, p := range k.Routes {
			want[p] = k.Key
		}
	}
	got := api.GatedRoutes()
	if !maps.Equal(got, want) {
		t.Errorf("gated routes differ from keys.json:\n got %v\nwant %v", got, want)
	}
	mounted := api.RoutePatterns(dbtest.Open(t))
	for p := range got {
		if !slices.Contains(mounted, p) {
			t.Errorf("gated route %s is not mounted", p)
		}
	}
}

type permErr struct {
	Error      string `json:"error"`
	Permission string `json:"permission"`
}

func callRaw(t *testing.T, method, url, path, token, body string) (int, permErr) {
	t.Helper()
	req, _ := http.NewRequest(method, url+path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var pe permErr
	_ = json.NewDecoder(resp.Body).Decode(&pe)
	return resp.StatusCode, pe
}

// TestDeniedUserIsRefusedOnEveryGatedRoute is the matrix walk of #319:
// ben's group denies every key, so every gated route answers him 403
// permission_denied naming the key, whatever the body. cat (no group, the
// defaults allow) and the server admin (always granted, here also in the
// group) never get permission_denied; an anonymous caller still gets 401.
func TestDeniedUserIsRefusedOnEveryGatedRoute(t *testing.T) {
	e := newPermEnv(t)
	e.want("PUT", "/api/admin/groups/"+e.class+"/members/1", e.root, map[string]any{"role": "member"}, 201) // root joins too
	e.denyAll()
	routes := api.GatedRoutes()
	if len(routes) < 10 {
		t.Fatalf("only %d gated routes", len(routes))
	}
	for pattern, key := range routes {
		method, path, _ := strings.Cut(pattern, " ")
		path = permPathVar.ReplaceAllString(path, "1")
		if st, pe := callRaw(t, method, e.url, path, e.ben, `{}`); st != 403 || pe.Error != "permission_denied" || pe.Permission != key {
			t.Errorf("%s as ben: %d %+v, want 403 permission_denied %s", pattern, st, pe, key)
		}
		for name, tok := range map[string]string{"cat": e.cat, "root": e.root} {
			if _, pe := callRaw(t, method, e.url, path, tok, `{}`); pe.Error == "permission_denied" {
				t.Errorf("%s as %s: permission_denied", pattern, name)
			}
		}
		if st, pe := callRaw(t, method, e.url, path, "", `{}`); st != 401 {
			t.Errorf("%s anonymous: %d %+v, want 401", pattern, st, pe)
		}
	}
}

// TestAccessTokensAreGatedToo: an access token acts with its owner's
// permissions.
func TestAccessTokensAreGatedToo(t *testing.T) {
	e := newPermEnv(t)
	tok, _, err := auth.CreateToken(context.Background(), e.db, e.benID, auth.TokenRequest{Name: "t", Scope: "write", ExpiresInDays: 30})
	if err != nil {
		t.Fatal(err)
	}
	if _, pe := callRaw(t, "POST", e.url, "/api/library/upload", tok, `{}`); pe.Error == "permission_denied" {
		t.Fatalf("token refused before any deny: %+v", pe)
	}
	e.want("PUT", "/api/admin/groups/"+e.class+"/permissions", e.root, map[string]any{"values": map[string]string{"uploadTexts": "deny"}}, 200)
	if st, pe := callRaw(t, "POST", e.url, "/api/library/upload", tok, `{}`); st != 403 || pe.Permission != "uploadTexts" {
		t.Errorf("token after the deny: %d %+v", st, pe)
	}
}

// TestSeveralGroupsAnyAllowsUnlessOneDenies through the API: the default
// off, a second group allows, then the first denies.
func TestSeveralGroupsAnyAllowsUnlessOneDenies(t *testing.T) {
	e := newPermEnv(t)
	var fam struct {
		Group struct {
			ID int64 `json:"id"`
		} `json:"group"`
	}
	r := doJSON(t, "POST", e.url, "/api/admin/groups", e.root, map[string]any{"name": "Family"})
	decodeJSON(t, r, &fam)
	family := itoa(fam.Group.ID)
	e.want("PUT", "/api/admin/groups/"+family+"/members/"+itoa(e.benID), e.root, map[string]any{"role": "member"}, 201)
	mine := func(tok string) map[string]struct {
		Allowed bool   `json:"allowed"`
		Reason  string `json:"reason"`
	} {
		var out struct {
			Permissions map[string]struct {
				Allowed bool   `json:"allowed"`
				Reason  string `json:"reason"`
			} `json:"permissions"`
		}
		decodeJSON(t, doJSON(t, "GET", e.url, "/api/account/permissions", tok, nil), &out)
		return out.Permissions
	}
	if p := mine(e.ben); len(p) != len(permKeys(t)) || !p["uploadTexts"].Allowed || p["uploadTexts"].Reason != "default" {
		t.Fatalf("ben out of the box: %+v", p)
	}
	e.want("PUT", "/api/admin/permissions", e.root, map[string]any{"defaults": map[string]bool{"uploadTexts": false}}, 200)
	if p := mine(e.cat); p["uploadTexts"].Allowed {
		t.Errorf("cat (no group) with the default off: %+v", p["uploadTexts"])
	}
	e.want("PUT", "/api/admin/groups/"+family+"/permissions", e.root, map[string]any{"values": map[string]string{"uploadTexts": "allow"}}, 200)
	if p := mine(e.ben); !p["uploadTexts"].Allowed || p["uploadTexts"].Reason != "group" {
		t.Errorf("family allows: %+v", p["uploadTexts"])
	}
	if p := mine(e.ann); p["uploadTexts"].Allowed {
		t.Errorf("ann (Class only) got Family's allow: %+v", p["uploadTexts"])
	}
	e.want("PUT", "/api/admin/groups/"+e.class+"/permissions", e.root, map[string]any{"values": map[string]string{"uploadTexts": "deny"}}, 200)
	if p := mine(e.ben); p["uploadTexts"].Allowed || p["uploadTexts"].Reason != "denied" {
		t.Errorf("class denies, family allows: %+v", p["uploadTexts"])
	}
	if p := mine(e.root); !p["uploadTexts"].Allowed || p["uploadTexts"].Reason != "serverAdmin" {
		t.Errorf("server admin: %+v", p["uploadTexts"])
	}
}

// TestGroupAdminsOnlyNarrow: the group admin's route takes narrowed only;
// a member gets 403, an outsider 404; the server admin may lift a
// narrowing but not set one.
func TestGroupAdminsOnlyNarrow(t *testing.T) {
	e := newPermEnv(t)
	path := "/api/groups/" + e.class + "/permissions"
	got := e.want("GET", path, e.ann, nil, 200)
	if !strings.Contains(got, `"aiOwnKey":{"value":"inherit","narrowed":false,"default":true,"given":true,"effective":true}`) {
		t.Errorf("group admin view %s", got)
	}
	e.want("PUT", path, e.ann, map[string]any{"values": map[string]string{"aiOwnKey": "allow"}}, 400) // no such member: they cannot widen
	e.want("PUT", path, e.ann, map[string]any{"narrowed": map[string]bool{"noSuchKey": true}}, 422)   // unknown
	e.want("GET", path, e.ben, nil, 403)
	e.want("GET", path, e.cat, nil, 404)
	e.want("GET", path, "", nil, 401)
	got = e.want("PUT", path, e.ann, map[string]any{"narrowed": map[string]bool{"aiOwnKey": true}}, 200)
	if !strings.Contains(got, `"aiOwnKey":{"value":"inherit","narrowed":true,"default":true,"given":true,"effective":false}`) {
		t.Errorf("after narrowing %s", got)
	}
	if st, pe := callRaw(t, "PUT", e.url, "/api/ai/active", e.ben, `{}`); st != 403 || pe.Permission != "aiOwnKey" {
		t.Errorf("ben after the narrowing: %d %+v", st, pe)
	}
	// The AI status says why, so every AI control hides; removing a stored key stays allowed.
	if got := e.want("GET", "/api/ai/status", e.ben, nil, 200); !strings.Contains(got, `"available":false`) || !strings.Contains(got, `"reason":"permission_denied"`) {
		t.Errorf("ai status after the narrowing: %s", got)
	}
	if _, pe := callRaw(t, "DELETE", e.url, "/api/ai/keys/openai", e.ben, ``); pe.Error == "permission_denied" {
		t.Errorf("deleting a stored key was refused")
	}
	if got := e.want("GET", "/api/ai/status", e.cat, nil, 200); strings.Contains(got, `permission_denied`) {
		t.Errorf("cat's ai status: %s", got)
	}
	// The group admin's own narrowing applies to them too.
	if st, _ := callRaw(t, "PUT", e.url, "/api/ai/active", e.ann, `{}`); st != 403 {
		t.Errorf("ann after her own narrowing: %d", st)
	}
	admin := "/api/admin/groups/" + e.class + "/permissions"
	e.want("PUT", admin, e.root, map[string]any{"narrowed": map[string]bool{"uploadTexts": true}}, 422)
	got = e.want("PUT", admin, e.root, map[string]any{"narrowed": map[string]bool{"aiOwnKey": false}}, 200)
	if !strings.Contains(got, `"aiOwnKey":{"value":"inherit","narrowed":false`) {
		t.Errorf("after lifting %s", got)
	}
	var n int
	e.db.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = 'group_permission_narrowed'`).Scan(&n)
	if n != 2 {
		t.Errorf("%d narrowing audit rows, want 2", n)
	}
}

// TestAdminPermissionRoutes: the defaults, a group's values, bad input,
// non-admins, an unknown group.
func TestAdminPermissionRoutes(t *testing.T) {
	e := newPermEnv(t)
	got := e.want("GET", "/api/admin/permissions", e.root, nil, 200)
	if !strings.Contains(got, `"keys":["uploadTexts","aiOwnKey","aiServerKey","changeLanguage","changeTheme","importDictionaries","social","directContact","shareJournal","shareTexts","shareNotes","publishDecks","shareActivity"]`) || !strings.Contains(got, `"aiOwnKey":true`) {
		t.Errorf("defaults %s", got)
	}
	got = e.want("PUT", "/api/admin/permissions", e.root, map[string]any{"defaults": map[string]bool{"aiOwnKey": false}}, 200)
	if !strings.Contains(got, `"aiOwnKey":false`) {
		t.Errorf("after the change %s", got)
	}
	e.want("PUT", "/api/admin/permissions", e.root, map[string]any{"defaults": map[string]bool{"nonsense": false}}, 422)
	e.want("PUT", "/api/admin/permissions", e.root, map[string]any{"other": 1}, 400)
	e.want("GET", "/api/admin/permissions", e.ann, nil, 403)
	e.want("PUT", "/api/admin/permissions", e.ben, map[string]any{"defaults": map[string]bool{"aiOwnKey": true}}, 403)
	e.want("GET", "/api/admin/permissions", "", nil, 403)
	e.want("PUT", "/api/admin/groups/"+e.class+"/permissions", e.root, map[string]any{"values": map[string]string{"aiOwnKey": "maybe"}}, 422)
	e.want("GET", "/api/admin/groups/999/permissions", e.root, nil, 404)
	e.want("PUT", "/api/admin/groups/999/permissions", e.root, map[string]any{"values": map[string]string{"aiOwnKey": "deny"}}, 404)
	e.want("GET", "/api/admin/groups/"+e.class+"/permissions", e.ann, nil, 403)
	var n int
	e.db.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = 'permission_default_changed'`).Scan(&n)
	if n != 1 {
		t.Errorf("%d default audit rows, want 1", n)
	}
	e.want("GET", "/api/account/permissions", "", nil, 401)
}

// TestThemeAndLanguageParts: the appearance row (rows API and sync push)
// and a workspace's interface language.
func TestThemeAndLanguageParts(t *testing.T) {
	e := newPermEnv(t)
	vals := map[string]string{"changeTheme": "deny", "changeLanguage": "deny"}
	e.want("PUT", "/api/rows/appearance", e.ben, map[string]any{"version": 1, "mode": "dark"}, 200)
	e.want("PUT", "/api/admin/groups/"+e.class+"/permissions", e.root, map[string]any{"values": vals}, 200)
	if st, pe := callRaw(t, "PUT", e.url, "/api/rows/appearance", e.ben, `{"version":1,"mode":"light"}`); st != 403 || pe.Permission != "changeTheme" {
		t.Errorf("PUT appearance: %d %+v", st, pe)
	}
	if st, pe := callRaw(t, "DELETE", e.url, "/api/rows/appearance", e.ben, ``); st != 403 || pe.Permission != "changeTheme" {
		t.Errorf("DELETE appearance: %d %+v", st, pe)
	}
	e.want("PUT", "/api/rows/appearance", e.cat, map[string]any{"theme": "light"}, 200)
	// The reading and accessibility settings in the same row stay free: only
	// the theme choice (mode, a slot's theme or accent) is gated.
	e.want("PUT", "/api/rows/appearance", e.ben, map[string]any{"version": 1, "mode": "dark"}, 200)
	if st, pe := callRaw(t, "PUT", e.url, "/api/rows/appearance", e.ben, `{"version":1,"mode":"light"}`); st != 403 || pe.Permission != "changeTheme" {
		t.Errorf("changing the mode after the deny: %d %+v", st, pe)
	}
	if st, pe := callRaw(t, "PUT", e.url, "/api/rows/appearance", e.ben, `{"version":1,"mode":"dark","light":{"theme":"nord"}}`); st != 403 || pe.Permission != "changeTheme" {
		t.Errorf("changing a slot's theme after the deny: %d %+v", st, pe)
	}
	e.want("PUT", "/api/rows/appearance", e.ben, map[string]any{"version": 1, "mode": "dark", "contrast": "high", "latinFont": "dyslexic"}, 200)
	// Pushed rows are stamped after the PUT above, so last-writer-wins never decides the outcome.
	later := time.Now().UTC().Add(time.Hour).Format(time.RFC3339)
	// The sync push refuses the appearance row alone.
	push := map[string]any{"rows": []map[string]any{
		{"key": "appearance", "data": map[string]any{"version": 1, "mode": "light"}, "updatedAt": later},
		{"key": "home-layout", "data": map[string]any{}, "updatedAt": later},
	}}
	var res struct {
		DataAccepted int `json:"dataAccepted"`
		DataRefused  int `json:"dataRefused"`
	}
	r := doJSON(t, "POST", e.url, "/api/sync/push", e.ben, push)
	decodeJSON(t, r, &res)
	if r.StatusCode != 200 || res.DataRefused != 1 {
		t.Errorf("push: %d %+v, want the appearance row refused", r.StatusCode, res)
	}
	if got := e.want("GET", "/api/rows/appearance", e.ben, nil, 200); !strings.Contains(got, `dark`) {
		t.Errorf("appearance changed through the push: %s", got)
	}
	// A pushed row that keeps the theme choice applies.
	push = map[string]any{"rows": []map[string]any{
		{"key": "appearance", "data": map[string]any{"version": 1, "mode": "dark", "uiSize": 130}, "updatedAt": later},
	}}
	r = doJSON(t, "POST", e.url, "/api/sync/push", e.ben, push)
	decodeJSON(t, r, &res)
	if r.StatusCode != 200 || res.DataRefused != 0 {
		t.Errorf("push keeping the theme: %d %+v", r.StatusCode, res)
	}
	if got := e.want("GET", "/api/rows/appearance", e.ben, nil, 200); !strings.Contains(got, `130`) {
		t.Errorf("reading settings not applied: %s", got)
	}
	// The interface language: the account route and a workspace's setting.
	if st, pe := callRaw(t, "PUT", e.url, "/api/me/interface-language", e.ben, `{"language":"de"}`); st != 403 || pe.Permission != "changeLanguage" {
		t.Errorf("interface language: %d %+v", st, pe)
	}
	// ben's workspace: the one registration made, else a new Chinese one.
	var list []struct {
		ID int64 `json:"id"`
	}
	decodeJSON(t, doJSON(t, "GET", e.url, "/api/workspaces", e.ben, nil), &list)
	if len(list) == 0 {
		var ws struct {
			ID int64 `json:"id"`
		}
		// The root's workspace sets the language up on a server without code packs.
		doJSON(t, "POST", e.url, "/api/workspaces", e.root, map[string]any{"language": "zh", "name": "Chinese"}).Body.Close()
		r = doJSON(t, "POST", e.url, "/api/workspaces", e.ben, map[string]any{"language": "zh", "name": "Chinese"})
		decodeJSON(t, r, &ws)
		list = append(list, ws)
	}
	ws := list[0]
	wsPath := "/api/workspaces/" + itoa(ws.ID)
	if st, pe := callRaw(t, "PUT", e.url, wsPath, e.ben, `{"settings":{"interfaceLanguage":"de"}}`); st != 403 || pe.Permission != "changeLanguage" {
		t.Errorf("workspace language: %d %+v", st, pe)
	}
	e.want("PUT", wsPath, e.ben, map[string]any{"settings": map[string]any{"audioAutoplay": true}}, 200)
	e.want("PUT", wsPath, e.ben, map[string]any{"settings": map[string]any{"interfaceLanguage": ""}}, 200) // unchanged: none
	// cat may.
	e.want("PUT", "/api/me/interface-language", e.cat, map[string]any{"language": "de"}, 200)
}

var permPathVar = regexp.MustCompile(`\{[^}]+\}`)
