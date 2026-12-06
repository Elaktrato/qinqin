package reminders

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"time"

	"qinqin/internal/netguard"
	"qinqin/internal/secretbox"
	"qinqin/internal/webpush"
)

// DefaultVAPIDSubject is the VAPID `sub` claim when QINQIN_VAPID_SUBJECT is
// not set: a contact URL for the push services (RFC 8292 section 2.1).
const DefaultVAPIDSubject = "https://github.com/Elaktrato/qinqin"

// PushProvider builds the web push sender on demand: the VAPID key pair is
// created on first use (sealed under QINQIN_SECRET) and every request goes
// through the network guard.
type PushProvider struct {
	DB        *sql.DB
	Cur, Prev *secretbox.Sealer
	Subject   string
	Policy    netguard.GuardPolicy
	Now       func() time.Time
	// Sender, when set, replaces the real one (tests).
	Sender PushSender
}

// Available reports whether push can be sent at all (a usable secret).
func (p *PushProvider) Available() bool { return p != nil && p.Cur != nil }

// VAPID returns the key pair (ErrNoSecret without a usable secret).
func (p *PushProvider) VAPID(ctx context.Context) (*webpush.VAPID, error) {
	if !p.Available() {
		return nil, ErrNoSecret
	}
	now := time.Now()
	if p.Now != nil {
		now = p.Now()
	}
	return LoadVAPID(ctx, p.DB, p.Cur, p.Prev, now)
}

// Sender is the push sender for the Scheduler's Push hook and the test route.
func (p *PushProvider) SenderFor(ctx context.Context) (PushSender, error) {
	if p.Sender != nil {
		return p.Sender, nil
	}
	v, err := p.VAPID(ctx)
	if err != nil {
		return nil, err
	}
	subject := p.Subject
	if subject == "" {
		subject = DefaultVAPIDSubject
	}
	return &webpush.Sender{VAPID: v, Subject: subject, Policy: p.Policy}, nil
}

// SendTest posts one "test" notification to each of the user's subscriptions
// and reports how many were delivered; gone subscriptions are deleted.
func SendTest(ctx context.Context, db *sql.DB, sender PushSender, userID int64, now time.Time) (delivered, total int, err error) {
	return SendNotice(ctx, db, sender, userID, Kind("test"), "/study", now)
}

// KindJournal is the push of journal sharing (#59): something new on a
// shared journal entry (no count; it opens /shared-journal).
const KindJournal Kind = "journal"

// KindInbox is the web push of the inbox (#365, package notify): something
// new behind the bell; it opens /notifications and carries the unread count,
// no text. It is declared here, with the other kinds, so the payload test
// sees it.
const KindInbox Kind = "inbox"

// SendNotice posts one notification of kind (no count) that opens route to
// each of the user's subscriptions and reports how many were delivered;
// failures count and prune like the scheduler's (recordDelivery).
func SendNotice(ctx context.Context, db *sql.DB, sender PushSender, userID int64, kind Kind, route string, now time.Time) (delivered, total int, err error) {
	return sendTo(ctx, db, sender, userID, payloadTo(kind, nil, route), now)
}

// SendCount is SendNotice with a count (the inbox's unread items, #365).
func SendCount(ctx context.Context, db *sql.DB, sender PushSender, userID int64, kind Kind, count int, route string, now time.Time) (delivered, total int, err error) {
	return sendTo(ctx, db, sender, userID, payloadTo(kind, &count, route), now)
}

func sendTo(ctx context.Context, db *sql.DB, sender PushSender, userID int64, payload []byte, now time.Time) (delivered, total int, err error) {
	subs, err := subscriptionsOf(ctx, db, userID)
	if err != nil {
		return 0, 0, err
	}
	for _, s := range subs {
		total++
		serr := sender.Send(ctx, s.sub, payload, webpush.Options{TTL: time.Hour, Urgency: "normal"})
		if serr == nil {
			delivered++
		}
		dropped, rerr := recordDelivery(ctx, db, s.id, serr, now)
		if rerr != nil {
			log.Printf("reminders: push: recording the delivery user=%d sub=%d: %v", userID, s.id, rerr)
		} else if dropped && !isGone(serr) {
			log.Printf("reminders: push subscription dropped after repeated failures user=%d sub=%d", userID, s.id)
		}
	}
	return delivered, total, nil
}

// HasSubscriptions reports whether the user has any.
func HasSubscriptions(ctx context.Context, db *sql.DB, userID int64) (bool, error) {
	var n int
	err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM push_subscriptions WHERE user_id = ?`, userID).Scan(&n)
	return n > 0, err
}

func isGone(err error) bool { return errors.Is(err, webpush.ErrGone) }

// recordDelivery stores the outcome of one send to a subscription (#407), the
// same for the scheduler's reminders and the one-off notices: a success sets
// last_success_at and clears the failure count; a gone endpoint is deleted; any
// other failure counts, and MaxPushFailures in a row delete the subscription.
// dropped reports a deletion. The caller decides whether sendErr is the
// endpoint's fault at all (the scheduler's own deadline is not).
func recordDelivery(ctx context.Context, db *sql.DB, subID int64, sendErr error, now time.Time) (dropped bool, err error) {
	switch {
	case sendErr == nil:
		_, err = db.ExecContext(ctx, `UPDATE push_subscriptions SET last_success_at = ?, failures = 0 WHERE id = ?`, now.UTC().Format(time.RFC3339), subID)
		return false, err
	case isGone(sendErr):
		_, err = db.ExecContext(ctx, `DELETE FROM push_subscriptions WHERE id = ?`, subID)
		return err == nil, err
	}
	if _, err = db.ExecContext(ctx, `UPDATE push_subscriptions SET failures = failures + 1 WHERE id = ?`, subID); err != nil {
		return false, err
	}
	res, err := db.ExecContext(ctx, `DELETE FROM push_subscriptions WHERE id = ? AND failures >= ?`, subID, MaxPushFailures)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}
