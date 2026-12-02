package themes

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/pack"
)

// ownFixture is docs/contracts/themes/own-themes.json.
type ownFixture struct {
	Version  int    `json:"version"`
	Rule     string `json:"rule"`
	Prefix   string `json:"prefix"`
	MaxOwn   int    `json:"maxThemes"`
	MaxBytes int    `json:"maxBytes"`
	Parse    []struct {
		Name string          `json:"name"`
		In   json.RawMessage `json:"in"`
		Code string          `json:"code"`
		Path string          `json:"path"`
	} `json:"parse"`
	Blocking []struct {
		Name     string          `json:"name"`
		Theme    json.RawMessage `json:"theme"`
		Blocking []string        `json:"blocking"`
		Warnings []string        `json:"warnings"`
	} `json:"blocking"`
	ImportIDs []struct {
		In  string `json:"in"`
		Out string `json:"out"`
	} `json:"importIds"`
	ExportIDs []struct {
		In  string `json:"in"`
		Out string `json:"out"`
	} `json:"exportIds"`
	Security []struct {
		Name string          `json:"name"`
		In   json.RawMessage `json:"in"`
	} `json:"security"`
}

func loadOwnFixture(t *testing.T) ownFixture {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/contracts/themes/own-themes.json")
	if err != nil {
		t.Fatal(err)
	}
	var f ownFixture
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	if f.Version != 1 || f.Rule != "themes/own-themes" {
		t.Fatalf("fixture %d %s", f.Version, f.Rule)
	}
	return f
}

func pairName(c Check) string { return c.FG + "/" + c.BG }

func TestOwnFixtureLimits(t *testing.T) {
	f := loadOwnFixture(t)
	if f.Prefix != OwnPrefix || f.MaxOwn != MaxOwn || f.MaxBytes != MaxOwnBytes {
		t.Errorf("fixture %q %d %d, code %q %d %d", f.Prefix, f.MaxOwn, f.MaxBytes, OwnPrefix, MaxOwn, MaxOwnBytes)
	}
}

func TestParseOwnFixture(t *testing.T) {
	for _, c := range loadOwnFixture(t).Parse {
		_, err := ParseOwn(c.In)
		var fe *FileError
		switch {
		case c.Code == "" && err != nil:
			t.Errorf("%s: %v", c.Name, err)
		case c.Code != "" && !errors.As(err, &fe):
			t.Errorf("%s: %v, want %s at %s", c.Name, err, c.Code, c.Path)
		case c.Code != "" && (fe.Code != c.Code || fe.Path != c.Path):
			t.Errorf("%s: %s at %s, want %s at %s", c.Name, fe.Code, fe.Path, c.Code, c.Path)
		}
	}
}

func TestBlockingFixture(t *testing.T) {
	for _, c := range loadOwnFixture(t).Blocking {
		th, err := ParseTheme(c.Theme)
		if err != nil {
			t.Fatalf("%s: %v", c.Name, err)
		}
		checks := Review(th)
		var block, warn []string
		for _, x := range Blocking(checks) {
			block = append(block, pairName(x))
		}
		for _, x := range checks {
			if !x.Pass && x.Min < MinText {
				warn = append(warn, pairName(x))
			}
		}
		if strings.Join(block, ",") != strings.Join(c.Blocking, ",") {
			t.Errorf("%s: blocking %v, want %v", c.Name, block, c.Blocking)
		}
		if strings.Join(warn, ",") != strings.Join(c.Warnings, ",") {
			t.Errorf("%s: warnings %v, want %v", c.Name, warn, c.Warnings)
		}
	}
}

func TestOwnIDFixture(t *testing.T) {
	f := loadOwnFixture(t)
	for _, c := range f.ImportIDs {
		if got := ImportID(c.In); got != c.Out {
			t.Errorf("ImportID(%q) = %q, want %q", c.In, got, c.Out)
		}
	}
	for _, c := range f.ExportIDs {
		if got := ExportID(c.In); got != c.Out {
			t.Errorf("ExportID(%q) = %q, want %q", c.In, got, c.Out)
		}
	}
}

// Security (#311): a theme value is a colour token and nothing else; CSS,
// url(), expressions and escapes are refused wherever a theme enters.
func TestOwnThemeRefusesCSS(t *testing.T) {
	cases := loadOwnFixture(t).Security
	if len(cases) < 5 {
		t.Fatalf("only %d security cases", len(cases))
	}
	for _, c := range cases {
		if _, err := ParseOwn(c.In); err == nil {
			t.Errorf("%s: ParseOwn accepted it", c.Name)
		}
		file := append(append([]byte("["), c.In...), ']')
		if _, err := ImportFile(file); err == nil {
			t.Errorf("%s: ImportFile accepted it", c.Name)
		}
	}
}

func ownTheme(t *testing.T, id string) Theme {
	t.Helper()
	b, _ := json.Marshal(testTheme(id))
	th, err := ParseOwn(b)
	if err != nil {
		t.Fatal(err)
	}
	return th
}

func newOwnDB(t *testing.T) (context.Context, *sql.DB) {
	t.Helper()
	sqlDB := dbtest.Open(t)
	for _, name := range []string{"alice", "bob"} {
		if _, err := sqlDB.Exec(`INSERT INTO users (username, hash, admin, updated_at) VALUES (?, 'h', 0, 't')`, name); err != nil {
			t.Fatal(err)
		}
	}
	return context.Background(), sqlDB
}

func TestOwnStoreListPutDelete(t *testing.T) {
	ctx, s := newOwnDB(t)
	a := ownTheme(t, "own-sunset")
	created, err := PutOwn(ctx, s, 1, a)
	if err != nil || !created {
		t.Fatalf("put: %v %v", created, err)
	}
	a.Name = "Sunset 2"
	if created, err := PutOwn(ctx, s, 1, a); err != nil || created {
		t.Fatalf("replace: %v %v", created, err)
	}
	if _, err := PutOwn(ctx, s, 1, ownTheme(t, "own-dusk")); err != nil {
		t.Fatal(err)
	}
	list, err := ListOwn(ctx, s, 1)
	if err != nil || len(list) != 2 || list[0].ID != "own-sunset" || list[0].Name != "Sunset 2" || list[1].ID != "own-dusk" {
		t.Fatalf("list: %+v %v", list, err)
	}
	// Bob sees none of them and cannot reach them.
	if l, _ := ListOwn(ctx, s, 2); len(l) != 0 {
		t.Errorf("bob lists %+v", l)
	}
	if _, err := GetOwn(ctx, s, 2, "own-sunset"); !errors.Is(err, ErrOwnNotFound) {
		t.Errorf("bob get: %v", err)
	}
	if err := DeleteOwn(ctx, s, 2, "own-sunset"); !errors.Is(err, ErrOwnNotFound) {
		t.Errorf("bob delete: %v", err)
	}
	if err := DeleteOwn(ctx, s, 1, "own-sunset"); err != nil {
		t.Fatal(err)
	}
	if err := DeleteOwn(ctx, s, 1, "own-sunset"); !errors.Is(err, ErrOwnNotFound) {
		t.Errorf("second delete: %v", err)
	}
	if got, err := GetOwn(ctx, s, 1, "own-dusk"); err != nil || got.ID != "own-dusk" {
		t.Errorf("get: %+v %v", got, err)
	}
}

func TestOwnStoreCapAndGate(t *testing.T) {
	ctx, s := newOwnDB(t)
	for i := 0; i < MaxOwn; i++ {
		if _, err := PutOwn(ctx, s, 1, ownTheme(t, "own-t"+strings.Repeat("a", i+1))); err != nil {
			t.Fatalf("%d: %v", i, err)
		}
	}
	if _, err := PutOwn(ctx, s, 1, ownTheme(t, "own-one-more")); !errors.Is(err, ErrOwnLimit) {
		t.Errorf("past the cap: %v", err)
	}
	// Replacing one at the cap is fine.
	if _, err := PutOwn(ctx, s, 1, ownTheme(t, "own-ta")); err != nil {
		t.Errorf("replace at the cap: %v", err)
	}
	// Bob has his own cap.
	if _, err := PutOwn(ctx, s, 2, ownTheme(t, "own-one-more")); err != nil {
		t.Errorf("bob: %v", err)
	}
	// A failing text check is refused with the checks.
	weak := ownTheme(t, "own-weak")
	weak.Colors.Text = weak.Colors.Panel
	_, err := PutOwn(ctx, s, 2, weak)
	var ce *ContrastError
	if !errors.As(err, &ce) || len(ce.Blocking) == 0 || pairName(ce.Blocking[0]) != "text/panel" {
		t.Errorf("weak theme: %v", err)
	}
	// Not an own- id: refused.
	plain := ownTheme(t, "own-x")
	plain.ID = "x"
	if _, err := PutOwn(ctx, s, 2, plain); err == nil {
		t.Error("an id without own- was stored")
	}
}

// The issue's round trip: an edited theme exported as a theme file imports
// back to the same theme, and the pack export installs through the staged
// upload's checks.
func TestOwnExportRoundTrip(t *testing.T) {
	th := ownTheme(t, "own-sunset")
	th.Family = "Mine"
	th.Colors.Panel = "#202030"
	th.Accents = append(th.Accents, Accent{Key: "teal", Color: "#94e2d5"})
	file := ExportFile(th)
	parsed, err := ParseFile(file)
	if err != nil || len(parsed) != 1 || parsed[0].ID != "sunset" {
		t.Fatalf("export file: %s %v", file, err)
	}
	back, err := ImportFile(file)
	if err != nil || len(back) != 1 {
		t.Fatalf("import: %v", err)
	}
	a, _ := th.MarshalJSON()
	b, _ := back[0].MarshalJSON()
	if string(a) != string(b) {
		t.Errorf("round trip:\n%s\n%s", a, b)
	}

	zipBytes, err := ExportPack(th)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "theme.zip")
	if err := os.WriteFile(path, zipBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	p, err := pack.LoadPack(path)
	if err != nil {
		t.Fatalf("LoadPack: %v", err)
	}
	t.Cleanup(func() { os.RemoveAll(p.Dir) })
	list, err := CheckPack(p)
	if err != nil || len(list) != 1 || list[0].ID != "sunset" || list[0].Colors != th.Colors {
		t.Fatalf("CheckPack: %+v %v", list, err)
	}
	if p.Manifest.License != "CC0-1.0" || p.Manifest.ID != "theme-sunset" || strings.Contains(p.Manifest.Attribution, "alice") {
		t.Errorf("manifest: %+v", p.Manifest)
	}
	// A theme named like a built-in one exports under another id.
	th.ID = "own-nord"
	zipBytes, _ = ExportPack(th)
	_ = os.WriteFile(path, zipBytes, 0o600)
	p2, err := pack.LoadPack(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(p2.Dir) })
	if _, err := CheckPack(p2); err != nil {
		t.Errorf("exported nord: %v", err)
	}
}

// An uploaded pack may not use the own- prefix.
func TestPackRefusesOwnPrefix(t *testing.T) {
	p := themePack(t, "mine", "1", []any{testTheme("own-sunset")})
	if _, err := CheckPack(p); !errors.Is(err, pack.ErrInvalidPack) || !strings.Contains(err.Error(), "own-") {
		t.Errorf("CheckPack: %v", err)
	}
}
