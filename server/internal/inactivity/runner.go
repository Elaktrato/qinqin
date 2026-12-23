package inactivity

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/mail"
	"qinqin/internal/periodic"
)

// Sender sends the policy's mails; *mail.Service is one.
type Sender interface {
	Configured(ctx context.Context) bool
	PublicURL(ctx context.Context) string
	SendInactivity(ctx context.Context, kind mail.Kind, userID int64, to string, d mail.InactivityData) error
}

// DefaultEvery is how often the policy runs (each run is idempotent).
const DefaultEvery = time.Hour

// DefaultMaxActions bounds the warnings, disables and deletions of one run.
const DefaultMaxActions = 50

// Runner applies the stored policy (#341). Every step re-checks the plan
// inside the transaction that takes it, so a sign-in between the plan and
// the step wins.
type Runner struct {
	DB      *sql.DB
	Users   *auth.Users // the process's one (its lock orders deletions)
	DataDir string
	Mail    Sender // nil: no mail, so no account can be warned
	Now     func() time.Time
	Every   time.Duration
	Logf    func(string, ...any)
	// Paused skips a run while it answers true (maintenance mode, #340).
	Paused func(ctx context.Context) bool
	// MaxActions bounds one run (DefaultMaxActions when 0).
	MaxActions int
}

// Result counts what one run did.
type Result struct {
	Warned, Notified, Disabled, Deleted, Cleared int
}

func (r *Runner) now() time.Time {
	if r.Now != nil {
		return r.Now().UTC().Truncate(time.Second)
	}
	return time.Now().UTC().Truncate(time.Second)
}

func (r *Runner) logf(f string, a ...any) {
	if r.Logf != nil {
		r.Logf(f, a...)
	}
}

// Run ticks until ctx ends; the first run is immediate.
func (r *Runner) Run(ctx context.Context) {
	every := r.Every
	if every <= 0 {
		every = DefaultEvery
	}
	periodic.Job{Name: "inactivity: run", Every: every, Logf: r.logf, Pass: func(ctx context.Context) {
		res, err := r.Tick(ctx)
		switch {
		case err != nil && ctx.Err() == nil:
			r.logf("inactivity: run: %v", err)
		case res != Result{}:
			r.logf("inactivity: warned %d, notified %d, disabled %d, deleted %d, cleared %d", res.Warned, res.Notified, res.Disabled, res.Deleted, res.Cleared)
		}
	}}.Run(ctx)
}

var errNotDue = errors.New("inactivity: no longer due")

// Tick runs the policy once.
func (r *Runner) Tick(ctx context.Context) (Result, error) {
	var res Result
	if r.Paused != nil && r.Paused(ctx) {
		return res, nil
	}
	p, err := Load(ctx, r.DB)
	if err != nil || !p.Enabled {
		return res, err
	}
	now := r.now()
	mailOK, err := MailState(ctx, r.DB, r.Mail != nil && r.Mail.Configured(ctx))
	if err != nil {
		return res, err
	}
	list, err := accounts(ctx, r.DB, now, mailOK, 0)
	if err != nil {
		return res, err
	}
	max := r.MaxActions
	if max <= 0 {
		max = DefaultMaxActions
	}
	capped := false
	actions := 0
	for _, a := range list {
		if ctx.Err() != nil || actions >= max {
			break
		}
		d := Plan(p, a.Account, now)
		if !d.Due {
			continue
		}
		var err error
		switch d.Next {
		case StepClear:
			if err = r.clear(ctx, p, a, now, mailOK); err == nil {
				res.Cleared++
			}
			// Clearing is not an action against the account: not counted.
		case StepWarn, StepNotify:
			if capped {
				continue
			}
			actions++
			err = r.warn(ctx, p, a, d.Next, now, mailOK)
			switch {
			case errors.Is(err, mail.ErrCapped), errors.Is(err, mail.ErrNotConfigured):
				capped, err = true, nil
			case err == nil && d.Next == StepWarn:
				res.Warned++
			case err == nil:
				res.Notified++
			}
		case StepDisable:
			actions++
			if err = r.disable(ctx, p, a, now, mailOK); err == nil {
				res.Disabled++
			}
		case StepDelete:
			actions++
			if err = r.delete(ctx, p, a, now, mailOK); err == nil {
				res.Deleted++
			}
		}
		switch {
		case err == nil, errors.Is(err, errNotDue), errors.Is(err, auth.ErrLastAdmin), errors.Is(err, auth.ErrUserNotFound):
		case ctx.Err() != nil:
			return res, nil
		default:
			// One account's failure never stops the others (no address in
			// the log: the user id only).
			r.logf("inactivity: user %d: %s: %v", a.ID, d.Next, err)
		}
	}
	return res, nil
}

// recheck plans the account again inside tx (with the stored policy) and
// refuses unless step is still due.
func recheck(ctx context.Context, tx *sql.Tx, id int64, step Step, now time.Time, mailOK bool) (row, error) {
	p, err := Load(ctx, tx)
	if err != nil {
		return row{}, err
	}
	list, err := accounts(ctx, tx, now, mailOK, id)
	if err != nil {
		return row{}, err
	}
	if len(list) != 1 {
		return row{}, errNotDue
	}
	if d := Plan(p, list[0].Account, now); d.Next != step || !d.Due {
		return row{}, errNotDue
	}
	return list[0], nil
}

func (r *Runner) audit(ctx context.Context, tx *sql.Tx, action string, id int64) error {
	return auth.Audit(ctx, tx, auth.AuditEvent{Action: action, ActorName: ActorName, TargetID: &id})
}

// clear forgets a warning after the account was used again.
func (r *Runner) clear(ctx context.Context, _ Policy, a row, now time.Time, mailOK bool) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := recheck(ctx, tx, a.ID, StepClear, now, mailOK); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE inactivity_marks SET warned_at = NULL, disable_due_at = NULL, delete_due_at = NULL WHERE user_id = ?`, a.ID); err != nil {
		return fmt.Errorf("clear warning: %w", err)
	}
	if err := r.audit(ctx, tx, "inactive_cleared", a.ID); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *Runner) signInLink(ctx context.Context) string {
	if r.Mail == nil {
		return ""
	}
	return r.Mail.PublicURL(ctx) + "/login"
}

// warn sends the warning (or a disabled account's notice of its deletion
// date) and records the dates it named. The mail goes first: a failed send
// is not a warning.
func (r *Runner) warn(ctx context.Context, p Policy, a row, step Step, now time.Time, mailOK bool) error {
	if r.Mail == nil || !a.Warnable {
		return mail.ErrNotConfigured
	}
	disable, del := Dates(p, a.LastActive, now)
	kind := mail.KindInactiveWarning
	if step == StepNotify {
		kind, disable = mail.KindInactiveDisabled, nil
	}
	if err := r.Mail.SendInactivity(ctx, kind, a.ID, a.email, mail.InactivityData{Username: a.Username, Link: r.signInLink(ctx), DisableOn: disable, DeleteOn: del}); err != nil {
		return err
	}
	// The mail went: record it even when the server is stopping.
	ctx = context.WithoutCancel(ctx)
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	ts := func(t *time.Time) any {
		if t == nil {
			return nil
		}
		return stamp(*t)
	}
	if step == StepNotify {
		_, err = tx.ExecContext(ctx, `UPDATE inactivity_marks SET delete_due_at = ? WHERE user_id = ?`, ts(del), a.ID)
	} else {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO inactivity_marks (user_id, warned_at, disable_due_at, delete_due_at) VALUES (?1, ?2, ?3, ?4)
			ON CONFLICT (user_id) DO UPDATE SET warned_at = excluded.warned_at, disable_due_at = excluded.disable_due_at, delete_due_at = excluded.delete_due_at`,
			a.ID, stamp(now), ts(disable), ts(del))
	}
	if err != nil {
		return fmt.Errorf("record warning: %w", err)
	}
	action := "inactive_warned"
	if step == StepNotify {
		action = "inactive_notified"
	}
	if err := r.audit(ctx, tx, action, a.ID); err != nil {
		return err
	}
	return tx.Commit()
}

// disable disables the account through the existing guarded statement and
// tells the person, when a warning can reach them, what happens next.
func (r *Runner) disable(ctx context.Context, p Policy, a row, now time.Time, mailOK bool) error {
	var fresh row
	err := r.Users.DisableWith(ctx, a.ID, auth.DisableOptions{Action: "inactive_disabled", ActorName: ActorName,
		Guard: func(ctx context.Context, tx *sql.Tx) error {
			var err error
			fresh, err = recheck(ctx, tx, a.ID, StepDisable, now, mailOK)
			return err
		},
		Then: func(ctx context.Context, tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `INSERT INTO inactivity_marks (user_id, disabled_at) VALUES (?1, ?2)
				ON CONFLICT (user_id) DO UPDATE SET disabled_at = excluded.disabled_at`, a.ID, stamp(now))
			return err
		}})
	if err != nil {
		return err
	}
	if fresh.Warnable && r.Mail != nil && fresh.WarnedAt != nil {
		var del *time.Time
		if p.DeleteMonths > 0 {
			del = fresh.DeleteDue
		}
		if err := r.Mail.SendInactivity(ctx, mail.KindInactiveDisabled, a.ID, fresh.email, mail.InactivityData{Username: fresh.Username, Link: r.signInLink(ctx), DeleteOn: del}); err != nil {
			r.logf("inactivity: user %d: the disabled notice was not sent", a.ID)
		}
	}
	return nil
}

// delete removes the account through the existing deletion (the registry,
// the files, the last-administrator guard).
func (r *Runner) delete(ctx context.Context, _ Policy, a row, now time.Time, mailOK bool) error {
	return r.Users.DeleteUserWith(ctx, 0, a.ID, r.DataDir, auth.DeleteOptions{Action: "inactive_deleted", ActorName: ActorName,
		Guard: func(ctx context.Context, tx *sql.Tx) error {
			_, err := recheck(ctx, tx, a.ID, StepDelete, now, mailOK)
			return err
		}})
}

// MarkedExempt lists the accounts an administrator marked exempt.
func MarkedExempt(ctx context.Context, db *sql.DB) ([]ExemptAccount, error) {
	rows, err := db.QueryContext(ctx, `SELECT u.id, u.username FROM inactivity_marks m JOIN users u ON u.id = m.user_id WHERE m.exempt = 1 ORDER BY u.username COLLATE NOCASE, u.id`)
	if err != nil {
		return nil, fmt.Errorf("list exempt: %w", err)
	}
	defer rows.Close()
	out := []ExemptAccount{}
	for rows.Next() {
		var e ExemptAccount
		if err := rows.Scan(&e.UserID, &e.Username); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// ExemptAccount is an account an administrator marked exempt.
type ExemptAccount struct {
	UserID   int64  `json:"userId"`
	Username string `json:"username"`
}
