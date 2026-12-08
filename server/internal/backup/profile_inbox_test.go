package backup

import (
	"context"
	"encoding/json"
	"testing"
)

// account.json carries the profile (#364: what the person wrote, the audience
// of each part, the group-requests switch) and the inbox (#365: each item's
// kind, time, read state and short names; the other person by user name, never
// this server's id), for information only: a restore never writes them, so
// what other people see changes only by the person's own hand, and an inbox
// never names another server's people.
func TestProfileAndInboxAreListedNotRestored(t *testing.T) {
	src := newWorld(t)
	exec(t, src.DB, `INSERT INTO profiles (user_id, name, about, tint, languages, updated_at) VALUES (?, 'Alice', 'Reading slowly.', 2, '["zh"]', 't')`, src.AliceUID)
	exec(t, src.DB, `INSERT INTO friend_sharing (user_id, streak, goal, week, course, about, shared, group_requests, updated_at) VALUES (?, 1, 0, 2, 0, 3, 2, 0, 't')`, src.AliceUID)
	exec(t, src.DB, `INSERT INTO notifications (user_id, kind, actor_id, ref, subject, detail, phase, count, dedupe, created_at, read_at)
		VALUES (?1, 'cheer', ?2, 0, '', '', 'keepGoing', 1, 'cheer:b', '2026-12-05T09:00:00Z', NULL),
		       (?1, 'challenge', NULL, 6, 'Reach your unit', 'Book club', 'halfway', 1, 'challenge:6:halfway', '2026-12-04T00:00:00Z', '2026-12-04T08:00:00Z')`, src.AliceUID, src.BobID)
	data, _ := exportBytes(t, src, src.AliceUID)
	files, _ := unzipAll(t, data)
	var acc struct {
		Profile       json.RawMessage `json:"profile"`
		Notifications json.RawMessage `json:"notifications"`
	}
	if err := json.Unmarshal(files[NameAccount], &acc); err != nil {
		t.Fatal(err)
	}
	var bob string
	src.DB.QueryRow(`SELECT username FROM users WHERE id = ?`, src.BobID).Scan(&bob)
	wantProfile := `{"name":"Alice","about":"Reading slowly.","tint":2,"languages":["zh"],"privacy":{"about":"everyone","streak":"friends","goal":"me","week":"groups","course":"me","shared":"groups","groupRequests":false}}`
	if string(acc.Profile) != wantProfile {
		t.Errorf("profile %s\nwant %s", acc.Profile, wantProfile)
	}
	wantInbox := `[{"kind":"cheer","at":"2026-12-05T09:00:00Z","read":false,"actor":"` + bob + `","subject":"","detail":"","phase":"keepGoing","count":1},` +
		`{"kind":"challenge","at":"2026-12-04T00:00:00Z","read":true,"actor":null,"subject":"Reach your unit","detail":"Book club","phase":"halfway","count":1}]`
	if string(acc.Notifications) != wantInbox {
		t.Errorf("notifications %s\nwant %s", acc.Notifications, wantInbox)
	}

	tg := newTarget(t, nil)
	exec(t, tg.DB, `INSERT INTO friend_sharing (user_id, streak, goal, week, course, about, group_requests, updated_at) VALUES (?, 0, 0, 0, 0, 0, 1, 't')`, tg.UID)
	if _, _, err := Restore(context.Background(), deps(tg.baseWorld), tg.UID, 0, openExport(t, src, src.AliceUID), Options{DropUnresolved: true}); err != nil {
		t.Fatal(err)
	}
	var profiles, items, about, shared, requests int
	tg.DB.QueryRow(`SELECT COUNT(*) FROM profiles`).Scan(&profiles)
	tg.DB.QueryRow(`SELECT COUNT(*) FROM notifications`).Scan(&items)
	tg.DB.QueryRow(`SELECT about, shared, group_requests FROM friend_sharing WHERE user_id = ?`, tg.UID).Scan(&about, &shared, &requests)
	if profiles != 0 || items != 0 || about != 0 || shared != 0 || requests != 1 {
		t.Errorf("the restore wrote profiles %d, items %d, audience about %d, shared %d, group requests %d (want 0, 0, 0, 0, 1)", profiles, items, about, shared, requests)
	}
}

// An account without a profile or an inbox exports neither member (older
// archives have none either).
func TestNoProfileNoInboxLeavesTheMembersOut(t *testing.T) {
	src := newWorld(t)
	data, _ := exportBytes(t, src, src.AliceUID)
	files, _ := unzipAll(t, data)
	var acc map[string]json.RawMessage
	if err := json.Unmarshal(files[NameAccount], &acc); err != nil {
		t.Fatal(err)
	}
	if _, ok := acc["profile"]; ok {
		t.Errorf("profile present: %s", acc["profile"])
	}
	if _, ok := acc["notifications"]; ok {
		t.Errorf("notifications present: %s", acc["notifications"])
	}
}
