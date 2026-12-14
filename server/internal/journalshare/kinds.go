package journalshare

import (
	"context"
	"database/sql"
	"errors"

	"qinqin/internal/dbx"
	"qinqin/internal/safety"
)

// The reportable content kinds of journal sharing (#329's registry): a
// shared entry (its owner is the subject) and a comment, reply or peer
// correction (its author). A viewer who does not see the item gets
// ErrNotFound; the group is the one the viewer sees the share through (its
// group admins moderate it), else none (server administrators).
func init() {
	safety.RegisterKind(safety.ContentKind{Name: KindShare, Lookup: lookupShare})
	safety.RegisterKind(safety.ContentKind{Name: KindComment, Lookup: lookupComment})
}

func viewedThrough(ctx context.Context, q dbx.Querier, viewer, shareID int64) (owner int64, group *int64, err error) {
	err = q.QueryRowContext(ctx, `SELECT s.user_id FROM journal_shares s WHERE s.id = ?2 AND `+viewerSQL, viewer, shareID).Scan(&owner)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil, safety.ErrNotFound
	}
	if err != nil || owner == viewer {
		return owner, nil, err
	}
	var g int64
	err = q.QueryRowContext(ctx, `SELECT t.group_id FROM journal_share_targets t JOIN journal_shares s ON s.id = t.share_id
		JOIN group_members m ON m.group_id = t.group_id
		WHERE t.share_id = ? AND m.user_id = ? AND m.status = 'active' AND `+liveTargetSQL+`
		AND NOT EXISTS (SELECT 1 FROM journal_share_targets p WHERE p.share_id = t.share_id AND p.target_id = ?
			AND EXISTS (SELECT 1 FROM friends f WHERE f.user_id = s.user_id AND f.target_id = p.target_id))
		ORDER BY t.group_id LIMIT 1`, shareID, viewer, viewer).Scan(&g)
	if errors.Is(err, sql.ErrNoRows) {
		return owner, nil, nil
	}
	if err != nil {
		return 0, nil, err
	}
	return owner, &g, nil
}

func lookupShare(ctx context.Context, q dbx.Querier, viewer, id int64) (safety.Content, error) {
	owner, group, err := viewedThrough(ctx, q, viewer, id)
	if err != nil {
		return safety.Content{}, err
	}
	return safety.Content{Owner: owner, GroupID: group, Visible: true}, nil
}

func lookupComment(ctx context.Context, q dbx.Querier, viewer, id int64) (safety.Content, error) {
	var shareID, author int64
	err := q.QueryRowContext(ctx, `SELECT share_id, user_id FROM journal_share_comments WHERE id = ?`, id).Scan(&shareID, &author)
	if errors.Is(err, sql.ErrNoRows) {
		return safety.Content{}, safety.ErrNotFound
	}
	if err != nil {
		return safety.Content{}, err
	}
	_, group, err := viewedThrough(ctx, q, viewer, shareID)
	if err != nil {
		return safety.Content{}, err
	}
	return safety.Content{Owner: author, GroupID: group, Visible: true}, nil
}
