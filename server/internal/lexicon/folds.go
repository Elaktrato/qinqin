package lexicon

import (
	"context"
	"fmt"
	"strings"

	"qinqin/internal/lang"
	"qinqin/internal/pack"
)

// SpellingsByFold returns the written forms of language's live entries whose
// search key (lang.FormFold) is text's: farmácia for farmacia, lírio for
// lirio. Each once, in text order, at most limit. None in a language whose
// profile does not fold diacritics (its forms have no key). The Reader's
// older-spelling lookup asks it (lookup.Parts, #752). It reads only the
// dictionaries the viewer may see (pack.LocalEntryCondition, #318).
func (s Store) SpellingsByFold(ctx context.Context, language, text string, limit int) ([]string, error) {
	fold := lang.FormFold(language, text)
	if fold == "" || limit <= 0 {
		return nil, nil
	}
	rows, err := s.DB.QueryContext(ctx, `
		SELECT DISTINCT f.text FROM forms f
		CROSS JOIN entries e ON e.id = f.entry_id
		WHERE f.fold = ? AND f.fold != '' AND f.deleted_at IS NULL
		  AND e.language = ? AND e.deleted_at IS NULL`+pack.LocalEntryCondition(ctx, "e")+`
		ORDER BY f.text LIMIT ?`, fold, strings.ToLower(language), limit)
	if err != nil {
		return nil, fmt.Errorf("spellings by fold: %w", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, fmt.Errorf("spellings by fold: %w", err)
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
