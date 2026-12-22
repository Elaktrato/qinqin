package atrest

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"qinqin/internal/ai"
	"qinqin/internal/auth"
	"qinqin/internal/dbx"
	"qinqin/internal/mail"
	"qinqin/internal/offsite"
	"qinqin/internal/reminders"
	"qinqin/internal/secretbox"
)

// columns lists every value sealed with QINQIN_SECRET. custom maps a custom
// AI provider id to its base URL (a custom endpoint's key is bound to it).
func columns(custom map[string]string) []sealedValue {
	userAAD := func(keys []any) (string, error) {
		id, ok := keys[0].(int64)
		if !ok {
			return "", errors.New("user id is not an integer")
		}
		return auth.TOTPAAD(id), nil
	}
	return []sealedValue{
		{"AI keys", secretbox.Column{Table: "ai_keys", Keys: []string{"user_id", "provider"}, Ct: "ciphertext", Nonce: "nonce", FP: "secret_fp",
			AAD: func(keys []any) (string, error) {
				user, ok1 := keys[0].(int64)
				provider, ok2 := keys[1].(string)
				if !ok1 || !ok2 {
					return "", errors.New("bad key columns")
				}
				for _, b := range ai.Builtins() {
					if b.ID == provider {
						return ai.KeyAAD(user, provider), nil
					}
				}
				if base, ok := custom[provider]; ok {
					return ai.KeyAADCustom(user, provider, base), nil
				}
				return "", ai.ErrUnknownProvider
			}}},
		{"server AI key", secretbox.Column{Table: "ai_server_key", Keys: []string{"id", "provider"}, Ct: "ciphertext", Nonce: "nonce", FP: "secret_fp",
			AAD: func(keys []any) (string, error) {
				provider, ok := keys[1].(string)
				if !ok {
					return "", errors.New("bad key columns")
				}
				for _, b := range ai.Builtins() {
					if b.ID == provider {
						return ai.ServerKeyAAD(provider), nil
					}
				}
				if base, ok := custom[provider]; ok {
					return ai.ServerKeyAADCustom(provider, base), nil
				}
				return "", ai.ErrUnknownProvider
			}}},
		{"authenticator secrets", secretbox.Column{Table: "mfa_totp", Keys: []string{"user_id"}, Ct: "secret_ct", Nonce: "secret_nonce", FP: "secret_fp", AAD: userAAD}},
		{"authenticator secrets being set up", secretbox.Column{Table: "mfa_totp", Keys: []string{"user_id"}, Ct: "pending_ct", Nonce: "pending_nonce", FP: "pending_fp", AAD: userAAD}},
		{"SMTP password", secretbox.Column{Table: "smtp_settings", Keys: []string{"id"}, Ct: "password_ct", Nonce: "password_nonce", FP: "secret_fp",
			AAD: func([]any) (string, error) { return mail.PasswordAAD, nil }}},
		{"off-site backup credential", secretbox.Column{Table: "offsite_backup_settings", Keys: []string{"id", "target"}, Ct: "secret_ct", Nonce: "secret_nonce", FP: "secret_fp",
			AAD: func(keys []any) (string, error) {
				t, ok := keys[1].(string)
				if !ok {
					return "", errors.New("target is not text")
				}
				return offsite.SecretAAD(t), nil
			}}},
		{"sign-in provider client secrets", auth.OIDCSecretColumn},
		{"web push key", secretbox.Column{Table: "push_vapid", Keys: []string{"id"}, Ct: "private_ct", Nonce: "private_nonce", FP: "secret_fp",
			AAD: func([]any) (string, error) { return reminders.VAPIDAAD, nil }}},
	}
}

// sealedColumns is columns without custom endpoints (for tests that check
// the shape only).
func sealedColumns() []sealedValue { return columns(nil) }

func customProviders(ctx context.Context, q dbx.Querier) (map[string]string, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, base_url FROM ai_custom_providers`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var id, base string
		if err := rows.Scan(&id, &base); err != nil {
			return nil, err
		}
		out[id] = base
	}
	return out, rows.Err()
}

// Count is how many values of one sealed column each secret sealed.
// Unreadable values were sealed with a secret this server does not have
// (a restore from another server, or a rotation that skipped
// QINQIN_SECRET_PREVIOUS); they read as "enter it again".
type Count struct {
	Name       string `json:"name"`
	Column     string `json:"column"`
	Current    int    `json:"current"`
	Previous   int    `json:"previous"`
	Unreadable int    `json:"unreadable"`
}

// Status counts the sealed values by the secret that sealed them, from the
// stored fingerprints (nothing is decrypted). current or previous may be
// nil: their values then count as unreadable.
func Status(ctx context.Context, db *sql.DB, current, previous *secretbox.Sealer) ([]Count, error) {
	var out []Count
	for _, s := range columns(nil) {
		c := Count{Name: s.Name, Column: s.Column.Table + "." + s.Column.Ct}
		rows, err := db.QueryContext(ctx, `SELECT `+s.Column.FP+`, COUNT(*) FROM `+s.Column.Table+
			` WHERE `+s.Column.Ct+` IS NOT NULL GROUP BY 1`)
		if err != nil {
			return nil, fmt.Errorf("status of %s: %w", c.Column, err)
		}
		for rows.Next() {
			var fp sql.NullString
			var n int
			if err := rows.Scan(&fp, &n); err != nil {
				rows.Close()
				return nil, err
			}
			switch {
			case current != nil && fp.String == current.Fingerprint():
				c.Current += n
			case previous != nil && fp.String == previous.Fingerprint():
				c.Previous += n
			default:
				c.Unreadable += n
			}
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

// Unreadable sums the unreadable values of a status.
func Unreadable(counts []Count) int {
	n := 0
	for _, c := range counts {
		n += c.Unreadable
	}
	return n
}

// ErrSameSecret: the old and the new secret are the same.
var ErrSameSecret = errors.New("QINQIN_SECRET_PREVIOUS is the same secret as QINQIN_SECRET")

// UnreadableError refuses a rotation: some values open with neither the old
// nor the new secret. Nothing was changed.
type UnreadableError struct{ Counts []Count }

// Error counts the unreadable values per table and column.
func (e *UnreadableError) Error() string {
	var parts []string
	for _, c := range e.Counts {
		if c.Unreadable > 0 {
			parts = append(parts, fmt.Sprintf("%d %s (%s)", c.Unreadable, c.Name, c.Column))
		}
	}
	return "nothing was changed: these values open with neither the old nor the new secret: " + strings.Join(parts, ", ")
}

// Rotate re-seals every value sealed with old under current, in one
// transaction, and checks that every value already sealed with current
// opens. It is strict: a value that neither secret opens (another
// fingerprint, a wrong AAD, damaged bytes) refuses the whole rotation with
// an *UnreadableError and nothing changes; so does a wrong old secret
// whenever there is anything it should have opened. old may be nil to only
// check. The answer counts per column: Previous is how many moved, Current
// how many were already sealed with current.
func Rotate(ctx context.Context, db *sql.DB, old, current *secretbox.Sealer) ([]Count, error) {
	if current == nil {
		return nil, errors.New("no usable QINQIN_SECRET")
	}
	if old != nil && old.Fingerprint() == current.Fingerprint() {
		return nil, ErrSameSecret
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	custom, err := customProviders(ctx, tx)
	if err != nil {
		return nil, err
	}
	var out []Count
	bad := false
	for _, s := range columns(custom) {
		c, err := rotateColumn(ctx, tx, s, old, current)
		if err != nil {
			return nil, err
		}
		if c.Unreadable > 0 {
			bad = true
		}
		out = append(out, c)
	}
	if bad {
		return out, &UnreadableError{Counts: out}
	}
	return out, tx.Commit()
}

func rotateColumn(ctx context.Context, tx *sql.Tx, s sealedValue, old, current *secretbox.Sealer) (Count, error) {
	col := s.Column
	c := Count{Name: s.Name, Column: col.Table + "." + col.Ct}
	rows, err := tx.QueryContext(ctx, `SELECT `+strings.Join(append(append([]string{}, col.Keys...), col.Ct, col.Nonce, col.FP), ", ")+
		` FROM `+col.Table+` WHERE `+col.Ct+` IS NOT NULL`)
	if err != nil {
		return c, fmt.Errorf("rotate %s: %w", c.Column, err)
	}
	type value struct {
		keys      []any
		ct, nonce []byte
		fp        sql.NullString
	}
	var values []value
	for rows.Next() {
		v := value{keys: make([]any, len(col.Keys))}
		dest := make([]any, 0, len(col.Keys)+3)
		for i := range v.keys {
			dest = append(dest, &v.keys[i])
		}
		dest = append(dest, &v.ct, &v.nonce, &v.fp)
		if err := rows.Scan(dest...); err != nil {
			rows.Close()
			return c, fmt.Errorf("rotate %s: %w", c.Column, err)
		}
		values = append(values, v)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return c, fmt.Errorf("rotate %s: %w", c.Column, err)
	}
	where := make([]string, len(col.Keys))
	for i, k := range col.Keys {
		where[i] = k + " = ?"
	}
	update := `UPDATE ` + col.Table + ` SET ` + col.Ct + ` = ?, ` + col.Nonce + ` = ?, ` + col.FP + ` = ? WHERE ` + strings.Join(where, " AND ")
	for _, v := range values {
		aad, aerr := col.AAD(v.keys)
		switch {
		case aerr != nil:
			c.Unreadable++
		case v.fp.String == current.Fingerprint():
			if _, err := current.Open(v.ct, v.nonce, aad); err != nil {
				c.Unreadable++
			} else {
				c.Current++
			}
		case old != nil && v.fp.String == old.Fingerprint():
			plain, err := old.Open(v.ct, v.nonce, aad)
			if err != nil {
				c.Unreadable++
				continue
			}
			ct, nonce, err := current.Seal(plain, aad)
			clear(plain)
			if err != nil {
				return c, err
			}
			if _, err := tx.ExecContext(ctx, update, append([]any{ct, nonce, current.Fingerprint()}, v.keys...)...); err != nil {
				return c, fmt.Errorf("rotate %s: %w", c.Column, err)
			}
			c.Previous++
		default:
			c.Unreadable++
		}
	}
	return c, nil
}

// Forgotten is what Forget cleared, per column, and the confirmed
// authenticator secrets it leaves for an administrator to reset.
type Forgotten struct {
	Counts []Count
	// KeptTOTP are users whose confirmed authenticator secret no secret
	// opens: Forget never removes a second step by itself; reset them in
	// Settings → Admin → Users or with qinqin recover --reset-mfa.
	KeptTOTP []string
}

// Forget clears the sealed values that neither current nor previous opens
// (by fingerprint), in one transaction, so they read as never set: AI keys
// are deleted (users enter them again), the SMTP password and the off-site
// credential and sign-in provider client secrets are emptied (the
// administrator enters them again), a pending
// authenticator setup is dropped, and an unreadable web push key is deleted
// with every push subscription made for it (browsers subscribe again to the
// new key). Confirmed authenticator secrets are kept and named.
func Forget(ctx context.Context, db *sql.DB, current, previous *secretbox.Sealer) (Forgotten, error) {
	if current == nil {
		return Forgotten{}, errors.New("no usable QINQIN_SECRET")
	}
	known := []any{current.Fingerprint(), current.Fingerprint()}
	if previous != nil {
		known[1] = previous.Fingerprint()
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return Forgotten{}, err
	}
	defer tx.Rollback()
	var out Forgotten
	unknown := func(fp, ct string) string {
		return ct + ` IS NOT NULL AND (` + fp + ` IS NULL OR ` + fp + ` NOT IN (?, ?))`
	}
	steps := []struct {
		name, column, stmt string
		after              string
	}{
		{"AI keys", "ai_keys.ciphertext", `DELETE FROM ai_keys WHERE ` + unknown("secret_fp", "ciphertext"), ""},
		{"server AI key", "ai_server_key.ciphertext", `DELETE FROM ai_server_key WHERE ` + unknown("secret_fp", "ciphertext"), ""},
		{"authenticator secrets being set up", "mfa_totp.pending_ct",
			`UPDATE mfa_totp SET pending_ct = NULL, pending_nonce = NULL, pending_fp = NULL, pending_at = NULL WHERE ` + unknown("pending_fp", "pending_ct"), ""},
		{"SMTP password", "smtp_settings.password_ct",
			`UPDATE smtp_settings SET password_ct = NULL, password_nonce = NULL, secret_fp = NULL WHERE ` + unknown("secret_fp", "password_ct"), ""},
		{"off-site backup credential", "offsite_backup_settings.secret_ct",
			`UPDATE offsite_backup_settings SET secret_ct = NULL, secret_nonce = NULL, secret_fp = NULL WHERE ` + unknown("secret_fp", "secret_ct"), ""},
		// A sign-in provider's client secret (#337) is emptied: the administrator enters it again.
		{"sign-in provider client secrets", "oidc_providers.secret_ct",
			`UPDATE oidc_providers SET secret_ct = NULL, secret_nonce = NULL, secret_fp = NULL WHERE ` + unknown("secret_fp", "secret_ct"), ""},
		{"web push key", "push_vapid.private_ct", `DELETE FROM push_vapid WHERE ` + unknown("secret_fp", "private_ct"), `DELETE FROM push_subscriptions`},
	}
	for _, s := range steps {
		res, err := tx.ExecContext(ctx, s.stmt, known...)
		if err != nil {
			return Forgotten{}, fmt.Errorf("forget %s: %w", s.column, err)
		}
		n, _ := res.RowsAffected()
		if n > 0 && s.after != "" {
			if _, err := tx.ExecContext(ctx, s.after); err != nil {
				return Forgotten{}, fmt.Errorf("forget %s: %w", s.column, err)
			}
		}
		out.Counts = append(out.Counts, Count{Name: s.name, Column: s.column, Unreadable: int(n)})
	}
	rows, err := tx.QueryContext(ctx, `SELECT u.username FROM mfa_totp t JOIN users u ON u.id = t.user_id WHERE `+
		unknown("t.secret_fp", "t.secret_ct")+` ORDER BY u.username`, known...)
	if err != nil {
		return Forgotten{}, err
	}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return Forgotten{}, err
		}
		out.KeptTOTP = append(out.KeptTOTP, name)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return Forgotten{}, err
	}
	return out, tx.Commit()
}
