package announcements

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"qinqin/internal/mail"
	"qinqin/internal/periodic"
)

// Sender sends one announcement mail; *mail.Service is one.
type Sender interface {
	Configured(ctx context.Context) bool
	SendAnnouncement(ctx context.Context, userID int64, to, link string, pick func(setting string) (title, text string)) error
}

// DefaultMailEvery is how often the mail run looks.
const DefaultMailEvery = time.Minute

// mailBatch bounds the recipients one announcement takes per pass.
const mailBatch = 50

// Mailer is the email delivery of announcements (#320): once an
// announcement with email has started, every recipient gets one mail,
// worked through by user id with a stored cursor (a restart never mails
// twice). Recipients are active accounts with a verified address that are
// in the audience when the mail goes and have not dismissed it. The mail
// service's hourly cap paces it; an announcement that ends, is deleted or
// has email turned off stops.
type Mailer struct {
	DB        *sql.DB
	Mail      Sender // nil: no email
	PublicURL func(ctx context.Context) string
	Now       func() time.Time
	Every     time.Duration
	Logf      func(string, ...any)
	// Paused skips a pass while it answers true (maintenance, #340); the
	// stored cursor picks up afterwards. nil: never paused.
	Paused func(ctx context.Context) bool
}

func (m *Mailer) now() time.Time {
	if m.Now != nil {
		return m.Now()
	}
	return time.Now()
}

func (m *Mailer) logf(f string, a ...any) {
	if m.Logf != nil {
		m.Logf(f, a...)
	}
}

// Run ticks until ctx ends; the first pass is immediate.
func (m *Mailer) Run(ctx context.Context) {
	every := m.Every
	if every <= 0 {
		every = DefaultMailEvery
	}
	periodic.Job{Name: "announcements: mail run", Every: every, Logf: m.logf, Pass: func(ctx context.Context) {
		if err := m.Tick(ctx); err != nil && ctx.Err() == nil {
			m.logf("announcements: mail run: %v", err)
		}
	}}.Run(ctx)
}

type pending struct {
	id       int64
	audience string
	lang     string
	title    string
	body     string
	ended    bool
	cursor   int64
}

// Tick runs one pass: every started announcement whose mail is not done
// sends to its next recipients until the hourly cap stops it.
func (m *Mailer) Tick(ctx context.Context) error {
	if m.Paused != nil && m.Paused(ctx) {
		return nil
	}
	if m.Mail == nil || !m.Mail.Configured(ctx) {
		return nil
	}
	now := Stamp(m.now())
	rows, err := m.DB.QueryContext(ctx, `
		SELECT id, audience, lang, title, body, ends_at IS NOT NULL AND ends_at <= ?1, mail_cursor
		FROM announcements WHERE email = 1 AND mail_done_at IS NULL AND starts_at <= ?1 ORDER BY starts_at, id`, now)
	if err != nil {
		return fmt.Errorf("list announcements to mail: %w", err)
	}
	var list []pending
	for rows.Next() {
		var p pending
		if err := rows.Scan(&p.id, &p.audience, &p.lang, &p.title, &p.body, &p.ended, &p.cursor); err != nil {
			rows.Close()
			return err
		}
		list = append(list, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	link := ""
	if m.PublicURL != nil {
		link = m.PublicURL(ctx) + "/announcements"
	}
	for _, p := range list {
		if p.ended {
			if err := m.done(ctx, p.id, now); err != nil {
				return err
			}
			continue
		}
		capped, err := m.send(ctx, p, link, now)
		if err != nil {
			return err
		}
		if capped {
			return nil
		}
	}
	return nil
}

func (m *Mailer) done(ctx context.Context, id int64, now string) error {
	if _, err := m.DB.ExecContext(ctx, `UPDATE announcements SET mail_done_at = ? WHERE id = ?`, now, id); err != nil {
		return fmt.Errorf("finish announcement mail: %w", err)
	}
	return nil
}

type recipient struct {
	id    int64
	email string
}

// send mails p's next recipients; capped reports the hourly cap.
func (m *Mailer) send(ctx context.Context, p pending, link, now string) (capped bool, err error) {
	tr, err := translations(ctx, m.DB, p.id)
	if err != nil {
		return false, err
	}
	pick := func(setting string) (string, string) {
		t := Pick(p.lang, p.title, p.body, tr, setting)
		return t.Title, t.Body
	}
	for {
		rows, err := m.DB.QueryContext(ctx, `
			SELECT u.id, u.email FROM users u
			WHERE u.id > ?1 AND u.disabled_at IS NULL AND u.email IS NOT NULL AND u.email <> '' AND u.email_verified_at IS NOT NULL
			AND (?3 = 'all' OR EXISTS (SELECT 1 FROM announcement_groups ag JOIN group_members gm ON gm.group_id = ag.group_id AND gm.status = 'active'
				WHERE ag.announcement_id = ?2 AND gm.user_id = u.id))
			AND NOT EXISTS (SELECT 1 FROM announcement_dismissals d WHERE d.announcement_id = ?2 AND d.user_id = u.id)
			ORDER BY u.id LIMIT ?4`, p.cursor, p.id, p.audience, mailBatch)
		if err != nil {
			return false, fmt.Errorf("list recipients: %w", err)
		}
		var batch []recipient
		for rows.Next() {
			var r recipient
			if err := rows.Scan(&r.id, &r.email); err != nil {
				rows.Close()
				return false, err
			}
			batch = append(batch, r)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return false, err
		}
		if len(batch) == 0 {
			return false, m.done(ctx, p.id, now)
		}
		for _, r := range batch {
			// Stop at once when the announcement was deleted, or its email
			// turned off, while this run was going.
			var still bool
			if err := m.DB.QueryRowContext(ctx, `SELECT email = 1 AND mail_done_at IS NULL FROM announcements WHERE id = ?`, p.id).Scan(&still); errors.Is(err, sql.ErrNoRows) || (err == nil && !still) {
				return false, nil
			} else if err != nil {
				return false, err
			}
			err := m.Mail.SendAnnouncement(ctx, r.id, r.email, link, pick)
			if errors.Is(err, mail.ErrCapped) {
				return true, nil
			}
			if errors.Is(err, mail.ErrNotConfigured) {
				return true, nil
			}
			if err != nil {
				// Logged by the mail service (category only); a failed
				// recipient is not retried, so one bad address cannot stall
				// the run.
				m.logf("announcements: mail to user %d failed", r.id)
			}
			// The cursor moves even when the server is stopping, so the mail
			// that just went is never sent again.
			p.cursor = r.id
			if _, err := m.DB.ExecContext(context.WithoutCancel(ctx), `UPDATE announcements SET mail_cursor = ? WHERE id = ?`, r.id, p.id); err != nil {
				return false, fmt.Errorf("advance mail cursor: %w", err)
			}
			if ctx.Err() != nil {
				return true, nil
			}
		}
	}
}
