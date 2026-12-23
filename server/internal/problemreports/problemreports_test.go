package problemreports

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"qinqin/internal/dbtest"
)

func newStore(t *testing.T) (*Store, int64) {
	t.Helper()
	sqlDB := dbtest.Open(t)
	res, err := sqlDB.Exec(`INSERT INTO users (username, hash, admin, updated_at, created_at) VALUES ('ann', 'x', 0, 't', 't')`)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	at := time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)
	return &Store{DB: sqlDB, Now: func() time.Time { return at }}, id
}

func TestSubmitKeepsAtMostTwentyNewReportsAPerson(t *testing.T) {
	s, ann := newStore(t)
	ctx := context.Background()
	in := Input{Kind: KindBug, Summary: "x"}
	for i := range MaxNewPerUser {
		if _, err := s.Submit(ctx, ann, in); err != nil {
			t.Fatalf("report %d: %v", i+1, err)
		}
	}
	if _, err := s.Submit(ctx, ann, in); !errors.Is(err, ErrLimit) {
		t.Fatalf("report %d: %v, want ErrLimit", MaxNewPerUser+1, err)
	}
	// Seeing one makes room.
	if _, err := s.Update(ctx, Actor{UserID: ann}, 1, Patch{Status: new(StatusSeen)}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Submit(ctx, ann, in); err != nil {
		t.Fatalf("after one was seen: %v", err)
	}
}

func TestInboxFiltersAndPages(t *testing.T) {
	s, ann := newStore(t)
	ctx := context.Background()
	for range 4 {
		if _, err := s.Submit(ctx, ann, Input{Kind: KindIdea, Summary: "x"}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Update(ctx, Actor{UserID: ann}, 2, Patch{Status: new(StatusClosed)}); err != nil {
		t.Fatal(err)
	}
	ids := func(q Query) []int64 {
		list, err := s.Inbox(ctx, q)
		if err != nil {
			t.Fatal(err)
		}
		var out []int64
		for _, r := range list {
			out = append(out, r.Report.ID)
		}
		return out
	}
	for name, c := range map[string]struct {
		q    Query
		want string
	}{
		"open":   {Query{}, "[4 3 1]"},
		"done":   {Query{Filter: FilterDone}, "[2]"},
		"closed": {Query{Filter: StatusClosed}, "[2]"},
		"page":   {Query{Filter: FilterAll, Before: 4, Limit: 2}, "[3 2]"},
	} {
		if got := fmt.Sprint(ids(c.q)); got != c.want {
			t.Errorf("%s: %s, want %s", name, got, c.want)
		}
	}
	if ValidFilter("bogus") {
		t.Error("bogus is a filter")
	}
}

func TestIssueAddressMustBeHTTPS(t *testing.T) {
	for raw, ok := range map[string]bool{
		"https://github.com/o/r/issues/1": true,
		"":                                true,
		"http://github.com/o/r/issues/1":  false,
		"javascript:alert(1)":             false,
		"https://user@github.com/x":       false,
		"https://github.com/a b":          false,
		"https:/no-host":                  false,
		"https://example.com/<img/src=x/onerror=alert(1)>":   false,
		`https://a.b/x"><script>`:                            false,
		"https://github.com/o/r/issues/1#](javascript:x(1))": false,
	} {
		if _, err := cleanIssueURL(raw); (err == nil) != ok {
			t.Errorf("%q: %v", raw, err)
		}
	}
}

func TestReaderKeys(t *testing.T) {
	s, ann := newStore(t)
	ctx := context.Background()
	if _, err := s.DB.Exec(`UPDATE users SET admin = 1 WHERE id = ?`, ann); err != nil {
		t.Fatal(err)
	}
	key, info, err := s.CreateKey(ctx, ann, "my AI")
	if err != nil || !IsKeyShaped(key) || !strings.HasPrefix(key[len(KeyPrefix):], info.Hint) {
		t.Fatalf("key %q %+v %v", key, info, err)
	}
	if id, err := s.Authenticate(ctx, key); err != nil || id != info.ID {
		t.Fatalf("authenticate: %d %v", id, err)
	}
	if _, err := s.Authenticate(ctx, key+"0"); !errors.Is(err, ErrNotFound) {
		t.Errorf("a longer key: %v", err)
	}
	keys, _ := s.Keys(ctx)
	if len(keys) != 1 || keys[0].LastUsedAt == nil {
		t.Errorf("keys %+v", keys)
	}
	for i := 1; i < MaxKeys; i++ {
		if _, _, err := s.CreateKey(ctx, ann, "k"); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := s.CreateKey(ctx, ann, "k"); !errors.Is(err, ErrLimit) {
		t.Errorf("key %d: %v", MaxKeys+1, err)
	}
	if err := s.RevokeKey(ctx, ann, info.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Authenticate(ctx, key); !errors.Is(err, ErrNotFound) {
		t.Errorf("a revoked key: %v", err)
	}
}

func TestMarkdownQuotesThePersonsWords(t *testing.T) {
	issue := "https://github.com/o/r/issues/9"
	md := Markdown([]Report{{
		ID: 7, Kind: KindBug, Summary: "Write to a@b.org\tplease ![x](https://t.example/p.png)", Details: "line one\n# not a heading\n```\n<img src=x>", Status: StatusFiled,
		IssueURL: &issue, CreatedAt: "2026-12-17T09:00:00Z",
		Diagnostics: &Diagnostics{Version: "v1", Client: "web", Language: "en", Errors: []RecentError{
			{At: "2026-12-17T08:59:00Z", Route: "/", Name: "TypeError", Message: "a `b`"}}},
	}}, "2026-12-17T10:00:00Z")
	for _, want := range []string{
		"## #7 Write to \\<email\\> please \\!\\[x\\]\\(https://t\\.example/p\\.png\\)\n",
		"````text\nline one\n# not a heading\n```\n<img src=x>\n````\n",
		"- Issue: <" + issue + ">", "TypeError: `a 'b'`",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("no %q in\n%s", want, md)
		}
	}
	if strings.Contains(md, "a@b.org") {
		t.Error("the address is in the export")
	}
}

// Diagnostics whose stored JSON would pass the table's 8 KiB lose their oldest errors until they fit: the report is
// kept, never refused or a failed insert.
func TestOversizedDiagnosticsDropOldestErrors(t *testing.T) {
	s, ann := newStore(t)
	errs := make([]RecentError, MaxErrors)
	for i := range errs {
		errs[i] = RecentError{At: "2026-12-17T09:00:00Z", Route: "/" + strings.Repeat("a", 199), Name: strings.Repeat("E", 64),
			Message: strings.Repeat(`"`, 299) + string(rune('a'+i))}
	}
	in := Input{Kind: KindBug, Summary: "x", Diagnostics: &Diagnostics{Version: "v1", Client: "web", Language: "en", Errors: errs}}
	own, err := s.Submit(context.Background(), ann, in)
	if err != nil {
		t.Fatalf("oversized diagnostics: %v", err)
	}
	got, err := s.Get(context.Background(), own.ID)
	if err != nil {
		t.Fatal(err)
	}
	kept := got.Report.Diagnostics.Errors
	if len(kept) == 0 || len(kept) >= MaxErrors {
		t.Fatalf("kept %d errors, want some but fewer than %d", len(kept), MaxErrors)
	}
	if last := kept[len(kept)-1].Message; !strings.HasSuffix(last, "j") {
		t.Errorf("the newest error was dropped: last kept ends %q", last[len(last)-3:])
	}
}

// A reader key works only while the administrator who made it still is one.
func TestReaderKeyEndsWithItsMakersAdminRole(t *testing.T) {
	ctx := context.Background()
	for name, change := range map[string]string{
		"demoted":  `UPDATE users SET admin = 0 WHERE id = ?`,
		"disabled": `UPDATE users SET disabled_at = 't' WHERE id = ?`,
		"deleted":  `DELETE FROM users WHERE id = ?`,
	} {
		t.Run(name, func(t *testing.T) {
			s, ann := newStore(t)
			if _, err := s.DB.Exec(`UPDATE users SET admin = 1 WHERE id = ?`, ann); err != nil {
				t.Fatal(err)
			}
			key, _, err := s.CreateKey(ctx, ann, "my AI")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.Authenticate(ctx, key); err != nil {
				t.Fatalf("before: %v", err)
			}
			if _, err := s.DB.Exec(change, ann); err != nil {
				t.Fatal(err)
			}
			if _, err := s.Authenticate(ctx, key); !errors.Is(err, ErrNotFound) {
				t.Errorf("after the maker was %s: %v, want ErrNotFound", name, err)
			}
			// Promoting or enabling the maker again does not bring the key back.
			_, _ = s.DB.Exec(`UPDATE users SET admin = 1, disabled_at = NULL WHERE id = ?`, ann)
			if _, err := s.Authenticate(ctx, key); !errors.Is(err, ErrNotFound) {
				t.Errorf("after the maker, %s, is an administrator again: %v, want ErrNotFound", name, err)
			}
			if keys, _ := s.Keys(ctx); len(keys) != 0 {
				t.Errorf("the key list still holds %d keys", len(keys))
			}
		})
	}
}
