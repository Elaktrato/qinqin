package journal

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"qinqin/internal/dbx"
)

// The journal side of the watch-out line (#375,
// docs/contracts/journal/watch-out.json): the grammar mistakes of the current
// reviews of one workspace. Nothing is stored: the line is computed on read,
// so it follows an entry delete, a new review, a "not a mistake" mark, a
// workspace delete and an account delete by construction.

// WatchOutItems is the most corrections one watch-out answer lists.
const WatchOutItems = 3

// GrammarMistake is a correction of an entry's current review that takes
// part in the watch-out line, with the entry it belongs to.
type GrammarMistake struct {
	EntryID      string `json:"entryId"`
	Date         string `json:"date"`
	Title        string `json:"title"`
	AnnotationID string `json:"annotationId"`
	Quote        string `json:"quote"`
	Correction   string `json:"correction"`
}

// CountsForWatchOut reports whether an annotation takes part: a mistake (a
// stored kind other than "suggestion" reads as one, as every client reads
// it) of the category grammar (trimmed, case-folded) that the learner has not
// marked "not a mistake" (notMistakes of the review's follow-ups).
func CountsForWatchOut(a Annotation, notMistakes []string) bool {
	return a.Kind != "suggestion" && strings.EqualFold(strings.TrimSpace(a.Category), "grammar") && !slices.Contains(notMistakes, a.ID)
}

// GrammarMistakes returns the corrections of the workspace's entries that
// count (CountsForWatchOut), newest entry first (the entry list's order),
// then in the review's order; never nil.
func GrammarMistakes(ctx context.Context, q dbx.Execer, userID, workspaceID int64) ([]GrammarMistake, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT e.id, e.date, e.title, r.annotations, r.created_at, COALESCE(f.not_mistakes, '[]'), COALESCE(f.review_at, '')
		FROM journal_entries e
		JOIN journal_reviews r ON r.user_id = e.user_id AND r.workspace_id = e.workspace_id AND r.entry_id = e.id
		LEFT JOIN journal_followups f ON f.user_id = e.user_id AND f.workspace_id = e.workspace_id AND f.source = ? AND f.source_id = e.id
		WHERE e.user_id = ? AND e.workspace_id = ?
		ORDER BY e.date DESC, e.updated_at DESC, e.id`, SourceEntry, userID, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("journal: grammar mistakes: %w", err)
	}
	defer rows.Close()
	out := []GrammarMistake{}
	for rows.Next() {
		var id, date, title, annotations, reviewAt, marks, marksAt string
		if err := rows.Scan(&id, &date, &title, &annotations, &reviewAt, &marks, &marksAt); err != nil {
			return nil, fmt.Errorf("journal: grammar mistakes: %w", err)
		}
		var anns []Annotation
		if err := json.Unmarshal([]byte(annotations), &anns); err != nil {
			return nil, fmt.Errorf("journal: decode review: %w", err)
		}
		var notMistakes []string
		// The marks belong to the review they were made on (followups.go).
		if marksAt == reviewAt {
			if err := json.Unmarshal([]byte(marks), &notMistakes); err != nil {
				return nil, fmt.Errorf("journal: decode follow-ups: %w", err)
			}
		}
		for _, a := range anns {
			if CountsForWatchOut(a, notMistakes) {
				out = append(out, GrammarMistake{EntryID: id, Date: date, Title: title, AnnotationID: a.ID, Quote: a.Quote, Correction: a.Correction})
			}
		}
	}
	return out, rows.Err()
}
