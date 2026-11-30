package backup

import (
	"context"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

// Several daily goals per workspace (docs/contracts/goals/goal-others.json,
// #162) live in the workspace row "goals:workspace" as the primary `history`
// plus the member `others`. A backup carries the row and a restore brings it
// back unchanged into the remapped workspace, every other goal included.
// Pinning test: the generic keyed-row path, no goals code.
func TestGoalsRowWithOtherGoalsSurvivesExportAndRestore(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/goals/goal-others.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Cases []struct {
			Name   string          `json:"name"`
			Expect json.RawMessage `json:"expect"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	var row json.RawMessage
	for _, c := range fixture.Cases {
		if c.Name == "make primary swaps the two goals from today" {
			row = c.Expect
		}
	}
	if row == nil {
		t.Fatal("fixture case not found")
	}
	var want map[string]any
	if err := json.Unmarshal(row, &want); err != nil {
		t.Fatal(err)
	}
	if others, _ := want["others"].([]any); len(others) == 0 {
		t.Fatalf("fixture row %s has no other goals", row)
	}

	src := newWorld(t)
	tg := newTarget(t, nil)
	exec(t, src.DB, `INSERT INTO keyed_rows (user_id, workspace_id, key, data, version, updated_at, modified_at, deleted_at)
		VALUES (?, ?, 'goals:workspace', ?, 1, '2026-11-30T08:00:00Z', '2026-11-30T08:00:00Z', NULL)`,
		src.AliceUID, src.Alice.WS2, string(row))

	if _, _, err := Restore(context.Background(), deps(tg.baseWorld), tg.UID, 0, openExport(t, src, src.AliceUID), Options{DropUnresolved: true}); err != nil {
		t.Fatal(err)
	}
	var body, lang string
	if err := tg.DB.QueryRow(`SELECT p.data, w.language FROM keyed_rows p JOIN workspaces w ON w.id = p.workspace_id
		WHERE p.user_id = ? AND w.user_id = ? AND p.key = 'goals:workspace' AND p.deleted_at IS NULL`, tg.UID, tg.UID).Scan(&body, &lang); err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatal(err)
	}
	if lang != "ja" || !reflect.DeepEqual(got, want) {
		t.Fatalf("restored goals row %s in the %s workspace, want %s in ja", body, lang, row)
	}
}
