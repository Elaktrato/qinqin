// Package speech is the natural voice on the server (docs/contracts/speech/):
// for now the administrator's switch "Offer the natural voice"; the speech
// service (front ends, cache, limits) joins it in later tasks. The sidecar
// process is speech/engine.
package speech

import (
	"context"
	"database/sql"
	"errors"

	"qinqin/internal/dbx"
)

// enabledKey is the server_meta key of the administrator's switch.
const enabledKey = "speech_enabled"

// Enabled reads the switch "Offer the natural voice" (Server admin →
// Speech). It is on unless an administrator switched it off
// (docs/contracts/speech/fetch.json, speech: "default on"): nothing is
// offered anyway until a pack is installed and the engine is present.
func Enabled(ctx context.Context, q dbx.Querier) (bool, error) {
	var v string
	err := q.QueryRowContext(ctx, `SELECT value FROM server_meta WHERE key = ?`, enabledKey).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return v != "off", nil
}

// SetEnabled sets the switch.
func SetEnabled(ctx context.Context, ex dbx.Execer, on bool) error {
	v := "off"
	if on {
		v = "on"
	}
	_, err := ex.ExecContext(ctx, `INSERT INTO server_meta (key, value) VALUES (?, ?) ON CONFLICT (key) DO UPDATE SET value = excluded.value`, enabledKey, v)
	return err
}
