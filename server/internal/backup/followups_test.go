package backup

import (
	"context"
	"testing"
)

// #298: the follow-ups of an entry's review travel in the personal backup
// (journal:followups:entry:<id>, after the entry and its review) and come
// back on a restore.
func TestExportAndRestoreFollowups(t *testing.T) {
	w := newWorld(t)
	uid, ws := w.AliceUID, w.Alice.WS1
	exec(t, w.DB, `INSERT INTO journal_entries (user_id, workspace_id, id, date, title, text, source, created_at, updated_at)
		VALUES (?, ?, 'E1', '2026-11-28', '', '我是很好。', 'typed', '2026-11-28T09:00:00Z', '2026-11-28T09:00:00Z')`, uid, ws)
	exec(t, w.DB, `INSERT INTO journal_reviews (user_id, workspace_id, entry_id, text_hash, annotations, overall, model, provider, fallback_from, dropped, created_at)
		VALUES (?, ?, 'E1', 'h', '[{"id":"a1","quote":"是很","prefix":"我","suffix":"好。","correction":"很","explanation":"e","category":"grammar","kind":"mistake"}]', '{"summary":"","strengths":[],"focus":[]}', 'm', 'anthropic', '', '{}', '2026-11-28T10:00:00Z')`, uid, ws)
	exec(t, w.DB, `INSERT INTO journal_followups (user_id, workspace_id, source, source_id, review_at, threads, not_mistakes, updated_at)
		VALUES (?, ?, 'entry', 'E1', '2026-11-28T10:00:00Z',
		'[{"annotationId":"a1","messages":[{"seq":1,"role":"learner","text":"为什么？","textHash":"h","turnId":"q1","createdAt":"2026-11-28T10:01:00Z"},{"seq":2,"role":"tutor","text":"Because.","textHash":"h","originalOk":true,"model":"m","provider":"anthropic","turnId":"q1","createdAt":"2026-11-28T10:01:00Z"}]}]',
		'["a1"]', '2026-11-28T10:01:00Z')`, uid, ws)

	a := openExport(t, w, uid)
	var keep int64
	w.DB.QueryRow(`SELECT id FROM sessions WHERE token_hash = 'keep'`).Scan(&keep)
	if res, rep, err := Restore(context.Background(), deps(w), uid, keep, a, Options{}); err != nil || res.DroppedRows != 0 {
		t.Fatalf("Restore: %v (%+v, %+v)", err, res, rep)
	}
	var threads, marks string
	if err := w.DB.QueryRow(`SELECT threads, not_mistakes FROM journal_followups WHERE user_id = ? AND source = 'entry' AND source_id = 'E1'`, uid).Scan(&threads, &marks); err != nil {
		t.Fatalf("no follow-ups after the restore: %v", err)
	}
	if marks != `["a1"]` || len(threads) < 100 {
		t.Errorf("after restore: threads %s, marks %s", threads, marks)
	}
}
