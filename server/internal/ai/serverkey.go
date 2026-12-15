package ai

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"qinqin/internal/secretbox"
)

// The server's own key (#342, docs/contracts/ai-server/): one provider key
// the administrator stores, sealed with QINQIN_SECRET like a user's key.
// Members whose groups allow aiServerKey and who have no key of their own
// send their requests with it, within their monthly budget (aibudget).

// ServerKeyAAD binds the server key to a built-in provider.
func ServerKeyAAD(provider string) string {
	return "qinqin/ai_server_key/v1|provider=" + provider
}

// ServerKeyAADCustom binds the server key to a custom endpoint and its
// normalised base URL, so repointing base_url cannot deliver it elsewhere.
func ServerKeyAADCustom(provider, baseURL string) string {
	return fmt.Sprintf("qinqin/ai_server_key/v2|provider=%s|base=%s", provider, baseURL)
}

// ServerKeyInfo is what the API shows about the server key: never the key.
type ServerKeyInfo struct {
	Provider   string     `json:"provider"`
	Hint       string     `json:"hint"`
	Model      string     `json:"model"`
	State      KeyState   `json:"state"`
	CreatedAt  time.Time  `json:"createdAt"`
	UpdatedAt  time.Time  `json:"updatedAt"`
	LastUsedAt *time.Time `json:"lastUsedAt,omitempty"`
}

// ServerKeyStore keeps the server key (table ai_server_key, one row).
type ServerKeyStore struct {
	DB                *sql.DB
	Current, Previous *Sealer
	Now               func() time.Time
	// AADFor returns the additional data the key is sealed under. Nil means
	// ServerKeyAAD (built-in providers only). An error leaves the key
	// undecryptable.
	AADFor func(provider string) (string, error)
}

func (k *ServerKeyStore) now() time.Time {
	if k.Now != nil {
		return k.Now().UTC()
	}
	return time.Now().UTC()
}

func (k *ServerKeyStore) aad(provider string) (string, error) {
	if k.AADFor == nil {
		return ServerKeyAAD(provider), nil
	}
	return k.AADFor(provider)
}

type serverKeyRow struct {
	provider, fp, hint, model, created, updated string
	ct, nonce                                   []byte
	lastUsed                                    sql.NullString
}

func (k *ServerKeyStore) row(ctx context.Context) (serverKeyRow, error) {
	var r serverKeyRow
	err := k.DB.QueryRowContext(ctx, `SELECT provider, ciphertext, nonce, secret_fp, hint, model, created_at, updated_at, last_used_at
		FROM ai_server_key WHERE id = 1`).Scan(&r.provider, &r.ct, &r.nonce, &r.fp, &r.hint, &r.model, &r.created, &r.updated, &r.lastUsed)
	if errors.Is(err, sql.ErrNoRows) {
		return r, ErrNoKey
	}
	return r, err
}

func (k *ServerKeyStore) open(r serverKeyRow) ([]byte, error) {
	aad, err := k.aad(r.provider)
	if err != nil {
		return nil, ErrKeyUndecryptable
	}
	for _, s := range []*Sealer{k.Current, k.Previous} {
		if s != nil && s.Fingerprint() == r.fp {
			plain, err := s.Open(r.ct, r.nonce, aad)
			if err != nil {
				return nil, ErrKeyUndecryptable
			}
			return plain, nil
		}
	}
	return nil, ErrKeyUndecryptable
}

// Info describes the server key without exposing it; ErrNoKey when none is
// stored.
func (k *ServerKeyStore) Info(ctx context.Context) (*ServerKeyInfo, error) {
	r, err := k.row(ctx)
	if err != nil {
		return nil, err
	}
	info := ServerKeyInfo{Provider: r.provider, Hint: r.hint, Model: r.model, State: KeyOK}
	if _, err := k.open(r); err != nil {
		info.State = KeyUndecryptable
	}
	info.CreatedAt, _ = time.Parse(time.RFC3339, r.created)
	info.UpdatedAt, _ = time.Parse(time.RFC3339, r.updated)
	if r.lastUsed.Valid {
		if t, err := time.Parse(time.RFC3339, r.lastUsed.String); err == nil {
			info.LastUsedAt = &t
		}
	}
	return &info, nil
}

// Put stores or replaces the server key, sealed under the current secret.
// The model must be a valid model id.
func (k *ServerKeyStore) Put(ctx context.Context, provider, apiKey, model string, opt PutOptions) error {
	apiKey = strings.TrimSpace(apiKey)
	switch {
	case apiKey == "" && !opt.AllowEmptyKey:
		return errors.New("ai: empty key")
	case provider == "":
		return errors.New("ai: empty provider")
	case !ValidModelID(model):
		return errors.New("ai: invalid model")
	case k.Current == nil:
		return errors.New("ai: no usable QINQIN_SECRET")
	}
	aad, err := k.aad(provider)
	if err != nil {
		return err
	}
	ct, nonce, err := k.Current.Seal([]byte(apiKey), aad)
	if err != nil {
		return err
	}
	now := stamp(k.now())
	tx, err := k.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `INSERT INTO ai_server_key (id, provider, ciphertext, nonce, secret_fp, hint, model, created_at, updated_at)
		VALUES (1, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET provider = excluded.provider, ciphertext = excluded.ciphertext, nonce = excluded.nonce,
			secret_fp = excluded.secret_fp, hint = excluded.hint, model = excluded.model, updated_at = excluded.updated_at, last_used_at = NULL`,
		provider, ct, nonce, k.Current.Fingerprint(), hintOf(apiKey), model, now, now); err != nil {
		return err
	}
	// As KeyStore.Put: an endpoint deleted or repointed since the key was
	// sealed must not leave a wrongly bound row behind.
	again, err := k.aad(provider)
	if err != nil || again != aad {
		return fmt.Errorf("ai: provider %q changed while the key was stored", provider)
	}
	return tx.Commit()
}

// SetModel changes the server key's model; ErrNoKey when none is stored.
func (k *ServerKeyStore) SetModel(ctx context.Context, model string) error {
	if !ValidModelID(model) {
		return errors.New("ai: invalid model")
	}
	res, err := k.DB.ExecContext(ctx, `UPDATE ai_server_key SET model = ?, updated_at = ? WHERE id = 1`, model, stamp(k.now()))
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNoKey
	}
	return nil
}

// Credentials decrypts the server key for a provider call and stamps
// last_used_at. It answers the provider id beside them; BaseURL is left for
// the caller.
func (k *ServerKeyStore) Credentials(ctx context.Context) (Credentials, string, error) {
	r, err := k.row(ctx)
	if err != nil {
		return Credentials{}, "", err
	}
	plain, err := k.open(r)
	if err != nil {
		return Credentials{}, "", err
	}
	if _, err := k.DB.ExecContext(ctx, `UPDATE ai_server_key SET last_used_at = ? WHERE id = 1`, stamp(k.now())); err != nil {
		return Credentials{}, "", err
	}
	return Credentials{APIKey: string(plain), Model: r.model}, r.provider, nil
}

// Delete removes the server key; deleting nothing is fine.
func (k *ServerKeyStore) Delete(ctx context.Context) error {
	_, err := k.DB.ExecContext(ctx, `DELETE FROM ai_server_key`)
	return err
}

// Rotate re-seals the server key under Current when Previous sealed it and
// answers how many it moved (0 or 1).
func (k *ServerKeyStore) Rotate(ctx context.Context) (int, error) {
	rot := secretbox.Rotator{Current: k.Current, Previous: k.Previous}
	if !rot.Active() {
		return 0, nil
	}
	tx, err := k.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	n, err := rot.Rotate(ctx, tx, secretbox.Column{
		Table: "ai_server_key", Keys: []string{"id", "provider"}, Ct: "ciphertext", Nonce: "nonce", FP: "secret_fp",
		AAD: func(keys []any) (string, error) {
			provider, _ := keys[1].(string)
			return k.aad(provider)
		}})
	if err != nil {
		return 0, err
	}
	return n, tx.Commit()
}
