package lexicon

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// KeyedWord is the live word entry of language with the entry key a
// dictionary gave it (ru-words: "<stressed form>|<part of speech>", #710),
// a server dictionary's, never a local file's (LocalKeyPrefix); ErrNotFound
// when there is none. Packs that attach to keyed words (a meaning pack, a
// sentences pack, #720) resolve through it before the form.
func (s Store) KeyedWord(ctx context.Context, language, key string) (*Entry, error) {
	id, err := s.KeyedWordID(ctx, language, key)
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}

// KeyedWordID is KeyedWord without loading the entry: the id of the live
// word entry with that key, or ErrNotFound. Bulk resolutions (the decks of
// a deck pack, #726) need only the ids.
func (s Store) KeyedWordID(ctx context.Context, language, key string) (int64, error) {
	if key == "" || strings.HasPrefix(key, LocalKeyPrefix) {
		return 0, ErrNotFound
	}
	var id int64
	err := s.DB.QueryRowContext(ctx, `SELECT id FROM entries WHERE language = ? AND kind = 'word' AND ext_key = ? AND deleted_at IS NULL`,
		strings.ToLower(language), key).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("keyed word %s: %w", language, err)
	}
	return id, nil
}
