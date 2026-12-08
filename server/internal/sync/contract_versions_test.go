package sync_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"qinqin/internal/api"
	"qinqin/internal/dbtest"
	"qinqin/internal/study"
	"qinqin/internal/study/rows"
	chinsync "qinqin/internal/sync"
)

// versionsFixture is docs/contracts/sync/push-versions.json (contract 159, #455).
type versionsFixture struct {
	Card  map[string]any `json:"card"`
	Cases []struct {
		Name   string `json:"name"`
		Stored *struct {
			Version  int      `json:"version"`
			DeckIDs  []string `json:"deckIds"`
			EditedAt string   `json:"editedAt"`
			Deleted  bool     `json:"deleted"`
		} `json:"stored"`
		Push struct {
			DeckIDs   []string `json:"deckIds"`
			UpdatedAt string   `json:"updatedAt"`
			Deleted   bool     `json:"deleted"`
		} `json:"push"`
		Condition *struct {
			Version *int `json:"version"`
		} `json:"condition"`
		Expect struct {
			Skipped bool       `json:"skipped"`
			Row     *storedRow `json:"row"`
		} `json:"expect"`
	} `json:"cases"`
	Invalid []struct {
		Name   string          `json:"name"`
		Body   json.RawMessage `json:"body"`
		Expect struct {
			TextPrefix string `json:"textPrefix"`
		} `json:"expect"`
	} `json:"invalid"`
	Race struct {
		Queued  struct{ DeckIDs []string } `json:"queued"`
		Between struct{ DeckIDs []string } `json:"between"`
		Expect  struct {
			Pushes  int      `json:"pushes"`
			DeckIDs []string `json:"deckIds"`
			Version int      `json:"version"`
		} `json:"expect"`
	} `json:"race"`
}

// storedRow is what a case expects of the stored card afterwards.
type storedRow struct {
	Version int      `json:"version"`
	DeckIDs []string `json:"deckIds"`
	Deleted bool     `json:"deleted"`
}

func readVersionsFixture(t *testing.T) versionsFixture {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/contracts/sync/push-versions.json")
	if err != nil {
		t.Fatal(err)
	}
	var f versionsFixture
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

// fixtureCard is the fixture's card for workspace ws with deckIds and the stamps.
func fixtureCard(f versionsFixture, ws int64, deckIDs []string, updatedAt string, deleted bool) json.RawMessage {
	c := map[string]any{}
	for k, v := range f.Card {
		c[k] = v
	}
	c["workspaceId"], c["deckIds"], c["updatedAt"] = ws, deckIDs, updatedAt
	if deleted {
		c["deletedAt"] = updatedAt
	}
	raw, _ := json.Marshal(c)
	return raw
}

// condition is one baseVersions entry for the fixture's card (version nil: the client read no row).
func condition(ws int64, version *int) map[string]any {
	return map[string]any{"collection": "cards", "workspaceId": ws, "id": "c-vocab-1201", "version": version}
}

// cardNow reads the stored card c-vocab-1201 (tombstone included); nil when none.
func cardNow(t *testing.T, sqlDB *sql.DB, user, ws int64) *storedRow {
	t.Helper()
	r, ok, err := study.Load(context.Background(), sqlDB, user, ws, rows.Cards, "c-vocab-1201")
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		return nil
	}
	return &storedRow{Version: r.M().Version, DeckIDs: r.(*rows.Card).DeckIDs, Deleted: r.M().DeletedAt != nil}
}

// Every case of push-versions.json straight through sync.Push, and once over HTTP (the handler's lenient decode
// passes baseVersions on).
func TestContractPushVersions(t *testing.T) {
	f := readVersionsFixture(t)
	if len(f.Cases) < 10 {
		t.Fatalf("%d cases", len(f.Cases))
	}
	for _, c := range f.Cases {
		for _, overHTTP := range []bool{false, true} {
			name := c.Name
			if overHTTP {
				name += " (HTTP)"
			}
			t.Run(name, func(t *testing.T) {
				ctx := context.Background()
				sqlDB := dbtest.Open(t)
				var alice int64
				var push func(body map[string]any) chinsync.PushResult
				if overHTTP {
					ts := httptest.NewServer(api.New(sqlDB, t.TempDir(), nil))
					t.Cleanup(ts.Close)
					token := registerAndLogin(t, sqlDB, ts.URL)
					sqlDB.QueryRow(`SELECT id FROM users WHERE username = 'owner'`).Scan(&alice)
					push = func(body map[string]any) chinsync.PushResult {
						raw, _ := json.Marshal(body)
						req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/sync/push", strings.NewReader(string(raw)))
						req.Header.Set("Authorization", "Bearer "+token)
						resp, err := http.DefaultClient.Do(req)
						if err != nil {
							t.Fatal(err)
						}
						defer resp.Body.Close()
						var res chinsync.PushResult
						json.NewDecoder(resp.Body).Decode(&res)
						if resp.StatusCode != http.StatusOK {
							t.Fatalf("push status %d", resp.StatusCode)
						}
						return res
					}
				} else {
					alice = newUser(t, sqlDB, "alice")
					push = func(body map[string]any) chinsync.PushResult {
						raw, _ := json.Marshal(body)
						var b chinsync.PushBody
						if err := json.Unmarshal(raw, &b); err != nil {
							t.Fatal(err)
						}
						res, err := chinsync.Push(ctx, sqlDB, alice, b)
						if err != nil {
							t.Fatal(err)
						}
						return res
					}
				}
				ws := newWorkspace(t, sqlDB, alice)
				if s := c.Stored; s != nil {
					row, err := rows.Decode(rows.Cards, fixtureCard(f, ws, s.DeckIDs, s.EditedAt, false))
					if err != nil {
						t.Fatal(err)
					}
					var deleted *string
					if s.Deleted {
						deleted = &s.EditedAt
					}
					if err := study.InsertStored(ctx, sqlDB, alice, row, s.Version, s.EditedAt, s.EditedAt, deleted); err != nil {
						t.Fatal(err)
					}
				}
				body := map[string]any{"cards": []json.RawMessage{fixtureCard(f, ws, c.Push.DeckIDs, c.Push.UpdatedAt, c.Push.Deleted)}}
				if c.Condition != nil {
					body["baseVersions"] = []any{condition(ws, c.Condition.Version)}
				}
				res := push(body)
				want := chinsync.PushResult{DataAccepted: 1, Skipped: []chinsync.SkippedRow{}}
				if c.Expect.Skipped {
					want = chinsync.PushResult{DataSkipped: 1, Skipped: []chinsync.SkippedRow{{Collection: "cards", ID: "c-vocab-1201"}}}
				}
				if !reflect.DeepEqual(res, want) {
					t.Errorf("push = %+v, want %+v", res, want)
				}
				if got := cardNow(t, sqlDB, alice, ws); !reflect.DeepEqual(got, c.Expect.Row) {
					t.Errorf("stored = %+v, want %+v", got, c.Expect.Row)
				}
			})
		}
	}
}

// The invalid bodies of push-versions.json: refused whole (ErrInvalid), nothing applied.
func TestContractPushVersionsInvalid(t *testing.T) {
	f := readVersionsFixture(t)
	if len(f.Invalid) < 6 {
		t.Fatalf("%d invalid cases", len(f.Invalid))
	}
	for _, c := range f.Invalid {
		t.Run(c.Name, func(t *testing.T) {
			sqlDB := dbtest.Open(t)
			alice := newUser(t, sqlDB, "alice")
			ws := newWorkspace(t, sqlDB, alice)
			raw := strings.ReplaceAll(string(c.Body), `"$ws"`, strconv.FormatInt(ws, 10))
			var body chinsync.PushBody
			if err := json.Unmarshal([]byte(raw), &body); err != nil {
				t.Fatal(err)
			}
			_, err := chinsync.Push(context.Background(), sqlDB, alice, body)
			if !errors.Is(err, chinsync.ErrInvalid) || !strings.HasPrefix(err.Error(), c.Expect.TextPrefix) {
				t.Errorf("Push error %v, want ErrInvalid %q…", err, c.Expect.TextPrefix)
			}
			if got := cardNow(t, sqlDB, alice, ws); got != nil {
				t.Errorf("a refused push stored %+v", got)
			}
		})
	}
}

// The same-second race of the card flush (push-versions.json `race`), as a client following the rule drives it: its
// pull shows no card; another device's add lands after that pull in the same second; the client's push of its queued
// add, conditioned on the row it read (none), is skipped instead of overwriting; the read again shows the other
// device's card and the merge, conditioned on that version, lands. Without the condition the same push would have
// won as a plain last write (the "old client" case).
func TestPushVersionsSameSecondRace(t *testing.T) {
	f := readVersionsFixture(t)
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	alice := newUser(t, sqlDB, "alice")
	ws := newWorkspace(t, sqlDB, alice)
	only := map[string]bool{"cards": true}
	pushBody := func(card json.RawMessage, cond map[string]any) chinsync.PushBody {
		b := chinsync.PushBody{Cards: []json.RawMessage{card}}
		if cond != nil {
			raw, _ := json.Marshal(cond)
			if err := json.Unmarshal([]byte(`{"baseVersions":[`+string(raw)+`]}`), &b); err != nil {
				t.Fatal(err)
			}
			b.Cards = []json.RawMessage{card}
		}
		return b
	}
	// Every write of this test falls into one second: the pull, the other device's write and the first push.
	second := time.Now().UTC().Truncate(time.Second).Format(time.RFC3339)

	d, err := pullDelta(ctx, sqlDB, alice, true, only)
	if err != nil || len(d.Cards) != 0 {
		t.Fatalf("first pull = %+v, %v; want no card", d.Cards, err)
	}
	if res, err := chinsync.Push(ctx, sqlDB, alice, pushBody(fixtureCard(f, ws, f.Race.Between.DeckIDs, second, false), nil)); err != nil || res.DataAccepted != 1 {
		t.Fatalf("the other device's push = %+v, %v", res, err)
	}
	pushes := 0
	res, err := chinsync.Push(ctx, sqlDB, alice, pushBody(fixtureCard(f, ws, f.Race.Queued.DeckIDs, second, false), condition(ws, nil)))
	pushes++
	if err != nil || res.DataSkipped != 1 || !slices.Equal(res.Skipped, []chinsync.SkippedRow{{Collection: "cards", ID: "c-vocab-1201"}}) {
		t.Fatalf("the conditioned push = %+v, %v; want skipped", res, err)
	}
	if got := cardNow(t, sqlDB, alice, ws); got == nil || !slices.Equal(got.DeckIDs, f.Race.Between.DeckIDs) {
		t.Fatalf("the other device's write was overwritten: %+v", got)
	}
	d, err = pullDelta(ctx, sqlDB, alice, true, only)
	if err != nil || len(d.Cards) != 1 {
		t.Fatalf("the read again = %+v, %v; want the other device's card", d.Cards, err)
	}
	read := d.Cards[0]
	merged := slices.Clone(read.DeckIDs)
	for _, id := range f.Race.Queued.DeckIDs {
		if !slices.Contains(merged, id) {
			merged = append(merged, id)
		}
	}
	version := read.Version
	res, err = chinsync.Push(ctx, sqlDB, alice, pushBody(fixtureCard(f, ws, merged, second, false), condition(ws, &version)))
	pushes++
	if err != nil || res.DataAccepted != 1 || res.DataSkipped != 0 {
		t.Fatalf("the merged push = %+v, %v; want accepted", res, err)
	}
	got := cardNow(t, sqlDB, alice, ws)
	want := &storedRow{Version: f.Race.Expect.Version, DeckIDs: f.Race.Expect.DeckIDs}
	if pushes != f.Race.Expect.Pushes || !reflect.DeepEqual(got, want) {
		t.Errorf("after %d pushes the card is %+v, want %d pushes and %+v", pushes, got, f.Race.Expect.Pushes, want)
	}
}

// A condition that stays stale is skipped every time, never applied: the server keeps no retry state, the client's
// bound (outbox-v4 `remerges`) ends the loop.
func TestPushVersionsStaleConditionNeverApplies(t *testing.T) {
	f := readVersionsFixture(t)
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	alice := newUser(t, sqlDB, "alice")
	ws := newWorkspace(t, sqlDB, alice)
	at := time.Now().UTC().Add(-time.Minute).Truncate(time.Second).Format(time.RFC3339)
	row, _ := rows.Decode(rows.Cards, fixtureCard(f, ws, []string{"d3"}, at, false))
	if err := study.InsertStored(ctx, sqlDB, alice, row, 7, at, at, nil); err != nil {
		t.Fatal(err)
	}
	for i := range 5 {
		stale := 6
		raw, _ := json.Marshal(map[string]any{"cards": []json.RawMessage{fixtureCard(f, ws, []string{"d1"}, time.Now().UTC().Format(time.RFC3339), false)},
			"baseVersions": []any{condition(ws, &stale)}})
		var body chinsync.PushBody
		json.Unmarshal(raw, &body)
		res, err := chinsync.Push(ctx, sqlDB, alice, body)
		if err != nil || res.DataSkipped != 1 {
			t.Fatalf("push %d = %+v, %v; want skipped", i, res, err)
		}
	}
	if got := cardNow(t, sqlDB, alice, ws); got.Version != 7 || !slices.Equal(got.DeckIDs, []string{"d3"}) {
		t.Errorf("stored = %+v, want version 7 with d3", got)
	}
}

// A live write equal to the stored live row is accepted unchanged whatever the condition: nothing would be lost, and
// nothing is written (the version stays).
func TestPushVersionsEqualContentUnchanged(t *testing.T) {
	f := readVersionsFixture(t)
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	alice := newUser(t, sqlDB, "alice")
	ws := newWorkspace(t, sqlDB, alice)
	at := time.Now().UTC().Add(-time.Minute).Truncate(time.Second).Format(time.RFC3339)
	row, _ := rows.Decode(rows.Cards, fixtureCard(f, ws, []string{"d1"}, at, false))
	if err := study.InsertStored(ctx, sqlDB, alice, row, 3, at, at, nil); err != nil {
		t.Fatal(err)
	}
	stale := 2
	raw, _ := json.Marshal(map[string]any{"cards": []json.RawMessage{fixtureCard(f, ws, []string{"d1"}, time.Now().UTC().Format(time.RFC3339), false)},
		"baseVersions": []any{condition(ws, &stale)}})
	var body chinsync.PushBody
	json.Unmarshal(raw, &body)
	res, err := chinsync.Push(ctx, sqlDB, alice, body)
	if err != nil || res.DataAccepted != 1 || res.DataSkipped != 0 {
		t.Fatalf("push = %+v, %v; want accepted unchanged", res, err)
	}
	if got := cardNow(t, sqlDB, alice, ws); got.Version != 3 {
		t.Errorf("stored version %d, want 3 (nothing written)", got.Version)
	}
}
