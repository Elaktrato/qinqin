package api

import (
	"encoding/json"
	"os"
	"sort"
	"strings"
	"testing"
)

// docs/contracts/auth/permissions.json is the permission table (#323): every
// route with who may call it (access, the restrictions a session route
// accepts), whether an access token may and with which scope, and the
// ownership it enforces. It is generated from the route rows; the walk in
// authz_matrix_test.go reads the file and checks the running server against
// it. Regenerate with UPDATE_PERMISSIONS_FIXTURE=1 (or UPDATE_ROUTES_FIXTURE=1)
// go test -run PermissionsFixture ./internal/api/ and review the diff.
const permissionsFixturePath = "../../../docs/contracts/auth/permissions.json"

type permissionToken struct {
	Scope     string `json:"scope"`
	Workspace string `json:"workspace"`
}

type permissionRow struct {
	Pattern string           `json:"pattern"`
	Access  string           `json:"access"`
	Allow   []string         `json:"allow,omitempty"`
	Token   *permissionToken `json:"token"`
	Owner   string           `json:"owner"`
}

func permissionRows(routes []route) []permissionRow {
	scope := map[tokenScope]string{tokRead: "read", tokWrite: "write"}
	ws := map[tokenWS]string{wsNone: "refused", wsGlobal: "any", wsQuery: "query"}
	rows := []permissionRow{}
	for _, rt := range routes {
		row := permissionRow{Pattern: rt.pattern, Access: string(rt.access), Owner: string(rt.own)}
		if len(rt.allow) > 0 {
			row.Allow = append([]string(nil), rt.allow...)
			sort.Strings(row.Allow)
		}
		if rt.token != noTok {
			row.Token = &permissionToken{scope[rt.token.scope], ws[rt.token.ws]}
		}
		rows = append(rows, row)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Pattern < rows[j].Pattern })
	return rows
}

const permissionsDoc = "GENERATED from the route table by server/internal/api/permissions_test.go (UPDATE_PERMISSIONS_FIXTURE=1). The permission table (rule auth/permissions, README.md): every route, who may call it and whose data it reaches. access: public, user, session (with allow: the restrictions it accepts), admin, admin-signed-in. token: null (403 token_not_allowed) or {scope: read|write, workspace: any|query|refused}. owner: server, self, object, workspace, ticket, shared, admin. Another user's object or workspace answers 404, never 403. Walked by server/internal/api/authz_matrix_test.go."

func TestPermissionsFixture(t *testing.T) {
	s, _, _, _ := newGateServer(t)
	doc := struct {
		Doc    string          `json:"_doc"`
		Routes []permissionRow `json:"routes"`
	}{permissionsDoc, permissionRows(s.routes())}
	want, _ := json.MarshalIndent(doc, "", "\t")
	want = append(want, '\n')
	if os.Getenv("UPDATE_PERMISSIONS_FIXTURE") != "" || os.Getenv("UPDATE_ROUTES_FIXTURE") != "" {
		if err := os.WriteFile(permissionsFixturePath, want, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	have, err := os.ReadFile(permissionsFixturePath)
	if err != nil {
		t.Fatalf("read fixture: %v (regenerate with UPDATE_PERMISSIONS_FIXTURE=1)", err)
	}
	if string(have) != string(want) {
		t.Fatalf("routes() and %s differ: a route was added, removed or re-protected. Regenerate with UPDATE_PERMISSIONS_FIXTURE=1, review the diff, and give a new object or workspace route its probe in authz_matrix_test.go", permissionsFixturePath)
	}
}

// TestOwnershipConsistency: every row declares an ownership, and the
// ownership agrees with the row's access and token rule.
func TestOwnershipConsistency(t *testing.T) {
	s, _, _, _ := newGateServer(t)
	known := map[ownership]bool{ownServer: true, ownSelf: true, ownObject: true, ownWorkspace: true, ownTicket: true, ownShared: true, ownAdmin: true, ownGroup: true}
	for _, rt := range s.routes() {
		_, path, _ := strings.Cut(rt.pattern, " ")
		admin := rt.access == accAdmin || rt.access == accAdminSignedIn
		switch {
		case !known[rt.own]:
			t.Errorf("%s: ownership %q; decide server, self, object, workspace, ticket, shared, group or admin", rt.pattern, rt.own)
		case admin != (rt.own == ownAdmin):
			t.Errorf("%s: access %s with ownership %s; admin routes and only they are ownAdmin", rt.pattern, rt.access, rt.own)
		case strings.Contains(path, "{ticket}") && rt.own != ownTicket:
			t.Errorf("%s: a ticket in the path is ownTicket", rt.pattern)
		case rt.own == ownTicket && rt.access != accPublic:
			t.Errorf("%s: a ticket is its own credential; the route is public", rt.pattern)
		case rt.own == ownObject && !strings.Contains(path, "{"):
			t.Errorf("%s: ownObject without an id in the path", rt.pattern)
		case rt.own == ownShared && rt.access == accPublic:
			t.Errorf("%s: ownShared is for signed-in users", rt.pattern)
		case rt.token.ws == wsQuery && rt.own != ownWorkspace:
			t.Errorf("%s: a token workspace rule of query needs ownWorkspace", rt.pattern)
		case rt.access == accGroupAdmin && rt.own != ownGroup:
			t.Errorf("%s: the group-admin access class acts on a group: ownGroup", rt.pattern)
		case rt.own == ownGroup && !strings.HasPrefix(path, "/api/groups/{id}"):
			t.Errorf("%s: ownGroup names its group as /api/groups/{id}", rt.pattern)
		case rt.own == ownGroup && rt.access != accUser && rt.access != accGroupAdmin:
			t.Errorf("%s: ownGroup is for members (user) or group admins (group-admin)", rt.pattern)
		case rt.own == ownSelf && rt.access == accPublic:
			t.Errorf("%s: public and ownSelf; a public route has no caller to own data", rt.pattern)
		}
	}
}
