package backup

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
)

// The exam target (docs/contracts/studyplan/README.md, #226) is the workspace
// keyed row `study-plan`: a level by pack id and ord, and a date, no entry,
// card or workspace id. A live row is exported and restored into the
// remapped workspace with its data unchanged; a tombstone is not exported.
// Pinning test: the generic keyed-row path, no study-plan code.
func TestStudyPlanTargetSurvivesExportAndRestore(t *testing.T) {
	src := newWorld(t)
	tg := newTarget(t, nil)
	target := `{"version":1,"scheme":"hsk-words","level":4,"date":"2027-06-30","setOn":"2026-11-28","note":"kept"}`
	exec(t, src.DB, `INSERT INTO keyed_rows (user_id, workspace_id, key, data, version, updated_at, modified_at, deleted_at)
		VALUES (?, ?, 'study-plan', ?, 1, '2026-11-28T08:00:00Z', '2026-11-28T08:00:00Z', NULL)`, src.AliceUID, src.Alice.WS1, target)
	exec(t, src.DB, `INSERT INTO keyed_rows (user_id, workspace_id, key, data, version, updated_at, modified_at, deleted_at)
		VALUES (?, ?, 'study-plan', '{"version":1}', 2, '2026-11-28T08:00:00Z', '2026-11-28T08:00:00Z', '2026-11-28T09:00:00Z')`, src.AliceUID, src.Alice.WS2)

	if _, _, err := Restore(context.Background(), deps(tg.baseWorld), tg.UID, 0, openExport(t, src, src.AliceUID), Options{DropUnresolved: true}); err != nil {
		t.Fatal(err)
	}
	rs, err := tg.DB.Query(`SELECT p.data, w.language FROM keyed_rows p JOIN workspaces w ON w.id = p.workspace_id
		WHERE p.user_id = ? AND w.user_id = ? AND p.key = 'study-plan' AND p.deleted_at IS NULL`, tg.UID, tg.UID)
	if err != nil {
		t.Fatal(err)
	}
	defer rs.Close()
	var got []map[string]any
	for rs.Next() {
		var body, lang string
		if err := rs.Scan(&body, &lang); err != nil {
			t.Fatal(err)
		}
		var v map[string]any
		if err := json.Unmarshal([]byte(body), &v); err != nil {
			t.Fatal(err)
		}
		v["@language"] = lang
		got = append(got, v)
	}
	var want map[string]any
	_ = json.Unmarshal([]byte(target), &want)
	want["@language"] = "zh"
	if !reflect.DeepEqual(got, []map[string]any{want}) {
		t.Errorf("restored study-plan rows %v\nwant %v (the live row only, in the workspace it came from)", got, want)
	}
}
