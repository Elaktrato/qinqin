package api_test

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"testing"

	"qinqin/internal/api"
	"qinqin/internal/dbtest"
)

type themeEnv struct{ url, alice, bob string }

func newThemeEnv(t *testing.T) themeEnv {
	t.Helper()
	sqlDB := dbtest.Open(t)
	ts := newTestServer(sqlDB, api.New(sqlDB, t.TempDir(), nil))
	t.Cleanup(ts.Close)
	admin := registerUser(t, ts.URL, "root", "")
	return themeEnv{url: ts.URL, alice: registerUser(t, ts.URL, "alice", admin), bob: registerUser(t, ts.URL, "bob", admin)}
}

// mochaTheme is Catppuccin Mocha (every check passes) under the id.
func mochaTheme(id string) map[string]any {
	return map[string]any{"id": id, "name": "Sunset", "scheme": "dark",
		"colors": map[string]string{"chrome": "#11111b", "panel": "#1e1e2e", "raised": "#313244", "line": "#45475a",
			"text": "#cdd6f4", "muted": "#a6adc8", "good": "#a6e3a1", "warn": "#f9e2af", "bad": "#f38ba8",
			"gradeAgain": "#f38ba8", "gradeHard": "#fab387", "gradeGood": "#a6e3a1", "gradeEasy": "#89b4fa"},
		"accents": map[string]string{"mauve": "#cba6f7"}, "defaultAccent": "mauve"}
}

func errorBody(t *testing.T, r *http.Response) map[string]any {
	t.Helper()
	var b map[string]any
	decodeJSON(t, r, &b)
	return b
}

func uploadTheme(t *testing.T, e themeEnv, token string, file []byte) *http.Response {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, _ := mw.CreateFormFile("file", "themes.json")
	fw.Write(file)
	mw.Close()
	req, _ := http.NewRequest(http.MethodPost, e.url+"/api/themes/own/import", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

type ownList struct {
	Themes []struct {
		ID      string            `json:"id"`
		Name    string            `json:"name"`
		Colors  map[string]string `json:"colors"`
		PackID  string            `json:"packId"`
		Builtin bool              `json:"builtin"`
		Own     bool              `json:"own"`
	} `json:"themes"`
	Limit int `json:"limit"`
}

func listOwn(t *testing.T, e themeEnv, token string) ownList {
	t.Helper()
	r := doJSON(t, http.MethodGet, e.url, "/api/themes/own", token, nil)
	if r.StatusCode != 200 {
		t.Fatalf("list: %d", r.StatusCode)
	}
	var l ownList
	decodeJSON(t, r, &l)
	return l
}

func TestOwnThemesSaveListDelete(t *testing.T) {
	e := newThemeEnv(t)
	if l := listOwn(t, e, e.alice); len(l.Themes) != 0 || l.Limit != 32 {
		t.Fatalf("empty list: %+v", l)
	}
	if r := doJSON(t, http.MethodPut, e.url, "/api/themes/own/own-sunset", e.alice, mochaTheme("own-sunset")); r.StatusCode != 201 {
		t.Fatalf("create: %d %v", r.StatusCode, errorBody(t, r))
	}
	th := mochaTheme("own-sunset")
	th["name"] = "Sunset 2"
	if r := doJSON(t, http.MethodPut, e.url, "/api/themes/own/own-sunset", e.alice, th); r.StatusCode != 200 {
		t.Fatalf("replace: %d", r.StatusCode)
	}
	l := listOwn(t, e, e.alice)
	if len(l.Themes) != 1 || l.Themes[0].Name != "Sunset 2" || !l.Themes[0].Own || l.Themes[0].Builtin || l.Themes[0].PackID != "" {
		t.Fatalf("list: %+v", l)
	}
	// Your themes are not in the public list.
	r := doJSON(t, http.MethodGet, e.url, "/api/themes", "", nil)
	if body := readAll(t, r); strings.Contains(body, "own-sunset") {
		t.Error("GET /api/themes lists a personal theme")
	}
	if r := doJSON(t, http.MethodDelete, e.url, "/api/themes/own/own-sunset", e.alice, nil); r.StatusCode != 204 {
		t.Fatalf("delete: %d", r.StatusCode)
	}
	if r := doJSON(t, http.MethodDelete, e.url, "/api/themes/own/own-sunset", e.alice, nil); r.StatusCode != 404 {
		t.Errorf("second delete: %d", r.StatusCode)
	}
}

func TestOwnThemesRefusals(t *testing.T) {
	e := newThemeEnv(t)
	put := func(id string, body any) *http.Response {
		return doJSON(t, http.MethodPut, e.url, "/api/themes/own/"+id, e.alice, body)
	}
	// The path and the body name one id.
	if r := put("own-other", mochaTheme("own-sunset")); r.StatusCode != 400 || errorBody(t, r)["error"] != "bad_request" {
		t.Errorf("id mismatch: %d", r.StatusCode)
	}
	// No own- prefix.
	if r := put("sunset", mochaTheme("sunset")); r.StatusCode != 400 {
		t.Errorf("no prefix: %d", r.StatusCode)
	} else if b := errorBody(t, r); b["error"] != "theme_invalid" || b["code"] != "bad-id" || b["path"] != "$.id" {
		t.Errorf("no prefix: %v", b)
	}
	// A derived token is not a theme member.
	th := mochaTheme("own-sunset")
	th["onAccent"] = "#ffffff"
	if r := put("own-sunset", th); r.StatusCode != 400 || errorBody(t, r)["code"] != "unknown-member" {
		t.Errorf("unknown member: %d", r.StatusCode)
	}
	// A failing text check blocks; the answer carries the checks.
	weak := mochaTheme("own-weak")
	weak["colors"].(map[string]string)["muted"] = "#45475a"
	r := put("own-weak", weak)
	if r.StatusCode != 422 {
		t.Fatalf("weak: %d", r.StatusCode)
	}
	b := errorBody(t, r)
	if b["error"] != "theme_contrast" {
		t.Errorf("weak: %v", b)
	}
	if bl, _ := b["blocking"].([]any); len(bl) != 3 || bl[0].(map[string]any)["fg"] != "muted" {
		t.Errorf("blocking: %v", b["blocking"])
	}
	if ch, _ := b["checks"].([]any); len(ch) != 12 {
		t.Errorf("checks: %d", len(ch))
	}
	// A failing 3:1 check only warns: saved.
	soft := mochaTheme("own-soft")
	soft["accents"] = map[string]string{"mauve": "#cba6f7", "dim": "#313244"}
	if r := put("own-soft", soft); r.StatusCode != 201 {
		t.Errorf("a weak accent: %d", r.StatusCode)
	}
	// Too large.
	big := mochaTheme("own-big")
	big["name"] = strings.Repeat("x", 17<<10)
	if r := put("own-big", big); r.StatusCode != 413 {
		t.Errorf("too large: %d", r.StatusCode)
	}
	// The cap.
	for i := 0; i < 31; i++ {
		id := "own-t" + strings.Repeat("a", i+1)
		if r := put(id, mochaTheme(id)); r.StatusCode != 201 {
			t.Fatalf("%d: %d", i, r.StatusCode)
		}
	}
	if r := put("own-past", mochaTheme("own-past")); r.StatusCode != 409 || errorBody(t, r)["error"] != "theme_limit" {
		t.Errorf("past the cap: %d", r.StatusCode)
	}
}

// Security (#311): a theme value is a colour and nothing else. Every
// security case of docs/contracts/themes/own-themes.json is refused by the
// save and by the import, and nothing is stored.
func TestOwnThemesRefuseCSSInjection(t *testing.T) {
	e := newThemeEnv(t)
	raw, err := os.ReadFile("../../../docs/contracts/themes/own-themes.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx struct {
		Security []struct {
			Name string          `json:"name"`
			In   json.RawMessage `json:"in"`
		} `json:"security"`
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	for _, c := range fx.Security {
		if r := doRaw(t, http.MethodPut, e.url, "/api/themes/own/own-sunset", e.alice, string(c.In)); r.StatusCode != 400 {
			t.Errorf("%s: PUT %d", c.Name, r.StatusCode)
		} else if b := errorBody(t, r); b["error"] != "theme_invalid" {
			t.Errorf("%s: %v", c.Name, b)
		}
		file := append(append([]byte("["), c.In...), ']')
		if r := uploadTheme(t, e, e.alice, file); r.StatusCode != 400 {
			t.Errorf("%s: import %d", c.Name, r.StatusCode)
		}
	}
	if l := listOwn(t, e, e.alice); len(l.Themes) != 0 {
		t.Errorf("stored: %+v", l)
	}
}

func TestOwnThemesImport(t *testing.T) {
	e := newThemeEnv(t)
	file, _ := json.Marshal([]any{mochaTheme("sunset"), mochaTheme("own-dusk")})
	r := uploadTheme(t, e, e.alice, file)
	if r.StatusCode != 200 {
		t.Fatalf("import: %d %s", r.StatusCode, readAll(t, r))
	}
	var got struct {
		Themes []struct {
			Theme    map[string]any `json:"theme"`
			Checks   []any          `json:"checks"`
			Blocking []any          `json:"blocking"`
		} `json:"themes"`
	}
	decodeJSON(t, r, &got)
	if len(got.Themes) != 2 || got.Themes[0].Theme["id"] != "own-sunset" || got.Themes[1].Theme["id"] != "own-dusk" ||
		len(got.Themes[0].Checks) != 12 || len(got.Themes[0].Blocking) != 0 {
		t.Fatalf("import: %+v", got)
	}
	// A draft is in the theme file's form: exactly what PUT takes back.
	for _, k := range []string{"packId", "builtin", "own"} {
		if _, ok := got.Themes[0].Theme[k]; ok {
			t.Errorf("an imported draft carries %s", k)
		}
	}
	// Nothing is stored.
	if l := listOwn(t, e, e.alice); len(l.Themes) != 0 {
		t.Errorf("import stored %+v", l)
	}
	// Not JSON at all, a binary, a bad file, too large.
	if r := uploadTheme(t, e, e.alice, []byte("not json")); r.StatusCode != 400 || errorBody(t, r)["error"] != "theme_invalid" {
		t.Errorf("not json: %d", r.StatusCode)
	}
	if r := uploadTheme(t, e, e.alice, []byte("PK\x03\x04zipzipzip")); r.StatusCode != 400 || errorBody(t, r)["error"] != "theme_invalid" {
		t.Errorf("a zip: %d", r.StatusCode)
	}
	if r := uploadTheme(t, e, e.alice, append([]byte("[ "), bytes.Repeat([]byte(" "), 257<<10)...)); r.StatusCode != 413 {
		t.Errorf("too large: %d", r.StatusCode)
	}
}

func TestOwnThemesExport(t *testing.T) {
	e := newThemeEnv(t)
	if r := doJSON(t, http.MethodPut, e.url, "/api/themes/own/own-sunset", e.alice, mochaTheme("own-sunset")); r.StatusCode != 201 {
		t.Fatal(r.StatusCode)
	}
	r := doJSON(t, http.MethodGet, e.url, "/api/themes/own/own-sunset/export?as=file", e.alice, nil)
	if r.StatusCode != 200 || r.Header.Get("Content-Type") != "application/json" || r.Header.Get("X-Content-Type-Options") != "nosniff" ||
		!strings.Contains(r.Header.Get("Content-Disposition"), `attachment; filename="sunset.json"`) {
		t.Fatalf("file: %d %v", r.StatusCode, r.Header)
	}
	file, _ := io.ReadAll(r.Body)
	// The exported file imports back to the same theme.
	back := uploadTheme(t, e, e.alice, file)
	var got struct {
		Themes []struct {
			Theme map[string]any `json:"theme"`
		} `json:"themes"`
	}
	decodeJSON(t, back, &got)
	if len(got.Themes) != 1 || got.Themes[0].Theme["id"] != "own-sunset" || got.Themes[0].Theme["name"] != "Sunset" {
		t.Errorf("round trip: %+v", got)
	}
	r = doJSON(t, http.MethodGet, e.url, "/api/themes/own/own-sunset/export?as=pack", e.alice, nil)
	if r.StatusCode != 200 || r.Header.Get("Content-Type") != "application/zip" || !strings.Contains(r.Header.Get("Content-Disposition"), "theme-sunset.zip") {
		t.Fatalf("pack: %d %v", r.StatusCode, r.Header)
	}
	zb, _ := io.ReadAll(r.Body)
	zr, err := zip.NewReader(bytes.NewReader(zb), int64(len(zb)))
	if err != nil || len(zr.File) != 2 {
		t.Fatalf("zip: %v", err)
	}
	if r := doJSON(t, http.MethodGet, e.url, "/api/themes/own/own-sunset/export?as=css", e.alice, nil); r.StatusCode != 400 {
		t.Errorf("as=css: %d", r.StatusCode)
	}
}

// #311: every route of your themes needs a signed-in user, refuses access
// tokens and never reaches another user's themes.
func TestOwnThemesAccess(t *testing.T) {
	e := newThemeEnv(t)
	if r := doJSON(t, http.MethodPut, e.url, "/api/themes/own/own-sunset", e.alice, mochaTheme("own-sunset")); r.StatusCode != 201 {
		t.Fatal(r.StatusCode)
	}
	routes := []struct {
		method, path string
		owned        bool
	}{
		{http.MethodGet, "/api/themes/own", false},
		{http.MethodPut, "/api/themes/own/own-sunset", true},
		{http.MethodDelete, "/api/themes/own/own-sunset", true},
		{http.MethodGet, "/api/themes/own/own-sunset/export?as=file", true},
		{http.MethodPost, "/api/themes/own/import", false},
	}
	for _, rt := range routes {
		if r := doJSON(t, rt.method, e.url, rt.path, "", mochaTheme("own-sunset")); r.StatusCode != 401 {
			t.Errorf("%s %s without a session: %d", rt.method, rt.path, r.StatusCode)
		}
	}
	// Bob: his list is empty, alice's theme is not found for him; his PUT
	// of the same id makes his own theme and leaves alice's.
	if l := listOwn(t, e, e.bob); len(l.Themes) != 0 {
		t.Errorf("bob lists %+v", l)
	}
	if r := doJSON(t, http.MethodGet, e.url, "/api/themes/own/own-sunset/export?as=file", e.bob, nil); r.StatusCode != 404 {
		t.Errorf("bob export: %d", r.StatusCode)
	}
	if r := doJSON(t, http.MethodDelete, e.url, "/api/themes/own/own-sunset", e.bob, nil); r.StatusCode != 404 {
		t.Errorf("bob delete: %d", r.StatusCode)
	}
	bobs := mochaTheme("own-sunset")
	bobs["name"] = "Bob's"
	if r := doJSON(t, http.MethodPut, e.url, "/api/themes/own/own-sunset", e.bob, bobs); r.StatusCode != 201 {
		t.Errorf("bob put: %d", r.StatusCode)
	}
	if l := listOwn(t, e, e.alice); len(l.Themes) != 1 || l.Themes[0].Name != "Sunset" {
		t.Errorf("alice after bob: %+v", l)
	}
}
