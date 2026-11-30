package backup

import (
	"context"
	"fmt"
	"testing"
)

// A personal backup carries a listening card (#135) and a card of a kind this
// server does not know (a newer client's, contract 61) out and back in: the
// export does not fail on the foreign kind, the restore stores both with their
// kinds, and the derived ids follow the entry.
func TestBackupCarriesListeningAndForeignKindCards(t *testing.T) {
	w := newWorld(t)
	uid := w.AliceUID
	for _, kind := range []string{"listening", "flash"} {
		exec(t, w.DB, `INSERT INTO study_cards (user_id, workspace_id, id, kind, entry_id, deck_ids, created_at, version, updated_at, modified_at)
			VALUES (?, ?, ?, ?, ?, '["general"]', '2026-11-10T08:00:00Z', 1, '2026-11-10T08:00:00Z', '2026-11-10T08:00:00Z')`,
			uid, w.Alice.WS1, fmt.Sprintf("c-%s-%d", kind, w.E1), kind, w.E1)
	}
	a := openExport(t, w, uid)
	exec(t, w.DB, `DELETE FROM study_cards WHERE user_id = ? AND kind IN ('listening', 'flash')`, uid)
	if _, rep, err := Restore(context.Background(), deps(w), uid, 0, a, Options{}); err != nil {
		t.Fatalf("Restore: %v (%+v)", err, rep)
	}
	for _, kind := range []string{"listening", "flash"} {
		var id string
		var entry int64
		err := w.DB.QueryRow(`SELECT id, entry_id FROM study_cards WHERE user_id = ? AND kind = ? AND deleted_at IS NULL`, uid, kind).Scan(&id, &entry)
		if err != nil {
			t.Errorf("%s card not restored: %v", kind, err)
			continue
		}
		if want := fmt.Sprintf("c-%s-%d", kind, entry); id != want {
			t.Errorf("%s card id %q, want %q", kind, id, want)
		}
	}
}
