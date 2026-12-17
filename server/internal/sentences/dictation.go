package sentences

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"qinqin/internal/dbx"
	"qinqin/internal/model"
)

// Sentence dictation (docs/contracts/dictation/): the sentences a learner
// saved (from a book, a video, a grammar lesson or a conversation) are the
// items of the Practice drill `sentence-dictation`. The server only lists
// them; playing, checking and the schedule are the client's.

// MaxDictationSentences is the most sentences the list gives (newest first).
const MaxDictationSentences = 500

// DictationSentence is one saved sentence of the list: the lowest id of the
// caller's own rows with that text (the drill's item), every entry it was
// saved for (oldest first), its text and translation, and where it was read
// (the newest row's source, absent when none has one).
type DictationSentence struct {
	ID          int64                 `json:"id"`
	EntryIDs    []int64               `json:"entryIds"`
	Text        string                `json:"text"`
	Translation string                `json:"translation"`
	Source      *model.SentenceSource `json:"source,omitempty"`
}

// SavedForDictation lists the caller's saved sentences of a language: their
// own sentences that an AI did not write, of active entries of the language.
// Rows with the same normalised text (one sentence saved for two words) are
// one sentence. Newest first (by the newest row of each text), at most
// MaxDictationSentences; never nil.
func SavedForDictation(ctx context.Context, q dbx.Querier, userID int64, language string) ([]DictationSentence, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT `+prefixed("s.", sentenceColumns)+`
		FROM sentences s JOIN entries e ON e.id = s.entry_id
		WHERE s.user_id = ? AND s.deleted_at IS NULL AND s.ai_provider = '' AND s.ai_model = ''
		  AND e.language = ? AND e.deleted_at IS NULL
		ORDER BY s.id`, userID, language)
	if err != nil {
		return nil, fmt.Errorf("saved sentences for dictation: %w", err)
	}
	defer rows.Close()
	type group struct {
		item   DictationSentence
		newest int64
	}
	byText := map[string]*group{}
	var order []*group
	for rows.Next() {
		s, err := scanSentence(rows)
		if err != nil {
			return nil, fmt.Errorf("saved sentences for dictation: %w", err)
		}
		text := NormalizeText(s.Hanzi)
		if text == "" {
			continue
		}
		g := byText[text]
		if g == nil {
			g = &group{item: DictationSentence{ID: s.ID, EntryIDs: []int64{}, Text: text}}
			byText[text] = g
			order = append(order, g)
		}
		g.newest = s.ID
		if !slices.Contains(g.item.EntryIDs, s.EntryID) {
			g.item.EntryIDs = append(g.item.EntryIDs, s.EntryID)
		}
		if s.Translation != "" {
			g.item.Translation = s.Translation
		}
		if s.Source != nil {
			g.item.Source = s.Source
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("saved sentences for dictation: %w", err)
	}
	slices.SortStableFunc(order, func(a, b *group) int {
		switch {
		case a.newest > b.newest:
			return -1
		case a.newest < b.newest:
			return 1
		}
		return 0
	})
	out := make([]DictationSentence, 0, min(len(order), MaxDictationSentences))
	for _, g := range order[:min(len(order), MaxDictationSentences)] {
		out = append(out, g.item)
	}
	return out, nil
}

// prefixed qualifies every column of a column list with a table alias.
func prefixed(alias, columns string) string {
	parts := strings.Split(columns, ",")
	for i, p := range parts {
		parts[i] = alias + strings.TrimSpace(p)
	}
	return strings.Join(parts, ", ")
}
