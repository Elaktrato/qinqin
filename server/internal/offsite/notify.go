package offsite

import (
	"context"
	"database/sql"

	"qinqin/internal/mail"
)

// Recipient is an administrator a failure mail goes to.
type Recipient struct {
	UserID int64
	Email  string
}

// AdminRecipients are the active administrators with a confirmed address
// (an unconfirmed one may belong to someone else).
func AdminRecipients(ctx context.Context, db *sql.DB) ([]Recipient, error) {
	rows, err := db.QueryContext(ctx, `SELECT id, email FROM users
		WHERE admin = 1 AND disabled_at IS NULL AND email IS NOT NULL AND email <> '' AND email_verified_at IS NOT NULL ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Recipient
	for rows.Next() {
		var r Recipient
		if err := rows.Scan(&r.UserID, &r.Email); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// MailNotifier queues the failure mail to every recipient when mail is
// configured; each in that administrator's interface language. The mail
// names no reason: the reason is in Settings, Admin, Backup.
func MailNotifier(db *sql.DB, svc *mail.Service, logf func(string, ...any)) func(ctx context.Context, code string) {
	return func(ctx context.Context, _ string) {
		if !svc.Configured(ctx) {
			return
		}
		to, err := AdminRecipients(ctx, db)
		if err != nil {
			logf("off-site backup: failure mail: %v", err)
			return
		}
		for _, r := range to {
			svc.Enqueue(mail.Job{Kind: mail.KindOffsiteFailed, UserID: r.UserID, To: r.Email})
		}
	}
}
