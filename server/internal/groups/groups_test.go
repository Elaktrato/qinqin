package groups_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"qinqin/internal/auth"
	"qinqin/internal/dbtest"
	"qinqin/internal/groups"
)

var ctx = context.Background()

func user(t *testing.T, db *sql.DB, name string) int64 {
	t.Helper()
	u, err := auth.CreateUserWith(ctx, db, auth.NewUser{Username: name, Hash: "x"})
	if err != nil {
		t.Fatal(err)
	}
	return u.ID
}

type world struct {
	db                  *sql.DB
	s                   *groups.Store
	root, ann, ben, cat int64
	g                   groups.Group
}

// newWorld: root (server admin) made "Class 3B"; ann is its group admin,
// ben a member, cat is in no group.
func newWorld(t *testing.T) world {
	t.Helper()
	db := dbtest.Open(t)
	w := world{db: db, s: &groups.Store{DB: db}}
	w.root = user(t, db, "root")
	if _, err := db.Exec(`UPDATE users SET admin = 1 WHERE id = ?`, w.root); err != nil {
		t.Fatal(err)
	}
	w.ann, w.ben, w.cat = user(t, db, "ann"), user(t, db, "ben"), user(t, db, "cat")
	g, err := w.s.Create(ctx, w.root, "  Class 3B ", "Thursday class")
	if err != nil {
		t.Fatal(err)
	}
	w.g = g
	if _, _, err := w.s.SetMember(ctx, w.root, g.ID, w.ann, groups.RoleGroupAdmin); err != nil {
		t.Fatal(err)
	}
	if _, _, err := w.s.SetMember(ctx, w.root, g.ID, w.ben, groups.RoleMember); err != nil {
		t.Fatal(err)
	}
	return w
}

func standing(t *testing.T, w world, user int64) groups.Standing {
	t.Helper()
	st, err := groups.StandingOf(ctx, w.db, w.g.ID, user)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func TestCreateValidatesAndFoldsNames(t *testing.T) {
	w := newWorld(t)
	if w.g.Name != "Class 3B" {
		t.Errorf("name %q, want trimmed", w.g.Name)
	}
	if _, err := w.s.Create(ctx, w.root, "class 3b", ""); !errors.Is(err, groups.ErrNameTaken) {
		t.Errorf("case-folded duplicate: %v, want ErrNameTaken", err)
	}
	for _, bad := range []string{"", "   ", string(make([]rune, 81)), "a\tb"} {
		if _, err := w.s.Create(ctx, w.root, bad, ""); !errors.Is(err, groups.ErrInput) {
			t.Errorf("name %q: %v, want ErrInput", bad, err)
		}
	}
	long := make([]rune, 501)
	for i := range long {
		long[i] = 'x'
	}
	if _, err := w.s.Create(ctx, w.root, "Other", string(long)); !errors.Is(err, groups.ErrInput) {
		t.Errorf("long description: %v", err)
	}
	g, err := w.s.Get(ctx, w.g.ID)
	if err != nil || g.MemberCount != 2 || g.AdminCount != 1 || g.PendingCount != 0 {
		t.Errorf("counts %+v %v", g, err)
	}
}

func TestStandingAndHelpers(t *testing.T) {
	w := newWorld(t)
	if st := standing(t, w, w.ann); !st.GroupAdmin() {
		t.Errorf("ann %+v, want group admin", st)
	}
	if st := standing(t, w, w.ben); !st.Active() || st.GroupAdmin() {
		t.Errorf("ben %+v, want member", st)
	}
	if st := standing(t, w, w.cat); st.Status != "" {
		t.Errorf("cat %+v, want none", st)
	}
	if st, err := groups.StandingOf(ctx, w.db, 999, w.ann); err != nil || st.Status != "" {
		t.Errorf("unknown group %+v %v, want none", st, err)
	}
	for _, c := range []struct {
		actor, user int64
		want        bool
	}{{w.ann, w.ben, true}, {w.ben, w.ann, false}, {w.ann, w.cat, false}, {w.ann, w.ann, false}, {w.root, w.ben, false}} {
		got, err := groups.IsGroupAdminOf(ctx, w.db, c.actor, c.user)
		if err != nil || got != c.want {
			t.Errorf("IsGroupAdminOf(%d, %d) = %v %v, want %v", c.actor, c.user, got, err, c.want)
		}
	}
}

func TestJoinOrderIsStrict(t *testing.T) {
	w := newWorld(t)
	g2, err := w.s.Create(ctx, w.root, "Book club", "")
	if err != nil {
		t.Fatal(err)
	}
	g3, _ := w.s.Create(ctx, w.root, "Family", "")
	// ben joins Family, then Book club (same second): join_seq orders them.
	w.s.SetMember(ctx, w.root, g3.ID, w.ben, groups.RoleMember)
	w.s.SetMember(ctx, w.root, g2.ID, w.ben, groups.RoleMember)
	ms, err := groups.ActiveMemberships(ctx, w.db, w.ben)
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) != 3 || ms[0].GroupID != w.g.ID || ms[1].GroupID != g3.ID || ms[2].GroupID != g2.ID {
		t.Fatalf("memberships %+v, want class, family, book club", ms)
	}
	if !(ms[0].JoinSeq < ms[1].JoinSeq && ms[1].JoinSeq < ms[2].JoinSeq) {
		t.Errorf("join_seq not increasing: %+v", ms)
	}
}

func TestRequestIsPendingUntilAccepted(t *testing.T) {
	w := newWorld(t)
	m, created, err := w.s.Request(ctx, w.ann, w.g.ID, " CAT ")
	if err != nil || !created || m.Status != groups.StatusPending || m.JoinedAt != nil {
		t.Fatalf("request = %+v %v %v", m, created, err)
	}
	if ok, _ := groups.IsGroupAdminOf(ctx, w.db, w.ann, w.cat); ok {
		t.Error("a pending request already counts as membership")
	}
	if _, created, err := w.s.Request(ctx, w.ann, w.g.ID, "cat"); created || err != nil {
		t.Errorf("second request created=%v %v", created, err)
	}
	if _, _, err := w.s.Request(ctx, w.ann, w.g.ID, "nobody"); !errors.Is(err, groups.ErrUserNotFound) {
		t.Errorf("unknown name: %v", err)
	}
	w.db.Exec(`UPDATE users SET disabled_at = 't' WHERE id = ?`, w.root)
	if _, _, err := w.s.Request(ctx, w.ann, w.g.ID, "root"); !errors.Is(err, groups.ErrUserNotFound) {
		t.Errorf("disabled account: %v", err)
	}
	if err := w.s.Accept(ctx, w.cat, w.g.ID); err != nil {
		t.Fatal(err)
	}
	if st := standing(t, w, w.cat); !st.Active() || st.Role != groups.RoleMember {
		t.Errorf("after accept %+v", st)
	}
	if err := w.s.Accept(ctx, w.cat, w.g.ID); err != nil {
		t.Errorf("accept again: %v", err)
	}
	g2, _ := w.s.Create(ctx, w.root, "Other", "")
	if err := w.s.Accept(ctx, w.cat, g2.ID); !errors.Is(err, groups.ErrNotMember) {
		t.Errorf("accept without a request: %v", err)
	}
}

func TestLeaveRules(t *testing.T) {
	w := newWorld(t)
	// A locked group keeps its members; a request can always be declined.
	locked := true
	if _, err := w.s.Update(ctx, w.ann, w.g.ID, groups.Patch{Locked: &locked}); err != nil {
		t.Fatal(err)
	}
	if err := w.s.Leave(ctx, w.ben, w.g.ID); !errors.Is(err, groups.ErrLocked) {
		t.Errorf("member leaving a locked group: %v, want ErrLocked", err)
	}
	w.s.Request(ctx, w.ann, w.g.ID, "cat")
	if err := w.s.Leave(ctx, w.cat, w.g.ID); err != nil {
		t.Errorf("declining a request in a locked group: %v", err)
	}
	// The last group admin cannot leave, locked or not.
	if err := w.s.Leave(ctx, w.ann, w.g.ID); !errors.Is(err, groups.ErrLastGroupAdmin) {
		t.Errorf("last group admin: %v, want ErrLastGroupAdmin", err)
	}
	// With a second group admin, one may go even from a locked group.
	w.s.SetMember(ctx, w.root, w.g.ID, w.cat, groups.RoleGroupAdmin)
	if err := w.s.Leave(ctx, w.ann, w.g.ID); err != nil {
		t.Errorf("group admin with another left: %v", err)
	}
	unlocked := false
	w.s.Update(ctx, w.cat, w.g.ID, groups.Patch{Locked: &unlocked})
	if err := w.s.Leave(ctx, w.ben, w.g.ID); err != nil {
		t.Errorf("member leaving an open group: %v", err)
	}
	if err := w.s.Leave(ctx, w.ben, w.g.ID); !errors.Is(err, groups.ErrNotMember) {
		t.Errorf("leaving twice: %v", err)
	}
	var n int
	w.db.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action IN ('group_member_left', 'group_member_declined')`).Scan(&n)
	if n != 3 {
		t.Errorf("%d leave audit rows, want 3", n)
	}
}

func TestRemoveRules(t *testing.T) {
	w := newWorld(t)
	w.s.SetMember(ctx, w.root, w.g.ID, w.cat, groups.RoleGroupAdmin)
	if err := w.s.Remove(ctx, w.ann, w.g.ID, w.cat, true); !errors.Is(err, groups.ErrNotAllowed) {
		t.Errorf("group admin removing a group admin: %v", err)
	}
	if err := w.s.Remove(ctx, w.ann, w.g.ID, w.ann, true); !errors.Is(err, groups.ErrSelf) {
		t.Errorf("group admin removing themselves: %v", err)
	}
	if err := w.s.Remove(ctx, w.ann, w.g.ID, w.ben, true); err != nil {
		t.Errorf("group admin removing a member: %v", err)
	}
	if err := w.s.Remove(ctx, w.ann, w.g.ID, w.ben, true); !errors.Is(err, groups.ErrNotMember) {
		t.Errorf("removing twice: %v", err)
	}
	// The server admin removes anyone, the group admins included.
	for _, id := range []int64{w.ann, w.cat} {
		if err := w.s.Remove(ctx, w.root, w.g.ID, id, false); err != nil {
			t.Errorf("server admin removing %d: %v", id, err)
		}
	}
	g, _ := w.s.Get(ctx, w.g.ID)
	if g.AdminCount != 0 || g.MemberCount != 0 {
		t.Errorf("after removals %+v", g)
	}
}

func TestRoleChangesAreAudited(t *testing.T) {
	w := newWorld(t)
	m, created, err := w.s.SetMember(ctx, w.root, w.g.ID, w.ben, groups.RoleGroupAdmin)
	if err != nil || created || m.Role != groups.RoleGroupAdmin {
		t.Fatalf("promote: %+v %v %v", m, created, err)
	}
	if _, _, err := w.s.SetMember(ctx, w.root, w.g.ID, w.ben, "owner"); !errors.Is(err, groups.ErrInput) {
		t.Errorf("unknown role: %v", err)
	}
	if _, _, err := w.s.SetMember(ctx, w.root, w.g.ID, 999, groups.RoleMember); !errors.Is(err, groups.ErrUserNotFound) {
		t.Errorf("unknown user: %v", err)
	}
	if _, _, err := w.s.SetMember(ctx, w.root, 999, w.ben, groups.RoleMember); !errors.Is(err, groups.ErrNotFound) {
		t.Errorf("unknown group: %v", err)
	}
	var detail string
	w.db.QueryRow(`SELECT detail FROM auth_audit WHERE action = 'group_role_changed'`).Scan(&detail)
	if detail != `{"groupId":`+itoa(w.g.ID)+`,"to":"groupAdmin"}` {
		t.Errorf("audit detail %s", detail)
	}
}

func itoa(n int64) string {
	b := []byte{}
	if n == 0 {
		return "0"
	}
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

// TestDeleteGroupTakesMembersAndInvites: foreign keys do not cascade here,
// so the explicit statements must.
func TestDeleteGroupTakesMembersAndInvites(t *testing.T) {
	w := newWorld(t)
	days := 7
	gid := w.g.ID
	if _, _, err := auth.CreateInviteFor(ctx, w.db, w.ann, auth.InviteRequest{MaxUses: 1, ExpiresInDays: &days, GroupID: &gid}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := auth.CreateInviteFor(ctx, w.db, w.root, auth.InviteRequest{MaxUses: 1, ExpiresInDays: &days}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.db.Exec(`INSERT INTO registration_requests (username, username_key, hash, group_id, created_at, expires_at)
		VALUES ('pupil', 'pupil', 'h', ?, 't', '2999-01-01T00:00:00Z')`, gid); err != nil {
		t.Fatal(err)
	}
	if _, err := w.db.Exec(`INSERT INTO storage_quotas (scope, group_id, total_bytes, updated_at) VALUES ('group', ?, 5, 't')`, gid); err != nil {
		t.Fatal(err)
	}
	if err := w.s.Delete(ctx, w.root, gid); err != nil {
		t.Fatal(err)
	}
	noGroupRefs(t, w.db, gid)
	// A waiting sign-up from the group's invite stays, without the group (#321).
	var waiting, withGroup int
	w.db.QueryRow(`SELECT COUNT(*), COUNT(group_id) FROM registration_requests`).Scan(&waiting, &withGroup)
	if waiting != 1 || withGroup != 0 {
		t.Errorf("waiting sign-ups after delete: %d, %d with a group; want 1, 0", waiting, withGroup)
	}
	var members, invites, plain int
	w.db.QueryRow(`SELECT COUNT(*) FROM group_members`).Scan(&members)
	w.db.QueryRow(`SELECT COUNT(*) FROM invites WHERE group_id IS NOT NULL`).Scan(&invites)
	w.db.QueryRow(`SELECT COUNT(*) FROM invites WHERE group_id IS NULL`).Scan(&plain)
	if members != 0 || invites != 0 || plain != 1 {
		t.Errorf("after delete: members %d, group invites %d, plain invites %d", members, invites, plain)
	}
	var quotas int
	w.db.QueryRow(`SELECT COUNT(*) FROM storage_quotas`).Scan(&quotas)
	if quotas != 0 {
		t.Errorf("the group's storage quota (#317) stayed: %d rows", quotas)
	}
	if err := w.s.Delete(ctx, w.root, gid); !errors.Is(err, groups.ErrNotFound) {
		t.Errorf("delete twice: %v", err)
	}
	var detail string
	w.db.QueryRow(`SELECT detail FROM auth_audit WHERE action = 'group_deleted'`).Scan(&detail)
	if detail != `{"count":2,"groupId":`+itoa(gid)+`}` {
		t.Errorf("audit %s", detail)
	}
}

// TestAccountDeletionEndsMemberships: the last group admin's account goes,
// the group stays without one.
func TestAccountDeletionEndsMemberships(t *testing.T) {
	w := newWorld(t)
	p, err := auth.DeletionPreview(ctx, w.db, w.ann)
	if err != nil || p.Groups != 1 {
		t.Fatalf("preview groups %d %v, want 1", p.Groups, err)
	}
	users := auth.NewUsers(w.db)
	if err := users.DeleteUser(ctx, w.ann, w.ann, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	g, err := w.s.Get(ctx, w.g.ID)
	if err != nil || g.AdminCount != 0 || g.MemberCount != 1 {
		t.Errorf("group after its group admin's deletion: %+v %v", g, err)
	}
}

func TestViewsShowNoMemberList(t *testing.T) {
	w := newWorld(t)
	w.s.Request(ctx, w.ann, w.g.ID, "cat")
	v, err := groups.ViewFor(ctx, w.db, w.g.ID, w.cat)
	if err != nil || v.Status != groups.StatusPending || v.MemberCount != 2 || len(v.Admins) != 1 || v.Admins[0].Name != "ann" {
		t.Errorf("pending view %+v %v", v, err)
	}
	if _, err := groups.ViewFor(ctx, w.db, w.g.ID, w.root); !errors.Is(err, groups.ErrNotMember) {
		t.Errorf("server admin who is not a member: %v", err)
	}
	mine, err := groups.MyGroups(ctx, w.db, w.ben)
	if err != nil || len(mine) != 1 || mine[0].Role != groups.RoleMember {
		t.Errorf("ben's groups %+v %v", mine, err)
	}
	ug, err := groups.GroupsOfUser(ctx, w.db, w.ann)
	if err != nil || len(ug) != 1 || ug[0].Name != "Class 3B" || ug[0].Role != groups.RoleGroupAdmin || ug[0].JoinedAt == nil {
		t.Errorf("ann's groups %+v %v", ug, err)
	}
}

func TestUpdateAuditsEachField(t *testing.T) {
	w := newWorld(t)
	name, desc, yes := "Class 3C", "Friday", true
	g, err := w.s.Update(ctx, w.root, w.g.ID, groups.Patch{Name: &name, Description: &desc, AllowNewAccounts: &yes})
	if err != nil || g.Name != "Class 3C" || !g.AllowNewAccounts {
		t.Fatalf("update %+v %v", g, err)
	}
	var n int
	w.db.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = 'group_updated'`).Scan(&n)
	if n != 3 {
		t.Errorf("%d update audit rows, want 3 (name, description, allowNewAccounts)", n)
	}
	if _, err := w.s.Update(ctx, w.root, 999, groups.Patch{}); !errors.Is(err, groups.ErrNotFound) {
		t.Errorf("unknown group: %v", err)
	}
}
