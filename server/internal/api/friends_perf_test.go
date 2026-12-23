package api_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"qinqin/internal/api"
	"qinqin/internal/auth"
	"qinqin/internal/dbtest"
)

// friendsListStatements is how many statements GET /api/friends sends for
// a person with n friends who share everything (#589).
func friendsListStatements(t *testing.T, n int) int64 {
	t.Helper()
	sqlDB, path := dbtest.OpenPath(t)
	cdb, c := dbtest.Counting(t, path)
	p := api.DefaultAuthPolicy()
	p.Client.Burst = 5000
	ts := newTestServer(cdb, api.New(cdb, t.TempDir(), nil, api.WithAuthPolicy(p)))
	t.Cleanup(ts.Close)
	me := registerUser(t, ts.URL, "me", "")
	meID := userID(t, sqlDB, "me")
	stamp := time.Now().UTC().Format(time.RFC3339)
	for i := range n {
		id, err := auth.CreateUser(context.Background(), sqlDB, fmt.Sprintf("friend%02d", i), "Secret-pass-1-friend", false)
		if err != nil {
			t.Fatal(err)
		}
		for _, q := range []string{
			`INSERT INTO friends (user_id, target_id, created_at) VALUES (?, ?, ?)`,
			`INSERT INTO friends (target_id, user_id, created_at) VALUES (?, ?, ?)`,
		} {
			if _, err := sqlDB.Exec(q, meID, id.ID, stamp); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := sqlDB.Exec(`INSERT INTO friend_sharing (user_id, streak, goal, week, course, updated_at) VALUES (?, 1, 1, 1, 1, ?)`, id.ID, stamp); err != nil {
			t.Fatal(err)
		}
	}
	doJSON(t, "GET", ts.URL, "/api/friends", me, nil).Body.Close() // warm the session
	c.Reset()
	r := doJSON(t, "GET", ts.URL, "/api/friends", me, nil)
	r.Body.Close()
	if r.StatusCode != 200 {
		t.Fatalf("GET /api/friends = %d", r.StatusCode)
	}
	return c.Statements()
}

// The friends list costs a fixed number of statements per friend: each
// person's learner days are read once, the permission defaults once per
// request, the plain count rules in one statement, and "new cards today"
// probes an index instead of the whole history (#589). Before: 32 per
// friend (41, 169 and 649 for 1, 5 and 20 friends); then 23, and 24 since
// the week's study time adds the person's finished course lessons (one read).
func TestFriendsListStatements(t *testing.T) {
	five, twenty := friendsListStatements(t, 5), friendsListStatements(t, 20)
	if per := (twenty - five) / 15; per > 24 {
		t.Errorf("%d statements per friend (5 friends: %d, 20 friends: %d), want at most 24", per, five, twenty)
	}
}
