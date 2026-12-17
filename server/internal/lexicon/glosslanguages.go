package lexicon

import (
	"context"
	"fmt"
)

// hasGlossLanguageQuery reports whether a live server dictionary (not
// local: docs/contracts/yomitan/) is glossed in the bound primary subtag:
// the dictionaries the shared lists read (glossLists).
const hasGlossLanguageQuery = `SELECT EXISTS(SELECT 1 FROM dictionaries d
	WHERE d.deleted_at IS NULL AND d.scope = 'server' AND d.local = 0 AND ` + glossPrimary + ` = ?)`

// HasGlossLanguage reports whether a live server dictionary is glossed in
// primary (a primary subtag, lower case). A personal or group dictionary
// does not count: it never glosses a shared list, and a cache key or ETag
// keyed by the answer would tell an anonymous caller it exists.
func (s Store) HasGlossLanguage(ctx context.Context, primary string) (bool, error) {
	var has bool
	if err := s.DB.QueryRowContext(ctx, hasGlossLanguageQuery, primary).Scan(&has); err != nil {
		return false, fmt.Errorf("gloss language %q: %w", primary, err)
	}
	return has, nil
}
