package glyphforms_test

import (
	"context"
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/glyphforms"
	"qinqin/internal/images"
	"qinqin/internal/pack"
)

type formsFixture struct {
	Header  string   `json:"header"`
	Scripts []string `json:"scripts"`
	Limits  struct {
		AuthorBytes, DrawingBytes int
	} `json:"limits"`
	Licences struct {
		Allowed, Refused []string
	} `json:"licences"`
	Files []struct{ Of, Script, File, Page string } `json:"files"`
	Rows  struct {
		Valid, Invalid []struct{ Name, Line string }
	} `json:"rows"`
}

func loadFixture(t *testing.T) formsFixture {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/contracts/glyph-forms/forms.json")
	if err != nil {
		t.Fatal(err)
	}
	var f formsFixture
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestTheContract(t *testing.T) {
	f := loadFixture(t)
	if f.Header != glyphforms.Header || !slices.Equal(f.Scripts, glyphforms.Scripts) {
		t.Fatalf("header or scripts differ from the contract")
	}
	if f.Limits.DrawingBytes != images.MaxSVGBytes {
		t.Errorf("drawing cap %d, contract %d", images.MaxSVGBytes, f.Limits.DrawingBytes)
	}
	for _, l := range f.Licences.Allowed {
		if !glyphforms.AllowedLicence(l) {
			t.Errorf("licence %q refused", l)
		}
	}
	for _, l := range f.Licences.Refused {
		if glyphforms.AllowedLicence(l) {
			t.Errorf("licence %q allowed", l)
		}
	}
	for _, c := range f.Files {
		if got := glyphforms.FileName(c.Of, c.Script); got != c.File {
			t.Errorf("FileName(%s, %s) = %s, want %s", c.Of, c.Script, got, c.File)
		}
		if got := glyphforms.PageURL(c.Of, c.Script); got != c.Page {
			t.Errorf("PageURL(%s, %s) = %s, want %s", c.Of, c.Script, got, c.Page)
		}
	}
	for _, c := range f.Rows.Valid {
		if _, err := glyphforms.ParseIndex([]byte(f.Header + "\n" + c.Line + "\n")); err != nil {
			t.Errorf("%s: %v", c.Name, err)
		}
	}
	for _, c := range f.Rows.Invalid {
		if _, err := glyphforms.ParseIndex([]byte(f.Header + "\n" + c.Line + "\n")); err == nil {
			t.Errorf("%s: accepted", c.Name)
		}
	}
}

func TestParseIndexOrderAndShape(t *testing.T) {
	f := loadFixture(t)
	a, b := f.Rows.Valid[1].Line, f.Rows.Valid[0].Line // 人 (U+4EBA) before 马 (U+9A6C)
	for name, body := range map[string]string{
		"no header":      a + "\n",
		"no rows":        f.Header + "\n",
		"out of order":   f.Header + "\n" + b + "\n" + a + "\n",
		"listed twice":   f.Header + "\n" + a + "\n" + a + "\n",
		"not UTF-8":      f.Header + "\n\xff\n",
		"a blank line":   f.Header + "\n" + a + "\n\n" + b + "\n",
		"a script twice": f.Header + "\n" + a + "\n" + strings.Replace(a, "Ex", "Ey", 1) + "\n",
	} {
		if _, err := glyphforms.ParseIndex([]byte(body)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	rows, err := glyphforms.ParseIndex([]byte(f.Header + "\r\n" + a + "\r\n" + b))
	if err != nil || len(rows) != 2 || rows[0].Char != "人" {
		t.Fatalf("CRLF and no final newline: %v %+v", err, rows)
	}
}

// writePack writes a pack of id with the rows (lines of forms.tsv) and one
// drawing per file they name.
func writePack(t *testing.T, id string, lines ...string) pack.Pack {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, glyphforms.Dir), 0o755); err != nil {
		t.Fatal(err)
	}
	m := `{"id":"` + id + `","name":"Forms","version":"1","type":"glyph-forms","format":"glyph-forms-svg","license":"Per file","attribution":"Test"}`
	files := map[string]string{"manifest.json": m, glyphforms.File: glyphforms.Header + "\n" + strings.Join(lines, "\n") + "\n"}
	for _, l := range lines {
		f := strings.Split(l, "\t")[2]
		files[f] = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><path d="M0 0L5 5" id="` + id + `-` + path.Base(f) + `"/></svg>`
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func line(char, script, of, licence string) string {
	return strings.Join([]string{char, script, glyphforms.FileName(of, script), of, "Someone", licence,
		glyphforms.PageURL(of, script), "2024-05-01T12:00:00Z"}, "\t")
}

func TestImportAndLookup(t *testing.T) {
	db := dbtest.Open(t)
	ctx := context.Background()
	a := writePack(t, "a-forms",
		line("馬", "oracle", "馬", "Public domain"),
		line("馬", "seal", "馬", "CC BY-SA 4.0"),
		line("马", "seal", "馬", "CC BY-SA 4.0"))
	b := writePack(t, "b-forms",
		line("馬", "bronze", "馬", "CC0"),
		line("馬", "seal", "馬", "Public domain"))
	for _, p := range []pack.Pack{b, a} {
		if _, err := glyphforms.Import(ctx, db, p); err != nil {
			t.Fatal(err)
		}
	}
	forms, char, err := glyphforms.Lookup(ctx, db, []string{"马", "馬"})
	if err != nil {
		t.Fatal(err)
	}
	if char != "马" || len(forms) != 1 || forms[0].Script != "seal" || forms[0].Of != "馬" {
		t.Fatalf("马 = %s %+v (the first character with forms wins, even with fewer)", char, forms)
	}
	forms, char, err = glyphforms.Lookup(ctx, db, []string{"妈", "馬"})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range forms {
		got = append(got, f.Script+":"+f.PackID)
	}
	if char != "馬" || strings.Join(got, " ") != "oracle:a-forms bronze:b-forms seal:a-forms" {
		t.Fatalf("馬 = %s %v (oldest script first, the lowest pack id wins a script)", char, got)
	}
	if !strings.Contains(forms[0].SVG, `id="a-forms-`) {
		t.Errorf("drawing of the wrong pack: %s", forms[0].SVG)
	}
	if forms, _, _ := glyphforms.Lookup(ctx, db, nil); forms != nil {
		t.Errorf("no characters: %v", forms)
	}
	list, err := glyphforms.List(ctx, db)
	if err != nil || len(list) != 2 || list[0].Forms != 3 || list[0].Characters != 2 {
		t.Fatalf("List = %+v, %v", list, err)
	}
	if err := glyphforms.Uninstall(ctx, db, "a-forms"); err != nil {
		t.Fatal(err)
	}
	if err := glyphforms.Uninstall(ctx, db, "a-forms"); err == nil {
		t.Error("a second uninstall passed")
	}
	forms, _, _ = glyphforms.Lookup(ctx, db, []string{"马", "馬"})
	if len(forms) != 2 || forms[0].PackID != "b-forms" {
		t.Fatalf("after uninstalling a-forms: %+v", forms)
	}
}

func TestImportRefusesABadPack(t *testing.T) {
	db := dbtest.Open(t)
	p := writePack(t, "bad", line("馬", "oracle", "馬", "Public domain"))
	f := filepath.Join(p.Dir, glyphforms.FileName("馬", "oracle"))
	if err := os.WriteFile(f, []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := glyphforms.Import(context.Background(), db, p); err == nil || !strings.Contains(err.Error(), "script") {
		t.Fatalf("a drawing with a script: %v", err)
	}
	shared := writePack(t, "shared", line("馬", "oracle", "馬", "Public domain"), line("馬", "seal", "馬", "Public domain"))
	for _, script := range []string{"oracle", "seal"} {
		d := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><path d="M0 0L5 5" id="stroke"/></svg>`
		if err := os.WriteFile(filepath.Join(shared.Dir, glyphforms.FileName("馬", script)), []byte(d), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := glyphforms.Import(context.Background(), db, shared); err == nil || !strings.Contains(err.Error(), "unique") {
		t.Fatalf("an id in two drawings: %v", err)
	}
	if err := os.Remove(f); err != nil {
		t.Fatal(err)
	}
	if _, err := glyphforms.Import(context.Background(), db, p); err == nil {
		t.Fatal("a missing drawing passed")
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM glyph_form_packs`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("a refused pack left %d registry rows (%v)", n, err)
	}
}
