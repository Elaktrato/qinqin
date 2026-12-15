package api_test

import (
	"encoding/json"
	"strings"
	"testing"

	"qinqin/internal/lang"
)

// The notification inbox (#365, docs/contracts/notifications/). groupEnv:
// ann leads Class 3B, ben is a member, cat is in no group.

type inboxItem struct {
	ID      int64  `json:"id"`
	Kind    string `json:"kind"`
	Read    bool   `json:"read"`
	Subject string `json:"subject"`
	Detail  string `json:"detail"`
	Ref     int64  `json:"ref"`
	Count   int    `json:"count"`
	Phase   string `json:"phase"`
	Actor   *struct {
		Username string `json:"username"`
	} `json:"actor"`
	Request *struct {
		ID int64 `json:"id"`
	} `json:"request"`
}

type inboxAnswer struct {
	Items  []inboxItem `json:"items"`
	Unread int         `json:"unread"`
}

func inboxOf(t *testing.T, url, token string) inboxAnswer {
	t.Helper()
	r := doJSON(t, "GET", url, "/api/notifications", token, nil)
	b := readAll(t, r)
	if r.StatusCode != 200 {
		t.Fatalf("inbox = %d %s", r.StatusCode, b)
	}
	var out inboxAnswer
	if err := json.Unmarshal([]byte(b), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func kindOf(a inboxAnswer, kind string) *inboxItem {
	for i := range a.Items {
		if a.Items[i].Kind == kind {
			return &a.Items[i]
		}
	}
	return nil
}

func TestNotificationRoutesNeedASession(t *testing.T) {
	e := newGroupEnv(t)
	e.want("GET", "/api/notifications", "", nil, 401)
	e.want("GET", "/api/notifications/unread", "", nil, 401)
	e.want("POST", "/api/notifications/read", "", map[string]any{"all": true}, 401)
}

func TestInboxFriendRequestCheerAndRead(t *testing.T) {
	e := newGroupEnv(t)
	e.want("POST", "/api/friend-requests", e.cat, map[string]any{"name": "ben"}, 202)
	in := inboxOf(t, e.url, e.ben)
	fr := kindOf(in, "friendRequest")
	if fr == nil || fr.Actor == nil || fr.Actor.Username != "cat" || fr.Request == nil || fr.Read || in.Unread != 1 {
		t.Fatalf("ben's inbox %+v", in)
	}
	if got := e.want("GET", "/api/notifications/unread", e.ben, nil, 200); !strings.Contains(got, `"unread":1`) {
		t.Errorf("unread %s", got)
	}
	// A request to nobody (an unknown name) tells nobody; cat's own inbox stays empty.
	e.want("POST", "/api/friend-requests", e.cat, map[string]any{"name": "nobody"}, 202)
	if got := inboxOf(t, e.url, e.cat); len(got.Items) != 0 {
		t.Errorf("cat's inbox %+v", got)
	}
	// Accepted in place: the item stays, its request is gone.
	e.want("POST", "/api/friend-requests/"+itoa(fr.Request.ID)+"/accept", e.ben, nil, 204)
	if fr := kindOf(inboxOf(t, e.url, e.ben), "friendRequest"); fr == nil || fr.Request != nil {
		t.Errorf("after accepting %+v", fr)
	}
	// A cheer, and none from a muted friend.
	e.want("POST", "/api/friends/"+itoa(e.benID)+"/nudges", e.cat, map[string]any{"kind": "studyTogether"}, 204)
	if c := kindOf(inboxOf(t, e.url, e.ben), "cheer"); c == nil || c.Phase != "studyTogether" {
		t.Errorf("cheer %+v", c)
	}
	e.want("POST", "/api/notifications/read", e.ben, map[string]any{"all": true}, 204)
	e.want("PUT", "/api/friends/"+itoa(e.catID)+"/mute", e.ben, map[string]any{"muted": true}, 204)
	e.want("POST", "/api/friends/"+itoa(e.benID)+"/nudges", e.cat, map[string]any{"kind": "keepGoing"}, 204)
	if in := inboxOf(t, e.url, e.ben); in.Unread != 0 {
		t.Errorf("a muted friend's cheer arrived %+v", in)
	}
	// Read state: one's own ids; another's change nothing; bodies are checked.
	ids := []int64{}
	for _, it := range inboxOf(t, e.url, e.ben).Items {
		ids = append(ids, it.ID)
	}
	e.want("POST", "/api/notifications/read", e.ben, map[string]any{"ids": []int64{}}, 422)
	e.want("POST", "/api/notifications/read", e.ben, map[string]any{"ids": ids, "all": true}, 422)
	e.want("POST", "/api/notifications/read", e.ben, map[string]any{"bogus": 1}, 400)
	e.want("POST", "/api/notifications/read", e.cat, map[string]any{"ids": ids}, 204)
}

func TestInboxLeavesOutABlockedPerson(t *testing.T) {
	e := newGroupEnv(t)
	e.want("POST", "/api/friend-requests", e.ann, map[string]any{"name": "ben"}, 202)
	if in := inboxOf(t, e.url, e.ben); len(in.Items) != 1 {
		t.Fatalf("ben's inbox %+v", in)
	}
	e.want("POST", "/api/safety/blocks", e.ben, map[string]any{"userId": e.annID}, 204)
	if in := inboxOf(t, e.url, e.ben); len(in.Items) != 0 {
		t.Errorf("a blocked person's item listed %+v", in)
	}
}

func TestInboxUpvotesCorrectionsAndJournal(t *testing.T) {
	e := newGroupEnv(t)
	n := e.publishNote(e.ben, map[string]any{"text": "mine", "language": "en", "anonymous": true}, 201)
	e.want("PUT", "/api/shared-notes/"+itoa(n.ID)+"/vote", e.cat, map[string]any{"voted": true}, 200)
	e.want("PUT", "/api/shared-notes/"+itoa(n.ID)+"/vote", e.ann, map[string]any{"voted": true}, 200)
	up := kindOf(inboxOf(t, e.url, e.ben), "upvote")
	if up == nil || up.Count != 2 || up.Actor != nil || up.Ref != 7001 { // the test entry has no written form: no subject
		t.Errorf("upvote %+v", up)
	}
	// An accepted dictionary correction.
	entry, dict := e.correctionEntry()
	c := e.suggest(e.cat, entry, meaning(dict, 1, "right sense", ""), 201)
	e.want("POST", "/api/admin/corrections/"+itoa(c.ID)+"/decision", e.root, map[string]any{"action": "approve"}, 200)
	if ca := kindOf(inboxOf(t, e.url, e.cat), "correctionAccepted"); ca == nil || ca.Subject != "猫" || ca.Ref != c.ID {
		t.Errorf("correction accepted %+v", ca)
	}
	// A peer correction and a comment on a shared journal entry.
	ws := e.writeEntry(e.ann)
	id := e.shareEntry(e.ann, ws, nil, []string{e.group}, 200).Share.ID
	v := e.sharedEntry(e.ben, id)
	corr := map[string]any{"start": 4, "end": 8, "textHash": v.TextHash, "correction": "bin", "explanation": "", "kind": "mistake"}
	e.want("POST", "/api/journal/shared/"+itoa(id)+"/corrections", e.ben, corr, 201)
	e.want("POST", "/api/journal/shared/"+itoa(id)+"/comments", e.ben, map[string]any{"text": "Schön!"}, 201)
	in := inboxOf(t, e.url, e.ann)
	if jc := kindOf(in, "journalCorrection"); jc == nil || jc.Ref != id || jc.Actor == nil || jc.Actor.Username != "ben" {
		t.Errorf("journal correction %+v", jc)
	}
	if jc := kindOf(in, "journalComment"); jc == nil || jc.Ref != id {
		t.Errorf("journal comment %+v", jc)
	}
}

func TestInboxSweepsAnnouncementsAndChallenges(t *testing.T) {
	e := newGroupEnv(t)
	if _, err := e.db.Exec(`INSERT INTO announcements (audience, severity, lang, title, body, starts_at, created_by, created_at, updated_at)
		VALUES ('all', 'info', 'en', 'Sunday update', 'b', '2020-01-01T00:00:00Z', 1, 't', 't')`); err != nil {
		t.Fatal(err)
	}
	if _, err := e.db.Exec(`INSERT INTO challenges (group_id, user_id, name, start_date, end_date, ranking, created_at)
		VALUES (?, ?, 'Reach your unit', '2020-01-01', '2099-12-31', 0, 't')`, e.group, e.annID); err != nil {
		t.Fatal(err)
	}
	in := inboxOf(t, e.url, e.ben)
	if a := kindOf(in, "announcement"); a == nil || a.Subject != "Sunday update" {
		t.Errorf("announcement %+v", a)
	}
	if c := kindOf(in, "challenge"); c == nil || c.Phase != "start" || c.Detail != "Class 3B" {
		t.Errorf("challenge %+v", c)
	}
	// cat is in no group: the announcement only.
	if in := inboxOf(t, e.url, e.cat); len(in.Items) != 1 {
		t.Errorf("cat's inbox %+v", in)
	}
}

func TestInboxDeckCommentsAndReplies(t *testing.T) {
	e := newDeckEnv(t)
	d := decodeDeck(t, e.call("POST", "/api/shared-decks", e.ann, e.publishBody("d-1"), 201))
	id := itoa(d.Deck.ID)
	e.call("POST", "/api/shared-decks/"+id+"/import", e.ben, nil, 200)
	var c struct {
		Comment deckCommentDTO `json:"comment"`
	}
	json.Unmarshal([]byte(e.call("POST", "/api/shared-decks/"+id+"/comments", e.ben, map[string]any{"text": "Great"}, 201)), &c)
	if dc := kindOf(inboxOf(t, e.url, e.ann), "deckComment"); dc == nil || dc.Ref != d.Deck.ID || dc.Actor == nil || dc.Actor.Username != "ben" {
		t.Errorf("deck comment %+v", dc)
	}
	e.call("POST", "/api/shared-decks/"+id+"/comments", e.ann, map[string]any{"text": "Thanks", "replyTo": c.Comment.ID}, 201)
	if dr := kindOf(inboxOf(t, e.url, e.ben), "deckReply"); dr == nil || dr.Ref != d.Deck.ID || dr.Actor == nil || dr.Actor.Username != "ann" {
		t.Errorf("deck reply %+v", dr)
	}
}

func init() {
	// ann has blocked ben: an item of ann's in ben's inbox is left out.
	blockProbes["GET /api/notifications"] = func(t *testing.T, e *groupEnv) {
		if _, err := e.db.Exec(`INSERT INTO notifications (user_id, kind, actor_id, dedupe, created_at) VALUES (?, 'cheer', ?, 'probe', strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))`,
			e.benID, e.annID); err != nil {
			t.Fatal(err)
		}
		for _, it := range inboxOf(t, e.url, e.ben).Items {
			if it.Actor != nil && it.Actor.Username == "ann" {
				t.Errorf("an item across the block %+v", it)
			}
		}
	}
}

// Deleting a group takes the inbox items about its challenges, announcements,
// shared decks, shared notes and accepted corrections with it (#365): they would open what no longer
// exists and name a group that is gone.
func TestDeletingAGroupForgetsItsInboxItems(t *testing.T) {
	e := newGroupEnv(t)
	if _, err := e.db.Exec(`INSERT INTO challenges (id, group_id, user_id, name, start_date, end_date, ranking, created_at)
		VALUES (41, ?, ?, 'Reach your unit', '2020-01-01', '2099-12-31', 0, 't')`, e.group, e.annID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.db.Exec(`INSERT INTO announcements (id, audience, group_id, severity, lang, title, body, starts_at, created_by, created_at, updated_at)
		VALUES (42, 'groups', ?, 'info', 'en', 'Group news', 'b', '2020-01-01T00:00:00Z', ?, 't', 't')`, e.group, e.annID); err != nil {
		t.Fatal(err)
	}
	e.db.Exec(`INSERT INTO announcement_groups (announcement_id, group_id) VALUES (42, ?)`, e.group)
	// An accepted correction of the group's.
	if _, err := e.db.Exec(`INSERT INTO dictionary_corrections (id, entry_id, group_id, user_id, kind, patch, reason, license, status, created_at)
		VALUES (43, 1, ?, ?, 'meaning', '{}', 'r', 'CC0-1.0', 'approved', 't')`, e.group, e.benID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.db.Exec(`INSERT INTO notifications (user_id, kind, ref, dedupe, created_at) VALUES (?, 'correctionAccepted', 43, 'c43', 't')`, e.benID); err != nil {
		t.Fatal(err)
	}
	in := inboxOf(t, e.url, e.ben)
	if kindOf(in, "challenge") == nil {
		t.Fatalf("no challenge item before %+v", in)
	}
	// A friend request item stays: it is not about the group.
	e.want("POST", "/api/friend-requests", e.cat, map[string]any{"name": "ben"}, 202)
	e.want("DELETE", "/api/admin/groups/"+e.group, e.root, map[string]any{"confirm": "Class 3B", "currentPassword": "Secret-pass-1-root"}, 204)
	var left int
	e.db.QueryRow(`SELECT COUNT(*) FROM notifications WHERE kind IN ('challenge', 'announcement', 'correctionAccepted') AND ref IN (41, 42, 43)`).Scan(&left)
	if left != 0 {
		t.Errorf("%d items about the deleted group are left", left)
	}
	if fr := kindOf(inboxOf(t, e.url, e.ben), "friendRequest"); fr == nil {
		t.Error("the friend request item went with the group")
	}
}

// A deleted workspace's language leaves the profile (#364): a profile never
// shows a language the person no longer studies.
func TestDeletingAWorkspaceTakesItsLanguageOffTheProfile(t *testing.T) {
	e := newGroupEnv(t)
	lang.Register(lang.Zh{})
	lang.Register(lang.Ja{})
	zh := newWorkspace(t, e.url, e.ben, "zh", "Chinesisch")
	newWorkspace(t, e.url, e.ben, "ja", "Japanisch")
	e.want("PUT", "/api/profile", e.ben, map[string]any{"name": "Ben", "about": "", "languages": []string{"zh", "ja"}}, 200)
	e.want("DELETE", "/api/workspaces/"+itoa(zh), e.ben, nil, 204)
	me := e.profile(e.ben, "/api/profile", 200)
	if len(me.Profile.Languages) != 1 || me.Profile.Languages[0] != "ja" {
		t.Errorf("languages after deleting the Chinese workspace: %v", me.Profile.Languages)
	}
	// Another person sees the same (the about part shown to friends and groups; ann leads ben's group).
	e.want("PUT", "/api/profile/privacy", e.ben, privacyBody("groups", "me", "me", "me", "me", true), 200)
	if p := e.profile(e.ann, "/api/people/"+itoa(e.benID), 200); len(p.Profile.Languages) != 1 || p.Profile.Languages[0] != "ja" {
		t.Errorf("ann sees languages %v", p.Profile.Languages)
	}
	// What is left can still be saved as it is.
	e.want("PUT", "/api/profile", e.ben, map[string]any{"name": "Ben", "about": "", "languages": me.Profile.Languages}, 200)
}
