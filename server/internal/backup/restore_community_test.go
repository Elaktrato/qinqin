package backup

import (
	"context"
	"slices"
	"testing"

	"qinqin/internal/auth"
)

// A restore gives every workspace a new id. The community rows that are
// kept on restore and name a workspace follow it to its new id (review
// server-1): the journal share still reaches its restored entry (so Prune
// leaves it and other people's comments alone), the challenge target still
// counts, a re-published deck stays one deck, the reminder facts and the
// reactions to a milestone keep their workspace. A row of a workspace the
// archive does not hold is handled as a workspace delete would: the
// challenge target and the reminder facts go, the published deck stays.
func TestRestoreRemapsKeptWorkspaceRows(t *testing.T) {
	w := newWorld(t)
	uid, ws := w.AliceUID, w.Alice.WS1
	exec(t, w.DB, `INSERT INTO journal_entries (user_id, workspace_id, id, date, title, text, source, created_at, updated_at)
		VALUES (?, ?, 'E1', '2026-11-28', '', '我是很好。', 'typed', '2026-11-28T09:00:00Z', '2026-11-28T09:00:00Z')`, uid, ws)
	a := openExport(t, w, uid)
	extraWS, _ := scramble(t, w)
	exec(t, w.DB, `INSERT INTO journal_shares (id, user_id, workspace_id, entry_id, created_at) VALUES (5, ?, ?, 'E1', 't')`, uid, ws)
	exec(t, w.DB, `INSERT INTO journal_share_targets (share_id, user_id, target_id, created_at) VALUES (5, ?, ?, 't')`, uid, w.BobID)
	exec(t, w.DB, `INSERT INTO journal_share_comments (share_id, user_id, kind, text, created_at, updated_at) VALUES (5, ?, 'comment', 'bob says hi', 't', 't')`, w.BobID)
	exec(t, w.DB, `INSERT INTO user_groups (id, name, name_norm, created_at, updated_at) VALUES (7, 'G', 'g', 't', 't')`)
	for _, c := range []int{3, 4} {
		exec(t, w.DB, `INSERT INTO challenges (id, group_id, user_id, name, start_date, end_date, created_at) VALUES (?, 7, ?, 'c', '2026-11-01', '2026-12-31', 't')`, c, w.BobID)
	}
	exec(t, w.DB, `INSERT INTO challenge_members (challenge_id, user_id, workspace_id, kind, amount, joined_at) VALUES (3, ?, ?, 'reviews', 10, 't')`, uid, ws)
	exec(t, w.DB, `INSERT INTO challenge_members (challenge_id, user_id, workspace_id, kind, amount, joined_at) VALUES (4, ?, ?, 'reviews', 10, 't')`, uid, extraWS)
	exec(t, w.DB, `INSERT INTO challenge_members (challenge_id, user_id, workspace_id, kind, amount, joined_at) VALUES (3, ?, ?, 'reviews', 10, 't')`, w.BobID, w.Bob.WS1)
	exec(t, w.DB, `INSERT INTO shared_decks (source_id, user_id, workspace_id, deck_id, name, language, licence, author, created_at, updated_at)
		VALUES ('s1', ?, ?, 'd1', 'D', 'zh', 'CC-BY-4.0', 'alice', 't', 't')`, uid, ws)
	exec(t, w.DB, `INSERT INTO shared_decks (source_id, user_id, workspace_id, deck_id, name, language, licence, author, created_at, updated_at)
		VALUES ('s2', ?, ?, 'd2', 'D2', 'zh', 'CC-BY-4.0', 'alice', 't', 't')`, uid, extraWS)
	exec(t, w.DB, `DELETE FROM reminder_facts WHERE user_id = ?`, uid)
	exec(t, w.DB, `INSERT INTO reminder_facts (user_id, workspace_id, as_of, data, updated_at) VALUES (?, ?, 't', '{}', 't'), (?, ?, 't', '{}', 't')`, uid, ws, uid, extraWS)
	mItem := func(id int64) string { return "m:" + itoa64(id) + ":streak-7" }
	exec(t, w.DB, `INSERT INTO activity_reactions (target_id, item_id, user_id, created_at) VALUES (?, ?, ?, 't'), (?, 'd:9', ?, 't'), (?, ?, ?, 't')`,
		uid, mItem(ws), w.BobID, uid, w.BobID, w.BobID, mItem(w.Bob.WS1), uid)

	if _, rep, err := Restore(context.Background(), deps(w), uid, 0, a, Options{}); err != nil {
		t.Fatalf("Restore: %v (%+v)", err, rep)
	}
	var newWS int64
	if err := w.DB.QueryRow(`SELECT workspace_id FROM journal_entries WHERE user_id = ? AND id = 'E1'`, uid).Scan(&newWS); err != nil {
		t.Fatalf("entry not restored: %v", err)
	}
	if newWS == ws {
		t.Fatalf("the restore kept the workspace id %d", ws)
	}
	count := func(q string, args ...any) int {
		t.Helper()
		var n int
		if err := w.DB.QueryRow(q, args...).Scan(&n); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		return n
	}
	if n := count(`SELECT COUNT(*) FROM journal_shares WHERE id = 5 AND workspace_id = ?`, newWS); n != 1 {
		t.Errorf("the kept journal share does not reach its restored entry (Prune would delete it and bob's comment)")
	}
	if n := count(`SELECT COUNT(*) FROM challenge_members m JOIN workspaces w ON w.id = m.workspace_id WHERE m.challenge_id = 3 AND m.user_id = ?`, uid); n != 1 {
		t.Errorf("the kept challenge target points at a deleted workspace")
	}
	if n := count(`SELECT COUNT(*) FROM challenge_members WHERE challenge_id = 4`); n != 0 {
		t.Errorf("the challenge target of a workspace outside the archive survived")
	}
	if n := count(`SELECT COUNT(*) FROM challenge_members WHERE user_id = ? AND workspace_id = ?`, w.BobID, w.Bob.WS1); n != 1 {
		t.Errorf("bob's challenge target changed")
	}
	if n := count(`SELECT COUNT(*) FROM shared_decks WHERE source_id = 's1' AND workspace_id = ?`, newWS); n != 1 {
		t.Errorf("the published deck does not follow its workspace (a re-publish would make a second deck)")
	}
	if n := count(`SELECT COUNT(*) FROM shared_decks WHERE source_id = 's2' AND workspace_id = ?`, extraWS); n != 1 {
		t.Errorf("a published deck outlives its workspace, also on a restore")
	}
	if n := count(`SELECT COUNT(*) FROM reminder_facts WHERE user_id = ? AND workspace_id = ?`, uid, newWS); n != 1 {
		t.Errorf("the reminder facts do not follow their workspace")
	}
	if n := count(`SELECT COUNT(*) FROM reminder_facts WHERE user_id = ?`, uid); n != 1 {
		t.Errorf("%d reminder fact rows, want only the remapped one", n)
	}
	if n := count(`SELECT COUNT(*) FROM activity_reactions WHERE target_id = ? AND item_id = ?`, uid, mItem(newWS)); n != 1 {
		t.Errorf("the reaction to a milestone lost its item")
	}
	if n := count(`SELECT COUNT(*) FROM activity_reactions WHERE target_id = ? AND item_id = 'd:9'`, uid); n != 1 {
		t.Errorf("a reaction to a deck item changed")
	}
	if n := count(`SELECT COUNT(*) FROM activity_reactions WHERE target_id = ? AND item_id = ?`, w.BobID, mItem(w.Bob.WS1)); n != 1 {
		t.Errorf("a reaction to bob's milestone changed")
	}
}

// Guard: every table kept on restore whose rows name a workspace is
// remapped by the restore, so the next such table cannot be forgotten.
func TestEveryKeptWorkspaceTableIsRemapped(t *testing.T) {
	var kept []string
	for _, tb := range auth.UserTables() {
		if tb.Restore == auth.RestoreKeep && slices.Contains(tb.Columns, "workspace_id") {
			kept = append(kept, tb.Name)
		}
	}
	remapped := RemappedWorkspaceTables()
	for _, name := range kept {
		if !slices.Contains(remapped, name) {
			t.Errorf("%s is kept on restore and names a workspace, but the restore does not remap it (restore_kept.go keptWorkspaceTables)", name)
		}
	}
	for _, name := range remapped {
		if !slices.Contains(kept, name) {
			t.Errorf("%s is remapped by the restore but is not a kept table with a workspace_id column", name)
		}
	}
}
