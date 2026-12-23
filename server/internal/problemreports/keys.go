package problemreports

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"qinqin/internal/randx"
)

// Reader keys: a key an administrator makes for a program of their choice (an AI that turns reports into GitHub
// issues) so it can list the reports and mark them filed or closed, and nothing else. It is not an account's
// credential: personal access tokens have no admin scope on purpose (auth.ScopeRead, auth.ScopeWrite). The key is
// shown once; the server keeps its SHA-256 and its first characters as a hint.

// KeyPrefix starts every reader key.
const KeyPrefix = "qq_prk_"

const (
	keyHexLen  = 64
	keyHintLen = 6
	// MaxKeys is how many reader keys the server holds.
	MaxKeys = 5
	// MaxKeyName is the longest name of a key, in characters.
	MaxKeyName = 60
)

// ReaderKeyInfo is a reader key as the administrators see it, never the key itself.
type ReaderKeyInfo struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	Hint       string  `json:"hint"`
	CreatedAt  string  `json:"createdAt"`
	LastUsedAt *string `json:"lastUsedAt"`
}

// IsKeyShaped reports whether s has the form of a reader key.
func IsKeyShaped(s string) bool {
	if len(s) != len(KeyPrefix)+keyHexLen || !strings.HasPrefix(s, KeyPrefix) {
		return false
	}
	for _, c := range s[len(KeyPrefix):] {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

func hashKey(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// CreateKey makes a reader key named name; the key is in the answer only. ErrLimit when the server holds MaxKeys.
func (s *Store) CreateKey(ctx context.Context, adminID int64, name string) (string, ReaderKeyInfo, error) {
	name, err := cleanText("the name", name, MaxKeyName, false)
	if err != nil {
		return "", ReaderKeyInfo{}, err
	}
	if name == "" {
		return "", ReaderKeyInfo{}, bad("the name is empty")
	}
	key := KeyPrefix + randx.Hex(keyHexLen/2)
	info := ReaderKeyInfo{Name: name, Hint: key[len(KeyPrefix) : len(KeyPrefix)+keyHintLen], CreatedAt: s.stamp()}
	err = inTx(ctx, s.DB, func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM problem_report_keys`).Scan(&n); err != nil {
			return fmt.Errorf("count reader keys: %w", err)
		}
		if n >= MaxKeys {
			return ErrLimit
		}
		var by any // 0: made by the server itself (a test, a command)
		if adminID != 0 {
			by = adminID
		}
		res, err := tx.ExecContext(ctx, `
			INSERT INTO problem_report_keys (name, key_hash, hint, created_by, created_at) VALUES (?, ?, ?, ?, ?)`,
			info.Name, hashKey(key), info.Hint, by, info.CreatedAt)
		if err != nil {
			return fmt.Errorf("store reader key: %w", err)
		}
		if info.ID, err = res.LastInsertId(); err != nil {
			return fmt.Errorf("reader key id: %w", err)
		}
		return audit(ctx, tx, "problem_report_key_created", Actor{UserID: adminID}, map[string]any{"keyId": info.ID})
	})
	if err != nil {
		return "", ReaderKeyInfo{}, err
	}
	return key, info, nil
}

// Keys lists the reader keys, oldest first.
func (s *Store) Keys(ctx context.Context) ([]ReaderKeyInfo, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT id, name, hint, created_at, last_used_at FROM problem_report_keys ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("read reader keys: %w", err)
	}
	defer rows.Close()
	list := []ReaderKeyInfo{}
	for rows.Next() {
		var k ReaderKeyInfo
		if err := rows.Scan(&k.ID, &k.Name, &k.Hint, &k.CreatedAt, &k.LastUsedAt); err != nil {
			return nil, fmt.Errorf("read reader key: %w", err)
		}
		list = append(list, k)
	}
	return list, rows.Err()
}

// RevokeKey deletes reader key id at once.
func (s *Store) RevokeKey(ctx context.Context, adminID, id int64) error {
	return inTx(ctx, s.DB, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM problem_report_keys WHERE id = ?`, id)
		if err != nil {
			return fmt.Errorf("revoke reader key: %w", err)
		}
		if n, err := res.RowsAffected(); err != nil {
			return fmt.Errorf("revoke reader key: %w", err)
		} else if n == 0 {
			return ErrNotFound
		}
		return audit(ctx, tx, "problem_report_key_revoked", Actor{UserID: adminID}, map[string]any{"keyId": id})
	})
}

// Authenticate resolves a reader key to its id and records its use; ErrNotFound for a key of the wrong form, one
// the server does not hold, or one whose maker is no longer an active administrator (demoted, disabled or
// deleted). There is one lookup, on the hash of the presented string.
func (s *Store) Authenticate(ctx context.Context, raw string) (int64, error) {
	if !IsKeyShaped(raw) {
		return 0, ErrNotFound
	}
	var id int64
	err := s.DB.QueryRowContext(ctx, `
		UPDATE problem_report_keys SET last_used_at = ? WHERE key_hash = ?
		  AND EXISTS (SELECT 1 FROM users u WHERE u.id = problem_report_keys.created_by
		              AND u.admin = 1 AND u.disabled_at IS NULL)
		RETURNING id`, s.stamp(), hashKey(raw)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("check reader key: %w", err)
	}
	return id, nil
}
