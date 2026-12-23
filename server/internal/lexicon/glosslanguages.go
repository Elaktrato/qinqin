package lexicon

import (
	"context"
	"fmt"
)

// hasGlossLanguageQuery reports whether a live server dictionary is glossed
// in the second bound primary subtag; the first bound value says whether a
// local server dictionary (docs/contracts/yomitan/) counts.
const hasGlossLanguageQuery = `SELECT EXISTS(SELECT 1 FROM dictionaries d
	WHERE d.deleted_at IS NULL AND d.scope = 'server' AND (? OR d.local = 0) AND ` + glossPrimary + ` = ?)`

// HasGlossLanguage reports whether a live server dictionary is glossed in
// primary (a primary subtag, lower case). includeLocal counts the local
// server dictionaries too: every signed-in caller sees them (a starter or
// frequency deck), an anonymous one does not (the character list, which
// reads only the dictionaries that are not local: glossLists). A personal
// or group dictionary never counts: it is not part of an answer shared by
// every user, so a cache key or ETag keyed by the result does not depend
// on one.
func (s Store) HasGlossLanguage(ctx context.Context, primary string, includeLocal bool) (bool, error) {
	var has bool
	if err := s.DB.QueryRowContext(ctx, hasGlossLanguageQuery, includeLocal, primary).Scan(&has); err != nil {
		return false, fmt.Errorf("gloss language %q: %w", primary, err)
	}
	return has, nil
}
