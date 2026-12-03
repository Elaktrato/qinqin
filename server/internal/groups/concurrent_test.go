package groups_test

import (
	"database/sql"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/groups"
	"qinqin/internal/pack"
)

// Every group transaction holds SQLite's write lock from its start. A deferred
// transaction that reads first (the caller's standing) takes a WAL snapshot; its
// first write then fails at once with SQLITE_BUSY_SNAPSHOT when another connection
// committed in between, and the busy timeout does not help: accepting an invitation
// answered 500 in CI while the invited person's other requests wrote (groups.spec.ts).
func TestGroupWritesHoldTheWriteLockFromTheStart(t *testing.T) {
	sqlDB, path := dbtest.OpenPath(t)
	if _, err := sqlDB.Exec(`CREATE TABLE other_writes (n INTEGER)`); err != nil {
		t.Fatal(err)
	}
	other, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(0)&_pragma=journal_mode(WAL)") // reopen
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { other.Close() })
	s := &groups.Store{DB: sqlDB}
	root, ann, cat := user(t, sqlDB, "root"), user(t, sqlDB, "ann"), user(t, sqlDB, "cat")
	sqlDB.Exec(`UPDATE users SET admin = 1 WHERE id = ?`, root)

	begins, committedBetween := 0, 0
	restore := pack.SetAfterBeginForTests(func(tx *sql.Tx) {
		begins++
		var n int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM group_members`).Scan(&n); err != nil {
			t.Errorf("read in the transaction: %v", err)
		}
		if _, err := other.Exec(`INSERT INTO other_writes VALUES (1)`); err == nil {
			committedBetween++
		}
	})
	defer restore()

	g, err := s.Create(ctx, root, "Class 3B", "")
	if err != nil {
		t.Fatal(err)
	}
	steps := []struct {
		name string
		run  func() error
	}{
		{"update", func() error {
			d := "Thursdays"
			_, err := s.Update(ctx, root, g.ID, groups.Patch{Description: &d})
			return err
		}},
		{"set member", func() error { _, _, err := s.SetMember(ctx, root, g.ID, ann, groups.RoleGroupAdmin); return err }},
		{"request", func() error { _, _, err := s.Request(ctx, ann, g.ID, "cat"); return err }},
		{"accept", func() error { return s.Accept(ctx, cat, g.ID) }},
		{"leave", func() error { return s.Leave(ctx, cat, g.ID) }},
		{"request again", func() error { _, _, err := s.Request(ctx, ann, g.ID, "cat"); return err }},
		{"remove", func() error { return s.Remove(ctx, ann, g.ID, cat, true) }},
		{"delete", func() error { return s.Delete(ctx, root, g.ID) }},
	}
	for _, step := range steps {
		before := begins
		if err := step.run(); err != nil {
			t.Errorf("%s: %v", step.name, err)
		}
		if begins == before {
			t.Errorf("%s: its transaction did not begin through pack.BeginWrite", step.name)
		}
	}
	if committedBetween > 0 {
		t.Errorf("another connection committed inside %d of %d group transactions", committedBetween, begins)
	}
}
