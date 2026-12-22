package grammar

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"qinqin/internal/lexicon"
)

// Key words (docs/contracts/grammar/README.md, "Key words"): a lesson's
// optional `words` name the dictionary words its grammar point is about.
// They link a word's entry page to the lesson (LessonsNaming) and, once
// the point is learned, keep the word's word salad and cloze cards from
// being made (LearnedWords, read by the study eligibility).

// WordLesson is a lesson that names a word among its key words.
type WordLesson struct {
	// Point is the grammar point, "<packId>:<lessonId>": of the pack the
	// lesson's pack translates when it names one (translationOf, #766),
	// so the same lesson in two explanation languages shares its point.
	Point  string `json:"point"`
	Pack   string `json:"pack"`
	Lesson string `json:"lesson"`
	Title  string `json:"title"`
	// Level is the lesson's level id in its pack.
	Level string `json:"level"`
	// GlossLanguage is the language the pack explains its lessons in (#766).
	GlossLanguage string `json:"glossLanguage"`
}

// KeyWordEntry returns the dictionary entry a key word names: the best
// word entry for it (lexicon.Store.BestWord), the one the lesson page
// links. A spelling shared by other words (地 dì "ground" beside the
// particle 地 de) names only that entry. ok is false when no entry has it.
func KeyWordEntry(ctx context.Context, sqlDB *sql.DB, language, word string) (id int64, ok bool, err error) {
	id, err = lexicon.Store{DB: sqlDB}.BestWordReadingID(ctx, language, word, "") // no reading: BestWord's pick
	if errors.Is(err, lexicon.ErrNotFound) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("grammar key word %q: %w", word, err)
	}
	return id, true, nil
}

// LessonsNaming returns the active lessons of the installed grammar packs
// of language with a key word among forms (entry entryID's written forms)
// that names entryID (KeyWordEntry), each once, in pack id, then the
// pack's lesson order; never nil.
func LessonsNaming(ctx context.Context, sqlDB *sql.DB, language string, entryID int64, forms []string) ([]WordLesson, error) {
	out := []WordLesson{}
	seen := map[string]bool{}
	var wanted []any
	for _, f := range forms {
		if f != "" && !seen[f] {
			seen[f] = true
			wanted = append(wanted, f)
		}
	}
	if len(wanted) == 0 {
		return out, nil
	}
	args := append([]any{strings.ToLower(strings.TrimSpace(language))}, wanted...)
	rows, err := sqlDB.QueryContext(ctx, `
		SELECT p.pack_id, l.lesson_id, l.title, l.level_id, w.word, p.gloss_language, p.translation_of
		FROM grammar_lesson_words w
		JOIN grammar_lessons l ON l.id = w.lesson_id AND l.deleted_at IS NULL
		JOIN grammar_packs p ON p.id = l.pack_id AND p.deleted_at IS NULL
		WHERE p.language = ? AND w.word IN (?`+strings.Repeat(", ?", len(wanted)-1)+`)
		ORDER BY p.pack_id, l.ord, w.ord`, args...)
	if err != nil {
		return nil, fmt.Errorf("grammar lessons naming a word: %w", err)
	}
	type candidate struct {
		lesson WordLesson
		word   string
	}
	var found []candidate
	for rows.Next() {
		var (
			c      candidate
			source string
		)
		if err := rows.Scan(&c.lesson.Pack, &c.lesson.Lesson, &c.lesson.Title, &c.lesson.Level, &c.word, &c.lesson.GlossLanguage, &source); err != nil {
			rows.Close()
			return nil, fmt.Errorf("grammar lessons naming a word: %w", err)
		}
		c.lesson.Point = SourcePoint(c.lesson.Pack, source, c.lesson.Lesson)
		found = append(found, c)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("grammar lessons naming a word: %w", err)
	}
	rows.Close()
	names := map[string]bool{}
	resolved := map[string]bool{}
	added := map[string]bool{}
	for _, c := range found {
		if !resolved[c.word] {
			id, ok, err := KeyWordEntry(ctx, sqlDB, language, c.word)
			if err != nil {
				return nil, err
			}
			resolved[c.word], names[c.word] = true, ok && id == entryID
		}
		if key := c.lesson.Pack + ":" + c.lesson.Lesson; names[c.word] && !added[key] {
			added[key] = true
			out = append(out, c.lesson)
		}
	}
	return out, nil
}

// SourcePoint is the grammar point of a lesson of packID (#766): of the
// pack it translates (translationOf, "" for a pack of its own), so a lesson
// keeps one point in every explanation language.
func SourcePoint(packID, translationOf, lessonID string) string {
	if translationOf != "" {
		packID = translationOf
	}
	return packID + ":" + lessonID
}

// LearnedPoints returns the grammar points userID has learned in any of
// their workspaces: a point with a `lesson` run of total > 0 and
// 100 · score ≥ 80 · total (docs/contracts/grammar/README.md, "Review":
// learned). Events that are not runs count nowhere.
func LearnedPoints(ctx context.Context, sqlDB *sql.DB, userID int64) (map[string]bool, error) {
	rows, err := sqlDB.QueryContext(ctx, `SELECT payload FROM study_events WHERE user_id = ? AND type = ?`, userID, EventType)
	if err != nil {
		return nil, fmt.Errorf("learned grammar points: %w", err)
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var payload string
		if err := rows.Scan(&payload); err != nil {
			return nil, fmt.Errorf("learned grammar points: %w", err)
		}
		var run struct {
			Point string          `json:"point"`
			Mode  string          `json:"mode"`
			Score json.RawMessage `json:"score"`
			Total json.RawMessage `json:"total"`
		}
		if json.Unmarshal([]byte(payload), &run) != nil || run.Mode != "lesson" {
			continue
		}
		if _, _, ok := SplitPoint(run.Point); !ok {
			continue
		}
		score, okScore := wholeNumber(run.Score)
		total, okTotal := wholeNumber(run.Total)
		if !okScore || !okTotal || total <= 0 || total > MaxExercises || score < 0 || score > total {
			continue
		}
		if 100*score >= 80*total {
			out[run.Point] = true
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("learned grammar points: %w", err)
	}
	return out, nil
}

// wholeNumber reads a JSON number that is a whole number (3, 3.0), as a
// client's parse does; ok is false for anything else.
func wholeNumber(raw json.RawMessage) (int, bool) {
	var f float64
	if len(raw) == 0 || json.Unmarshal(raw, &f) != nil || f != float64(int(f)) {
		return 0, false
	}
	return int(f), true
}

// LearnedWords returns, per language, the key words of the active lessons
// of the grammar points userID has learned (LearnedPoints).
func LearnedWords(ctx context.Context, sqlDB *sql.DB, userID int64) (map[string]map[string]bool, error) {
	points, err := LearnedPoints(ctx, sqlDB, userID)
	if err != nil || len(points) == 0 {
		return map[string]map[string]bool{}, err
	}
	rows, err := sqlDB.QueryContext(ctx, `
		SELECT p.language, p.pack_id, p.translation_of, l.lesson_id, w.word
		FROM grammar_lesson_words w
		JOIN grammar_lessons l ON l.id = w.lesson_id AND l.deleted_at IS NULL
		JOIN grammar_packs p ON p.id = l.pack_id AND p.deleted_at IS NULL`)
	if err != nil {
		return nil, fmt.Errorf("learned grammar words: %w", err)
	}
	defer rows.Close()
	out := map[string]map[string]bool{}
	for rows.Next() {
		var language, packID, source, lessonID, word string
		if err := rows.Scan(&language, &packID, &source, &lessonID, &word); err != nil {
			return nil, fmt.Errorf("learned grammar words: %w", err)
		}
		// A run of a lesson in another explanation language is recorded under its source's point (#766); an
		// older run under the translation's own point counts too.
		if !points[SourcePoint(packID, source, lessonID)] && !points[packID+":"+lessonID] {
			continue
		}
		if out[language] == nil {
			out[language] = map[string]bool{}
		}
		out[language][word] = true
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("learned grammar words: %w", err)
	}
	return out, nil
}
