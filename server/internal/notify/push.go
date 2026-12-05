package notify

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"qinqin/internal/reminders"
	"qinqin/internal/studyday"
)

// KindInbox is the web push of the inbox (#365): something new behind the
// bell; it opens /notifications and carries the unread count, no text.
const KindInbox reminders.Kind = "inbox"

// InboxRoute is where the push opens.
const InboxRoute = "/notifications"

// Outcome is what the push rule decided for one new item.
type Outcome int

const (
	Skip Outcome = iota // not told outside the app (switched off, never pushed, or not the first unread)
	Send                // pushed now
	Hold                // pushed when the quiet hours end
)

// Decide is the push rule for a new item of kind: the person's reminders
// on with the push channel, the kind's people switch on, and the item the
// first unread one (calm: one push per batch of news); then sent at once, or
// held while local ("HH:MM") is inside the quiet hours.
func Decide(set reminders.Settings, kind string, first bool, local string) Outcome {
	sw := PushSwitch(kind)
	if sw == "" || !first || !set.Enabled || !set.Channels.Push || !set.People.On(sw) {
		return Skip
	}
	if Held(set.Quiet, local) {
		return Hold
	}
	return Send
}

// LocalClock is "HH:MM" of now in the person's current zone (#99's history).
func LocalClock(ctx context.Context, db *sql.DB, userID int64, now time.Time) (string, error) {
	hist, _, err := studyday.Load(ctx, db, userID)
	if err != nil {
		return "", err
	}
	loc, err := time.LoadLocation(hist.Zone())
	if err != nil {
		loc = time.UTC
	}
	return now.In(loc).Format("15:04"), nil
}

// SetHeld marks a push waiting for the end of a person's quiet hours.
func (s *Store) SetHeld(ctx context.Context, userID int64) error {
	_, err := s.DB.ExecContext(ctx, `INSERT INTO notification_push (user_id, held) VALUES (?, 1)
		ON CONFLICT (user_id) DO UPDATE SET held = 1`, userID)
	if err != nil {
		return fmt.Errorf("notify: hold: %w", err)
	}
	return nil
}

// Sent records a push (and that none waits).
func (s *Store) Sent(ctx context.Context, userID int64) error {
	_, err := s.DB.ExecContext(ctx, `INSERT INTO notification_push (user_id, held, last_sent) VALUES (?, 0, ?)
		ON CONFLICT (user_id) DO UPDATE SET held = 0, last_sent = excluded.last_sent`, userID, s.stamp())
	if err != nil {
		return fmt.Errorf("notify: sent: %w", err)
	}
	return nil
}

// Pusher sends the held pushes once the quiet hours are over (a pass every
// few minutes, stopped with its context; paused with maintenance like the
// reminders).
type Pusher struct {
	DB     *sql.DB
	Push   func(ctx context.Context) (reminders.PushSender, error)
	Now    func() time.Time
	Every  time.Duration
	Logf   func(string, ...any)
	Paused func(ctx context.Context) bool
	// Social reports whether a person's groups allow `social` (#319): only
	// then does the challenge pass reach them. nil: nobody (the private default).
	Social func(ctx context.Context, userID int64) (bool, error)
}

func (p *Pusher) now() time.Time {
	if p.Now != nil {
		return p.Now()
	}
	return time.Now()
}

// Run ticks until ctx ends.
func (p *Pusher) Run(ctx context.Context) {
	every := p.Every
	if every <= 0 {
		every = reminders.DefaultEvery
	}
	for {
		p.Tick(ctx)
		select {
		case <-ctx.Done():
			return
		case <-time.After(every):
		}
	}
}

// Tick tells about new challenge phases (challengePass), then sends each
// held push whose person is out of their quiet hours and still has something
// unread; a person who switched push off in between gets nothing, and the
// hold is dropped.
func (p *Pusher) Tick(ctx context.Context) {
	if p.Push == nil || (p.Paused != nil && p.Paused(ctx)) {
		return
	}
	p.challengePass(ctx)
	rows, err := p.DB.QueryContext(ctx, `SELECT user_id FROM notification_push WHERE held = 1`)
	if err != nil {
		p.logf("notify: held: %v", err)
		return
	}
	var users []int64
	for rows.Next() {
		var id int64
		if rows.Scan(&id) == nil {
			users = append(users, id)
		}
	}
	rows.Close()
	now := p.now()
	st := &Store{DB: p.DB, Now: p.Now}
	for _, u := range users {
		if ctx.Err() != nil {
			return
		}
		set, err := reminders.LoadSettings(ctx, p.DB, u)
		if err != nil {
			continue
		}
		local, err := LocalClock(ctx, p.DB, u, now)
		if err != nil {
			continue
		}
		if set.Enabled && set.Channels.Push && Held(set.Quiet, local) {
			continue // still quiet
		}
		unread, err := st.Unread(ctx, u)
		if err != nil {
			continue
		}
		if set.Enabled && set.Channels.Push && unread > 0 {
			if sender, err := p.Push(ctx); err == nil && sender != nil {
				if _, _, err := reminders.SendCount(ctx, p.DB, sender, u, KindInbox, unread, InboxRoute, now); err != nil {
					p.logf("notify: push: %v", err)
				}
			}
		}
		if err := st.Sent(ctx, u); err != nil {
			p.logf("notify: %v", err)
		}
	}
}

func (p *Pusher) logf(f string, a ...any) {
	if p.Logf != nil {
		p.Logf(f, a...)
	}
}

// challengePass is the push for group challenge phases (#364 part 2): a
// challenge phase has no moment of its own (the inbox sweeps it in when it is
// read), so every tick looks at the people who could be told — an active
// member of a group with a running challenge, a push subscription, reminders
// on with the push channel and the `challenges` people switch, and `social`
// allowed — sweeps their phases in, and tells about a new one by the push
// rule (Decide: the first unread item, held by the quiet hours).
func (p *Pusher) challengePass(ctx context.Context) {
	if p.Social == nil {
		return
	}
	now := p.now()
	// Learner days lie within a day of the server's date.
	lo, hi := now.AddDate(0, 0, -1).Format(time.DateOnly), now.AddDate(0, 0, 1).Format(time.DateOnly)
	rows, err := p.DB.QueryContext(ctx, `SELECT DISTINCT m.user_id FROM group_members m
		JOIN challenges c ON c.group_id = m.group_id
		WHERE m.status = 'active' AND c.start_date <= ? AND c.end_date >= ?
		AND EXISTS (SELECT 1 FROM push_subscriptions s WHERE s.user_id = m.user_id) ORDER BY m.user_id`, hi, lo)
	if err != nil {
		p.logf("notify: challenge pass: %v", err)
		return
	}
	var users []int64
	for rows.Next() {
		var id int64
		if rows.Scan(&id) == nil {
			users = append(users, id)
		}
	}
	rows.Close()
	st := &Store{DB: p.DB, Now: p.Now}
	for _, u := range users {
		if ctx.Err() != nil {
			return
		}
		set, err := reminders.LoadSettings(ctx, p.DB, u)
		if err != nil || !set.Enabled || !set.Channels.Push || !set.People.On(PushSwitch(Challenge)) {
			continue
		}
		if ok, err := p.Social(ctx, u); err != nil || !ok {
			continue
		}
		before, err := st.Unread(ctx, u)
		if err != nil {
			continue
		}
		added, err := st.SweepChallenges(ctx, u, now)
		if err != nil {
			p.logf("notify: challenge pass: %v", err)
			continue
		}
		if added == 0 {
			continue
		}
		local, err := LocalClock(ctx, p.DB, u, now)
		if err != nil {
			continue
		}
		switch Decide(set, Challenge, before == 0, local) {
		case Hold:
			if err := st.SetHeld(ctx, u); err != nil {
				p.logf("notify: %v", err)
			}
		case Send:
			unread, err := st.Unread(ctx, u)
			if err != nil || unread == 0 {
				continue
			}
			if sender, err := p.Push(ctx); err == nil && sender != nil {
				if _, _, err := reminders.SendCount(ctx, p.DB, sender, u, KindInbox, unread, InboxRoute, now); err != nil {
					p.logf("notify: push: %v", err)
				}
			}
			if err := st.Sent(ctx, u); err != nil {
				p.logf("notify: %v", err)
			}
		}
	}
}
