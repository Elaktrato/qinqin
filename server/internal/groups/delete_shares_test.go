package groups_test

import (
	"slices"
	"testing"
)

// A group delete takes the library shares and journal share targets that
// name the group (review: they were left behind as orphan rows). A book
// shared only with the deleted group is no longer shared: its hidden mark
// goes too; one still shared with another group keeps it.
func TestDeleteGroupTakesItsShares(t *testing.T) {
	w := newWorld(t)
	gid := w.g.ID
	other, err := w.s.Create(ctx, w.root, "Other", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO library_shares (user_id, book_id, group_id, created_at) VALUES (?, 11, ?, 't'), (?, 11, ?, 't'), (?, 12, ?, 't')`,
			[]any{w.ann, gid, w.ann, other.ID, w.ann, gid}},
		{`INSERT INTO hidden_content (content_kind, content_id, created_at) VALUES ('book', 11, 't'), ('book', 12, 't')`, nil},
		{`INSERT INTO journal_shares (id, user_id, workspace_id, entry_id, created_at) VALUES (5, ?, 1, 'E1', 't')`, []any{w.ann}},
		{`INSERT INTO journal_share_targets (share_id, user_id, group_id, created_at) VALUES (5, ?, ?, 't'), (5, ?, ?, 't')`,
			[]any{w.ann, gid, w.ann, other.ID}},
		{`INSERT INTO journal_share_targets (share_id, user_id, target_id, created_at) VALUES (5, ?, ?, 't')`, []any{w.ann, w.ben}},
	} {
		if _, err := w.db.Exec(q.sql, q.args...); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.s.Delete(ctx, w.root, gid); err != nil {
		t.Fatal(err)
	}
	noGroupRefs(t, w.db, gid)
	count := func(q string, args ...any) int {
		t.Helper()
		var n int
		if err := w.db.QueryRow(q, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := count(`SELECT COUNT(*) FROM library_shares WHERE group_id = ?`, gid); n != 0 {
		t.Errorf("%d library shares of the deleted group left", n)
	}
	if n := count(`SELECT COUNT(*) FROM library_shares WHERE group_id = ?`, other.ID); n != 1 {
		t.Errorf("the other group's library share: %d rows, want 1", n)
	}
	if n := count(`SELECT COUNT(*) FROM journal_share_targets WHERE group_id = ?`, gid); n != 0 {
		t.Errorf("%d journal share targets of the deleted group left", n)
	}
	if n := count(`SELECT COUNT(*) FROM journal_share_targets WHERE share_id = 5`); n != 2 {
		t.Errorf("the share's other targets: %d, want 2", n)
	}
	var hidden []int64
	rows, err := w.db.Query(`SELECT content_id FROM hidden_content WHERE content_kind = 'book' ORDER BY content_id`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var id int64
		rows.Scan(&id)
		hidden = append(hidden, id)
	}
	rows.Close()
	if !slices.Equal(hidden, []int64{11}) {
		t.Errorf("hidden books after delete %v, want [11] (12 is no longer shared)", hidden)
	}
}
