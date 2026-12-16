package api_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/internal/glyphforms"
	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
	"qinqin/internal/packs"
)

type glyphAnswerCase struct {
	Name   string          `json:"name"`
	Answer json.RawMessage `json:"answer"`
	Forms  json.RawMessage `json:"forms"`
}

func glyphAnswerCases(t *testing.T) []glyphAnswerCase {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/contracts/glyph-forms/answer.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Cases []glyphAnswerCase `json:"cases"`
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	return f.Cases
}

// installGlyphForms installs a pack "glyph-forms" whose rows are the forms
// of answer.json's case "two forms" for 馬, and a row for 國 (no entry of
// the fixture has it).
func installGlyphForms(t *testing.T, sqlDB *sql.DB, cases []glyphAnswerCase) {
	t.Helper()
	var forms []struct{ Script, Of, SVG, Author, License, Page string }
	if err := json.Unmarshal(cases[0].Forms, &forms); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "forms"), 0o755); err != nil {
		t.Fatal(err)
	}
	var rows []glyphforms.Row
	for _, f := range forms {
		r := glyphforms.Row{Char: "馬", Script: f.Script, File: glyphforms.FileName(f.Of, f.Script), Of: f.Of,
			Author: f.Author, License: f.License, Page: f.Page, Revised: "2024-05-01T12:00:00Z"}
		rows = append(rows, r)
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(r.File)), []byte(f.SVG), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	first := rows[0]
	first.Char = "國"
	rows = append(rows, first)
	glyphforms.SortRows(rows)
	lines := []string{glyphforms.Header}
	for _, r := range rows {
		lines = append(lines, r.Line())
	}
	files := map[string]string{
		"forms.tsv": strings.Join(lines, "\n") + "\n",
		"manifest.json": `{"id":"glyph-forms","name":"Historical character forms","version":"2026-12-16","type":"glyph-forms",
			"format":"glyph-forms-svg","license":"Per file","attribution":"Ancient Chinese characters project","notice":"A notice."}`,
	}
	for n, b := range files {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(b), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := packs.Import(context.Background(), sqlDB, p); err != nil {
		t.Fatal(err)
	}
}

func getGlyphForms(t *testing.T, base string, id int64, token string) (int, string) {
	t.Helper()
	code, raw := getStarter(t, base, fmt.Sprintf("/api/entries/%d/glyph-forms", id), token)
	return code, strings.TrimSpace(string(raw))
}

// The forms of an entry: signed in only, the same for every user; the
// headword's own forms, a variant's, or a written form's; none for a word,
// for a character without forms, and before a pack is installed.
func TestGlyphFormsRoute(t *testing.T) {
	ts, sqlDB := newServer(t)
	ids := seedOrigins(t, sqlDB)
	cases := glyphAnswerCases(t)
	alice := registerUser(t, ts.URL, "alice", "")
	if code, raw := getGlyphForms(t, ts.URL, ids.horse, alice); code != http.StatusOK || raw != `{"forms":[]}` {
		t.Fatalf("no pack: %d %s", code, raw)
	}
	installGlyphForms(t, sqlDB, cases)
	if code, _ := getGlyphForms(t, ts.URL, ids.horse, ""); code != http.StatusUnauthorized {
		t.Fatalf("anonymous = %d, want 401", code)
	}
	if code, _ := getGlyphForms(t, ts.URL, 999999, alice); code != http.StatusNotFound {
		t.Fatalf("unknown entry = %d, want 404", code)
	}
	var want struct {
		Forms json.RawMessage `json:"forms"`
	}
	want.Forms = cases[0].Forms
	wantRaw, _ := json.Marshal(want)
	bob := registerUser(t, ts.URL, "bob", alice)
	for _, token := range []string{alice, bob} {
		code, raw := getGlyphForms(t, ts.URL, ids.horse, token)
		var got, exp any
		_ = json.Unmarshal([]byte(raw), &got)
		_ = json.Unmarshal(wantRaw, &exp)
		if code != http.StatusOK || fmt.Sprint(got) != fmt.Sprint(exp) {
			t.Fatalf("馬 = %d %s\nwant answer.json %q: %s", code, raw, cases[0].Name, wantRaw)
		}
	}
	// 媽 has no forms; its components and the word 好人 neither; 妈's variant 媽 has none either.
	for name, id := range map[string]int64{"媽": ids.ma, "妈": ids.maSimp, "好人": ids.word, "国 without its old form": ids.kuni} {
		if code, raw := getGlyphForms(t, ts.URL, id, alice); code != http.StatusOK || raw != `{"forms":[]}` {
			t.Errorf("%s = %d %s", name, code, raw)
		}
	}
}

// A variant's forms stand in for the headword's: 马 is linked to 馬.
func TestGlyphFormsOfAVariant(t *testing.T) {
	ts, sqlDB := newServer(t)
	ids := seedOrigins(t, sqlDB)
	st := lexicon.Store{DB: sqlDB}
	var dict int64
	if err := sqlDB.QueryRow(`SELECT id FROM dictionaries LIMIT 1`).Scan(&dict); err != nil {
		t.Fatal(err)
	}
	simp, err := st.Put(context.Background(), &lexicon.Entry{Language: "zh", Kind: "character", Key: "zh:马",
		Forms: []lexicon.Form{{Text: "马"}}, Senses: []lexicon.Sense{{Glosses: []string{"horse"}}}}, dict)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Link(context.Background(), simp, ids.horse, lexicon.LinkVariant); err != nil {
		t.Fatal(err)
	}
	installGlyphForms(t, sqlDB, glyphAnswerCases(t))
	alice := registerUser(t, ts.URL, "alice", "")
	code, raw := getGlyphForms(t, ts.URL, simp, alice)
	if code != http.StatusOK || !strings.Contains(raw, `"script":"oracle","of":"馬"`) || strings.Count(raw, `"script"`) != 2 {
		t.Fatalf("马 = %d %s", code, raw)
	}
}

// GET /api/glyph-form-packs lists the installed packs for anyone.
func TestGlyphFormPacksList(t *testing.T) {
	ts, sqlDB := newServer(t)
	if code, raw := getStarter(t, ts.URL, "/api/glyph-form-packs", ""); code != http.StatusOK || strings.TrimSpace(string(raw)) != "[]" {
		t.Fatalf("empty = %d %s", code, raw)
	}
	installGlyphForms(t, sqlDB, glyphAnswerCases(t))
	code, raw := getStarter(t, ts.URL, "/api/glyph-form-packs", "")
	var list []struct {
		PackID, Name, Version, License, Attribution, Notice string
		Forms, Characters                                   int
	}
	if code != http.StatusOK || json.Unmarshal(raw, &list) != nil || len(list) != 1 {
		t.Fatalf("list = %d %s", code, raw)
	}
	if p := list[0]; p.PackID != "glyph-forms" || p.Version != "2026-12-16" || p.Forms != 3 || p.Characters != 2 || p.Notice == "" {
		t.Fatalf("pack = %+v", p)
	}
}
