package lexicon

import (
	"context"
	"fmt"
	"strings"
)

// glossVersionQuery is the version of the dictionaries table: any insert,
// update, soft or hard delete changes it (the table is a few rows).
const glossVersionQuery = `SELECT COALESCE(MAX(updated_at), '') || '/' || COALESCE(MAX(id), 0) || '/' || COUNT(*) FROM dictionaries`

// glossLanguagesQuery is the version (glossVersionQuery) and the primary
// subtags of the live dictionaries' gloss languages, comma separated.
const glossLanguagesQuery = `
	SELECT
		(` + glossVersionQuery + `),
		(SELECT COALESCE(group_concat(DISTINCT ` + glossPrimary + `), '') FROM dictionaries d WHERE d.deleted_at IS NULL)`

// GlossLanguagesVersion returns a value that changes on every write to the
// dictionaries table, in one cheap read: a caller keeps GlossLanguages
// under it. Stamps have second resolution, as CharactersVersion's.
func (s Store) GlossLanguagesVersion(ctx context.Context) (string, error) {
	var v string
	if err := s.DB.QueryRowContext(ctx, glossVersionQuery).Scan(&v); err != nil {
		return "", fmt.Errorf("gloss languages version: %w", err)
	}
	return v, nil
}

// GlossLanguages returns the primary subtags (lower case) of the gloss
// languages of the live dictionaries, local ones included, and the
// GlossLanguagesVersion they were read at.
func (s Store) GlossLanguages(ctx context.Context) (map[string]bool, string, error) {
	var version, list string
	if err := s.DB.QueryRowContext(ctx, glossLanguagesQuery).Scan(&version, &list); err != nil {
		return nil, "", fmt.Errorf("gloss languages: %w", err)
	}
	out := map[string]bool{}
	for l := range strings.SplitSeq(list, ",") {
		if l != "" {
			out[l] = true
		}
	}
	return out, version, nil
}
