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

	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
	"qinqin/internal/packs"
)

// pitchLookups is answer.json "lookups" (docs/contracts/pitch/).
type pitchLookups struct {
	Lookups []struct {
		Name  string `json:"name"`
		Packs []struct {
			PackID   string   `json:"packId"`
			Name     string   `json:"name"`
			Language string   `json:"language"`
			License  string   `json:"license"`
			Rows     []string `json:"rows"`
		} `json:"packs"`
		Entry struct {
			Language string   `json:"language"`
			Forms    []string `json:"forms"`
			Readings []struct {
				Value string   `json:"value"`
				Flags []string `json:"flags"`
			} `json:"readings"`
			UK bool `json:"uk"`
		} `json:"entry"`
		Pitch json.RawMessage `json:"pitch"`
	} `json:"lookups"`
}

func writePitch(t *testing.T, id, name, language, license string, rows []string) pack.Pack {
	t.Helper()
	dir := t.TempDir()
	m, _ := json.Marshal(map[string]string{"id": id, "name": name, "version": "1", "type": "pitch", "language": language,
		"license": license, "attribution": "Test fixture", "format": "pitch-tsv", "notice": "From a test."})
	files := map[string]string{"manifest.json": string(m), "pitch.tsv": strings.Join(rows, "\n") + "\n"}
	for n, data := range files {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// pitchJSON is raw compacted, as a string.
func pitchJSON(t *testing.T, raw []byte) string { return string(compactJSON(t, raw)) }

// Every lookup of the contract, served by the route for an entry stored
// through the lexicon store.
func TestEntryPitchFollowsTheContract(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/pitch/answer.json")
	if err != nil {
		t.Fatal(err)
	}
	var f pitchLookups
	if err := json.Unmarshal(raw, &f); err != nil || len(f.Lookups) == 0 {
		t.Fatalf("fixture: %v", err)
	}
	ctx := context.Background()
	for _, c := range f.Lookups {
		ts, sqlDB := newServer(t)
		for _, p := range c.Packs {
			if _, err := packs.Import(ctx, sqlDB, writePitch(t, p.PackID, p.Name, p.Language, p.License, p.Rows)); err != nil {
				t.Fatalf("%s: %v", c.Name, err)
			}
		}
		var dict int64
		if err := sqlDB.QueryRow(`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at)
			VALUES ('d', 'd', '1', 'x', 'x', '2026-01-01T00:00:00Z') RETURNING id`).Scan(&dict); err != nil {
			t.Fatal(err)
		}
		e := lexicon.Entry{Language: c.Entry.Language, Kind: "word", Key: c.Entry.Language + ":" + c.Name, UK: c.Entry.UK,
			Senses: []lexicon.Sense{{Glosses: []string{"x"}}}}
		for _, form := range c.Entry.Forms {
			e.Forms = append(e.Forms, lexicon.Form{Text: form})
		}
		for _, r := range c.Entry.Readings {
			e.Readings = append(e.Readings, lexicon.Reading{Type: "kana", Value: r.Value, Plain: r.Value, Flags: r.Flags})
		}
		id, err := lexicon.Store{DB: sqlDB}.Put(ctx, &e, dict)
		if err != nil {
			t.Fatal(err)
		}
		alice := registerUser(t, ts.URL, "alice", "")
		code, body := getStarter(t, ts.URL, fmt.Sprintf("/api/entries/%d/pitch", id), alice)
		want := `{"pitch":` + pitchJSON(t, c.Pitch) + `}`
		if code != http.StatusOK || pitchJSON(t, body) != want {
			t.Errorf("%s: %d %s\nwant %s", c.Name, code, body, want)
		}
	}
}

// pitchEntry installs a pitch pack with 橋 はし and stores the entry 橋,
// returning its id.
func pitchEntry(t *testing.T, sqlDB *sql.DB) int64 {
	t.Helper()
	ctx := context.Background()
	if _, err := packs.Import(ctx, sqlDB, writePitch(t, "p", "P", "ja", "CC0-1.0", []string{"橋\tはし\t2"})); err != nil {
		t.Fatal(err)
	}
	var dict int64
	if err := sqlDB.QueryRow(`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at)
		VALUES ('d', 'd', '1', 'x', 'x', '2026-01-01T00:00:00Z') RETURNING id`).Scan(&dict); err != nil {
		t.Fatal(err)
	}
	id, err := lexicon.Store{DB: sqlDB}.Put(ctx, &lexicon.Entry{Language: "ja", Kind: "word", Key: "ja:橋",
		Forms: []lexicon.Form{{Text: "橋"}}, Readings: []lexicon.Reading{{Type: "kana", Value: "はし", Plain: "はし"}},
		Senses: []lexicon.Sense{{Glosses: []string{"bridge"}}}}, dict)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// The route is for signed-in users; two users get the same answer; an
// unknown entry is 404.
func TestEntryPitchAccess(t *testing.T) {
	ts, sqlDB := newServer(t)
	id := pitchEntry(t, sqlDB)
	path := fmt.Sprintf("/api/entries/%d/pitch", id)
	if code, _ := getStarter(t, ts.URL, path, ""); code != http.StatusUnauthorized {
		t.Fatalf("anonymous = %d, want 401", code)
	}
	alice := registerUser(t, ts.URL, "alice", "")
	bob := registerUser(t, ts.URL, "bob", alice)
	codeA, rawA := getStarter(t, ts.URL, path, alice)
	codeB, rawB := getStarter(t, ts.URL, path, bob)
	if codeA != http.StatusOK || codeB != http.StatusOK || string(rawA) != string(rawB) || !strings.Contains(string(rawA), `"downstep":2`) {
		t.Fatalf("alice %d %s, bob %d %s", codeA, rawA, codeB, rawB)
	}
	if code, _ := getStarter(t, ts.URL, "/api/entries/999999/pitch", alice); code != http.StatusNotFound {
		t.Fatalf("unknown entry = %d, want 404", code)
	}
}

// GET /api/pitch-packs lists the installed packs with their credits, for
// anyone (the Sources page); an uninstalled pack is gone from it.
func TestPitchPacksList(t *testing.T) {
	ts, sqlDB := newServer(t)
	if code, raw := getStarter(t, ts.URL, "/api/pitch-packs", ""); code != http.StatusOK || strings.TrimSpace(string(raw)) != "[]" {
		t.Fatalf("empty = %d %s", code, raw)
	}
	if _, err := packs.Import(context.Background(), sqlDB, writePitch(t, "p", "P", "ja", "CC0-1.0", []string{"橋\tはし\t2"})); err != nil {
		t.Fatal(err)
	}
	code, raw := getStarter(t, ts.URL, "/api/pitch-packs", "")
	want := `[{"packId":"p","name":"P","version":"1","language":"ja","license":"CC0-1.0","attribution":"Test fixture","notice":"From a test."}]`
	if code != http.StatusOK || pitchJSON(t, raw) != want {
		t.Fatalf("list = %d %s", code, raw)
	}
	if err := packs.Uninstall(context.Background(), sqlDB, pack.TypePitch, "p"); err != nil {
		t.Fatal(err)
	}
	if _, raw := getStarter(t, ts.URL, "/api/pitch-packs", ""); strings.TrimSpace(string(raw)) != "[]" {
		t.Fatalf("after uninstall = %s", raw)
	}
}

// The browser add-on reads an entry's pitch with its access token (#504): a
// read token, a write token (the add-on's) and a token limited to one
// workspace all get the session's answer, and the entry's other session-only
// reads still refuse tokens.
func TestEntryPitchTakesAnAccessToken(t *testing.T) {
	captureLog(t)
	ts, sqlDB := newTokenServer(t)
	id := pitchEntry(t, sqlDB)
	alice := registerUser(t, ts.URL, "alice", "")
	path := fmt.Sprintf("/api/entries/%d/pitch", id)
	_, session := getStarter(t, ts.URL, path, alice)
	ws := createWorkspace(t, ts.URL, alice, "ja", "Japanese")
	for _, b := range []map[string]any{
		tokenBody("read", "read", 30, nil, "Secret-pass-1-alice"),
		tokenBody("write", "write", 30, nil, "Secret-pass-1-alice"),
		tokenBody("limited", "read", 30, ws, "Secret-pass-1-alice"),
	} {
		st, c, e, _ := createTok(t, ts.URL, alice, b)
		if st != http.StatusCreated {
			t.Fatalf("create %v: %d %+v", b["name"], st, e)
		}
		if code, raw := getStarter(t, ts.URL, path, c.Token); code != http.StatusOK || string(raw) != string(session) {
			t.Errorf("%v token: %d %s, want 200 %s", b["name"], code, raw, session)
		}
		if code, _ := getStarter(t, ts.URL, "/api/entries/999999/pitch", c.Token); code != http.StatusNotFound {
			t.Errorf("%v token, unknown entry = %d, want 404", b["name"], code)
		}
		for _, other := range []string{"origin", "compounds", "homophones"} {
			code, raw := getStarter(t, ts.URL, fmt.Sprintf("/api/entries/%d/%s", id, other), c.Token)
			if code != http.StatusForbidden || !strings.Contains(string(raw), `"token_not_allowed"`) {
				t.Errorf("%v token on %s = %d %s, want 403 token_not_allowed", b["name"], other, code, raw)
			}
		}
	}
}

// POST /api/entries/bases with "pitch" (contract 195) looks up the readings
// the caller's row shows: an own edit of the readings changes it for that
// user alone.
func TestEntryBasesPitchFollowsTheOwnEdit(t *testing.T) {
	ts, sqlDB := newServer(t)
	id := pitchEntry(t, sqlDB)
	alice := registerUser(t, ts.URL, "alice", "")
	bob := registerUser(t, ts.URL, "bob", alice)
	body := map[string]any{"ids": []int64{id}, "with": []string{"pitch"}}
	pitchOf := func(token string) string {
		t.Helper()
		var rows []struct {
			Pitch json.RawMessage `json:"pitch"`
		}
		if err := json.Unmarshal([]byte(wantStatus(t, ts.URL, "POST", "/api/entries/bases", token, body, 200)), &rows); err != nil || len(rows) != 1 {
			t.Fatalf("rows: %v %v", rows, err)
		}
		return pitchJSON(t, rows[0].Pitch)
	}
	if got := pitchOf(alice); !strings.Contains(got, `"reading":"はし"`) || !strings.Contains(got, `"downstep":2`) {
		t.Fatalf("before the edit: %s", got)
	}
	wantStatus(t, ts.URL, "PUT", fmt.Sprintf("/api/entries/%d", id), alice,
		map[string]any{"written": "橋", "readings": []map[string]string{{"type": "kana", "value": "きょう"}}}, 200)
	if got := pitchOf(alice); got != "[]" {
		t.Errorf("after alice's edit, alice: %s, want []", got)
	}
	if got := pitchOf(bob); !strings.Contains(got, `"reading":"はし"`) {
		t.Errorf("bob: %s, want はし's pitch", got)
	}
}
