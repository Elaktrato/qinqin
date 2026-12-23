package doctor

import (
	"context"
	"database/sql"
	"strings"

	"qinqin/internal/mail"
	"qinqin/internal/netguard"
	"qinqin/internal/secretbox"
)

// SealedColumn is a column holding the fingerprint of the secret a row's
// sealed value was sealed with; When limits it to the rows that hold one.
type SealedColumn struct {
	Table, FP, When string
}

// SealedColumns is every fingerprint column of the schema (a test guards
// that no `*_fp` column is missing): the AI keys, the SMTP password, the
// two-factor secrets (current and pending), the web push key and the
// off-site backup's storage secret (#233) and sign-in provider client
// secrets (#337) and the server's own AI key (#342).
var SealedColumns = []SealedColumn{
	{"ai_keys", "secret_fp", ""},
	{"smtp_settings", "secret_fp", "password_ct IS NOT NULL AND length(password_ct) > 0"},
	{"mfa_totp", "secret_fp", "secret_ct IS NOT NULL"},
	{"mfa_totp", "pending_fp", "pending_ct IS NOT NULL"},
	{"push_vapid", "secret_fp", ""},
	{"offsite_backup_settings", "secret_fp", "secret_ct IS NOT NULL"},
	{"oidc_providers", "secret_fp", "secret_ct IS NOT NULL"}, // a sign-in provider's client secret (#337)
	{"ai_server_key", "secret_fp", ""},                       // the AI key the server provides (#342)
}

// secrets is QINQIN_SECRET and QINQIN_SECRET_PREVIOUS as parsed.
type secrets struct {
	state           secretbox.SecretState
	cur, prev       *secretbox.Sealer
	previousInvalid bool
}

func parseSecrets(set Settings) secrets {
	raw, state := secretbox.ParseSecret(set.Secret)
	s := secrets{state: state}
	if state == secretbox.SecretOK {
		s.cur = secretbox.NewSealer(raw)
	}
	if p := set.SecretPrevious; p != "" {
		if prev, ps := secretbox.ParseSecret(p); ps == secretbox.SecretOK {
			s.prev = secretbox.NewSealer(prev)
		} else {
			s.previousInvalid = true
		}
	}
	return s
}

// fingerprints counts the sealed rows by whether the current secret, only
// the previous one, or neither opens them (by fingerprint: nothing is
// decrypted).
func fingerprints(ctx context.Context, db *sql.DB, s secrets) (current, previous, none int, err error) {
	cur, prev := "", ""
	if s.cur != nil {
		cur = s.cur.Fingerprint()
	}
	if s.prev != nil {
		prev = s.prev.Fingerprint()
	}
	for _, col := range SealedColumns {
		q := `SELECT ` + col.FP + `, COUNT(*) FROM ` + col.Table
		if col.When != "" {
			q += ` WHERE ` + col.When
		}
		q += ` GROUP BY 1`
		rows, err := db.QueryContext(ctx, q)
		if err != nil {
			return 0, 0, 0, err
		}
		for rows.Next() {
			var fp sql.NullString
			var n int
			if err := rows.Scan(&fp, &n); err != nil {
				rows.Close()
				return 0, 0, 0, err
			}
			switch {
			case cur != "" && fp.String == cur:
				current += n
			case prev != "" && fp.String == prev:
				previous += n
			default:
				none += n
			}
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return 0, 0, 0, err
		}
	}
	return current, previous, none, nil
}

// PublicURLDocs is the wiki page of QINQIN_PUBLIC_URL, the fix of a public
// URL that is missing or comes from the variable (#578).
const PublicURLDocs = "Admin-environment-variables"

func checkSettings(ctx context.Context, env Env, r *Report) {
	sec := parseSecrets(env.Settings)
	check(r, CheckSecret, "", nil, func(c *collector) error {
		switch sec.state {
		case secretbox.SecretMissing:
			c.add("missing", Warning, map[string]any{"variable": "QINQIN_SECRET"}, &Fix{Command: "openssl rand -base64 32"},
				"QINQIN_SECRET is not set: authenticator apps, AI keys and the mail password cannot be stored. Put the output of openssl rand -base64 32 into QINQIN_SECRET (in .env or the stack) and recreate the container.")
		case secretbox.SecretInvalid:
			c.add("invalid", Problem, map[string]any{"variable": "QINQIN_SECRET"}, &Fix{Command: "openssl rand -base64 32"},
				"QINQIN_SECRET is not 32 bytes of base64; every feature that needs it is off.")
		}
		if sec.previousInvalid {
			c.add("invalid", Problem, map[string]any{"variable": "QINQIN_SECRET_PREVIOUS"}, nil,
				"QINQIN_SECRET_PREVIOUS is set but is not 32 bytes of base64; nothing sealed with it can be opened.")
		}
		current, previous, none, err := fingerprints(ctx, env.DB, sec)
		if err != nil {
			return err
		}
		if none > 0 {
			c.add("unsealable", Problem, map[string]any{"count": none}, nil,
				"%d stored secret(s) (AI keys, the mail password, authenticator secrets, the web push key) were sealed with a secret that is not QINQIN_SECRET or QINQIN_SECRET_PREVIOUS. Set the old secret as QINQIN_SECRET_PREVIOUS, or the users enter them again.", none)
		}
		if previous > 0 {
			c.add("rotationPending", Warning, map[string]any{"count": previous}, &Fix{Command: "qinqin serve"},
				"%d stored secret(s) are still sealed with QINQIN_SECRET_PREVIOUS; the server re-seals them when it starts. Keep the previous secret set until then.", previous)
		}
		if len(c.out) == 0 {
			c.add("ok", OK, map[string]any{"count": current}, nil, "QINQIN_SECRET is set and opens all %d stored secret(s).", current)
		}
		return nil
	})

	store := &mail.Store{DB: env.DB, Current: sec.cur, Previous: sec.prev,
		Policy: netguard.GuardPolicy{AllowPrivate: truthy(env.Settings.SMTPAllowPrivate)}}
	cfg, cfgErr := store.Load(ctx)
	check(r, CheckMail, "", nil, func(c *collector) error {
		if cfgErr != nil {
			return cfgErr
		}
		if cfg == nil || cfg.Host == "" {
			c.add("notConfigured", OK, nil, &Fix{Settings: "email"}, "Mail is not configured (password resets and sign-in codes by email are off).")
			return nil
		}
		if _, err := store.Prepare(ctx, mail.Input{Config: *cfg}); err != nil {
			c.add("invalid", Problem, map[string]any{"reason": err.Error()}, &Fix{Settings: "email"},
				"The saved mail settings no longer pass validation (%v); mail is not sent. Open the email settings and save them again.", err)
			return nil
		}
		c.add("ok", OK, nil, nil, "The saved mail settings are valid.")
		return nil
	})

	check(r, CheckPush, "", nil, func(c *collector) error {
		var fp sql.NullString
		err := env.DB.QueryRowContext(ctx, `SELECT secret_fp FROM push_vapid WHERE id = 1`).Scan(&fp)
		if err == sql.ErrNoRows {
			c.add("notCreated", OK, nil, nil, "The web push key is created when the first device subscribes.")
			return nil
		}
		if err != nil {
			return err
		}
		switch {
		case sec.cur == nil:
			c.add("unavailable", Warning, nil, nil, "Web push is off: QINQIN_SECRET is not usable, so the push key cannot be opened.")
		case fp.String == sec.cur.Fingerprint() || (sec.prev != nil && fp.String == sec.prev.Fingerprint()):
			c.add("ok", OK, nil, nil, "The web push key opens with QINQIN_SECRET.")
		default:
			c.add("unsealable", Problem, nil, nil,
				"The web push key was sealed with another secret; reminders by push fail. Set that secret as QINQIN_SECRET_PREVIOUS.")
		}
		return nil
	})

	stored := ""
	if cfgErr == nil && cfg != nil {
		stored = cfg.PublicURL
	}
	check(r, CheckPublicURL, "", nil, func(c *collector) error {
		if cfgErr != nil {
			return cfgErr
		}
		// QINQIN_PUBLIC_URL wins over the email settings' public URL, as for
		// passkeys and the links in mails and push reminders (#578).
		public := publicAddress(env, stored)
		if public == "" {
			c.add("missing", Warning, nil, &Fix{Docs: PublicURLDocs},
				"No public URL is set: links in mails and push reminders cannot be built. Set QINQIN_PUBLIC_URL (or the public URL in the email settings) and recreate the container.")
			return nil
		}
		if env.Request != nil && env.Request.Origin != "" && !strings.EqualFold(strings.TrimSuffix(env.Request.Origin, "/"), public) {
			fix := &Fix{Settings: "email"}
			if publicAddress(env, "") != "" { // it came from QINQIN_PUBLIC_URL
				fix = &Fix{Docs: PublicURLDocs}
			}
			c.add("mismatch", Warning, map[string]any{"configured": public, "seen": env.Request.Origin}, fix,
				"This page reached the server as %s, but the public URL is %s. If users reach it the way you do, correct the public URL (QINQIN_PUBLIC_URL when it is set, else the one in the email settings); check the proxy's forwarded headers.", env.Request.Origin, public)
			return nil
		}
		c.add("ok", OK, map[string]any{"configured": public}, nil, "The public URL is %s.", public)
		return nil
	})

	check(r, CheckProxy, "", nil, func(c *collector) error {
		switch {
		case env.Request == nil:
			c.add("cliOnly", OK, nil, &Fix{Settings: "health"},
				"The reverse proxy headers can only be checked from a request: open Settings → Admin → Health.")
		case env.Request.Forwarded && !env.Request.PeerTrusted:
			c.add("untrusted", Warning, nil, &Fix{Command: "QINQIN_TRUSTED_PROXIES=<proxy address>"},
				"The request came with forwarded headers from an address that is not a trusted proxy: they are ignored, so sign-in limits count the proxy, not the user. Add the proxy to QINQIN_TRUSTED_PROXIES.")
		default:
			c.add("ok", OK, map[string]any{"forwarded": env.Request.Forwarded}, nil, "The forwarded headers of this request are handled as configured.")
		}
		return nil
	})

	checkPostQuantum(ctx, env, r, stored)
}

// truthy reports 1 or true, as serve reads QINQIN_SMTP_ALLOW_PRIVATE.
func truthy(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true":
		return true
	}
	return false
}
