package backup

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

const ownSunset = `{"id":"own-sunset","name":"Sunset","scheme":"dark","colors":{"chrome":"#11111b","panel":"#1e1e2e","raised":"#313244","line":"#45475a","text":"#cdd6f4","muted":"#a6adc8","good":"#a6e3a1","warn":"#f9e2af","bad":"#f38ba8","gradeAgain":"#f38ba8","gradeHard":"#fab387","gradeGood":"#a6e3a1","gradeEasy":"#89b4fa"},"accents":{"mauve":"#cba6f7"},"defaultAccent":"mauve"}`

func ownThemeIDs(t *testing.T, w *baseWorld, uid int64) string {
	t.Helper()
	rows, err := w.DB.Query(`SELECT theme_id FROM user_themes WHERE user_id = ? ORDER BY rowid`, uid)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		rows.Scan(&id)
		ids = append(ids, id)
	}
	return strings.Join(ids, ",")
}

// Your themes (#311) travel in account.json (ownThemes, the canonical file
// form) and replace the target's themes on restore.
func TestOwnThemesExportAndRestore(t *testing.T) {
	src := newWorld(t)
	exec(t, src.DB, `INSERT INTO user_themes (user_id, theme_id, data, created_at, updated_at) VALUES (?, 'own-sunset', ?, 't', 't')`, src.AliceUID, ownSunset)
	data, _ := exportBytes(t, src, src.AliceUID)
	files, _ := unzipAll(t, data)
	var acc struct {
		OwnThemes []json.RawMessage `json:"ownThemes"`
	}
	if err := json.Unmarshal(files[NameAccount], &acc); err != nil {
		t.Fatal(err)
	}
	if len(acc.OwnThemes) != 1 || string(acc.OwnThemes[0]) != ownSunset {
		t.Fatalf("exported ownThemes %s", acc.OwnThemes)
	}

	tg := newTarget(t, nil)
	exec(t, tg.DB, `INSERT INTO user_themes (user_id, theme_id, data, created_at, updated_at) VALUES (?, 'own-old', ?, 't', 't')`,
		tg.UID, strings.Replace(ownSunset, "own-sunset", "own-old", 1))
	if _, _, err := Restore(context.Background(), deps(tg.baseWorld), tg.UID, 0, openExport(t, src, src.AliceUID), Options{DropUnresolved: true}); err != nil {
		t.Fatal(err)
	}
	if got := ownThemeIDs(t, tg.baseWorld, tg.UID); got != "own-sunset" {
		t.Errorf("after restore %q, want own-sunset", got)
	}
}

// A restore validates every theme like PUT /api/themes/own/{id}: CSS, an id
// without the prefix, a failing text check or a repeated id never lands;
// the rest of the restore goes on.
func TestOwnThemesRestoreRefusesBadThemes(t *testing.T) {
	files := sampleFiles(t)
	var acc map[string]any
	if err := json.Unmarshal(files[NameAccount], &acc); err != nil {
		t.Fatal(err)
	}
	bad := []string{
		strings.Replace(ownSunset, `"panel":"#1e1e2e"`, `"panel":"url(https://tracker.example/x)"`, 1),
		strings.Replace(ownSunset, `"own-sunset"`, `"sunset"`, 1),
		strings.Replace(strings.Replace(ownSunset, `"text":"#cdd6f4"`, `"text":"#1e1e2e"`, 1), "own-sunset", "own-weak", 1),
		ownSunset, // kept
		ownSunset, // a repeat: dropped
	}
	var list []json.RawMessage
	for _, b := range bad {
		list = append(list, json.RawMessage(b))
	}
	acc["ownThemes"] = list
	files[NameAccount], _ = json.Marshal(acc)
	a, err := Open(writeZip(t, files, zopts{}))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer a.Close()
	tg, _ := sampleTarget(t)
	res, _, err := Restore(context.Background(), deps(tg.baseWorld), tg.UID, 0, a, Options{})
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if got := ownThemeIDs(t, tg.baseWorld, tg.UID); got != "own-sunset" {
		t.Errorf("restored %q, want own-sunset only", got)
	}
	if res.DroppedRows < 4 {
		t.Errorf("dropped %d, want at least 4", res.DroppedRows)
	}
}
