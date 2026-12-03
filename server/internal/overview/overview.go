// Package overview computes the user overview (#315,
// docs/contracts/user-overview/): per user, numbers only. Activity (days
// since the last study event, reviews in the last 7 and 30 days), the
// account and its security state for the server admin, and a group's
// active members with their activity for its group admins. It reads
// counts, times and flags, never a payload, a title, a name the user typed
// or any study content.
//
// Every read is one aggregate statement over all users (correlated
// subqueries on indexed columns), never one statement per user; the API
// filters, sorts and pages in memory.
package overview

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/stats"
	"qinqin/internal/studyday"
)

// tsLayout is the stored instant format (study_events.ts, sessions,
// tokens); bounds use exactly it so text comparison stays chronological.
const tsLayout = time.RFC3339

// DetailDays is how many learner days the detail lists.
const DetailDays = 30

// Queryer is what the reads need (a *sql.DB or a *sql.Tx).
type Queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// Activity is one user's study activity, numbers only.
type Activity struct {
	// DaysSinceActive is whole days since the newest study event; nil:
	// never active. Never a time of day.
	DaysSinceActive *int  `json:"daysSinceActive"`
	Reviews7        int64 `json:"reviews7"`
	Reviews30       int64 `json:"reviews30"`
}

// notReplacing keeps a review that does not replace an earlier one (a
// changed grade, docs/contracts/events/review-replace.json): the answer is
// counted once, by the review it replaced. The LIKE prefilter skips the
// JSON parse of every ordinary review.
const notReplacing = NotReplacing

// NotReplacing is the same rule for other aggregates over study_events
// aliased e (the dashboard, #338).
const NotReplacing = `NOT (e.payload LIKE '%"replaces"%' AND json_valid(e.payload) AND json_type(e.payload, '$.replaces') = 'text')`

// Activities returns the activity of every user with any study event
// (users without one are missing: never active, no reviews). Events
// stamped after now (a wrong device clock) are ignored. Two statements.
func Activities(ctx context.Context, q Queryer, now time.Time) (map[int64]Activity, error) {
	nowS := now.UTC().Format(tsLayout)
	d7 := now.UTC().Add(-7 * 24 * time.Hour).Format(tsLayout)
	d30 := now.UTC().Add(-30 * 24 * time.Hour).Format(tsLayout)
	out := map[int64]Activity{}
	rows, err := q.QueryContext(ctx, `
		SELECT u.id, (SELECT MAX(e.ts) FROM study_events e INDEXED BY idx_study_events_user_ts WHERE e.user_id = u.id AND e.ts <= ?1)
		FROM users u`, nowS)
	if err != nil {
		return nil, fmt.Errorf("overview: last activity: %w", err)
	}
	for rows.Next() {
		var id int64
		var last sql.NullString
		if err := rows.Scan(&id, &last); err != nil {
			rows.Close()
			return nil, fmt.Errorf("overview: scan last activity: %w", err)
		}
		if !last.Valid {
			continue
		}
		at, err := time.Parse(tsLayout, last.String)
		if err != nil {
			continue // a stamp no client writes: not counted as activity
		}
		days := int(now.Sub(at) / (24 * time.Hour))
		out[id] = Activity{DaysSinceActive: &days}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, fmt.Errorf("overview: last activity: %w", err)
	}
	// CROSS JOIN fixes users as the outer loop: each user is one range of
	// idx_study_events_user_type_ts.
	rows, err = q.QueryContext(ctx, `
		SELECT u.id, COUNT(*), SUM(e.ts >= ?3)
		FROM users u CROSS JOIN study_events e INDEXED BY idx_study_events_user_type_ts
		WHERE e.user_id = u.id AND e.type = 'review' AND e.ts >= ?2 AND e.ts <= ?1 AND `+notReplacing+`
		GROUP BY u.id`, nowS, d30, d7)
	if err != nil {
		return nil, fmt.Errorf("overview: reviews: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id, n30, n7 int64
		if err := rows.Scan(&id, &n30, &n7); err != nil {
			return nil, fmt.Errorf("overview: scan reviews: %w", err)
		}
		a := out[id]
		a.Reviews30, a.Reviews7 = n30, n7
		out[id] = a
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("overview: reviews: %w", err)
	}
	return out, nil
}

// GroupRef is a group a user is an active member of.
type GroupRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// Security is a user's sign-in state as the server admin sees it: flags,
// counts and times, never a secret, a token's name or an address.
type Security struct {
	TwoStep         bool    `json:"twoStep"` // any second factor: an authenticator, emailed codes or a passkey
	TOTP            bool    `json:"totp"`
	EmailCode       bool    `json:"emailCode"`
	Passkeys        int     `json:"passkeys"`
	Sessions        int     `json:"sessions"`     // live sessions (within SessionIdle and SessionMaxAge)
	LastSignInAt    *string `json:"lastSignInAt"` // the newest live session's start
	LastSeenAt      *string `json:"lastSeenAt"`   // the newest use of any session
	Tokens          int     `json:"tokens"`       // unexpired access tokens
	TokenNextExpiry *string `json:"tokenNextExpiry"`
}

// User is one row of the server admin's overview.
type User struct {
	ID                 int64      `json:"id"`
	Username           string     `json:"username"`
	Email              *string    `json:"email"`
	Admin              bool       `json:"admin"`
	Disabled           bool       `json:"disabled"`
	MustChangePassword bool       `json:"mustChangePassword"`
	CreatedAt          string     `json:"createdAt"`
	Groups             []GroupRef `json:"groups"`
	Activity           Activity   `json:"activity"`
	// StorageBytes is the user's total in the last storage report (#310);
	// nil before one, or for a user created since.
	StorageBytes *int64   `json:"storageBytes"`
	Security     Security `json:"security"`
}

// Users returns every user with the account, security and group parts
// (Activity and StorageBytes are left for the caller), ordered by id.
// hideEmail blanks the stored addresses (the email policy is off). Two
// statements.
func Users(ctx context.Context, q Queryer, now time.Time, hideEmail bool) ([]User, error) {
	nowS := now.UTC().Format(tsLayout)
	idle := now.UTC().Add(-auth.SessionIdle).Format(tsLayout)
	oldest := now.UTC().Add(-auth.SessionMaxAge).Format(tsLayout)
	rows, err := q.QueryContext(ctx, `
		SELECT u.id, u.username, u.email, u.admin, u.disabled_at IS NOT NULL, u.must_change_password, u.created_at,
		       EXISTS (SELECT 1 FROM mfa_totp t WHERE t.user_id = u.id AND t.confirmed_at IS NOT NULL), u.mfa_email,
		       (SELECT COUNT(*) FROM passkeys p WHERE p.user_id = u.id),
		       (SELECT COUNT(*) FROM sessions s WHERE s.user_id = u.id AND s.last_used_at > ?2 AND s.created_at > ?3),
		       (SELECT MAX(s.created_at) FROM sessions s WHERE s.user_id = u.id AND s.last_used_at > ?2 AND s.created_at > ?3),
		       (SELECT MAX(s.last_used_at) FROM sessions s WHERE s.user_id = u.id),
		       (SELECT COUNT(*) FROM access_tokens a WHERE a.user_id = u.id AND a.expires_at > ?1),
		       (SELECT MIN(a.expires_at) FROM access_tokens a WHERE a.user_id = u.id AND a.expires_at > ?1)
		FROM users u ORDER BY u.id`, nowS, idle, oldest)
	if err != nil {
		return nil, fmt.Errorf("overview: users: %w", err)
	}
	out := []User{}
	index := map[int64]int{}
	for rows.Next() {
		var u User
		var email, signIn, seen, expiry sql.NullString
		var admin, disabled, must, totp, mfaEmail int
		s := &u.Security
		if err := rows.Scan(&u.ID, &u.Username, &email, &admin, &disabled, &must, &u.CreatedAt, &totp, &mfaEmail,
			&s.Passkeys, &s.Sessions, &signIn, &seen, &s.Tokens, &expiry); err != nil {
			rows.Close()
			return nil, fmt.Errorf("overview: scan user: %w", err)
		}
		u.Admin, u.Disabled, u.MustChangePassword = admin != 0, disabled != 0, must != 0
		s.TOTP, s.EmailCode = totp != 0, mfaEmail != 0
		s.TwoStep = s.TOTP || s.EmailCode || s.Passkeys > 0
		if email.Valid && !hideEmail {
			u.Email = &email.String
		}
		s.LastSignInAt, s.LastSeenAt, s.TokenNextExpiry = str(signIn), str(seen), str(expiry)
		u.Groups = []GroupRef{}
		index[u.ID] = len(out)
		out = append(out, u)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, fmt.Errorf("overview: users: %w", err)
	}
	rows, err = q.QueryContext(ctx, `
		SELECT m.user_id, g.id, g.name FROM group_members m JOIN user_groups g ON g.id = m.group_id
		WHERE m.status = 'active' ORDER BY g.name_norm, g.id`)
	if err != nil {
		return nil, fmt.Errorf("overview: groups: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var uid int64
		var g GroupRef
		if err := rows.Scan(&uid, &g.ID, &g.Name); err != nil {
			return nil, fmt.Errorf("overview: scan group: %w", err)
		}
		if i, ok := index[uid]; ok {
			out[i].Groups = append(out[i].Groups, g)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("overview: groups: %w", err)
	}
	return out, nil
}

func str(s sql.NullString) *string {
	if !s.Valid {
		return nil
	}
	return &s.String
}

// Member is one row of a group admin's overview: who, their place in the
// group, and their activity. Nothing else.
type Member struct {
	ID       int64    `json:"id"`
	Username string   `json:"username"`
	Role     string   `json:"role"` // groups.RoleMember or groups.RoleGroupAdmin
	JoinedAt string   `json:"joinedAt"`
	Activity Activity `json:"activity"`
}

// Members returns the group's active members whose account is not
// disabled (Activity left for the caller). One statement.
func Members(ctx context.Context, q Queryer, groupID int64) ([]Member, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT u.id, u.username, m.role, m.joined_at FROM group_members m JOIN users u ON u.id = m.user_id
		WHERE m.group_id = ? AND m.status = 'active' AND u.disabled_at IS NULL ORDER BY u.id`, groupID)
	if err != nil {
		return nil, fmt.Errorf("overview: members: %w", err)
	}
	defer rows.Close()
	out := []Member{}
	for rows.Next() {
		var m Member
		if err := rows.Scan(&m.ID, &m.Username, &m.Role, &m.JoinedAt); err != nil {
			return nil, fmt.Errorf("overview: scan member: %w", err)
		}
		m.Role = apiRole(m.Role)
		out = append(out, m)
	}
	return out, rows.Err()
}

// apiRole maps a stored role to the API's (internal/groups).
func apiRole(role string) string {
	if role == auth.RoleGroupAdmin {
		return "groupAdmin"
	}
	return "member"
}

// Day is one learner day of the detail.
type Day struct {
	Day     string `json:"day"`
	Reviews int64  `json:"reviews"`
	Active  bool   `json:"active"` // any activity by the heatmap's rules
}

// Days returns the user's last DetailDays learner days (in the user's own
// study-day zone history), oldest first, with reviews and activity by the
// heatmap's rules (internal/stats), and how many of them were active.
func Days(ctx context.Context, db *sql.DB, userID int64, now time.Time) ([]Day, int, error) {
	hist, _, err := studyday.Load(ctx, db, userID)
	if err != nil {
		return nil, 0, err
	}
	today := hist.DayOf(now)
	from := today.AddDays(-(DetailDays - 1))
	cells, err := stats.Activity(ctx, db, userID, hist.Windows(from, today), nil, stats.Rules)
	if err != nil {
		return nil, 0, err
	}
	out := make([]Day, DetailDays)
	at := map[string]int{}
	for i := range out {
		out[i].Day = from.AddDays(i).String()
		at[out[i].Day] = i
	}
	for _, c := range cells {
		i, ok := at[c.Day]
		if !ok || c.Points <= 0 {
			continue
		}
		out[i].Active = true
		if c.Type == "review" {
			out[i].Reviews += c.Points
		}
	}
	active := 0
	for _, d := range out {
		if d.Active {
			active++
		}
	}
	return out, active, nil
}

// Session is one live session in the detail: the device label the user's
// own session list shows, and times.
type Session struct {
	Device     string `json:"device"`
	CreatedAt  string `json:"createdAt"`
	LastUsedAt string `json:"lastUsedAt"`
}

// Sessions returns the user's live sessions, most recently used first.
func Sessions(ctx context.Context, q Queryer, userID int64, now time.Time) ([]Session, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT device, created_at, last_used_at FROM sessions
		WHERE user_id = ? AND last_used_at > ? AND created_at > ? ORDER BY last_used_at DESC, id DESC`,
		userID, now.UTC().Add(-auth.SessionIdle).Format(tsLayout), now.UTC().Add(-auth.SessionMaxAge).Format(tsLayout))
	if err != nil {
		return nil, fmt.Errorf("overview: sessions: %w", err)
	}
	defer rows.Close()
	out := []Session{}
	for rows.Next() {
		var s Session
		if err := rows.Scan(&s.Device, &s.CreatedAt, &s.LastUsedAt); err != nil {
			return nil, fmt.Errorf("overview: scan session: %w", err)
		}
		if s.Device == "" {
			s.Device = "Unknown device" // as auth.ListSessions
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// Token is one unexpired access token in the detail: never its name or
// hint.
type Token struct {
	Scope      string  `json:"scope"`
	CreatedAt  string  `json:"createdAt"`
	ExpiresAt  string  `json:"expiresAt"`
	LastUsedAt *string `json:"lastUsedAt"`
}

// Tokens returns the user's unexpired access tokens, soonest expiry first.
func Tokens(ctx context.Context, q Queryer, userID int64, now time.Time) ([]Token, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT scope, created_at, expires_at, last_used_at FROM access_tokens
		WHERE user_id = ? AND expires_at > ? ORDER BY expires_at, id`, userID, now.UTC().Format(tsLayout))
	if err != nil {
		return nil, fmt.Errorf("overview: tokens: %w", err)
	}
	defer rows.Close()
	out := []Token{}
	for rows.Next() {
		var t Token
		var last sql.NullString
		if err := rows.Scan(&t.Scope, &t.CreatedAt, &t.ExpiresAt, &last); err != nil {
			return nil, fmt.Errorf("overview: scan token: %w", err)
		}
		t.LastUsedAt = str(last)
		out = append(out, t)
	}
	return out, rows.Err()
}
