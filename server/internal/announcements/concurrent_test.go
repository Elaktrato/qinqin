package announcements_test

import (
	"database/sql"
	"testing"

	"qinqin/internal/announcements"
	"qinqin/internal/dbtest"
	"qinqin/internal/dbx"
	"qinqin/internal/groups"
)

// Every announcement transaction holds SQLite's write lock from its start. A
// deferred transaction that reads first (the limit count, the stored state)
// takes a WAL snapshot; its first write then fails at once with
// SQLITE_BUSY(_SNAPSHOT) when another connection holds the write lock or
// committed in between, and the busy timeout does not help: creating a group's
// announcement answered 500 in CI while the page load's time-zone write held
// the lock (announcements.spec.ts).
func TestAnnouncementWritesHoldTheWriteLockFromTheStart(t *testing.T) {
	sqlDB, path := dbtest.OpenPath(t)
	if _, err := sqlDB.Exec(`CREATE TABLE other_writes (n INTEGER)`); err != nil {
		t.Fatal(err)
	}
	other, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(0)&_pragma=journal_mode(WAL)") // reopen
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { other.Close() })
	s := &announcements.Store{DB: sqlDB}
	root, ann := user(t, sqlDB, "root"), user(t, sqlDB, "ann")
	sqlDB.Exec(`UPDATE users SET admin = 1 WHERE id = ?`, root)
	gs := &groups.Store{DB: sqlDB}
	g, err := gs.Create(ctx, root, "Class 3B", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := gs.SetMember(ctx, root, g.ID, ann, groups.RoleGroupAdmin); err != nil {
		t.Fatal(err)
	}
	group := announcements.GroupScope(g.ID)

	begins, committedBetween := 0, 0
	restore := dbx.SetAfterBeginForTests(func(tx *sql.Tx) {
		begins++
		var n int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM announcements`).Scan(&n); err != nil {
			t.Errorf("read in the transaction: %v", err)
		}
		if _, err := other.Exec(`INSERT INTO other_writes VALUES (1)`); err == nil {
			committedBetween++
		}
	})
	defer restore()

	var own, srv announcements.Announcement
	steps := []struct {
		name string
		run  func() error
	}{
		{"create in the group", func() (err error) {
			own, err = s.Create(ctx, ann, group, announcements.Input{Severity: "info", Lang: "en", Title: "Class note", Body: "x"})
			return err
		}},
		{"create on the server", func() (err error) {
			srv, err = s.Create(ctx, root, announcements.ServerScope, announcements.Input{Audience: "all", Severity: "info", Lang: "en", Title: "Server", Body: "y"})
			return err
		}},
		{"update in the group", func() error {
			_, err := s.Update(ctx, ann, group, own.ID, announcements.Patch{Title: ptr("Class note, edited")})
			return err
		}},
		{"update on the server", func() error {
			_, err := s.Update(ctx, root, announcements.ServerScope, srv.ID, announcements.Patch{Title: ptr("Server, edited")})
			return err
		}},
		{"delete in the group", func() error { return s.Delete(ctx, ann, group, own.ID) }},
		{"delete on the server", func() error { return s.Delete(ctx, root, announcements.ServerScope, srv.ID) }},
	}
	for _, step := range steps {
		before := begins
		if err := step.run(); err != nil {
			t.Errorf("%s: %v", step.name, err)
		}
		if begins == before {
			t.Errorf("%s: its transaction did not begin through dbx.BeginWrite", step.name)
		}
	}
	if committedBetween > 0 {
		t.Errorf("another connection committed inside %d of %d announcement transactions", committedBetween, begins)
	}
}
