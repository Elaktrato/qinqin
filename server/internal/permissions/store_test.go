package permissions_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"qinqin/internal/auth"
	"qinqin/internal/dbtest"
	"qinqin/internal/groups"
	"qinqin/internal/permissions"
	"qinqin/internal/reqmemo"
)

var ctx = context.Background()

type world struct {
	db                 *sql.DB
	g                  *groups.Store
	p                  *permissions.Store
	root, ann, ben, cy int64
	class, family      int64
}

func user(t *testing.T, db *sql.DB, name string) int64 {
	t.Helper()
	u, err := auth.CreateUserWith(ctx, db, auth.NewUser{Username: name, Hash: "x"})
	if err != nil {
		t.Fatal(err)
	}
	return u.ID
}

// newWorld: root is the server admin; "Class" has ann as group admin and
// ben as member; "Family" has ben (joined after Class); cy is in no group.
func newWorld(t *testing.T) world {
	t.Helper()
	db := dbtest.Open(t)
	w := world{db: db, g: &groups.Store{DB: db}, p: &permissions.Store{DB: db}}
	w.root = user(t, db, "root")
	if _, err := db.Exec(`UPDATE users SET admin = 1 WHERE id = ?`, w.root); err != nil {
		t.Fatal(err)
	}
	w.ann, w.ben, w.cy = user(t, db, "ann"), user(t, db, "ben"), user(t, db, "cy")
	class, err := w.g.Create(ctx, w.root, "Class", "")
	if err != nil {
		t.Fatal(err)
	}
	family, err := w.g.Create(ctx, w.root, "Family", "")
	if err != nil {
		t.Fatal(err)
	}
	w.class, w.family = class.ID, family.ID
	for _, m := range []struct {
		g, u int64
		role string
	}{{w.class, w.ann, groups.RoleGroupAdmin}, {w.class, w.ben, groups.RoleMember}, {w.family, w.ben, groups.RoleMember}} {
		if _, _, err := w.g.SetMember(ctx, w.root, m.g, m.u, m.role); err != nil {
			t.Fatal(err)
		}
	}
	return w
}

func allowed(t *testing.T, w world, userID int64, admin bool, k permissions.Key) permissions.Decision {
	t.Helper()
	d, err := permissions.Allowed(ctx, w.db, userID, admin, k)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func auditCount(t *testing.T, db *sql.DB, action string) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = ?`, action).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestDefaultsAreBuiltinUntilChanged(t *testing.T) {
	w := newWorld(t)
	d, err := permissions.Defaults(ctx, w.db)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range permissions.Keys() {
		if d[k] != permissions.BuiltinDefault(k) {
			t.Errorf("%s default %v out of the box, want the built-in %v", k, d[k], permissions.BuiltinDefault(k))
		}
	}
	if d[permissions.AIServerKey] {
		t.Error("aiServerKey (#342) is on out of the box: it spends the administrator's account")
	}
	if err := w.p.SetDefaults(ctx, w.root, map[permissions.Key]bool{permissions.AIOwnKey: false, permissions.UploadTexts: true}); err != nil {
		t.Fatal(err)
	}
	if got := allowed(t, w, w.cy, false, permissions.AIOwnKey); got != (permissions.Decision{Allowed: false, Reason: permissions.ReasonDefault}) {
		t.Errorf("cy (no group) after the default went off: %+v", got)
	}
	if n := auditCount(t, w.db, "permission_default_changed"); n != 1 {
		t.Errorf("%d default audit rows, want 1 (only the change)", n)
	}
	if err := w.p.SetDefaults(ctx, w.root, map[permissions.Key]bool{"noSuchKey": false}); !errors.Is(err, permissions.ErrUnknownKey) {
		t.Errorf("unknown key: %v, want ErrUnknownKey", err)
	}
}

func TestSeveralGroupsAnyAllowsUnlessOneDenies(t *testing.T) {
	w := newWorld(t)
	k := permissions.UploadTexts
	if err := w.p.SetDefaults(ctx, w.root, map[permissions.Key]bool{k: false}); err != nil {
		t.Fatal(err)
	}
	if got := allowed(t, w, w.ben, false, k); got.Allowed {
		t.Fatalf("ben with both groups inheriting a default off: %+v", got)
	}
	if err := w.p.SetGroupValues(ctx, w.root, w.family, map[permissions.Key]string{k: permissions.ValueAllow}); err != nil {
		t.Fatal(err)
	}
	if got := allowed(t, w, w.ben, false, k); got != (permissions.Decision{Allowed: true, Reason: permissions.ReasonGroup}) {
		t.Errorf("family allows: %+v", got)
	}
	if got := allowed(t, w, w.ann, false, k); got.Allowed {
		t.Errorf("ann (Class only) got the Family's allow: %+v", got)
	}
	if err := w.p.SetGroupValues(ctx, w.root, w.class, map[permissions.Key]string{k: permissions.ValueDeny}); err != nil {
		t.Fatal(err)
	}
	if got := allowed(t, w, w.ben, false, k); got != (permissions.Decision{Allowed: false, Reason: permissions.ReasonDenied}) {
		t.Errorf("class denies, family allows: %+v", got)
	}
	if got := allowed(t, w, w.root, true, k); got != (permissions.Decision{Allowed: true, Reason: permissions.ReasonServerAdmin}) {
		t.Errorf("server admin: %+v", got)
	}
	// Back to inherit removes the row.
	if err := w.p.SetGroupValues(ctx, w.root, w.class, map[permissions.Key]string{k: permissions.ValueInherit}); err != nil {
		t.Fatal(err)
	}
	var rows int
	w.db.QueryRow(`SELECT COUNT(*) FROM group_permissions WHERE group_id = ?`, w.class).Scan(&rows)
	if rows != 0 {
		t.Errorf("%d rows left after inherit", rows)
	}
	if n := auditCount(t, w.db, "group_permission_changed"); n != 3 {
		t.Errorf("%d group audit rows, want 3", n)
	}
}

func TestPendingMembershipsDoNotCount(t *testing.T) {
	w := newWorld(t)
	k := permissions.AIOwnKey
	if _, _, err := w.g.Request(ctx, w.ann, w.class, "cy"); err != nil {
		t.Fatal(err)
	}
	if err := w.p.SetGroupValues(ctx, w.root, w.class, map[permissions.Key]string{k: permissions.ValueDeny}); err != nil {
		t.Fatal(err)
	}
	if got := allowed(t, w, w.cy, false, k); !got.Allowed {
		t.Errorf("a pending request restricted cy: %+v", got)
	}
	if err := w.g.Accept(ctx, w.cy, w.class); err != nil {
		t.Fatal(err)
	}
	if got := allowed(t, w, w.cy, false, k); got.Allowed {
		t.Errorf("after accepting, the class's deny does not apply: %+v", got)
	}
}

func TestGroupAdminNarrowing(t *testing.T) {
	w := newWorld(t)
	k := permissions.ChangeTheme
	if err := w.p.SetGroupValues(ctx, w.root, w.family, map[permissions.Key]string{k: permissions.ValueAllow}); err != nil {
		t.Fatal(err)
	}
	if err := w.p.SetNarrowed(ctx, w.ann, w.class, map[permissions.Key]bool{k: true}); err != nil {
		t.Fatal(err)
	}
	if got := allowed(t, w, w.ben, false, k); got != (permissions.Decision{Allowed: false, Reason: permissions.ReasonDenied}) {
		t.Errorf("narrowed in Class, allowed in Family: %+v", got)
	}
	gs, err := permissions.GroupSettings(ctx, w.db, w.class)
	if err != nil {
		t.Fatal(err)
	}
	if gs[k] != (permissions.GroupValue{Value: permissions.ValueInherit, Narrowed: true}) {
		t.Errorf("class setting %+v", gs[k])
	}
	// The server admin's value survives a narrowing and its lifting.
	if err := w.p.SetGroupValues(ctx, w.root, w.class, map[permissions.Key]string{k: permissions.ValueAllow}); err != nil {
		t.Fatal(err)
	}
	if err := w.p.SetNarrowed(ctx, w.root, w.class, map[permissions.Key]bool{k: false}); err != nil {
		t.Fatal(err)
	}
	gs, _ = permissions.GroupSettings(ctx, w.db, w.class)
	if gs[k] != (permissions.GroupValue{Value: permissions.ValueAllow}) {
		t.Errorf("after lifting: %+v", gs[k])
	}
	if n := auditCount(t, w.db, "group_permission_narrowed"); n != 2 {
		t.Errorf("%d narrowing audit rows, want 2", n)
	}
	if err := w.p.SetNarrowed(ctx, w.ann, 9999, map[permissions.Key]bool{k: true}); !errors.Is(err, groups.ErrNotFound) {
		t.Errorf("unknown group: %v", err)
	}
	if err := w.p.SetGroupValues(ctx, w.root, w.class, map[permissions.Key]string{k: "maybe"}); !errors.Is(err, permissions.ErrInput) {
		t.Errorf("bad value: %v", err)
	}
}

func TestDeletingAGroupDropsItsPermissions(t *testing.T) {
	w := newWorld(t)
	k := permissions.AIOwnKey
	if err := w.p.SetGroupValues(ctx, w.root, w.class, map[permissions.Key]string{k: permissions.ValueDeny}); err != nil {
		t.Fatal(err)
	}
	if err := w.g.Delete(ctx, w.root, w.class); err != nil {
		t.Fatal(err)
	}
	var n int
	w.db.QueryRow(`SELECT COUNT(*) FROM group_permissions`).Scan(&n)
	if n != 0 {
		t.Errorf("%d permission rows outlived their group", n)
	}
}

func TestForListsEveryKey(t *testing.T) {
	w := newWorld(t)
	if err := w.p.SetGroupValues(ctx, w.root, w.class, map[permissions.Key]string{permissions.AIOwnKey: permissions.ValueDeny}); err != nil {
		t.Fatal(err)
	}
	all, err := permissions.For(ctx, w.db, w.ben, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != len(permissions.Keys()) {
		t.Fatalf("%d decisions, want %d", len(all), len(permissions.Keys()))
	}
	if all[permissions.AIOwnKey].Allowed || !all[permissions.UploadTexts].Allowed {
		t.Errorf("decisions %+v", all)
	}
	// A key the database knows and this version does not is ignored.
	if _, err := w.db.Exec(`INSERT INTO group_permissions (group_id, perm_key, value, narrowed, updated_at) VALUES (?, 'fromTheFuture', 'deny', 0, '2026-12-02T00:00:00Z')`, w.class); err != nil {
		t.Fatal(err)
	}
	if _, err := permissions.For(ctx, w.db, w.ben, false); err != nil {
		t.Errorf("an unknown stored key broke the read: %v", err)
	}
}

// TestSetGroupIsOneChange: values and narrowings together, all or nothing.
func TestSetGroupIsOneChange(t *testing.T) {
	w := newWorld(t)
	if err := w.p.SetNarrowed(ctx, w.ann, w.class, map[permissions.Key]bool{permissions.ChangeTheme: true}); err != nil {
		t.Fatal(err)
	}
	err := w.p.SetGroup(ctx, w.root, w.class, map[permissions.Key]string{permissions.AIOwnKey: permissions.ValueDeny},
		map[permissions.Key]bool{"noSuchKey": false})
	if !errors.Is(err, permissions.ErrUnknownKey) {
		t.Fatalf("unknown key: %v", err)
	}
	gs, _ := permissions.GroupSettings(ctx, w.db, w.class)
	if gs[permissions.AIOwnKey].Value != permissions.ValueInherit {
		t.Errorf("a refused change wrote a value: %+v", gs[permissions.AIOwnKey])
	}
	if err := w.p.SetGroup(ctx, w.root, w.class, map[permissions.Key]string{permissions.ChangeTheme: permissions.ValueAllow},
		map[permissions.Key]bool{permissions.ChangeTheme: false}); err != nil {
		t.Fatal(err)
	}
	gs, _ = permissions.GroupSettings(ctx, w.db, w.class)
	if gs[permissions.ChangeTheme] != (permissions.GroupValue{Value: permissions.ValueAllow}) {
		t.Errorf("after one change: %+v", gs[permissions.ChangeTheme])
	}
	if n := auditCount(t, w.db, "group_permission_changed"); n != 1 {
		t.Errorf("%d value audit rows, want 1", n)
	}
	if n := auditCount(t, w.db, "group_permission_narrowed"); n != 2 {
		t.Errorf("%d narrowing audit rows, want 2", n)
	}
}

// In one request the defaults are read once (#586); a change in that request
// is seen at once, a change by another request from its next request on, and
// a caller that changes the map it got changes nobody else's.
func TestDefaultsAreReadOncePerRequest(t *testing.T) {
	w := newWorld(t)
	req := reqmemo.With(ctx)
	first, err := permissions.Defaults(req, w.db)
	if err != nil {
		t.Fatal(err)
	}
	first[permissions.AIOwnKey] = false // a caller's own copy
	// Another request (or process) turns a default off: this request keeps
	// what it read, the next one sees the change.
	if _, err := w.db.Exec(`INSERT INTO permission_defaults (perm_key, allowed, updated_at) VALUES ('uploadTexts', 0, 't')`); err != nil {
		t.Fatal(err)
	}
	again, err := permissions.Defaults(req, w.db)
	if err != nil {
		t.Fatal(err)
	}
	if !again[permissions.AIOwnKey] || !again[permissions.UploadTexts] {
		t.Errorf("the same request read %+v, want what it read first (both on)", again)
	}
	next, _ := permissions.Defaults(reqmemo.With(ctx), w.db)
	if next[permissions.UploadTexts] {
		t.Error("the next request did not see the change")
	}
	// A change made in this request is seen in it at once.
	if err := w.p.SetDefaults(req, w.root, map[permissions.Key]bool{permissions.AIOwnKey: false}); err != nil {
		t.Fatal(err)
	}
	after, _ := permissions.Defaults(req, w.db)
	if after[permissions.AIOwnKey] || after[permissions.UploadTexts] {
		t.Errorf("after the request's own change: %+v, want both off", after)
	}
}
