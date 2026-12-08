package backup

import (
	"context"
	"fmt"
	"testing"
)

// A personal backup carries a speaking card (#136) out and back in. Its
// recordings never are: they stay on the learner's device (cards/README.md
// "Speaking"), so the archive has nothing of them to carry.
func TestBackupCarriesSpeakingCard(t *testing.T) {
	w := newWorld(t)
	uid := w.AliceUID
	exec(t, w.DB, `INSERT INTO study_cards (user_id, workspace_id, id, kind, entry_id, deck_ids, created_at, version, updated_at, modified_at)
		VALUES (?, ?, ?, 'speaking', ?, '["general"]', '2026-11-10T08:00:00Z', 1, '2026-11-10T08:00:00Z', '2026-11-10T08:00:00Z')`,
		uid, w.Alice.WS1, fmt.Sprintf("c-speaking-%d", w.E1), w.E1)

	a := openExport(t, w, uid)
	exec(t, w.DB, `DELETE FROM study_cards WHERE user_id = ? AND kind = 'speaking'`, uid)
	if _, rep, err := Restore(context.Background(), deps(w), uid, 0, a, Options{}); err != nil {
		t.Fatalf("Restore: %v (%+v)", err, rep)
	}
	var id string
	var entry int64
	if err := w.DB.QueryRow(`SELECT id, entry_id FROM study_cards WHERE user_id = ? AND kind = 'speaking' AND deleted_at IS NULL`, uid).Scan(&id, &entry); err != nil {
		t.Fatalf("speaking card not restored: %v", err)
	}
	if want := fmt.Sprintf("c-speaking-%d", entry); id != want {
		t.Errorf("speaking card id %q, want %q", id, want)
	}
}
