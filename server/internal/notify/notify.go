// Package notify is the notification inbox (#365, docs/contracts/notifications/):
// one stored item per thing that happened to a person — a friend request, a
// cheer, upvotes on a shared mnemonic, a comment or a reply on a shared deck,
// a comment or a correction on a shared journal entry, a group challenge's
// start, halfway and last day, an announcement, an accepted dictionary
// correction — read and marked read in the app behind the bell.
//
// The producers (the API handlers where each event happens) add items; the
// sweep brings in what has no event of its own (a challenge reaching a
// phase, an announcement starting) when the inbox is read. Who may reach
// whom is the API's decision, before an item is added and when it is listed.
// Items carry ids and short names (a deck's title, a headword), never a
// message's text.
package notify

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"qinqin/internal/dbx"
	"qinqin/internal/reminders"
	"qinqin/internal/studyday"
)

// Kinds, in the contract's order.
const (
	FriendRequest      = "friendRequest"
	Cheer              = "cheer"
	Upvote             = "upvote"
	DeckComment        = "deckComment"
	DeckReply          = "deckReply"
	JournalComment     = "journalComment"
	JournalCorrection  = "journalCorrection"
	Challenge          = "challenge"
	Announcement       = "announcement"
	CorrectionAccepted = "correctionAccepted"
)

// Kinds lists every kind.
var Kinds = []string{FriendRequest, Cheer, Upvote, DeckComment, DeckReply, JournalComment, JournalCorrection, Challenge, Announcement, CorrectionAccepted}

// ValidKind reports a kind of the contract.
func ValidKind(k string) bool { return slices.Contains(Kinds, k) }

// PushSwitch is the reminders row's people switch that lets a kind be told
// by push; "" for a kind that is never pushed (the journal's own notices
// push already, #59; announcements reach the inbox by the sweep; an accepted
// correction waits for the app). A challenge phase is pushed by the Pusher's
// pass (#364 part 2).
func PushSwitch(kind string) string {
	switch kind {
	case FriendRequest:
		return "friendRequests"
	case Cheer:
		return "cheers"
	case Upvote, DeckComment, DeckReply:
		return "social"
	case Challenge:
		return "challenges"
	}
	return ""
}

// Limits.
const (
	KeepDays  = 90  // older items are pruned
	KeepItems = 200 // and those past the newest 200
	PageSize  = 50  // the list answers at most this many
)

// Person is an item's other person.
type Person struct {
	UserID   int64  `json:"userId"`
	Username string `json:"username"`
}

// RequestRef is the open friend request of a friendRequest item.
type RequestRef struct {
	ID int64 `json:"id"`
}

// Item is one notification as its person reads it.
type Item struct {
	ID      int64       `json:"id"`
	Kind    string      `json:"kind"`
	At      string      `json:"at"`
	Read    bool        `json:"read"`
	Actor   *Person     `json:"actor"`
	Subject string      `json:"subject"`
	Detail  string      `json:"detail"`
	Ref     int64       `json:"ref"`
	Count   int         `json:"count"`
	Phase   string      `json:"phase"`
	Request *RequestRef `json:"request"`

	actorID int64
}

// ActorID is the item's other person (0: none); the API's reach check.
func (it Item) ActorID() int64 { return it.actorID }

// Event is one thing that happened, for Add.
type Event struct {
	Kind    string
	Actor   int64 // 0: none (or several, or anonymous)
	Ref     int64
	Subject string
	Detail  string
	Phase   string
	// Key de-duplicates: a new event with the same key updates the item
	// instead of adding one ("" : the kind and the ref).
	Key string
	// Count sets the item's count; 0 adds one to it (starting at 1).
	Count int
}

func (e Event) key() string {
	if e.Key != "" {
		return e.Key
	}
	return e.Kind + ":" + strconv.FormatInt(e.Ref, 10)
}

// Store reads and changes the inboxes of one database.
type Store struct {
	DB *sql.DB
	// Now is the clock (tests set it); nil: time.Now.
	Now func() time.Time
}

func (s *Store) clock() time.Time {
	if s.Now == nil {
		return time.Now().UTC()
	}
	return s.Now().UTC()
}

func (s *Store) stamp() string { return s.clock().Format(time.RFC3339) }

// ErrKind is an unknown kind.
var ErrKind = errors.New("notify: unknown kind")

// Add stores an event for userID: a new item, or the item of the same key
// moved to the top and unread again. first reports that the person had no
// unread item before (the push rule tells once per batch of news).
func (s *Store) Add(ctx context.Context, userID int64, e Event) (first bool, err error) {
	if !ValidKind(e.Kind) {
		return false, ErrKind
	}
	unread, err := s.Unread(ctx, userID)
	if err != nil {
		return false, err
	}
	var actor any
	if e.Actor != 0 {
		actor = e.Actor
	}
	count := e.Count
	_, err = s.DB.ExecContext(ctx, `INSERT INTO notifications (user_id, kind, actor_id, ref, subject, detail, phase, count, dedupe, created_at)
		VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, CASE WHEN ?8 > 0 THEN ?8 ELSE 1 END, ?9, ?10)
		ON CONFLICT (user_id, dedupe) DO UPDATE SET actor_id = excluded.actor_id, ref = excluded.ref, subject = excluded.subject,
		detail = excluded.detail, phase = excluded.phase,
		count = CASE WHEN ?8 > 0 THEN ?8 WHEN notifications.read_at IS NULL THEN notifications.count + 1 ELSE 1 END,
		created_at = excluded.created_at, read_at = NULL`,
		userID, e.Kind, actor, e.Ref, e.Subject, e.Detail, e.Phase, count, e.key(), s.stamp())
	if err != nil {
		return false, fmt.Errorf("notify: add: %w", err)
	}
	if err := s.prune(ctx, userID); err != nil {
		return false, err
	}
	return unread == 0, nil
}

// Ensure stores an item for an event that has no moment of its own (a sweep):
// added once, never made unread again.
func (s *Store) Ensure(ctx context.Context, userID int64, e Event, at time.Time) error {
	_, err := s.ensure(ctx, userID, e, at)
	return err
}

// ensure is Ensure, reporting whether the item is new.
func (s *Store) ensure(ctx context.Context, userID int64, e Event, at time.Time) (bool, error) {
	if !ValidKind(e.Kind) {
		return false, ErrKind
	}
	res, err := s.DB.ExecContext(ctx, `INSERT INTO notifications (user_id, kind, ref, subject, detail, phase, count, dedupe, created_at)
		VALUES (?, ?, ?, ?, ?, ?, 1, ?, ?) ON CONFLICT (user_id, dedupe) DO NOTHING`,
		userID, e.Kind, e.Ref, e.Subject, e.Detail, e.Phase, e.key(), at.UTC().Format(time.RFC3339))
	if err != nil {
		return false, fmt.Errorf("notify: ensure: %w", err)
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// prune drops a person's items older than KeepDays and past the newest
// KeepItems.
func (s *Store) prune(ctx context.Context, userID int64) error {
	cutoff := s.clock().AddDate(0, 0, -KeepDays).Format(time.RFC3339)
	if _, err := s.DB.ExecContext(ctx, `DELETE FROM notifications WHERE user_id = ? AND created_at < ?`, userID, cutoff); err != nil {
		return fmt.Errorf("notify: prune: %w", err)
	}
	_, err := s.DB.ExecContext(ctx, `DELETE FROM notifications WHERE user_id = ?1 AND id NOT IN
		(SELECT id FROM notifications WHERE user_id = ?1 ORDER BY created_at DESC, id DESC LIMIT ?2)`, userID, KeepItems)
	if err != nil {
		return fmt.Errorf("notify: prune: %w", err)
	}
	return nil
}

// List is a person's newest items (at most PageSize), newest first, with
// the actor's user name; leave reports an actor to leave out (out of reach).
func (s *Store) List(ctx context.Context, userID int64, leave func(actor int64) bool) ([]Item, error) {
	if err := s.prune(ctx, userID); err != nil {
		return nil, err
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT n.id, n.kind, n.created_at, n.read_at IS NOT NULL, n.actor_id, COALESCE(u.username, ''),
		n.subject, n.detail, n.ref, n.count, n.phase
		FROM notifications n LEFT JOIN users u ON u.id = n.actor_id
		WHERE n.user_id = ? ORDER BY n.created_at DESC, n.id DESC LIMIT ?`, userID, PageSize)
	if err != nil {
		return nil, fmt.Errorf("notify: list: %w", err)
	}
	defer rows.Close()
	out := []Item{}
	for rows.Next() {
		var it Item
		var actor sql.NullInt64
		var name string
		if err := rows.Scan(&it.ID, &it.Kind, &it.At, &it.Read, &actor, &name, &it.Subject, &it.Detail, &it.Ref, &it.Count, &it.Phase); err != nil {
			return nil, err
		}
		if actor.Valid {
			if leave != nil && leave(actor.Int64) {
				continue
			}
			it.actorID = actor.Int64
			it.Actor = &Person{UserID: actor.Int64, Username: name}
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// Unread counts a person's unread items.
func (s *Store) Unread(ctx context.Context, userID int64) (int, error) {
	var n int
	err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM notifications WHERE user_id = ? AND read_at IS NULL`, userID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("notify: unread: %w", err)
	}
	return n, nil
}

// MarkRead marks the person's items read: ids, or every one when ids is nil.
// Another person's id changes nothing.
func (s *Store) MarkRead(ctx context.Context, userID int64, ids []int64) error {
	now := s.stamp()
	if ids == nil {
		_, err := s.DB.ExecContext(ctx, `UPDATE notifications SET read_at = ? WHERE user_id = ? AND read_at IS NULL`, now, userID)
		return err
	}
	for _, id := range ids {
		if _, err := s.DB.ExecContext(ctx, `UPDATE notifications SET read_at = ? WHERE id = ? AND user_id = ? AND read_at IS NULL`, now, id, userID); err != nil {
			return fmt.Errorf("notify: read: %w", err)
		}
	}
	return nil
}

// ChallengePhase is the phase of a challenge running from start to end
// (learner days, inclusive) on today: start, halfway, lastDay or "".
func ChallengePhase(start, end, today studyday.Date) string {
	if today.Before(start) || end.Before(today) {
		return ""
	}
	if today == end {
		return "lastDay"
	}
	middle := start.AddDays((start.DaysUntil(end) + 1) / 2)
	if !today.Before(middle) {
		return "halfway"
	}
	return "start"
}

// Held reports whether a push at local ("HH:MM") waits for the end of the
// quiet hours q (nil: none).
func Held(q *reminders.Quiet, local string) bool {
	if q == nil || len(local) != 5 {
		return false
	}
	h, err1 := strconv.Atoi(local[:2])
	m, err2 := strconv.Atoi(local[3:])
	if err1 != nil || err2 != nil {
		return false
	}
	return q.Contains(h*60 + m)
}

// ForgetGroup removes the items about a group that is being deleted: its
// challenges, its announcements, its shared decks' comments and replies,
// its shared notes' upvotes and its accepted corrections (they would open
// what is gone and name the group). Call it inside the deletion, before those rows go.
func ForgetGroup(ctx context.Context, ex dbx.Execer, groupID int64) error {
	for _, q := range []string{
		`DELETE FROM notifications WHERE kind = 'challenge' AND ref IN (SELECT id FROM challenges WHERE group_id = ?1)`,
		`DELETE FROM notifications WHERE kind = 'announcement' AND ref IN (SELECT id FROM announcements WHERE group_id = ?1)`,
		`DELETE FROM notifications WHERE kind IN ('deckComment', 'deckReply') AND ref IN (SELECT id FROM shared_decks WHERE group_id = ?1)`,
		`DELETE FROM notifications WHERE kind = 'upvote' AND dedupe IN (SELECT 'upvote:' || id FROM shared_notes WHERE group_id = ?1)`,
		`DELETE FROM notifications WHERE kind = 'correctionAccepted' AND ref IN (SELECT id FROM dictionary_corrections WHERE group_id = ?1)`,
	} {
		if _, err := ex.ExecContext(ctx, q, groupID); err != nil {
			return fmt.Errorf("notify: forget group: %w", err)
		}
	}
	return nil
}
