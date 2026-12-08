package study_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"qinqin/internal/dbtest"
	"qinqin/internal/dbx"
	"qinqin/internal/study"
	"qinqin/internal/study/rows"
)

func openDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB := dbtest.Open(t)
	for _, s := range []string{
		`INSERT INTO users (id, username, hash, admin, updated_at) VALUES (1, 'alice', 'h', 1, 't'), (2, 'bob', 'h', 0, 't')`,
		`INSERT INTO workspaces (id, user_id, language, name, settings, updated_at) VALUES (7, 1, 'zh', '', '{}', 't'), (8, 1, 'ja', '', '{}', 't'), (9, 2, 'zh', '', '{}', 't')`,
	} {
		if _, err := sqlDB.Exec(s); err != nil {
			t.Fatal(err)
		}
	}
	return sqlDB
}

func ts(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func clockAt(t *testing.T, s string) func() {
	at := ts(t, s)
	return study.SetNowForTest(func() time.Time { return at })
}

// decodeBody builds a typed row from a fixture body (no meta) for a workspace.
func decodeBody(t *testing.T, f rows.Family, body json.RawMessage, ws int64, updatedAt string) rows.Row {
	t.Helper()
	var m map[string]json.RawMessage
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatal(err)
	}
	m["workspaceId"], _ = json.Marshal(ws)
	m["updatedAt"], _ = json.Marshal(updatedAt)
	raw, _ := json.Marshal(m)
	r, err := rows.Decode(f, raw)
	if err != nil {
		t.Fatalf("decode %s: %v", raw, err)
	}
	return r
}

type stored struct {
	Row        json.RawMessage `json:"row"`
	ModifiedAt string          `json:"modifiedAt"`
	Version    int             `json:"version"`
	UpdatedAt  string          `json:"updatedAt"`
	DeletedAt  *string         `json:"deletedAt"`
}

func TestLWWFixture(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/study/lww.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx struct {
		Now   string `json:"now"`
		Cases []struct {
			Name       string  `json:"name"`
			Collection string  `json:"collection"`
			Stored     *stored `json:"stored"`
			Push       struct {
				UpdatedAt string          `json:"updatedAt"`
				DeletedAt *string         `json:"deletedAt"`
				Row       json.RawMessage `json:"row"`
			} `json:"push"`
			Expect      string  `json:"expect"`
			StoredAfter *stored `json:"storedAfter"`
		} `json:"cases"`
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	if err := dec.Decode(&fx); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, c := range fx.Cases {
		t.Run(c.Name, func(t *testing.T) {
			sqlDB := openDB(t)
			f := rows.Family(c.Collection)
			var identity string
			if c.Stored != nil {
				r := decodeBody(t, f, c.Stored.Row, 7, c.Stored.UpdatedAt)
				identity = r.Identity()
				var del *string
				if c.Stored.DeletedAt != nil {
					del = c.Stored.DeletedAt
				}
				if err := study.InsertStored(ctx, sqlDB, 1, r, c.Stored.Version, c.Stored.UpdatedAt, c.Stored.ModifiedAt, del); err != nil {
					t.Fatal(err)
				}
			}
			defer clockAt(t, fx.Now)()
			r := decodeBody(t, f, c.Push.Row, 7, c.Push.UpdatedAt)
			identity = r.Identity()
			var deletedAt *time.Time
			if c.Push.DeletedAt != nil {
				d := ts(t, *c.Push.DeletedAt)
				deletedAt = &d
			}
			outcome, err := study.ApplyOutcome(ctx, sqlDB, 1, r, study.EditTime(r.M().UpdatedAt, deletedAt), deletedAt != nil)
			if err != nil {
				t.Fatal(err)
			}
			if outcome.String() != c.Expect {
				t.Errorf("outcome = %s, want %s", outcome, c.Expect)
			}
			got, ok, err := study.Load(ctx, sqlDB, 1, 7, f, identity)
			if err != nil {
				t.Fatal(err)
			}
			if c.StoredAfter == nil {
				if ok {
					t.Errorf("row stored, want none")
				}
				return
			}
			if !ok {
				t.Fatal("row missing")
			}
			want := decodeBody(t, f, c.StoredAfter.Row, 7, c.StoredAfter.UpdatedAt)
			if !rows.Equal(got, want) {
				g, _ := json.Marshal(got)
				t.Errorf("stored row %s, want %s", g, c.StoredAfter.Row)
			}
			m := got.M()
			if m.Version != c.StoredAfter.Version {
				t.Errorf("version %d, want %d", m.Version, c.StoredAfter.Version)
			}
			if m.UpdatedAt.Format(time.RFC3339) != c.StoredAfter.UpdatedAt || m.ModifiedAt.Format(time.RFC3339) != c.StoredAfter.ModifiedAt {
				t.Errorf("updated %s modified %s, want %s %s", m.UpdatedAt, m.ModifiedAt, c.StoredAfter.UpdatedAt, c.StoredAfter.ModifiedAt)
			}
			if (m.DeletedAt == nil) != (c.StoredAfter.DeletedAt == nil) || (m.DeletedAt != nil && m.DeletedAt.Format(time.RFC3339) != *c.StoredAfter.DeletedAt) {
				t.Errorf("deleted %v, want %v", m.DeletedAt, c.StoredAfter.DeletedAt)
			}
		})
	}
}

func card(t *testing.T, ws int64, id string, entry int) rows.Row {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"id": id, "kind": "vocab", "entryId": entry, "written": nil, "entryKind": nil, "sentenceId": nil,
		"skipKinds": []string{}, "deckIds": []string{"general"}, "createdAt": "t", "extra": map[string]any{}})
	return decodeBody(t, rows.Cards, body, ws, "2026-01-01T00:00:00Z")
}

func apply(t *testing.T, q dbx.Execer, user int64, r rows.Row, at string, deleted bool) bool {
	t.Helper()
	defer clockAt(t, at)()
	ok, err := study.Apply(context.Background(), q, user, r, ts(t, at), deleted)
	if err != nil {
		t.Fatal(err)
	}
	return ok
}

func TestApplyBumpsVersionAndRefusesInvalid(t *testing.T) {
	sqlDB := openDB(t)
	for i, at := range []string{"2026-11-01T00:00:00Z", "2026-11-01T00:00:05Z"} {
		r := card(t, 7, "c1", 1+i)
		if !apply(t, sqlDB, 1, r, at, false) {
			t.Fatal("not applied")
		}
		got, _, _ := study.Load(context.Background(), sqlDB, 1, 7, rows.Cards, "c1")
		if got.M().Version != i+1 {
			t.Errorf("version %d after %d writes", got.M().Version, i+1)
		}
	}
	bad := card(t, 7, "c2", 1).(*rows.Card)
	bad.Kind = "Flash!" // not a kind token (a foreign kind such as "flash" is valid, contract 61)
	if _, err := study.Apply(context.Background(), sqlDB, 1, bad, time.Now(), false); err == nil {
		t.Error("invalid row applied")
	}
}

// intruder runs another device's write of the card just before the write statement of ApplyChecked (after its
// check): the moment a same-second race lands between the check and the statement.
type intruder struct {
	*sql.DB
	t     *testing.T
	write string
}

func (q intruder) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	if q.write != "" && (strings.HasPrefix(strings.TrimSpace(query), "INSERT INTO study_cards") || strings.HasPrefix(strings.TrimSpace(query), "UPDATE study_cards")) {
		if _, err := q.DB.ExecContext(ctx, q.write); err != nil {
			q.t.Fatal(err)
		}
	}
	return q.DB.ExecContext(ctx, query, args...)
}

// A version-checked write (contract 159, #455) is guarded in the statement too: a write that lands between the
// check and the statement is not overwritten, and the outcome is Skipped.
func TestApplyCheckedGuardsTheStatement(t *testing.T) {
	ctx := context.Background()
	bump := `UPDATE study_cards SET version = version + 1, deck_ids = '["theirs"]' WHERE id = 'c1'`
	add := `INSERT INTO study_cards (user_id, workspace_id, id, kind, entry_id, skip_kinds, deck_ids, created_at, extra, version, updated_at, modified_at)
		VALUES (1, 7, 'c1', 'vocab', 1, '[]', '["theirs"]', 't', '{}', 1, '2026-11-01T00:00:00Z', '2026-11-01T00:00:00Z')`
	for _, c := range []struct {
		name    string
		stored  bool
		write   string
		cond    study.Condition
		deleted bool
	}{
		{"an edit of the version read", true, bump, study.Condition{Version: 1}, false},
		{"a deletion of the version read", true, bump, study.Condition{Version: 1}, true},
		{"an add of a row read as absent", false, add, study.Condition{Absent: true}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			sqlDB := openDB(t)
			if c.stored {
				apply(t, sqlDB, 1, card(t, 7, "c1", 1), "2026-11-01T00:00:00Z", false)
			}
			defer clockAt(t, "2026-11-01T00:00:10Z")()
			mine := card(t, 7, "c1", 1).(*rows.Card)
			mine.DeckIDs = []string{"mine"}
			cond := c.cond
			got, err := study.ApplyChecked(ctx, intruder{sqlDB, t, c.write}, 1, mine, ts(t, "2026-11-01T00:00:10Z"), c.deleted, &cond)
			if err != nil || got != study.Skipped {
				t.Fatalf("ApplyChecked = %v, %v; want skipped", got, err)
			}
			stored, _, _ := study.Load(ctx, sqlDB, 1, 7, rows.Cards, "c1")
			if d := stored.(*rows.Card).DeckIDs; len(d) != 1 || d[0] != "theirs" || stored.M().DeletedAt != nil {
				t.Errorf("the other device's write was overwritten: %+v", stored)
			}
		})
	}
}

func TestGetAndListCardsSkipTombstonesAndOtherUsers(t *testing.T) {
	sqlDB := openDB(t)
	ctx := context.Background()
	apply(t, sqlDB, 1, card(t, 7, "c-b", 2), "2026-11-01T10:00:00Z", false)
	apply(t, sqlDB, 1, card(t, 7, "c-a", 1), "2026-11-01T10:00:00Z", false)
	apply(t, sqlDB, 1, card(t, 8, "c-a", 1), "2026-11-01T09:00:00Z", false)
	apply(t, sqlDB, 1, card(t, 7, "c-gone", 3), "2026-11-01T08:00:00Z", false)
	apply(t, sqlDB, 1, card(t, 7, "c-gone", 3), "2026-11-01T11:00:00Z", true)
	apply(t, sqlDB, 2, card(t, 9, "c-a", 1), "2026-11-01T10:00:00Z", false)
	deck := decodeBody(t, rows.Decks, json.RawMessage(`{"id":"d1","name":"n","createdAt":"t","source":null,"extra":{}}`), 7, "2026-11-01T00:00:00Z")
	apply(t, sqlDB, 1, deck, "2026-11-01T12:00:00Z", false)

	// Get and ListCards skip tombstones and other users.
	if _, ok, _ := study.Get(ctx, sqlDB, 1, 7, rows.Cards, "c-gone"); ok {
		t.Error("Get returned a tombstone")
	}
	if _, ok, _ := study.Get(ctx, sqlDB, 2, 7, rows.Cards, "c-a"); ok {
		t.Error("user 2 read user 1's card")
	}
	if r, ok, _ := study.Get(ctx, sqlDB, 1, 7, rows.Cards, "c-a"); !ok || r.(*rows.Card).EntryID != 1 {
		t.Errorf("Get c-a = %v %v", r, ok)
	}
	list, err := study.ListCards(ctx, sqlDB, 1, 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].ID != "c-a" || list[1].ID != "c-b" {
		t.Errorf("ListCards = %+v", list)
	}
	if list, _ := study.ListCards(ctx, sqlDB, 2, 7); len(list) != 0 {
		t.Errorf("user 2 lists user 1's workspace: %v", list)
	}
}

func del(t *time.Time) string {
	if t != nil {
		return "x"
	}
	return ""
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
