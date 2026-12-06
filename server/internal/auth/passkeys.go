package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"

	"qinqin/internal/dbx"
	"qinqin/internal/randx"
)

// Passkeys (#156, docs/contracts/auth/passkeys.json): the stored side of
// WebAuthn credentials. Only public data is kept: the credential id, the
// COSE public key, the sign counter, transports, AAGUID, backup flags and the
// user's label. The ceremonies themselves live in the api package.

// Passkey errors.
var (
	ErrPasskeyNotFound = errors.New("passkey not found")
	ErrPasskeyExists   = errors.New("passkey already registered")
	ErrPasskeyLimit    = errors.New("too many passkeys")
	ErrPasskeyName     = errors.New("passkey name invalid")
)

// Passkey limits.
const (
	MaxPasskeys       = 20
	MaxPasskeyName    = 64
	passkeyHandleSize = 32
)

// Passkey is what the owner sees of a registered passkey (never the
// credential id or the key).
type Passkey struct {
	ID         int64    `json:"id"`
	Name       string   `json:"name"`
	CreatedAt  string   `json:"createdAt"`
	LastUsedAt *string  `json:"lastUsedAt"`
	Transports []string `json:"transports"`
	// BackedUp: the authenticator reported the key as synced (a passkey in
	// a password manager) rather than bound to one device.
	BackedUp bool `json:"backedUp"`
}

// CleanPasskeyName trims the label and checks its length (1–64 characters).
func CleanPasskeyName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > MaxPasskeyName || !utf8.ValidString(name) {
		return "", ErrPasskeyName
	}
	for _, r := range name {
		if r < ' ' || r == 0x7f {
			return "", ErrPasskeyName
		}
	}
	return name, nil
}

// PasskeyHandle returns the user's WebAuthn user handle; create makes one
// (32 random bytes) when there is none, otherwise nil means none yet.
func PasskeyHandle(ctx context.Context, sqlDB *sql.DB, userID int64, create bool) ([]byte, error) {
	var h []byte
	err := sqlDB.QueryRowContext(ctx, `SELECT handle FROM passkey_handles WHERE user_id = ?`, userID).Scan(&h)
	if err == nil {
		return h, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("load passkey handle: %w", err)
	}
	if !create {
		return nil, nil
	}
	if _, err := sqlDB.ExecContext(ctx, `INSERT INTO passkey_handles (user_id, handle, created_at) VALUES (?, ?, ?) ON CONFLICT(user_id) DO NOTHING`,
		userID, randx.Bytes(passkeyHandleSize), now()); err != nil {
		return nil, fmt.Errorf("store passkey handle: %w", err)
	}
	if err := sqlDB.QueryRowContext(ctx, `SELECT handle FROM passkey_handles WHERE user_id = ?`, userID).Scan(&h); err != nil {
		return nil, fmt.Errorf("load passkey handle: %w", err)
	}
	return h, nil
}

// UserByPasskeyHandle resolves a user handle (from a discoverable
// assertion) to the user id; ErrPasskeyNotFound when unknown.
func UserByPasskeyHandle(ctx context.Context, sqlDB *sql.DB, handle []byte) (int64, error) {
	if len(handle) != passkeyHandleSize {
		return 0, ErrPasskeyNotFound
	}
	var uid int64
	err := sqlDB.QueryRowContext(ctx, `SELECT user_id FROM passkey_handles WHERE handle = ?`, handle).Scan(&uid)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrPasskeyNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("resolve passkey handle: %w", err)
	}
	return uid, nil
}

// CountPasskeys counts the user's passkeys.
func CountPasskeys(ctx context.Context, ex dbx.Querier, userID int64) (int, error) {
	var n int
	err := ex.QueryRowContext(ctx, `SELECT COUNT(*) FROM passkeys WHERE user_id = ?`, userID).Scan(&n)
	return n, err
}

func splitTransports(s string) []string {
	if s == "" {
		return []string{}
	}
	return strings.Split(s, ",")
}

// ListPasskeys returns the user's passkeys, oldest first.
func ListPasskeys(ctx context.Context, sqlDB *sql.DB, userID int64) ([]Passkey, error) {
	rows, err := sqlDB.QueryContext(ctx, `SELECT id, name, created_at, last_used_at, transports, backup_state FROM passkeys WHERE user_id = ? ORDER BY id`, userID)
	if err != nil {
		return nil, fmt.Errorf("list passkeys: %w", err)
	}
	defer rows.Close()
	out := []Passkey{}
	for rows.Next() {
		var p Passkey
		var last sql.NullString
		var transports string
		var bs int
		if err := rows.Scan(&p.ID, &p.Name, &p.CreatedAt, &last, &transports, &bs); err != nil {
			return nil, fmt.Errorf("scan passkey: %w", err)
		}
		if last.Valid {
			p.LastUsedAt = &last.String
		}
		p.Transports, p.BackedUp = splitTransports(transports), bs != 0
		out = append(out, p)
	}
	return out, rows.Err()
}

// PasskeyCredentials loads the user's passkeys as library credentials (the
// records an assertion is verified against).
func PasskeyCredentials(ctx context.Context, sqlDB *sql.DB, userID int64) ([]webauthn.Credential, error) {
	rows, err := sqlDB.QueryContext(ctx, `SELECT credential_id, public_key, attestation_format, aaguid, sign_count, transports, backup_eligible, backup_state
		FROM passkeys WHERE user_id = ? ORDER BY id`, userID)
	if err != nil {
		return nil, fmt.Errorf("load passkeys: %w", err)
	}
	defer rows.Close()
	var out []webauthn.Credential
	for rows.Next() {
		var c webauthn.Credential
		var transports string
		var count int64
		var be, bs int
		if err := rows.Scan(&c.ID, &c.PublicKey, &c.AttestationFormat, &c.Authenticator.AAGUID, &count, &transports, &be, &bs); err != nil {
			return nil, fmt.Errorf("scan passkey: %w", err)
		}
		c.Authenticator.SignCount = uint32(count)
		for _, t := range splitTransports(transports) {
			c.Transport = append(c.Transport, protocol.AuthenticatorTransport(t))
		}
		c.Flags = webauthn.CredentialFlags{UserPresent: true, UserVerified: true, BackupEligible: be != 0, BackupState: bs != 0}
		out = append(out, c)
	}
	return out, rows.Err()
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// transportList keeps the known transport names only (a client cannot
// store arbitrary text through them).
func transportList(ts []protocol.AuthenticatorTransport) string {
	var out []string
	for _, t := range ts {
		switch t {
		case protocol.USB, protocol.NFC, protocol.BLE, protocol.SmartCard, protocol.Hybrid, protocol.Internal:
			out = append(out, string(t))
		}
	}
	return strings.Join(out, ",")
}

// AddPasskey stores a verified credential under the user's label, audited
// passkey_added. The first passkey of an account that has no recovery codes
// issues a set (returned once; nil otherwise): a lost passkey is recovered
// with the password and a recovery code. ErrPasskeyExists, ErrPasskeyLimit,
// ErrPasskeyName.
func AddPasskey(ctx context.Context, sqlDB *sql.DB, userID int64, name string, c webauthn.Credential, at time.Time) (Passkey, []string, error) {
	name, err := CleanPasskeyName(name)
	if err != nil {
		return Passkey{}, nil, err
	}
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return Passkey{}, nil, fmt.Errorf("begin add passkey: %w", err)
	}
	defer tx.Rollback()
	n, err := CountPasskeys(ctx, tx, userID)
	if err != nil {
		return Passkey{}, nil, err
	}
	if n >= MaxPasskeys {
		return Passkey{}, nil, ErrPasskeyLimit
	}
	stamp := at.UTC().Format(time.RFC3339)
	format := c.AttestationFormat
	if format == "" {
		format = "none"
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO passkeys (user_id, credential_id, public_key, attestation_format, aaguid, sign_count, transports,
		backup_eligible, backup_state, name, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		userID, c.ID, c.PublicKey, format, c.Authenticator.AAGUID, int64(c.Authenticator.SignCount), transportList(c.Transport),
		boolInt(c.Flags.BackupEligible), boolInt(c.Flags.BackupState), name, stamp)
	if err != nil {
		if isUniqueViolation(err) {
			return Passkey{}, nil, ErrPasskeyExists
		}
		return Passkey{}, nil, fmt.Errorf("insert passkey: %w", err)
	}
	id, _ := res.LastInsertId()
	var codes []string
	var have int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM mfa_recovery_codes WHERE user_id = ?`, userID).Scan(&have); err != nil {
		return Passkey{}, nil, fmt.Errorf("count recovery codes: %w", err)
	}
	if have == 0 {
		var hashes []string
		codes, hashes = newRecoverySet()
		if err := replaceRecoveryCodes(ctx, tx, userID, hashes); err != nil {
			return Passkey{}, nil, err
		}
	}
	if err := Audit(ctx, tx, AuditEvent{Action: "passkey_added", ActorID: userID, TargetID: &userID, Detail: map[string]any{"passkeyId": id}}); err != nil {
		return Passkey{}, nil, err
	}
	if err := tx.Commit(); err != nil {
		return Passkey{}, nil, err
	}
	return Passkey{ID: id, Name: name, CreatedAt: stamp, Transports: splitTransports(transportList(c.Transport)), BackedUp: c.Flags.BackupState}, codes, nil
}

// RenamePasskey changes the label of one of the user's passkeys (audited
// passkey_renamed, without the name). ErrPasskeyNotFound for a passkey of
// anyone else.
func RenamePasskey(ctx context.Context, sqlDB *sql.DB, userID, id int64, name string) error {
	name, err := CleanPasskeyName(name)
	if err != nil {
		return err
	}
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `UPDATE passkeys SET name = ? WHERE id = ? AND user_id = ?`, name, id, userID)
	if err != nil {
		return fmt.Errorf("rename passkey: %w", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return ErrPasskeyNotFound
	}
	if err := Audit(ctx, tx, AuditEvent{Action: "passkey_renamed", ActorID: userID, TargetID: &userID, Detail: map[string]any{"passkeyId": id}}); err != nil {
		return err
	}
	return tx.Commit()
}

// RemovePasskey deletes one of the user's passkeys (audited
// passkey_removed). When it was the user's last second step (no passkey
// left and no authenticator) the recovery codes go too.
func RemovePasskey(ctx context.Context, sqlDB *sql.DB, userID, id int64) error {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `DELETE FROM passkeys WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return fmt.Errorf("remove passkey: %w", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return ErrPasskeyNotFound
	}
	if err := dropOrphanRecoveryCodes(ctx, tx, userID); err != nil {
		return err
	}
	if err := Audit(ctx, tx, AuditEvent{Action: "passkey_removed", ActorID: userID, TargetID: &userID, Detail: map[string]any{"passkeyId": id}}); err != nil {
		return err
	}
	return tx.Commit()
}

// dropOrphanRecoveryCodes deletes the recovery codes of a user who has
// neither an authenticator nor a passkey left.
func dropOrphanRecoveryCodes(ctx context.Context, tx *sql.Tx, userID int64) error {
	_, err := tx.ExecContext(ctx, `DELETE FROM mfa_recovery_codes WHERE user_id = ?1
		AND NOT EXISTS (SELECT 1 FROM passkeys WHERE user_id = ?1)
		AND NOT EXISTS (SELECT 1 FROM mfa_totp WHERE user_id = ?1 AND confirmed_at IS NOT NULL)`, userID)
	if err != nil {
		return fmt.Errorf("drop recovery codes: %w", err)
	}
	return nil
}

// RecordPasskeyUse stores what a verified assertion changed: the sign
// counter (never lowered), the backup state and the last use.
func RecordPasskeyUse(ctx context.Context, sqlDB *sql.DB, userID int64, c webauthn.Credential, at time.Time) error {
	_, err := sqlDB.ExecContext(ctx, `UPDATE passkeys SET sign_count = MAX(sign_count, ?), backup_state = ?, last_used_at = ?
		WHERE user_id = ? AND credential_id = ?`,
		int64(c.Authenticator.SignCount), boolInt(c.Flags.BackupState), at.UTC().Format(time.RFC3339), userID, c.ID)
	if err != nil {
		return fmt.Errorf("record passkey use: %w", err)
	}
	return nil
}

// removePasskeys deletes every passkey of the user (an administrator's
// two-step reset) and returns how many went.
func removePasskeys(ctx context.Context, ex dbx.Execer, userID int64) (int64, error) {
	res, err := ex.ExecContext(ctx, `DELETE FROM passkeys WHERE user_id = ?`, userID)
	if err != nil {
		return 0, fmt.Errorf("remove passkeys: %w", err)
	}
	n, _ := res.RowsAffected()
	return n, nil
}
