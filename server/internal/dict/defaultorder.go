package dict

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"qinqin/internal/auth"
	"qinqin/internal/dbx"
	"qinqin/internal/pack"
)

// defaultOrderKey is the server_meta key of the administrator's default
// dictionary order: a JSON object of study language → server dictionary
// pack ids, first answers first. Pack ids (not row ids), so a reinstall or
// an update keeps its place.
const defaultOrderKey = "dictionary_default_order"

// MaxDefaultOrder is the most dictionaries one language's default order names.
const MaxDefaultOrder = 200

// ErrNotServerDictionary refuses a default order naming a dictionary that
// is not an installed server dictionary of the language.
var ErrNotServerDictionary = errors.New("dict: not an installed server dictionary of the language")

// DefaultOrder reads the administrator's default order: per study
// language, the server dictionaries' pack ids in order. Never nil; a
// malformed value reads as none.
func DefaultOrder(ctx context.Context, q dbx.Querier) (map[string][]string, error) {
	out := map[string][]string{}
	var v string
	err := q.QueryRowContext(ctx, `SELECT value FROM server_meta WHERE key = ?`, defaultOrderKey).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	if json.Unmarshal([]byte(v), &out) != nil || out == nil {
		return map[string][]string{}, nil
	}
	return out, nil
}

// DefaultRanks gives each installed server dictionary in list its place in
// the default order of its language (1 first), keyed by row id; a
// dictionary the order does not name, and any group or personal one, has
// none.
func DefaultRanks(order map[string][]string, list []Installed) map[int64]int {
	ranks := map[int64]int{}
	for _, d := range list {
		if d.Scope != pack.ScopeServer {
			continue
		}
		if i := slices.Index(order[d.Language], d.PackID); i >= 0 {
			ranks[d.ID] = i + 1
		}
	}
	return ranks
}

// SetDefaultOrder replaces the default order of one study language with
// ids (row ids of its installed server dictionaries, first answers first;
// empty clears it) for administrator actorID, and reports whether it
// changed. A change is audited settings_changed (field
// "dictionaryDefaultOrder", language) in the same transaction; the same
// order again writes nothing.
func SetDefaultOrder(ctx context.Context, db *sql.DB, language string, ids []int64, actorID int64) (bool, error) {
	if language == "" || len(ids) > MaxDefaultOrder {
		return false, ErrNotServerDictionary
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	packIDs := make([]string, 0, len(ids))
	for _, id := range ids {
		var packID string
		err := tx.QueryRowContext(ctx, `SELECT pack_id FROM dictionaries
			WHERE id = ? AND deleted_at IS NULL AND scope = ? AND language = ?`, id, pack.ScopeServer, language).Scan(&packID)
		if errors.Is(err, sql.ErrNoRows) {
			return false, ErrNotServerDictionary
		}
		if err != nil {
			return false, err
		}
		if slices.Contains(packIDs, packID) {
			return false, ErrNotServerDictionary
		}
		packIDs = append(packIDs, packID)
	}
	order, err := DefaultOrder(ctx, tx)
	if err != nil {
		return false, err
	}
	if slices.Equal(order[language], packIDs) {
		return false, nil
	}
	if len(packIDs) == 0 {
		delete(order, language)
	} else {
		order[language] = packIDs
	}
	b, err := json.Marshal(order)
	if err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO server_meta (key, value) VALUES (?, ?)
		ON CONFLICT (key) DO UPDATE SET value = excluded.value`, defaultOrderKey, string(b)); err != nil {
		return false, fmt.Errorf("dict: store default order: %w", err)
	}
	if err := auth.Audit(ctx, tx, auth.AuditEvent{Action: "settings_changed", ActorID: actorID,
		Detail: map[string]any{"field": "dictionaryDefaultOrder", "language": language}}); err != nil {
		return false, err
	}
	return true, tx.Commit()
}
