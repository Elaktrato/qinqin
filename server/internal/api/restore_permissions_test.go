package api_test

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// #330 review authz-1: a personal restore applies the #319 permissions the
// routes apply. With changeLanguage, changeTheme and uploadTexts denied, the
// archive's interface language, own themes, theme choice and books are not
// restored: the current language, own themes and theme choice stay, the
// books are left out, and the result names each in skipped.
func TestRestoreKeepsTheGroupPermissions(t *testing.T) {
	e := newBackupEnv(t)
	alice := registerUser(t, e.ts.URL, "alice", "")
	bob := registerUser(t, e.ts.URL, "bobby", alice)
	bobID := userID(t, e.db, "bobby")
	ws := createWorkspace(t, e.ts.URL, bob, "zh", "")

	// While allowed: German, an own theme, the light mode and a text.
	put := func(path string, body any, want int) {
		t.Helper()
		if r := doJSON(t, http.MethodPut, e.ts.URL, path, bob, body); r.StatusCode != want {
			t.Fatalf("PUT %s = %d, want %d", path, r.StatusCode, want)
		}
	}
	put("/api/me/interface-language", map[string]any{"language": "de"}, 200)
	put("/api/themes/own/own-mine", mochaTheme("own-mine"), 201)
	put("/api/rows/appearance", map[string]any{"version": 1, "mode": "light"}, 200)
	if code, body := postFile(t, e.ts.URL, bob, "/api/library/import", "a.txt", []byte("你好。我是学生。"),
		map[string]string{"workspace": strconv.FormatInt(ws, 10), "kind": "file", "title": "t"}); code != 201 {
		t.Fatalf("text import = %d %v", code, body)
	}
	archive := e.export(t, bob)
	put("/api/me/interface-language", map[string]any{"language": "en"}, 200)
	if r := doJSON(t, http.MethodDelete, e.ts.URL, "/api/themes/own/own-mine", bob, nil); r.StatusCode != 204 {
		t.Fatalf("delete theme = %d", r.StatusCode)
	}
	put("/api/themes/own/own-kept", mochaTheme("own-kept"), 201)
	put("/api/rows/appearance", map[string]any{"version": 1, "mode": "dark"}, 200)

	if _, err := e.db.Exec(`INSERT INTO permission_defaults (perm_key, allowed, updated_at) VALUES ('changeLanguage', 0, 't'), ('changeTheme', 0, 't'), ('uploadTexts', 0, 't')`); err != nil {
		t.Fatal(err)
	}
	code, rt, eb := e.upload(t, bob, archive)
	if code != 202 {
		t.Fatalf("upload = %d %+v", code, eb)
	}
	e.wait(t)
	if c, eb := e.apply(t, bob, rt, map[string]any{"confirm": "bobby", "password": "Secret-pass-1-bobby"}); c != 202 {
		t.Fatalf("apply = %d %+v", c, eb)
	}
	e.wait(t)
	_, st := e.status(t, bob, rt)
	if st.Status != "done" {
		t.Fatalf("restore %s %+v", st.Status, st.Error)
	}
	var lang string
	e.db.QueryRow(`SELECT IFNULL(interface_language, '') FROM users WHERE id = ?`, bobID).Scan(&lang)
	if lang != "en" {
		t.Errorf("interface language after the restore = %q, want the current en", lang)
	}
	var themes []string
	rows, _ := e.db.Query(`SELECT theme_id FROM user_themes WHERE user_id = ?`, bobID)
	for rows.Next() {
		var id string
		rows.Scan(&id)
		themes = append(themes, id)
	}
	rows.Close()
	if !slices.Equal(themes, []string{"own-kept"}) {
		t.Errorf("own themes after the restore = %v, want the current [own-kept]", themes)
	}
	var appearance string
	e.db.QueryRow(`SELECT data FROM keyed_rows WHERE user_id = ? AND workspace_id IS NULL AND key = 'appearance'`, bobID).Scan(&appearance)
	if !strings.Contains(appearance, `"dark"`) {
		t.Errorf("appearance after the restore = %s, want the current dark mode", appearance)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM library_books WHERE user_id = ?`, bobID); n != 0 {
		t.Errorf("%d books restored while uploadTexts is denied", n)
	}
	skipped := fmt.Sprint(st.Result["skipped"])
	for _, k := range []string{"interfaceLanguage", "ownThemes", "themeChoice", "books"} {
		if !strings.Contains(skipped, k) {
			t.Errorf("the result's skipped %s does not name %s", skipped, k)
		}
	}
}
