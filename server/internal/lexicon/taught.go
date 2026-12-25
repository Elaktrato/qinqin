package lexicon

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"qinqin/internal/lang"
)

// taughtWordQuery is TaughtWordID's query: bestFormReadingQuery's, with the
// reading optional and the entries of the given varieties left out.
const taughtWordQuery = `
	SELECT e.id FROM forms f
	CROSS JOIN entries e ON e.id = f.entry_id
	WHERE f.text = ? AND f.deleted_at IS NULL
	  AND e.language = ? AND e.kind = 'word' AND e.deleted_at IS NULL` + localFilter + `
	  AND COALESCE(json_extract(e.attrs, '$.variety'), '') NOT IN (SELECT value FROM json_each(?))
	  AND (? = '' OR EXISTS (SELECT 1 FROM readings r
		WHERE r.entry_id = e.id AND r.deleted_at IS NULL AND (r.plain IN (?, ?) OR r.value = ?)))
	ORDER BY ` + searchOnlyLast + `, (e.uk = 1 AND e.pri > 0) DESC, e.pri DESC, e.id
	LIMIT 1`

// TaughtWordID is the first word entry with the written form (and the
// reading, compared like BestWordReadingID's, when one is given) whose attr
// variety is none of untaught, ranked like BestWordReadingID; ErrNotFound
// when there is none. A starter deck takes it when the row's best entry is
// of a variety the language does not teach (freq.Top).
func (s Store) TaughtWordID(ctx context.Context, language, form, reading string, untaught []string) (int64, error) {
	list, err := json.Marshal(untaught)
	if err != nil {
		return 0, err
	}
	p := lang.For(language)
	kana, toneless := p.NormalizeReading("kana", reading), p.NormalizeReading("pinyin", reading)
	var id int64
	err = s.DB.QueryRowContext(ctx, scoped(ctx, taughtWordQuery), form, language, s.NoLocal, string(list),
		reading, kana, toneless, reading).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("taught word %s: %w", language, err)
	}
	return id, nil
}
