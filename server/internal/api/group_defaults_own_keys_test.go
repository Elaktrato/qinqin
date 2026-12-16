package api_test

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

// A group admin whom the server admin
// denies changeTheme and changeLanguage (#319) sets their own theme and
// interface language through their group's defaults (#314): they write the
// group profile and apply it to the group's active members, themselves
// included.
func TestGroupDefaultsKeepTheActorsThemeAndLanguageKeys(t *testing.T) {
	e := newPermEnv(t)
	// The server admin denies both keys to everyone (server default).
	e.want("PUT", "/api/admin/permissions", e.root, map[string]any{"defaults": map[string]bool{"changeTheme": false, "changeLanguage": false}}, 200)

	// ann (a group admin of Class) may not change her theme or language herself.
	if st, pe := callRaw(t, "PUT", e.url, "/api/rows/appearance", e.ann, `{"version":1,"mode":"dark"}`); st != 403 || pe.Permission != "changeTheme" {
		t.Fatalf("precondition: ann's own theme change = %d %+v, want 403 changeTheme", st, pe)
	}
	if st, pe := callRaw(t, "PUT", e.url, "/api/me/interface-language", e.ann, `{"language":"de"}`); st != 403 || pe.Permission != "changeLanguage" {
		t.Fatalf("precondition: ann's own language change = %d %+v, want 403 changeLanguage", st, pe)
	}

	// Through her group's defaults, applied to the group's members, herself included.
	e.want("PUT", "/api/groups/"+e.class+"/defaults", e.ann, map[string]any{"profile": map[string]any{
		"version": 1, "interfaceLanguage": "de", "appearance": map[string]any{"version": 1, "mode": "dark"},
	}}, 200)
	e.want("POST", "/api/groups/"+e.class+"/defaults/apply", e.ann, map[string]any{"fields": []string{"appearance", "interfaceLanguage"}}, 200)

	if st, body := getRow(t, e.url, e.ann); st == 200 && strings.Contains(body, `"mode":"dark"`) {
		t.Errorf("ann, denied changeTheme, set her own theme through the group defaults: %s", body)
	}
	if got := meInterfaceLanguage(t, e.url, e.ann); got == "de" {
		t.Errorf("ann, denied changeLanguage, set her own interface language through the group defaults: %q", got)
	}
	// The members still get the group's defaults.
	if got := meInterfaceLanguage(t, e.url, e.ben); got != "de" {
		t.Errorf("ben's interface language = %q, want the group default de", got)
	}
}

func getRow(t *testing.T, url, token string) (int, string) {
	t.Helper()
	req, _ := http.NewRequest("GET", url+"/api/rows/appearance", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(b)
}
