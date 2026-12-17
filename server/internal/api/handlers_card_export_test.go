package api_test

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	_ "modernc.org/sqlite"

	"qinqin/internal/deckexport"
	"qinqin/internal/lang"
	"qinqin/internal/lexicon"
)

type cardExportReply struct {
	URL              string `json:"url"`
	ExpiresInSeconds int    `json:"expiresInSeconds"`
	Cards            int    `json:"cards"`
	CSVOnly          int    `json:"csvOnly"`
}

func exportCardRow(ws int64, id, kind string, entry int64, decks, extra string) string {
	return fmt.Sprintf(`{"workspaceId":%d,"id":%q,"kind":%q,"entryId":%d,"written":null,"entryKind":null,"sentenceId":null,`+
		`"skipKinds":[],"deckIds":%s,"createdAt":"2026-11-14T10:00:00Z","extra":%s,"updatedAt":"2026-11-14T10:00:00Z"}`,
		ws, id, kind, entry, decks, extra)
}

func reviewEvent(ws int64, n int, ts, card string, grade int, more string) string {
	return fmt.Sprintf(`{"id":"01KAPZ%020d","workspaceId":%d,"device":"web","ts":%q,"type":"review",`+
		`"payload":{"cardId":%q,"mode":"vocab","grade":%d%s}}`, n, ws, ts, card, grade, more)
}

func exportBody(ws int64, format string, scheduling bool, cards ...string) map[string]any {
	list := []map[string]any{}
	for _, c := range cards {
		list = append(list, map[string]any{"id": c, "schedule": nil})
	}
	return map[string]any{"workspaceId": ws, "format": format, "scheduling": scheduling, "generalDeck": "Allgemein", "cards": list}
}

func startCardExport(t *testing.T, tsURL, token string, body any) cardExportReply {
	t.Helper()
	r := doJSON(t, "POST", tsURL, "/api/export/cards", token, body)
	if r.StatusCode != 200 {
		b, _ := io.ReadAll(r.Body)
		t.Fatalf("POST /api/export/cards = %d %s", r.StatusCode, b)
	}
	var reply cardExportReply
	decodeJSON(t, r, &reply)
	return reply
}

func respCode(t *testing.T, r *http.Response) string {
	t.Helper()
	var e struct {
		Error string `json:"error"`
	}
	decodeJSON(t, r, &e)
	return e.Error
}

// #141: the card export route — a session issues a single-use ticket for
// the caller's own cards only; the ticket streams a CSV the test reads back
// and an .apkg it opens as SQLite.
func TestCardExportCSVAndAPKGOfOwnCardsOnly(t *testing.T) {
	var logs bytes.Buffer
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	ts, sqlDB, dataDir := newServerWithDir(t)
	ids := seedSchemeEntries(t, sqlDB)
	alice := registerUser(t, ts.URL, "alice", "")
	bob := registerUser(t, ts.URL, "bobby", alice)
	wsA := createWorkspace(t, ts.URL, alice, "zh", "")
	wsB := createWorkspace(t, ts.URL, bob, "zh", "")

	yh := strconv.FormatInt(ids.yinhang, 10)
	push := `{"cards":[` +
		exportCardRow(wsA, "c-vocab-"+yh, "vocab", ids.yinhang, `["d1"]`, `{"tags":["finance"]}`) + `,` +
		exportCardRow(wsA, "c-reverse-"+yh, "reverse", ids.yinhang, `["d1"]`, `{}`) + `,` +
		exportCardRow(wsA, "c-writing-"+yh, "writing", ids.yinhang, `["general"]`, `{"suspended":{"at":"2026-11-20T00:00:00Z"}}`) +
		`],"decks":[{"workspaceId":` + strconv.FormatInt(wsA, 10) + `,"id":"d1","name":"Money","createdAt":"2026-11-14T10:00:00Z","source":null,"extra":{},"updatedAt":"2026-11-14T10:00:00Z"}]}`
	if r := doRaw(t, "POST", ts.URL, "/api/sync/push", alice, push); r.StatusCode != 200 {
		t.Fatalf("push = %d", r.StatusCode)
	}
	evs := `{"events":[` +
		reviewEvent(wsA, 1, "2026-11-20T09:00:00Z", "c-vocab-"+yh, 3, `,"meta":{"tier":0,"mistakes":0,"hints":0,"durationMs":5000}`) + `,` +
		reviewEvent(wsA, 2, "2026-11-22T09:00:00Z", "c-vocab-"+yh, 1, ``) + `,` +
		// a changed grade: event 3 replaces event 2 (same card, same second)
		reviewEvent(wsA, 3, "2026-11-22T09:00:00Z", "c-vocab-"+yh, 3, `,"replaces":"01KAPZ00000000000000000002"`) + `,` +
		reviewEvent(wsA, 4, "2026-11-23T09:00:00Z", "c-reverse-"+yh, 3, ``) + `,` +
		reviewEvent(wsA, 5, "2026-11-23T09:00:00Z", "c-writing-"+yh, 3, ``) + `]}`
	if r := doRaw(t, "POST", ts.URL, "/api/events/batch", alice, evs); r.StatusCode != 200 {
		t.Fatalf("events = %d", r.StatusCode)
	}
	all := []string{"c-vocab-" + yh, "c-reverse-" + yh, "c-writing-" + yh}

	// Anonymous: 401. Another user: alice's workspace is not found, alice's cards are not bob's.
	if r := doJSON(t, "POST", ts.URL, "/api/export/cards", "", exportBody(wsA, "csv", false, all...)); r.StatusCode != 401 {
		t.Errorf("anonymous = %d, want 401", r.StatusCode)
	}
	if r := doJSON(t, "POST", ts.URL, "/api/export/cards", bob, exportBody(wsA, "csv", false, all...)); r.StatusCode != 404 {
		t.Errorf("bob in alice's workspace = %d, want 404", r.StatusCode)
	}
	if r := doJSON(t, "POST", ts.URL, "/api/export/cards", bob, exportBody(wsB, "csv", false, all...)); r.StatusCode != 422 || respCode(t, r) != "export_no_cards" {
		t.Errorf("bob with alice's card ids: want 422 export_no_cards")
	}
	if r := doJSON(t, "POST", ts.URL, "/api/export/cards", alice, exportBody(wsA, "xlsx", false, all...)); r.StatusCode != 400 {
		t.Errorf("format xlsx = %d, want 400", r.StatusCode)
	}
	if r := doJSON(t, "POST", ts.URL, "/api/export/cards", alice, exportBody(wsA, "apkg", false, all[2])); r.StatusCode != 422 || respCode(t, r) != "export_no_anki_cards" {
		t.Error("an Anki export of a writing card alone: want 422 export_no_anki_cards")
	}
	huge := `{"workspaceId":1,"format":"csv","cards":[{"id":"` + strings.Repeat("x", deckexport.MaxBodyBytes) + `"}]}`
	if r := doRaw(t, "POST", ts.URL, "/api/export/cards", alice, huge); r.StatusCode != 413 {
		t.Errorf("a body past 8 MiB = %d, want 413", r.StatusCode)
	}

	// CSV: an unknown id and a repeat are left out; read the file back.
	tk := startCardExport(t, ts.URL, alice, exportBody(wsA, "csv", false, append(all, "c-vocab-999999", all[0])...))
	if tk.Cards != 3 || tk.CSVOnly != 1 || tk.ExpiresInSeconds != 60 || !strings.HasPrefix(tk.URL, "/api/export/cards/") {
		t.Fatalf("reply %+v", tk)
	}
	status, hdr, body := getRaw(t, ts.URL, tk.URL, "")
	if status != 200 {
		t.Fatalf("download = %d %s", status, body)
	}
	if hdr.Get("Content-Type") != "text/csv; charset=utf-8" || hdr.Get("Cache-Control") != "no-store" ||
		!strings.HasPrefix(hdr.Get("Content-Disposition"), `attachment; filename="qinqin-cards-alice-`) ||
		!strings.HasSuffix(hdr.Get("Content-Disposition"), `.csv"`) {
		t.Errorf("headers %v", hdr)
	}
	recs, err := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(body, []byte("\xef\xbb\xbf")))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 4 || !slices.Equal(recs[0], deckexport.Columns) {
		t.Fatalf("csv %q", recs)
	}
	col := func(row []string, name string) string { return row[slices.Index(deckexport.Columns, name)] }
	v := recs[1]
	if col(v, "card_id") != all[0] || col(v, "written") != "银行" || col(v, "meaning") != "bank" || col(v, "decks") != "Money" ||
		col(v, "tags") != "finance" || col(v, "reading") == "" || col(v, "source") != "CC-CEDICT test (CC BY-SA 4.0)" || col(v, "state") != "" {
		t.Errorf("vocab row %q", v)
	}
	if col(recs[3], "suspended") != "true" || col(recs[3], "decks") != "Allgemein" {
		t.Errorf("writing row %q", recs[3])
	}
	if status, _, _ := getRaw(t, ts.URL, tk.URL, ""); status != 404 {
		t.Errorf("second use = %d, want 404", status)
	}
	if status, _, _ := getRaw(t, ts.URL, "/api/export/cards/not-a-ticket", alice); status != 404 {
		t.Errorf("garbage ticket = %d, want 404", status)
	}
	if strings.Contains(logs.String(), tk.URL[strings.LastIndex(tk.URL, "/")+1:]) {
		t.Error("the ticket token was logged")
	}

	// .apkg with scheduling: the client's schedule of the vocab card, the revlog from the reviews.
	body2 := exportBody(wsA, "apkg", true, all...)
	body2["cards"].([]map[string]any)[0]["schedule"] = map[string]any{"state": 2, "due": "2026-12-05T09:00:00Z", "stability": 9.5,
		"difficulty": 4.75, "lastReview": "2026-11-22T09:00:00Z", "reviews": 2, "lapses": 0}
	tk = startCardExport(t, ts.URL, alice, body2)
	status, hdr, body = getRaw(t, ts.URL, tk.URL, "")
	if status != 200 || !strings.HasSuffix(hdr.Get("Content-Disposition"), `.apkg"`) {
		t.Fatalf("apkg download = %d %v", status, hdr)
	}
	db := openCollection(t, body)
	count := func(q string) int {
		var n int
		if err := db.QueryRow(q).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := count(`SELECT count(*) FROM notes`); n != 1 {
		t.Errorf("%d notes, want 1 (vocab and reverse are one note)", n)
	}
	if n := count(`SELECT count(*) FROM cards`); n != 2 {
		t.Errorf("%d cards, want 2 (the writing card is CSV only)", n)
	}
	if n := count(`SELECT count(*) FROM cards WHERE ord = 0 AND type = 2 AND queue = 2 AND data = '{"s":9.5,"d":4.75}'`); n != 1 {
		t.Error("the vocab card does not carry the client's schedule")
	}
	// two counted reviews of the vocab card (the replaced one left out), one of the reverse card
	if n := count(`SELECT count(*) FROM revlog`); n != 3 {
		t.Errorf("%d revlog rows, want 3", n)
	}
	if n := count(`SELECT count(*) FROM revlog WHERE ease = 1`); n != 0 {
		t.Error("the replaced Again reached the revlog")
	}
	if n := count(`SELECT count(*) FROM revlog WHERE time = 5000`); n != 1 {
		t.Error("the review's duration is not the revlog time")
	}
	var flds string
	db.QueryRow(`SELECT flds FROM notes`).Scan(&flds)
	if f := strings.Split(flds, "\x1f"); len(f) != 5 || f[0] != "银行" || f[2] != "bank" || f[3] != "y" {
		t.Errorf("note fields %q", f)
	}
	if left, _ := os.ReadDir(filepath.Join(dataDir, "tmp", "card-export")); len(left) != 0 {
		t.Errorf("temporary files left: %v", left)
	}

	// A dictionary that turns out to be a local (Yomitan) one: its meanings never leave the server.
	if _, err := sqlDB.Exec(`UPDATE dictionaries SET local = 1`); err != nil {
		t.Fatal(err)
	}
	tk = startCardExport(t, ts.URL, alice, exportBody(wsA, "csv", false, all[0]))
	_, _, body = getRaw(t, ts.URL, tk.URL, "")
	if bytes.Contains(body, []byte("bank")) || bytes.Contains(body, []byte("CC-CEDICT test")) {
		t.Errorf("a local dictionary's meaning was exported: %s", body)
	}
}

// The download is a plain navigation without the interface language
// header: the meanings follow the gloss preference of the POST that issued
// the ticket (its header, else its Accept-Language), not dictionary order.
func TestCardExportFollowsTheGlossLanguage(t *testing.T) {
	lang.Register(lang.Zh{})
	ts, sqlDB := newServer(t)
	ids := seedSchemeEntries(t, sqlDB)
	alice := registerUser(t, ts.URL, "alice", "")
	ws := createWorkspace(t, ts.URL, alice, "zh", "")
	ctx := context.Background()
	st := lexicon.Store{DB: sqlDB}
	put := func(pack, gl string, glosses []string) {
		t.Helper()
		var d int64
		if err := sqlDB.QueryRow(`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at, gloss_language)
			VALUES (?, ?, '1', 'x', 'x', '2026-01-01T00:00:00Z', ?) RETURNING id`, pack, pack, gl).Scan(&d); err != nil {
			t.Fatal(err)
		}
		e, err := st.Get(ctx, ids.nihao)
		if err != nil {
			t.Fatal(err)
		}
		e.Senses = []lexicon.Sense{{Glosses: glosses}}
		if _, err := st.Put(ctx, e, d); err != nil {
			t.Fatal(err)
		}
	}
	// Spanish goes in first: dictionary order alone would put it first.
	put("d-es", "es", []string{"hola", "buenas"})
	put("d-en", "en", []string{"hi", "how do you do"})

	card := "c-vocab-" + strconv.FormatInt(ids.nihao, 10)
	push := `{"cards":[` + exportCardRow(ws, card, "vocab", ids.nihao, `[]`, `{}`) + `],"decks":[]}`
	if r := doRaw(t, "POST", ts.URL, "/api/sync/push", alice, push); r.StatusCode != 200 {
		t.Fatalf("push = %d", r.StatusCode)
	}
	meaning := func(header, value string) string {
		t.Helper()
		b, err := json.Marshal(exportBody(ws, "csv", false, card))
		if err != nil {
			t.Fatal(err)
		}
		req, err := http.NewRequest(http.MethodPost, ts.URL+"/api/export/cards", bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+alice)
		req.Header.Set(header, value)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != 200 {
			b, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			t.Fatalf("%s %s: POST /api/export/cards = %d %s", header, value, resp.StatusCode, b)
		}
		var tk cardExportReply
		decodeJSON(t, resp, &tk)
		status, _, body := getRaw(t, ts.URL, tk.URL, "")
		if status != 200 {
			t.Fatalf("%s %s: download = %d %s", header, value, status, body)
		}
		recs, err := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(body, []byte("\xef\xbb\xbf")))).ReadAll()
		if err != nil || len(recs) != 2 {
			t.Fatalf("%s %s: csv %q, %v", header, value, recs, err)
		}
		return recs[1][slices.Index(deckexport.Columns, "meaning")]
	}
	if m := meaning("X-Qinqin-Interface-Language", "es"); m != "hola; buenas" {
		t.Errorf("interface language es: meaning %q, want only the Spanish glosses", m)
	}
	// the seeded dictionary's "hello", then d-en's glosses
	if m := meaning("X-Qinqin-Interface-Language", "en"); m != "hello; hi; how do you do" {
		t.Errorf("interface language en: meaning %q, want only the English glosses", m)
	}
	if m := meaning("Accept-Language", "es"); m != "hola; buenas" {
		t.Errorf("Accept-Language es: meaning %q, want only the Spanish glosses", m)
	}
}

func openCollection(t *testing.T, b []byte) *sql.DB {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatalf("not a zip: %v", err)
	}
	var col []byte
	for _, f := range zr.File {
		if f.Name == "collection.anki2" {
			rc, _ := f.Open()
			col, _ = io.ReadAll(rc)
			rc.Close()
		}
	}
	path := filepath.Join(t.TempDir(), "collection.anki2")
	if err := os.WriteFile(path, col, 0o600); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}
