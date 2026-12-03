package api_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"qinqin/internal/ai"
	"qinqin/internal/grammar"
	"qinqin/internal/journal"
	"qinqin/internal/pack"
)

// installGrammarPack installs a grammar pack written from manifest and lessons.
func installGrammarPack(t *testing.T, sqlDB *sql.DB, manifest, lessons string) {
	t.Helper()
	dir := t.TempDir()
	for name, body := range map[string]string{"manifest.json": manifest, "lessons.json": lessons} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	pk, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := grammar.Import(context.Background(), sqlDB, pk); err != nil {
		t.Fatal(err)
	}
}

// installWatchOutGrammar installs a small zh grammar pack whose titles give
// the forms 只有〜才 (zhiyou) and 因为〜所以 (yinwei).
func installWatchOutGrammar(t *testing.T, e journalEnv) {
	t.Helper()
	installGrammarPack(t, e.db, `{"id":"zh-watch","name":"Watch","version":"1","type":"grammar","language":"zh","license":"CC-BY-4.0","attribution":"me","format":"json"}`,
		`{"levels": [{"id": "a1-1", "name": "A1"}], "lessons": [
		  {"id": "zhiyou", "level": "a1-1", "title": "只有……才……: only if", "summary": "s", "body": ["B"], "examples": [{"id": "z-1", "text": "x", "translation": "y"}]},
		  {"id": "yinwei", "level": "a1-1", "title": "因为……所以……", "summary": "s", "body": ["B"], "examples": [{"id": "y-1", "text": "x", "translation": "y"}]}]}`)
}

type watchOutBody struct {
	Point string                   `json:"point"`
	Items []journal.GrammarMistake `json:"items"`
	More  int                      `json:"more"`
}

func getWatchOut(t *testing.T, e journalEnv, token string, ws int64, lesson string) (int, watchOutBody) {
	t.Helper()
	r := doJSON(t, http.MethodGet, e.url, "/api/journal/watch-out/zh-watch/"+lesson+"?workspace="+strconv.FormatInt(ws, 10), token, nil)
	var body watchOutBody
	if r.StatusCode == 200 {
		decodeJSON(t, r, &body)
	} else {
		r.Body.Close()
	}
	return r.StatusCode, body
}

// #375: the watch-out line of a grammar point lists the caller's own grammar
// mistakes that introduce the point's form; it appears only when one matches,
// goes with the entry, the correction (a new review) and a "not a mistake"
// mark, and never shows another user's corrections.
func TestJournalWatchOut(t *testing.T) {
	e := newJournalEnv(t, ai.Fake{}, false)
	installWatchOutGrammar(t, e)
	ctx := context.Background()
	q := func(ws int64) string { return "?workspace=" + strconv.FormatInt(ws, 10) }
	var alice int64
	if err := e.db.QueryRow(`SELECT id FROM users WHERE username = 'root'`).Scan(&alice); err != nil {
		t.Fatal(err)
	}
	bobTok := registerUser(t, e.url, "bob", e.token)
	bobWS := createWorkspace(t, e.url, bobTok, "zh", "")
	var bob int64
	if err := e.db.QueryRow(`SELECT id FROM users WHERE username = 'bob'`).Scan(&bob); err != nil {
		t.Fatal(err)
	}

	// 401 without a session; 400 without a workspace; 404 for another user's workspace and an unknown point.
	if r := doJSON(t, http.MethodGet, e.url, "/api/journal/watch-out/zh-watch/zhiyou"+q(e.ws), "", nil); r.StatusCode != 401 {
		t.Errorf("anonymous: %d, want 401", r.StatusCode)
	}
	if r := doJSON(t, http.MethodGet, e.url, "/api/journal/watch-out/zh-watch/zhiyou", e.token, nil); r.StatusCode != 400 {
		t.Errorf("no workspace: %d, want 400", r.StatusCode)
	}
	if status, _ := getWatchOut(t, e, bobTok, e.ws, "zhiyou"); status != 404 {
		t.Errorf("bob in alice's workspace: %d, want 404", status)
	}
	if status, _ := getWatchOut(t, e, e.token, e.ws, "nope"); status != 404 {
		t.Errorf("unknown point: %d, want 404", status)
	}

	// Nothing matches yet: no items.
	if status, body := getWatchOut(t, e, e.token, e.ws, "zhiyou"); status != 200 || body.Point != "zh-watch:zhiyou" || body.Items == nil || len(body.Items) != 0 || body.More != 0 {
		t.Errorf("empty journal: %d %+v", status, body)
	}

	put := func(user, ws int64, id, date string, anns ...journal.Annotation) {
		t.Helper()
		if _, err := journal.PutEntry(ctx, e.db, user, ws, journal.Entry{ID: id, Date: date, Title: "T " + id, Text: "只有努力，就能成功。下雨，我不去。", Source: "typed"}); err != nil {
			t.Fatal(err)
		}
		if err := journal.PutReview(ctx, e.db, user, ws, journal.Review{EntryID: id, TextHash: "h", Annotations: anns, Model: "m", CreatedAt: "2026-11-30T00:00:00Z"}); err != nil {
			t.Fatal(err)
		}
	}
	zhiyou := journal.Annotation{ID: "a1", Quote: "只有努力，就能成功", Correction: "只有努力，才能成功", Category: "grammar", Kind: "mistake"}
	yinwei := journal.Annotation{ID: "a2", Quote: "下雨，我不去", Correction: "因为下雨，所以我不去", Category: "grammar", Kind: "mistake"}
	asSuggestion := zhiyou
	asSuggestion.Kind = "suggestion"
	// Bob's own matching correction, in his own workspace.
	put(bob, bobWS, "B1", "2026-11-29", zhiyou)
	// A suggestion and another point's mistake do not match zhiyou.
	put(alice, e.ws, "E1", "2026-11-20", asSuggestion, yinwei)
	if _, body := getWatchOut(t, e, e.token, e.ws, "zhiyou"); len(body.Items) != 0 {
		t.Errorf("no matching correction, yet: %+v", body)
	}
	if _, body := getWatchOut(t, e, e.token, e.ws, "yinwei"); len(body.Items) != 1 || body.Items[0].EntryID != "E1" || body.Items[0].AnnotationID != "a2" {
		t.Errorf("yinwei: %+v", body)
	}

	// The matching correction appears, with its entry.
	put(alice, e.ws, "E2", "2026-11-25", zhiyou)
	status, body := getWatchOut(t, e, e.token, e.ws, "zhiyou")
	want := journal.GrammarMistake{EntryID: "E2", Date: "2026-11-25", Title: "T E2", AnnotationID: "a1", Quote: zhiyou.Quote, Correction: zhiyou.Correction}
	if status != 200 || len(body.Items) != 1 || body.Items[0] != want || body.More != 0 {
		t.Fatalf("one match: %d %+v", status, body)
	}
	// Another workspace of alice's sees none of it; bob sees only his own.
	if _, body := getWatchOut(t, e, e.token, e.other, "zhiyou"); len(body.Items) != 0 {
		t.Errorf("another workspace: %+v", body)
	}
	if _, body := getWatchOut(t, e, bobTok, bobWS, "zhiyou"); len(body.Items) != 1 || body.Items[0].EntryID != "B1" {
		t.Errorf("bob: %+v", body)
	}

	// At most three, newest entries first, the rest counted.
	for i, date := range []string{"2026-11-26", "2026-11-27", "2026-11-28"} {
		put(alice, e.ws, "E"+strconv.Itoa(3+i), date, zhiyou)
	}
	if _, body := getWatchOut(t, e, e.token, e.ws, "zhiyou"); len(body.Items) != 3 || body.More != 1 || body.Items[0].EntryID != "E5" || body.Items[2].EntryID != "E3" {
		t.Errorf("four matches: %+v", body)
	}
	for _, id := range []string{"E3", "E4", "E5"} {
		if r := doJSON(t, http.MethodDelete, e.url, "/api/journal/entries/"+id+q(e.ws), e.token, nil); r.StatusCode != 204 {
			t.Fatalf("delete %s: %d", id, r.StatusCode)
		}
	}

	// "Not a mistake" takes it out; clearing the mark brings it back.
	mark := func(on bool) {
		t.Helper()
		if r := doJSON(t, http.MethodPut, e.url, "/api/journal/entries/E2/followups/marks"+q(e.ws), e.token, map[string]any{"annotationId": "a1", "notMistake": on}); r.StatusCode != 200 {
			t.Fatalf("mark %v: %d", on, r.StatusCode)
		}
	}
	mark(true)
	if _, body := getWatchOut(t, e, e.token, e.ws, "zhiyou"); len(body.Items) != 0 {
		t.Errorf("marked not a mistake: %+v", body)
	}
	mark(false)
	if _, body := getWatchOut(t, e, e.token, e.ws, "zhiyou"); len(body.Items) != 1 {
		t.Errorf("mark cleared: %+v", body)
	}

	// A new review without the correction removes the line.
	if err := journal.PutReview(ctx, e.db, alice, e.ws, journal.Review{EntryID: "E2", TextHash: "h", Annotations: []journal.Annotation{}, Model: "m", CreatedAt: "2026-12-01T00:00:00Z"}); err != nil {
		t.Fatal(err)
	}
	if _, body := getWatchOut(t, e, e.token, e.ws, "zhiyou"); len(body.Items) != 0 {
		t.Errorf("correction gone: %+v", body)
	}

	// Deleting the entry removes the line.
	put(alice, e.ws, "E2", "2026-11-25", zhiyou)
	if _, body := getWatchOut(t, e, e.token, e.ws, "zhiyou"); len(body.Items) != 1 {
		t.Fatalf("again: %+v", body)
	}
	if r := doJSON(t, http.MethodDelete, e.url, "/api/journal/entries/E2"+q(e.ws), e.token, nil); r.StatusCode != 204 {
		t.Fatalf("delete: %d", r.StatusCode)
	}
	if _, body := getWatchOut(t, e, e.token, e.ws, "zhiyou"); len(body.Items) != 0 {
		t.Errorf("entry deleted: %+v", body)
	}

	// A workspace in another language than the point's has no items, even with a matching correction.
	jaWS := createWorkspace(t, e.url, e.token, "ja", "")
	put(alice, jaWS, "J1", "2026-11-25", zhiyou)
	if status, body := getWatchOut(t, e, e.token, jaWS, "zhiyou"); status != 200 || len(body.Items) != 0 {
		t.Errorf("another language: %d %+v", status, body)
	}

	// Bob's corrections never reached alice.
	r := doJSON(t, http.MethodGet, e.url, "/api/journal/watch-out/zh-watch/zhiyou"+q(e.ws), e.token, nil)
	var raw map[string]json.RawMessage
	decodeJSON(t, r, &raw)
	if string(raw["items"]) != "[]" {
		t.Errorf("alice's final items = %s", raw["items"])
	}
}
