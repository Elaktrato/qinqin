package inactivity

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"time"

	"qinqin/internal/auth"
)

// ActorName labels the policy's own audit rows (ActorID 0).
const ActorName = "inactivity policy"

// ErrUnknownGroup: an exempt group that does not exist.
var ErrUnknownGroup = errors.New("inactivity: unknown group")

type querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// stamp is the timestamp convention of every write (RFC 3339, UTC, seconds).
func stamp(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func parse(s string) (time.Time, bool) {
	t, err := time.Parse(time.RFC3339, s)
	return t.UTC(), err == nil
}

func parsePtr(s sql.NullString) *time.Time {
	if !s.Valid {
		return nil
	}
	t, ok := parse(s.String)
	if !ok {
		return nil
	}
	return &t
}

// Load reads the stored policy with its exempt groups.
func Load(ctx context.Context, q querier) (Policy, error) {
	var p Policy
	var enabled, tokens int
	var enabledAt sql.NullString
	if err := q.QueryRowContext(ctx, `SELECT enabled, warn_months, disable_months, delete_months, exempt_token_holders, enabled_at FROM inactivity_policy WHERE id = 1`).
		Scan(&enabled, &p.WarnMonths, &p.DisableMonths, &p.DeleteMonths, &tokens, &enabledAt); err != nil {
		return Policy{}, fmt.Errorf("load inactivity policy: %w", err)
	}
	p.Enabled, p.ExemptTokenHolders, p.EnabledAt = enabled != 0, tokens != 0, parsePtr(enabledAt)
	rows, err := q.QueryContext(ctx, `SELECT group_id FROM inactivity_exempt_groups ORDER BY group_id`)
	if err != nil {
		return Policy{}, fmt.Errorf("load exempt groups: %w", err)
	}
	defer rows.Close()
	p.ExemptGroups = []int64{}
	for rows.Next() {
		var g int64
		if err := rows.Scan(&g); err != nil {
			return Policy{}, err
		}
		p.ExemptGroups = append(p.ExemptGroups, g)
	}
	return p, rows.Err()
}

// Save stores a validated draft (a *ValidationError or ErrUnknownGroup when
// it is not one) and audits the change. Switching on stamps EnabledAt; the
// stored policy comes back.
func Save(ctx context.Context, db *sql.DB, actorID int64, p Policy, now time.Time) (Policy, error) {
	if verr := p.Validate(); verr != nil {
		return Policy{}, verr
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return Policy{}, fmt.Errorf("begin save inactivity policy: %w", err)
	}
	defer tx.Rollback()
	cur, err := Load(ctx, tx)
	if err != nil {
		return Policy{}, err
	}
	for _, g := range p.ExemptGroups {
		var one int
		if err := tx.QueryRowContext(ctx, `SELECT 1 FROM user_groups WHERE id = ?`, g).Scan(&one); errors.Is(err, sql.ErrNoRows) {
			return Policy{}, ErrUnknownGroup
		} else if err != nil {
			return Policy{}, fmt.Errorf("check group: %w", err)
		}
	}
	enabledAt := cur.EnabledAt
	if p.Enabled && !cur.Enabled {
		enabledAt = &now
	}
	var at any
	if enabledAt != nil {
		at = stamp(*enabledAt)
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE inactivity_policy SET enabled = ?, warn_months = ?, disable_months = ?, delete_months = ?, exempt_token_holders = ?,
			enabled_at = ?, updated_at = ?, updated_by = ? WHERE id = 1`,
		boolInt(p.Enabled), p.WarnMonths, p.DisableMonths, p.DeleteMonths, boolInt(p.ExemptTokenHolders), at, stamp(now), actorID); err != nil {
		return Policy{}, fmt.Errorf("save inactivity policy: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM inactivity_exempt_groups`); err != nil {
		return Policy{}, fmt.Errorf("clear exempt groups: %w", err)
	}
	for _, g := range p.ExemptGroups {
		if _, err := tx.ExecContext(ctx, `INSERT INTO inactivity_exempt_groups (group_id, created_at) VALUES (?, ?)`, g, stamp(now)); err != nil {
			return Policy{}, fmt.Errorf("store exempt group: %w", err)
		}
	}
	if err := auth.Audit(ctx, tx, auth.AuditEvent{Action: "inactivity_policy_changed", ActorID: actorID,
		Detail: map[string]any{"enabled": p.Enabled}}); err != nil {
		return Policy{}, err
	}
	out, err := Load(ctx, tx)
	if err != nil {
		return Policy{}, err
	}
	return out, tx.Commit()
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// SetExempt marks an account exempt or removes the mark (auth.ErrUserNotFound
// for no such account). Removing it starts the account's clock again, so the
// policy never acts on it sooner than on a fresh account.
func SetExempt(ctx context.Context, db *sql.DB, actorID, userID int64, exempt bool, now time.Time) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin set exempt: %w", err)
	}
	defer tx.Rollback()
	var one int
	if err := tx.QueryRowContext(ctx, `SELECT 1 FROM users WHERE id = ?`, userID).Scan(&one); errors.Is(err, sql.ErrNoRows) {
		return auth.ErrUserNotFound
	} else if err != nil {
		return fmt.Errorf("read user: %w", err)
	}
	q := `INSERT INTO inactivity_marks (user_id, exempt) VALUES (?1, 1) ON CONFLICT (user_id) DO UPDATE SET exempt = 1`
	if !exempt {
		q = `INSERT INTO inactivity_marks (user_id, exempt, clock_from) VALUES (?1, 0, ?2)
			ON CONFLICT (user_id) DO UPDATE SET exempt = 0, clock_from = excluded.clock_from`
	}
	if _, err := tx.ExecContext(ctx, q, userID, stamp(now)); err != nil {
		return fmt.Errorf("set exempt: %w", err)
	}
	if err := auth.Audit(ctx, tx, auth.AuditEvent{Action: "inactivity_exempt_set", ActorID: actorID, TargetID: &userID,
		Detail: map[string]any{"enabled": exempt}}); err != nil {
		return err
	}
	return tx.Commit()
}

// row is an account with its address (never shown: the preview says only
// whether a warning can reach it).
type row struct {
	Account
	email string
}

// MailState is whether warnings can go at all: a mail server is set up and
// the server's email policy is not off.
func MailState(ctx context.Context, q querier, configured bool) (bool, error) {
	if !configured {
		return false, nil
	}
	var policy string
	if err := q.QueryRowContext(ctx, `SELECT email_policy FROM auth_settings WHERE id = 1`).Scan(&policy); err != nil {
		return false, fmt.Errorf("read email policy: %w", err)
	}
	return policy != "off", nil
}

const accountSelect = `
	SELECT u.id, u.username, u.admin, u.disabled_at IS NOT NULL, u.created_at, COALESCE(u.email, ''), u.email_verified_at IS NOT NULL,
	       COALESCE(a.last_active_at, ''), COALESCE(m.clock_from, ''), COALESCE(m.exempt, 0),
	       m.warned_at, m.disable_due_at, m.delete_due_at, m.disabled_at IS NOT NULL,
	       EXISTS (SELECT 1 FROM group_members g WHERE g.user_id = u.id AND g.role = 'group_admin' AND g.status = 'active'),
	       EXISTS (SELECT 1 FROM group_members g JOIN inactivity_exempt_groups x ON x.group_id = g.group_id WHERE g.user_id = u.id AND g.status = 'active'),
	       EXISTS (SELECT 1 FROM access_tokens t WHERE t.user_id = u.id AND t.expires_at > ?1)
	FROM users u
	LEFT JOIN account_activity a ON a.user_id = u.id
	LEFT JOIN inactivity_marks m ON m.user_id = u.id`

// accounts reads the accounts (all, or the one with id when id > 0) as the
// planner sees them at now; mailOK says whether warnings can go at all.
func accounts(ctx context.Context, q querier, now time.Time, mailOK bool, id int64) ([]row, error) {
	query, args := accountSelect+` ORDER BY u.id`, []any{stamp(now)}
	if id > 0 {
		query, args = accountSelect+` WHERE u.id = ?2`, append(args, id)
	}
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list accounts: %w", err)
	}
	defer rows.Close()
	var out []row
	for rows.Next() {
		var r row
		var admin, disabled, verified, exempt, policyDisabled, groupAdmin, exemptGroup, token int
		var created, active, clock string
		var warned, disableDue, deleteDue sql.NullString
		if err := rows.Scan(&r.ID, &r.Username, &admin, &disabled, &created, &r.email, &verified, &active, &clock, &exempt,
			&warned, &disableDue, &deleteDue, &policyDisabled, &groupAdmin, &exemptGroup, &token); err != nil {
			return nil, err
		}
		r.Admin, r.Disabled, r.Exempt, r.PolicyDisabled = admin != 0, disabled != 0, exempt != 0, policyDisabled != 0
		r.GroupAdmin, r.ExemptGroup, r.TokenHolder = groupAdmin != 0, exemptGroup != 0, token != 0
		r.Warnable = mailOK && r.email != "" && verified != 0
		r.WarnedAt, r.DisableDue, r.DeleteDue = parsePtr(warned), parsePtr(disableDue), parsePtr(deleteDue)
		// The clock: the latest of the evidence. Nothing readable: now (the
		// safe side, nothing is due).
		var last time.Time
		for _, s := range []string{created, active, clock} {
			if t, ok := parse(s); ok && t.After(last) {
				last = t
			}
		}
		if last.IsZero() || last.After(now) {
			last = now
		}
		r.LastActive = last
		out = append(out, r)
	}
	return out, rows.Err()
}

// PreviewItem is one account in the dry run.
type PreviewItem struct {
	UserID       int64   `json:"userId"`
	Username     string  `json:"username"`
	LastActiveAt string  `json:"lastActiveAt"`
	Stage        string  `json:"stage"`
	Reason       string  `json:"reason,omitempty"`
	Next         Step    `json:"next"`
	At           *string `json:"at"`
	Due          bool    `json:"due"`
	Warnable     bool    `json:"warnable"`
}

// Preview is the dry run of a draft policy: the accounts it would act on,
// soonest first (at most PreviewLimit), the exempt and skipped accounts,
// and counts over all of them.
type Preview struct {
	Accounts  []PreviewItem `json:"accounts"`
	Exempt    []PreviewItem `json:"exempt"`
	Counts    PreviewCounts `json:"counts"`
	Truncated bool          `json:"truncated"`
	MailOK    bool          `json:"mail"`
}

// PreviewCounts counts the steps that are due now and those planned later.
type PreviewCounts struct {
	WarnNow    int `json:"warnNow"`
	DisableNow int `json:"disableNow"`
	DeleteNow  int `json:"deleteNow"`
	Later      int `json:"later"`
	Exempt     int `json:"exempt"`
}

// PreviewLimit bounds each list of the dry run.
const PreviewLimit = 500

// PreviewOf runs the planner over every account with draft switched on (as
// if now, when the stored policy is off) and changes nothing.
func PreviewOf(ctx context.Context, db *sql.DB, draft Policy, mailConfigured bool, now time.Time) (Preview, error) {
	cur, err := Load(ctx, db)
	if err != nil {
		return Preview{}, err
	}
	draft.Enabled = true
	draft.EnabledAt = &now
	if cur.Enabled && cur.EnabledAt != nil {
		draft.EnabledAt = cur.EnabledAt
	}
	mailOK, err := MailState(ctx, db, mailConfigured)
	if err != nil {
		return Preview{}, err
	}
	// The draft's exempt groups, not the stored ones.
	for _, g := range draft.ExemptGroups {
		var one int
		if err := db.QueryRowContext(ctx, `SELECT 1 FROM user_groups WHERE id = ?`, g).Scan(&one); errors.Is(err, sql.ErrNoRows) {
			return Preview{}, ErrUnknownGroup
		} else if err != nil {
			return Preview{}, fmt.Errorf("check group: %w", err)
		}
	}
	exemptGroup := map[int64]bool{}
	if len(draft.ExemptGroups) > 0 {
		rows, err := db.QueryContext(ctx, `SELECT DISTINCT user_id FROM group_members WHERE status = 'active' AND group_id IN (SELECT value FROM json_each(?))`, int64JSON(draft.ExemptGroups))
		if err != nil {
			return Preview{}, fmt.Errorf("exempt members: %w", err)
		}
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return Preview{}, err
			}
			exemptGroup[id] = true
		}
		rows.Close()
	}
	list, err := accounts(ctx, db, now, mailOK, 0)
	if err != nil {
		return Preview{}, err
	}
	out := Preview{Accounts: []PreviewItem{}, Exempt: []PreviewItem{}, MailOK: mailOK}
	for _, r := range list {
		r.ExemptGroup = exemptGroup[r.ID]
		d := Plan(draft, r.Account, now)
		item := PreviewItem{UserID: r.ID, Username: r.Username, LastActiveAt: stamp(r.LastActive), Stage: d.Stage, Reason: d.Reason,
			Next: d.Next, Due: d.Due, Warnable: r.Warnable}
		if !d.At.IsZero() {
			s := stamp(d.At)
			item.At = &s
		}
		switch {
		case d.Stage == StageExempt || d.Stage == StageSkipped:
			out.Counts.Exempt++
			out.Exempt = append(out.Exempt, item)
		case d.Next == StepNone || d.Next == StepClear:
		default:
			switch {
			case !d.Due:
				out.Counts.Later++
			case d.Next == StepWarn || d.Next == StepNotify:
				out.Counts.WarnNow++
			case d.Next == StepDisable:
				out.Counts.DisableNow++
			case d.Next == StepDelete:
				out.Counts.DeleteNow++
			}
			out.Accounts = append(out.Accounts, item)
		}
	}
	sort.SliceStable(out.Accounts, func(i, j int) bool { return *out.Accounts[i].At < *out.Accounts[j].At })
	if len(out.Accounts) > PreviewLimit {
		out.Accounts, out.Truncated = out.Accounts[:PreviewLimit], true
	}
	if len(out.Exempt) > PreviewLimit {
		out.Exempt, out.Truncated = out.Exempt[:PreviewLimit], true
	}
	return out, nil
}

func int64JSON(ids []int64) string {
	b := []byte{'['}
	for i, id := range ids {
		if i > 0 {
			b = append(b, ',')
		}
		b = fmt.Appendf(b, "%d", id)
	}
	return string(append(b, ']'))
}
