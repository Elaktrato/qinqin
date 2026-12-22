package study

import (
	"context"

	"qinqin/internal/dbx"
)

// CardsByLanguage counts the live study cards of every user per workspace
// language (numbers only, never whose): what Server admin → Packs shows
// beside a language before its packs are removed.
func CardsByLanguage(ctx context.Context, q dbx.Querier) (map[string]int, error) {
	rs, err := q.QueryContext(ctx, `
		SELECT w.language, COUNT(*) FROM study_cards c JOIN workspaces w ON w.id = c.workspace_id
		WHERE c.deleted_at IS NULL GROUP BY w.language`)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	out := map[string]int{}
	for rs.Next() {
		var code string
		var n int
		if err := rs.Scan(&code, &n); err != nil {
			return nil, err
		}
		out[code] = n
	}
	return out, rs.Err()
}
