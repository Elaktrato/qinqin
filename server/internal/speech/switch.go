package speech

import (
	"context"
	"database/sql"
	"errors"

	"qinqin/internal/auth"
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

// SetEnabled sets the switch for administrator actorID and reports
// whether it changed. A change is audited settings_changed (field "speech",
// enabled) in the same transaction (#583); setting the value it already
// has writes nothing.
func SetEnabled(ctx context.Context, db *sql.DB, on bool, actorID int64) (bool, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	was, err := Enabled(ctx, tx)
	if err != nil {
		return false, err
	}
	if was == on {
		return false, nil
	}
	v := "off"
	if on {
		v = "on"
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO server_meta (key, value) VALUES (?, ?) ON CONFLICT (key) DO UPDATE SET value = excluded.value`, enabledKey, v); err != nil {
		return false, err
	}
	if err := auth.Audit(ctx, tx, auth.AuditEvent{Action: "settings_changed", ActorID: actorID,
		Detail: map[string]any{"field": "speech", "enabled": on}}); err != nil {
		return false, err
	}
	return true, tx.Commit()
}
