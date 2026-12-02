package dict

import (
	"context"
	"database/sql"
	"errors"

	"qinqin/internal/pack"
)

// ErrNoMedia reports a picture a live dictionary does not hold.
var ErrNoMedia = errors.New("dict: no such picture")

// Media returns a picture of the structured content of the live
// dictionary id (docs/contracts/yomitan/): its media type and bytes, or
// ErrNoMedia. A dictionary outside ctx's viewer's scope has none (#318).
func Media(ctx context.Context, sqlDB *sql.DB, id int64, path string) (mime string, data []byte, err error) {
	err = sqlDB.QueryRowContext(ctx, `
		SELECT m.mime, m.data FROM dictionary_media m
		JOIN dictionaries d ON d.id = m.dictionary_id AND d.deleted_at IS NULL`+pack.LocalCondition(ctx, "d")+`
		WHERE m.dictionary_id = ? AND m.path = ?`, id, path).Scan(&mime, &data)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, ErrNoMedia
	}
	return mime, data, err
}
