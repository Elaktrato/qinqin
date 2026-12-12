package speechpack

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"qinqin/internal/dbx"
)

// State is the state of the live speech pack packID: StateReady or
// StateFilesMissing, or "" when none is installed.
func State(ctx context.Context, q dbx.Querier, packID string) (string, error) {
	var state string
	err := q.QueryRowContext(ctx, `SELECT state FROM speech_packs WHERE pack_id = ? AND deleted_at IS NULL`, packID).Scan(&state)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("speech pack %s: %w", packID, err)
	}
	return state, nil
}

// ReadyLanguages are the languages that have a live speech pack whose files
// are there (StateReady).
func ReadyLanguages(ctx context.Context, q dbx.Querier) (map[string]bool, error) {
	rows, err := q.QueryContext(ctx, `SELECT DISTINCT language FROM speech_packs WHERE state = ? AND deleted_at IS NULL`, StateReady)
	if err != nil {
		return nil, fmt.Errorf("speech pack languages: %w", err)
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var lang string
		if err := rows.Scan(&lang); err != nil {
			return nil, fmt.Errorf("speech pack languages: %w", err)
		}
		out[lang] = true
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("speech pack languages: %w", err)
	}
	return out, nil
}
