package libraryshare

import (
	"context"
	"database/sql"
	"errors"

	"qinqin/internal/dbx"
	"qinqin/internal/library"
	"qinqin/internal/safety"
)

// KindBook is the reportable content kind of a shared book (#329's
// registry; the original's id, its owner the subject). A viewer who does not
// see it gets ErrNotFound; the group is one the viewer sees it through (its
// group admins moderate it), else none (server administrators).
const KindBook = library.KindBook

func init() {
	safety.RegisterKind(safety.ContentKind{Name: KindBook, Lookup: lookupBook})
}

func lookupBook(ctx context.Context, q dbx.Querier, viewer, id int64) (safety.Content, error) {
	var owner int64
	err := q.QueryRowContext(ctx, `SELECT o.user_id FROM library_books o WHERE o.id = ?2 AND o.source <> '`+library.SourceShared+`'
		AND EXISTS (SELECT 1 FROM library_shares WHERE book_id = o.id)
		AND (o.user_id = ?1 OR `+library.SharedWithSQL("o", "?1")+`)`, viewer, id).Scan(&owner)
	if errors.Is(err, sql.ErrNoRows) {
		return safety.Content{}, safety.ErrNotFound
	}
	if err != nil {
		return safety.Content{}, err
	}
	if owner == viewer {
		return safety.Content{Owner: owner, Visible: true}, nil
	}
	var g int64
	err = q.QueryRowContext(ctx, `SELECT ls.group_id FROM library_shares ls JOIN group_members m ON m.group_id = ls.group_id
		WHERE ls.book_id = ? AND m.user_id = ? AND m.status = 'active' ORDER BY ls.group_id LIMIT 1`, id, viewer).Scan(&g)
	if errors.Is(err, sql.ErrNoRows) {
		return safety.Content{Owner: owner, Visible: true}, nil
	}
	if err != nil {
		return safety.Content{}, err
	}
	return safety.Content{Owner: owner, GroupID: &g, Visible: true}, nil
}
