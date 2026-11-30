package backup

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
)

// A personal backup carries a dictation card (#229) out and back in, and the
// workspace's dictation setting (slow playback, free replays) travels with the
// workspace settings, verbatim.
func TestBackupCarriesDictationCardAndSetting(t *testing.T) {
	w := newWorld(t)
	uid := w.AliceUID
	exec(t, w.DB, `UPDATE workspaces SET settings = json_patch(settings, '{"dictation":{"slow":true,"freeReplays":5}}') WHERE id = ?`, w.Alice.WS1)
	exec(t, w.DB, `INSERT INTO study_cards (user_id, workspace_id, id, kind, entry_id, deck_ids, created_at, version, updated_at, modified_at)
		VALUES (?, ?, ?, 'dictation', ?, '["general"]', '2026-11-10T08:00:00Z', 1, '2026-11-10T08:00:00Z', '2026-11-10T08:00:00Z')`,
		uid, w.Alice.WS1, fmt.Sprintf("c-dictation-%d", w.E1), w.E1)

	data, _ := exportBytes(t, w, uid)
	files, _ := unzipAll(t, data)
	var ws []struct {
		Language string         `json:"language"`
		Settings map[string]any `json:"settings"`
	}
	if err := json.Unmarshal(files[NameWorkspaces], &ws); err != nil {
		t.Fatalf("workspaces: %v", err)
	}
	found := false
	for _, x := range ws {
		if d, ok := x.Settings["dictation"].(map[string]any); ok {
			found = d["slow"] == true && d["freeReplays"] == float64(5)
		}
	}
	if !found {
		t.Errorf("the dictation setting is not in the archive's workspaces: %s", files[NameWorkspaces])
	}

	a := openExport(t, w, uid)
	exec(t, w.DB, `DELETE FROM study_cards WHERE user_id = ? AND kind = 'dictation'`, uid)
	if _, rep, err := Restore(context.Background(), deps(w), uid, 0, a, Options{}); err != nil {
		t.Fatalf("Restore: %v (%+v)", err, rep)
	}
	var id string
	var entry int64
	if err := w.DB.QueryRow(`SELECT id, entry_id FROM study_cards WHERE user_id = ? AND kind = 'dictation' AND deleted_at IS NULL`, uid).Scan(&id, &entry); err != nil {
		t.Fatalf("dictation card not restored: %v", err)
	}
	if want := fmt.Sprintf("c-dictation-%d", entry); id != want {
		t.Errorf("dictation card id %q, want %q", id, want)
	}
}
