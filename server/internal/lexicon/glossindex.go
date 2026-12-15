package lexicon

import (
	"context"
	"database/sql"
	"fmt"
)

// IndexGlosses adds the queued senses to the gloss search index
// (sense_glosses_fts, migration 129) in one statement and empties the
// queue. A new sense is queued, not indexed, by its insert (FTS5 writes a
// segment per statement, so a pack import of a quarter million senses
// would otherwise spend most of its time merging them); search reads the
// queue beside the index, so a queued sense is found at once and this
// only keeps the queue short. A writer of senses calls it once, after its
// last sense, inside its transaction. With nothing queued it writes
// nothing. Never write senses with REPLACE (INSERT OR REPLACE, REPLACE
// INTO): the row it replaces leaves without its delete trigger, so the
// index would keep it and gain the id a second time.
func IndexGlosses(ctx context.Context, tx *sql.Tx) error {
	for _, q := range []string{
		`INSERT INTO sense_glosses_fts (rowid, glosses)
		 SELECT s.id, s.glosses FROM sense_glosses_pending p JOIN senses s ON s.id = p.id`,
		`DELETE FROM sense_glosses_pending`,
	} {
		if _, err := tx.ExecContext(ctx, q); err != nil {
			return fmt.Errorf("index glosses: %w", err)
		}
	}
	return nil
}
