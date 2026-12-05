package notify_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"qinqin/internal/dbtest"
	"qinqin/internal/groups"
	"qinqin/internal/keyed"
	"qinqin/internal/notify"
	"qinqin/internal/reminders"
	"qinqin/internal/studyday"
	"qinqin/internal/webpush"
)

var ctx = context.Background()

type world struct {
	db             *sql.DB
	s              *notify.Store
	now            time.Time
	root, ann, ben int64
}

// 2026-12-05 21:30Z is 22:30 in Berlin (inside the default quiet hours).
func newWorld(t *testing.T) *world {
	t.Helper()
	db := dbtest.Open(t)
	w := &world{db: db, now: time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)}
	w.s = &notify.Store{DB: db, Now: func() time.Time { return w.now }}
	w.root = dbtest.User(t, db, "root")
	w.ann, w.ben = dbtest.User(t, db, "ann"), dbtest.User(t, db, "ben")
	for _, u := range []int64{w.ann, w.ben} {
		if _, err := studyday.Set(ctx, db, u, "Europe/Berlin", false, w.now.Add(-100*24*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	return w
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func (w *world) list(t *testing.T, user int64) []notify.Item {
	t.Helper()
	items, err := w.s.List(ctx, user, nil)
	must(t, err)
	return items
}

func TestAddAggregatesAndReadState(t *testing.T) {
	w := newWorld(t)
	first, err := w.s.Add(ctx, w.ann, notify.Event{Kind: notify.FriendRequest, Actor: w.ben, Key: "friendRequest:2"})
	must(t, err)
	if !first {
		t.Error("the first unread item is not first")
	}
	w.now = w.now.Add(time.Minute)
	first, err = w.s.Add(ctx, w.ann, notify.Event{Kind: notify.DeckComment, Actor: w.ben, Ref: 17, Subject: "Market words"})
	must(t, err)
	if first {
		t.Error("a second unread item is first")
	}
	w.now = w.now.Add(time.Minute)
	_, err = w.s.Add(ctx, w.ann, notify.Event{Kind: notify.DeckComment, Actor: w.root, Ref: 17, Subject: "Market words"})
	must(t, err)
	items := w.list(t, w.ann)
	if len(items) != 2 || items[0].Kind != notify.DeckComment || items[0].Count != 2 || items[0].Actor.Username != "root" {
		t.Fatalf("items %+v", items)
	}
	if n, _ := w.s.Unread(ctx, w.ann); n != 2 {
		t.Errorf("unread %d", n)
	}
	// Another person's id changes nothing; one's own is read.
	must(t, w.s.MarkRead(ctx, w.ben, []int64{items[0].ID}))
	must(t, w.s.MarkRead(ctx, w.ann, []int64{items[0].ID}))
	if n, _ := w.s.Unread(ctx, w.ann); n != 1 {
		t.Errorf("unread after one read %d", n)
	}
	// A new comment after reading starts the count again and is unread.
	_, err = w.s.Add(ctx, w.ann, notify.Event{Kind: notify.DeckComment, Actor: w.ben, Ref: 17, Subject: "Market words"})
	must(t, err)
	items = w.list(t, w.ann)
	if items[0].Read || items[0].Count != 1 {
		t.Errorf("revived %+v", items[0])
	}
	// A count given sets it (upvotes: the note's votes).
	_, err = w.s.Add(ctx, w.ann, notify.Event{Kind: notify.Upvote, Ref: 5, Subject: "故乡", Count: 4})
	must(t, err)
	if items = w.list(t, w.ann); items[0].Count != 4 || items[0].Actor != nil {
		t.Errorf("upvote %+v", items[0])
	}
	must(t, w.s.MarkRead(ctx, w.ann, nil))
	if n, _ := w.s.Unread(ctx, w.ann); n != 0 {
		t.Errorf("unread after all %d", n)
	}
	if _, err := w.s.Add(ctx, w.ann, notify.Event{Kind: "bogus"}); err == nil {
		t.Error("an unknown kind was stored")
	}
}

func TestListLeavesOutPeopleOutOfReachAndPrunes(t *testing.T) {
	w := newWorld(t)
	_, err := w.s.Add(ctx, w.ann, notify.Event{Kind: notify.Cheer, Actor: w.ben, Phase: "keepGoing", Key: "cheer:ben"})
	must(t, err)
	items, err := w.s.List(ctx, w.ann, func(actor int64) bool { return actor == w.ben })
	must(t, err)
	if len(items) != 0 {
		t.Errorf("a blocked person's cheer listed: %+v", items)
	}
	w.now = w.now.AddDate(0, 0, notify.KeepDays+1)
	if items := w.list(t, w.ann); len(items) != 0 {
		t.Errorf("an old item kept: %+v", items)
	}
	for i := range notify.KeepItems + 5 {
		w.now = w.now.Add(time.Second)
		_, err := w.s.Add(ctx, w.ann, notify.Event{Kind: notify.Upvote, Ref: int64(i + 1), Count: 1})
		must(t, err)
	}
	var n int
	must(t, w.db.QueryRow(`SELECT COUNT(*) FROM notifications WHERE user_id = ?`, w.ann).Scan(&n))
	if n != notify.KeepItems {
		t.Errorf("kept %d items, want %d", n, notify.KeepItems)
	}
	if items := w.list(t, w.ann); len(items) != notify.PageSize || items[0].Ref != int64(notify.KeepItems+5) {
		t.Errorf("page %d, first ref %d", len(items), items[0].Ref)
	}
}

func TestSweepBringsInAnnouncementsAndChallengePhases(t *testing.T) {
	w := newWorld(t)
	_, err := w.db.Exec(`INSERT INTO announcements (audience, severity, lang, title, body, starts_at, created_by, created_at, updated_at)
		VALUES ('all', 'info', 'en', 'Sunday update', 'b', '2026-12-04T08:00:00Z', ?, 't', 't')`, w.root)
	must(t, err)
	g := &groups.Store{DB: w.db, Now: func() time.Time { return w.now }}
	club, err := g.Create(ctx, w.root, "Book club", "")
	must(t, err)
	_, _, err = g.SetMember(ctx, w.root, club.ID, w.ann, groups.RoleMember)
	must(t, err)
	_, err = w.db.Exec(`INSERT INTO challenges (group_id, user_id, name, start_date, end_date, ranking, created_at)
		VALUES (?, ?, 'Reach your unit', '2026-12-01', '2026-12-10', 0, 't')`, club.ID, w.root)
	must(t, err)
	must(t, w.s.Sweep(ctx, w.ann, w.now, true))
	must(t, w.s.Sweep(ctx, w.ann, w.now, true)) // twice: no doubles
	items := w.list(t, w.ann)
	if len(items) != 2 {
		t.Fatalf("items %+v", items)
	}
	var ch, an *notify.Item
	for i := range items {
		switch items[i].Kind {
		case notify.Challenge:
			ch = &items[i]
		case notify.Announcement:
			an = &items[i]
		}
	}
	if an == nil || an.Subject != "Sunday update" || an.At != "2026-12-04T08:00:00Z" {
		t.Errorf("announcement %+v", an)
	}
	if ch == nil || ch.Phase != "start" || ch.Detail != "Book club" || ch.Subject != "Reach your unit" {
		t.Errorf("challenge %+v", ch)
	}
	// A read item stays read when the sweep sees it again; the next phase is new.
	must(t, w.s.MarkRead(ctx, w.ann, nil))
	w.now = time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	must(t, w.s.Sweep(ctx, w.ann, w.now, true))
	if n, _ := w.s.Unread(ctx, w.ann); n != 1 {
		t.Errorf("unread after halfway %d", n)
	}
	// Without social, no challenges.
	must(t, w.s.Sweep(ctx, w.ben, w.now, false))
	for _, it := range w.list(t, w.ben) {
		if it.Kind == notify.Challenge {
			t.Errorf("ben got a challenge %+v", it)
		}
	}
}

func TestDecide(t *testing.T) {
	on := reminders.DefaultSettings()
	on.Enabled, on.Channels.Push = true, true
	if got := notify.Decide(on, notify.FriendRequest, true, "19:00"); got != notify.Send {
		t.Errorf("friend request at 19:00: %v", got)
	}
	if got := notify.Decide(on, notify.FriendRequest, true, "23:00"); got != notify.Hold {
		t.Errorf("inside quiet hours: %v", got)
	}
	if got := notify.Decide(on, notify.FriendRequest, false, "19:00"); got != notify.Skip {
		t.Errorf("not the first unread: %v", got)
	}
	if got := notify.Decide(on, notify.Announcement, true, "19:00"); got != notify.Skip {
		t.Errorf("announcements are never pushed: %v", got)
	}
	off := on
	off.People.Cheers = false
	if got := notify.Decide(off, notify.Cheer, true, "19:00"); got != notify.Skip {
		t.Errorf("cheers switched off: %v", got)
	}
	noPush := on
	noPush.Channels.Push = false
	if got := notify.Decide(noPush, notify.Cheer, true, "19:00"); got != notify.Skip {
		t.Errorf("no push channel: %v", got)
	}
}

type fakePush struct {
	mu   sync.Mutex
	sent []string
}

func (f *fakePush) Send(_ context.Context, _ webpush.Subscription, payload []byte, _ webpush.Options) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, string(payload))
	return nil
}

func TestPusherSendsHeldPushesAfterTheQuietHours(t *testing.T) {
	w := newWorld(t)
	_, err := keyed.Put(ctx, w.db, w.ann, nil, reminders.Key, json.RawMessage(`{"version":1,"enabled":true,"channels":{"push":true}}`), nil)
	must(t, err)
	_, err = w.db.Exec(`INSERT INTO push_subscriptions (user_id, endpoint, p256dh, auth, created_at) VALUES (?, 'https://push.example/1', 'BAAA', 'AAAA', 't')`, w.ann)
	must(t, err)
	_, err = w.s.Add(ctx, w.ann, notify.Event{Kind: notify.Cheer, Actor: w.ben, Key: "cheer:ben"})
	must(t, err)
	must(t, w.s.SetHeld(ctx, w.ann))
	push := &fakePush{}
	p := &notify.Pusher{DB: w.db, Push: func(context.Context) (reminders.PushSender, error) { return push, nil }}
	// 23:30 in Berlin: still quiet.
	p.Now = func() time.Time { return time.Date(2026, 12, 5, 22, 30, 0, 0, time.UTC) }
	p.Tick(ctx)
	if len(push.sent) != 0 {
		t.Fatalf("sent inside the quiet hours: %v", push.sent)
	}
	// 08:30 in Berlin: sent once, with the unread count.
	p.Now = func() time.Time { return time.Date(2026, 12, 6, 7, 30, 0, 0, time.UTC) }
	p.Tick(ctx)
	p.Tick(ctx)
	if len(push.sent) != 1 || push.sent[0] != `{"v":1,"kind":"inbox","count":1,"route":"/notifications"}` {
		t.Errorf("sent %v", push.sent)
	}
}
