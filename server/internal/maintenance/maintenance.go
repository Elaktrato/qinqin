// Package maintenance is the server's maintenance mode (#340,
// docs/contracts/maintenance/): one row (maintenance_state) that says whether
// the server refuses writes, the administrator's message and the expected
// end, overlaid by the environment switch QINQIN_MAINTENANCE=on. The API's
// gate (internal/api/maintenance.go) and the background jobs read it; the
// admin route and `qinqin maintenance` change it, audited in one transaction.
package maintenance

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/auth"
	"qinqin/internal/dbx"
)

// MaxMessage is the longest message, in characters.
const MaxMessage = 500

// MaxAhead is how far ahead the expected end may be.
const MaxAhead = 30 * 24 * time.Hour

var (
	// ErrInvalid: the message or the expected end is not acceptable (the
	// error names the field).
	ErrInvalid = errors.New("invalid maintenance setting")
	// ErrForced: the environment forces maintenance on; it cannot be ended
	// here.
	ErrForced = errors.New("maintenance is forced on by QINQIN_MAINTENANCE")
	// ErrAlreadyOn: a Change with OnlyIfOff found maintenance on (set or
	// forced) and changed nothing.
	ErrAlreadyOn = errors.New("maintenance is already on")
	// ErrChanged: a Change with OnlyIf found the stored maintenance no
	// longer as the caller expected and changed nothing.
	ErrChanged = errors.New("maintenance changed meanwhile")
)

// State is the maintenance mode as the server applies it.
type State struct {
	Active  bool
	Message string
	Until   time.Time // the expected end; zero: none given
	Since   time.Time // when it began; zero while off or when only forced
	Forced  bool      // QINQIN_MAINTENANCE=on: on whatever the row says
}

// RetryAfter is the whole seconds (rounded up) until the expected end, and
// false when there is none or it has passed.
func (s State) RetryAfter(now time.Time) (int, bool) {
	if s.Until.IsZero() || !s.Until.After(now) {
		return 0, false
	}
	return int(math.Ceil(s.Until.Sub(now).Seconds())), true
}

// Forced is the environment switch: maintenance on from the start, with an
// optional message.
type Forced struct {
	Message string
}

// ParseForced reads the environment switch from its two values (config.Load
// hands them over): mode is QINQIN_MAINTENANCE (on, 1 or true force it on;
// off, 0, false or empty do not), message is QINQIN_MAINTENANCE_MESSAGE. Any
// other mode is an error: a typo must not silently leave the server writable.
func ParseForced(mode, message string) (*Forced, error) {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "", "off", "0", "false":
		return nil, nil
	case "on", "1", "true":
	default:
		return nil, errors.New("QINQIN_MAINTENANCE: want on or off")
	}
	msg, err := cleanMessage(message)
	if err != nil {
		return nil, fmt.Errorf("QINQIN_MAINTENANCE_MESSAGE: %w", err)
	}
	return &Forced{Message: msg}, nil
}

// Change is what an administrator sets. Turning it off clears the message
// and the end.
type Change struct {
	Active  bool
	Message string
	Until   time.Time // zero: none
	// OnlyIfOff switches maintenance on only when it is off, in the same
	// transaction as the check (an update's own maintenance, #380): when it
	// is on already, nothing changes and Set answers ErrAlreadyOn.
	OnlyIfOff bool
	// OnlyIf, when set, is asked about the stored state in the same
	// transaction as the write: false changes nothing and Set answers
	// ErrChanged (an update settles only the maintenance that is still its
	// own, #380).
	OnlyIf func(State) bool
}

// Actor is who changes it: an administrator's id, or a name for the command
// line ("cli").
type Actor struct {
	ID   int64
	Name string
}

// Switch reads and changes the maintenance mode of one database.
type Switch struct {
	DB     *sql.DB
	Forced *Forced          // nil: the environment does not force it
	Now    func() time.Time // nil: time.Now
}

func (s *Switch) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// load reads the row.
func load(ctx context.Context, q dbx.Querier) (State, error) {
	var active int
	var msg string
	var until, since sql.NullString
	err := q.QueryRowContext(ctx, `SELECT active, message, until_at, since_at FROM maintenance_state WHERE id = 1`).
		Scan(&active, &msg, &until, &since)
	if err != nil {
		return State{}, fmt.Errorf("read maintenance state: %w", err)
	}
	st := State{Active: active != 0, Message: msg}
	if until.Valid {
		st.Until, _ = time.Parse(time.RFC3339, until.String)
	}
	if since.Valid {
		st.Since, _ = time.Parse(time.RFC3339, since.String)
	}
	return st, nil
}

// State is the row with the environment's switch laid over it.
func (s *Switch) State(ctx context.Context) (State, error) {
	st, err := load(ctx, s.DB)
	if err != nil {
		return State{}, err
	}
	return s.overlay(st), nil
}

func (s *Switch) overlay(st State) State {
	if s.Forced == nil {
		return st
	}
	if !st.Active {
		st = State{Active: true, Message: s.Forced.Message}
	} else if st.Message == "" {
		st.Message = s.Forced.Message
	}
	st.Forced = true
	return st
}

// Active reports whether maintenance is on; a state that cannot be read
// counts as on (the background jobs pause rather than write blind).
func (s *Switch) Active(ctx context.Context) bool {
	st, err := s.State(ctx)
	return err != nil || st.Active
}

// cleanMessage trims the message, folds CRLF to LF and refuses other
// control characters and anything longer than MaxMessage characters.
func cleanMessage(m string) (string, error) {
	m = strings.TrimSpace(strings.ReplaceAll(m, "\r\n", "\n"))
	if !utf8.ValidString(m) {
		return "", fmt.Errorf("%w: message is not UTF-8", ErrInvalid)
	}
	for _, r := range m {
		if r != '\n' && unicode.IsControl(r) {
			return "", fmt.Errorf("%w: message holds a control character", ErrInvalid)
		}
	}
	if utf8.RuneCountInString(m) > MaxMessage {
		return "", fmt.Errorf("%w: message is longer than %d characters", ErrInvalid, MaxMessage)
	}
	return m, nil
}

// Set applies c and writes its audit row in the same transaction:
// maintenance_started, maintenance_updated (message or end changed while
// on) or maintenance_ended. A change to what is already set writes nothing.
// Ending it while the environment forces it is ErrForced.
func (s *Switch) Set(ctx context.Context, actor Actor, c Change) (State, error) {
	now := s.now().UTC()
	onlyIf := c.OnlyIf
	if !c.Active {
		if s.Forced != nil {
			return State{}, ErrForced
		}
		c = Change{}
	} else {
		msg, err := cleanMessage(c.Message)
		if err != nil {
			return State{}, err
		}
		c.Message = msg
		if !c.Until.IsZero() {
			c.Until = c.Until.UTC().Truncate(time.Second)
			if !c.Until.After(now) {
				return State{}, fmt.Errorf("%w: the expected end is not in the future", ErrInvalid)
			}
			if c.Until.After(now.Add(MaxAhead)) {
				return State{}, fmt.Errorf("%w: the expected end is more than 30 days ahead", ErrInvalid)
			}
		}
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return State{}, err
	}
	defer tx.Rollback()
	cur, err := load(ctx, tx)
	if err != nil {
		return State{}, err
	}
	if c.OnlyIfOff && (cur.Active || s.Forced != nil) {
		return s.overlay(cur), ErrAlreadyOn
	}
	if onlyIf != nil && !onlyIf(cur) {
		return s.overlay(cur), ErrChanged
	}
	var action string
	switch {
	case c.Active && !cur.Active:
		action = "maintenance_started"
	case !c.Active && cur.Active:
		action = "maintenance_ended"
	case c.Active && (c.Message != cur.Message || !c.Until.Equal(cur.Until)):
		action = "maintenance_updated"
	default:
		return s.overlay(cur), nil
	}
	next := State{Active: c.Active, Message: c.Message, Until: c.Until}
	if c.Active {
		next.Since = cur.Since
		if !cur.Active || next.Since.IsZero() {
			next.Since = now.Truncate(time.Second)
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE maintenance_state SET active = ?, message = ?, until_at = ?, since_at = ?, updated_at = ? WHERE id = 1`,
		boolInt(next.Active), next.Message, timeOrNull(next.Until), timeOrNull(next.Since), now.Format(time.RFC3339)); err != nil {
		return State{}, fmt.Errorf("write maintenance state: %w", err)
	}
	if err := auth.Audit(ctx, tx, auth.AuditEvent{Action: action, ActorID: actor.ID, ActorName: actor.Name}); err != nil {
		return State{}, err
	}
	if err := tx.Commit(); err != nil {
		return State{}, err
	}
	return s.overlay(next), nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func timeOrNull(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t.UTC().Format(time.RFC3339)
}
