package main

import (
	"context"
	"database/sql"
	"time"

	"qinqin/internal/atrest"
	"qinqin/internal/auth"
	"qinqin/internal/config"
	"qinqin/internal/mail"
	"qinqin/internal/reminders"
)

// rotateSecrets re-seals what QINQIN_SECRET_PREVIOUS sealed in the mail
// settings and the two-factor store (the AI keys rotate in newAIService). It
// logs counts only.
func rotateSecrets(ctx context.Context, sqlDB *sql.DB, sec config.Secrets, svc *mail.Service, logf func(string, ...any)) {
	if sec.Current == nil || sec.Previous == nil {
		return
	}
	mfa := &auth.MFA{DB: sqlDB, Current: sec.Current, Previous: sec.Previous}
	nTOTP, err := mfa.Rotate(ctx)
	if err != nil {
		logf("rotating two-factor secrets to the new QINQIN_SECRET failed: %v", err)
	}
	nMail, err := svc.Store.Rotate(ctx)
	if err != nil {
		logf("rotating the mail password to the new QINQIN_SECRET failed: %v", err)
	}
	oidc := &auth.OIDCProviders{DB: sqlDB, Current: sec.Current, Previous: sec.Previous}
	if n, err := oidc.Rotate(ctx); err != nil {
		logf("rotating sign-in provider secrets to the new QINQIN_SECRET failed: %v", err)
	} else if n > 0 {
		logf("rotated %d sign-in provider secrets to the new QINQIN_SECRET", n)
	}
	// The web push key is otherwise re-sealed only on its first use after the
	// restart, which may be days away; do it now so PREVIOUS can go at once.
	var hasKey int
	if err := sqlDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM push_vapid`).Scan(&hasKey); err == nil && hasKey > 0 {
		if _, err := reminders.LoadVAPID(ctx, sqlDB, sec.Current, sec.Previous, time.Now()); err != nil {
			logf("rotating the web push key to the new QINQIN_SECRET failed: %v", err)
		}
	}
	if nTOTP > 0 || nMail > 0 {
		logf("rotated %d two-factor secrets and %d mail passwords to the new QINQIN_SECRET", nTOTP, nMail)
	}
}

// warnUnreadableSecrets logs, once at start, how many sealed values neither
// QINQIN_SECRET nor QINQIN_SECRET_PREVIOUS opens (a restore from a server
// with another secret, or a rotation that skipped a value). Counts only.
func warnUnreadableSecrets(ctx context.Context, sqlDB *sql.DB, sec config.Secrets, logf func(string, ...any)) {
	if sec.Current == nil {
		return
	}
	counts, err := atrest.Status(ctx, sqlDB, sec.Current, sec.Previous)
	if err != nil {
		logf("secrets: status: %v", err)
		return
	}
	if n := atrest.Unreadable(counts); n > 0 {
		logf("secrets: %d sealed values were sealed with a secret this server does not have; they read as \"enter it again\" (see `qinqin secret status`)", n)
	}
}
