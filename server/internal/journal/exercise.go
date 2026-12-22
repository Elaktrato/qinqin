package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	mrand "math/rand/v2"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/ai"
	"qinqin/internal/courses"
	"qinqin/internal/dbx"
	"qinqin/internal/lang"
	"qinqin/internal/randx"
)

// Translation exercises (#307, docs/contracts/translation/): the learner
// translates a prompt into the studied language and the AI reviews the
// answer in the journal's annotation shape. An exercise is stored whole once
// the review succeeded; its follow-up questions are the journal's, source
// "exercise". The prompts come from the Tatoeba sentence packs, the courses'
// unit texts and the AI (drafts).

// SourceExercise is the follow-ups source of a translation exercise.
const SourceExercise = "exercise"

// Prompt sources.
const (
	FromTatoeba = "tatoeba"
	FromCourse  = "course"
	FromAI      = "ai"
)

// Limits of the exercises (the contract's `limits`).
const (
	MaxExerciseAnswerRunes = ai.MaxTranslationAnswerRunes
	MaxPromptRunes         = ai.MaxTranslationPromptRunes
	MaxTranslationRunes    = 400
	MaxTranslations        = 3
	MaxSummaryRunes        = 1000
	MaxDraftRunes          = 200
	MaxExercises           = 2000
	PromptCandidates       = 10
	maxOriginalRunes       = 400
	maxTatoebaTextRunes    = 40
	maxTatoebaCandidates   = 2000
)

// Exercise errors.
var (
	ErrEmptyAnswer   = errors.New("journal: the answer is empty")
	ErrAnswerTooLong = errors.New("journal: the answer is too long")
	ErrNoTranslation = errors.New("journal: the review has no usable translation")
)

// PromptCredit is a Tatoeba prompt's credit: the sentence (the original) and
// its English translation (the prompt), each with its Tatoeba id and owner.
type PromptCredit struct {
	ID               int64  `json:"id"`
	Owner            string `json:"owner"`
	TranslationID    int64  `json:"translationId"`
	TranslationOwner string `json:"translationOwner"`
}

// PromptCourse names a course prompt's course pack, unit and course title.
type PromptCourse struct {
	ID    string `json:"id"`
	Unit  string `json:"unit"`
	Title string `json:"title"`
}

// PromptAI marks an AI-written prompt.
type PromptAI struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Level    string `json:"level"`
}

// ExercisePrompt is a prompt as shown. Original is the text in the studied
// language it came from (a Tatoeba sentence, a course line); an exercise
// shows it only after the answer, and a candidate list never carries it.
type ExercisePrompt struct {
	Source   string        `json:"source"`
	Text     string        `json:"text"`
	Language string        `json:"language"`
	Original string        `json:"original,omitempty"`
	Credit   *PromptCredit `json:"credit,omitempty"`
	Course   *PromptCourse `json:"course,omitempty"`
	AI       *PromptAI     `json:"ai,omitempty"`
}

// Prompt is a candidate prompt: its key (the drill item) and the prompt
// without its original.
type Prompt struct {
	Key string `json:"key"`
	ExercisePrompt
}

// Exercise is one reviewed translation.
type Exercise struct {
	ID           string         `json:"id"`
	PromptKey    string         `json:"promptKey"`
	Prompt       ExercisePrompt `json:"prompt"`
	Answer       string         `json:"answer"`
	Annotations  []Annotation   `json:"annotations"`
	Summary      string         `json:"summary"`
	Translations []string       `json:"translations"`
	Model        string         `json:"model"`
	Provider     string         `json:"provider"`
	CreatedAt    string         `json:"createdAt"`
}

// Draft is one AI prompt of the latest generation.
type Draft struct {
	ID        string `json:"id"`
	Key       string `json:"key"`
	Text      string `json:"text"`
	Language  string `json:"language"`
	Level     string `json:"level"`
	Provider  string `json:"provider"`
	Model     string `json:"model"`
	CreatedAt string `json:"createdAt"`
}

var (
	tatoebaKey = regexp.MustCompile(`^tatoeba:[1-9][0-9]{0,11}$`)
	courseKey  = regexp.MustCompile(`^course:([a-z0-9]+(?:-[a-z0-9]+)*):([a-z0-9]+(?:-[a-z0-9]+)*):([1-9][0-9]{0,3})$`)
	aiKey      = regexp.MustCompile(`^ai:d[0-9a-f]{16}$`)
	exerciseID = regexp.MustCompile(`^[0-9A-HJKMNP-TV-Z]{26}$`)
)

// PromptSource is the source a prompt key names, or "" for no valid key
// (the contract's `keys`).
func PromptSource(key string) string {
	switch {
	case tatoebaKey.MatchString(key):
		return FromTatoeba
	case len(key) <= 200 && courseKey.MatchString(key):
		return FromCourse
	case aiKey.MatchString(key):
		return FromAI
	}
	return ""
}

// ValidExerciseID reports whether id is a ULID (the id of the exercise's drill event).
func ValidExerciseID(id string) bool { return exerciseID.MatchString(id) }

// CheckAnswer checks the learner's answer: blank is ErrEmptyAnswer, control
// characters (line breaks included: an answer is one line) an InvalidError,
// over MaxExerciseAnswerRunes ErrAnswerTooLong.
func CheckAnswer(text string) error {
	t := strings.TrimSpace(text)
	switch {
	case t == "":
		return ErrEmptyAnswer
	case !utf8.ValidString(t) || strings.ContainsFunc(t, unicode.IsControl):
		return invalid("answer must be one line of plain text.")
	case utf8.RuneCountInString(t) > MaxExerciseAnswerRunes:
		return ErrAnswerTooLong
	}
	return nil
}

// oneLine is s as valid UTF-8 without control characters, every run of white
// space one space, trimmed.
func oneLine(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && !unicode.IsSpace(r) {
			return -1
		}
		return r
	}, strings.ToValidUTF8(s, ""))
	return strings.Join(strings.Fields(s), " ")
}

// CleanTranslations is the model translations as stored (the contract's
// `translations`): each one line without the stress marks of a language that
// writes its reading in the word (Russian, #728: the app draws them from its
// dictionaries), the empty ones, those over
// MaxTranslationRunes and those not mostly in the language's script dropped,
// duplicates dropped, at most MaxTranslations.
func CleanTranslations(language string, raw []string) []string {
	out := []string{}
	for _, t := range raw {
		t = oneLine(lang.WithoutWrittenReading(language, t))
		if t == "" || utf8.RuneCountInString(t) > MaxTranslationRunes || !lang.MostlyInScript(language, t) || slices.Contains(out, t) {
			continue
		}
		if out = append(out, t); len(out) == MaxTranslations {
			break
		}
	}
	return out
}

// CleanDrafts is the AI prompts as stored (the contract's `drafts`): each one
// line, the empty ones and those over MaxDraftRunes dropped, duplicates
// dropped, at most ai.MaxTranslationPrompts.
func CleanDrafts(raw []string) []string {
	out := []string{}
	for _, t := range raw {
		t = oneLine(t)
		if t == "" || utf8.RuneCountInString(t) > MaxDraftRunes || slices.Contains(out, t) {
			continue
		}
		if out = append(out, t); len(out) == ai.MaxTranslationPrompts {
			break
		}
	}
	return out
}

// ExerciseSummary is the model's summary as stored: plain text, trimmed, cut
// to MaxSummaryRunes.
func ExerciseSummary(raw string) string {
	return strings.TrimSpace(cutRunes(plainOnly(raw), MaxSummaryRunes))
}

// NewDraftID returns a random draft id: "d" and 16 hex characters.
func NewDraftID() string {
	return "d" + randx.Hex(8)
}

func scanExercise(row scanner) (Exercise, error) {
	var e Exercise
	var prompt, anns, trs string
	if err := row.Scan(&e.ID, &e.PromptKey, &prompt, &e.Answer, &anns, &e.Summary, &trs, &e.Model, &e.Provider, &e.CreatedAt); err != nil {
		return Exercise{}, err
	}
	if err := errors.Join(json.Unmarshal([]byte(prompt), &e.Prompt), json.Unmarshal([]byte(anns), &e.Annotations), json.Unmarshal([]byte(trs), &e.Translations)); err != nil {
		return Exercise{}, fmt.Errorf("journal: decode exercise: %w", err)
	}
	if e.Annotations == nil {
		e.Annotations = []Annotation{}
	}
	if e.Translations == nil {
		e.Translations = []string{}
	}
	return e, nil
}

const exerciseCols = `id, prompt_key, prompt, answer, annotations, summary, translations, model, provider, created_at`

// ListExercises returns the workspace's exercises, newest first.
func ListExercises(ctx context.Context, q dbx.Execer, userID, workspaceID int64) ([]Exercise, error) {
	rows, err := q.QueryContext(ctx, `SELECT `+exerciseCols+` FROM translation_exercises WHERE user_id = ? AND workspace_id = ?
		ORDER BY created_at DESC, id DESC`, userID, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("journal: list exercises: %w", err)
	}
	defer rows.Close()
	out := []Exercise{}
	for rows.Next() {
		e, err := scanExercise(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// GetExercise returns one exercise; ErrNotFound when it is missing.
func GetExercise(ctx context.Context, q dbx.Execer, userID, workspaceID int64, id string) (Exercise, error) {
	e, err := scanExercise(q.QueryRowContext(ctx, `SELECT `+exerciseCols+` FROM translation_exercises WHERE user_id = ? AND workspace_id = ? AND id = ?`,
		userID, workspaceID, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Exercise{}, ErrNotFound
	}
	return e, err
}

func insertExercise(ctx context.Context, q dbx.Execer, userID, workspaceID int64, e Exercise) error {
	prompt, err := json.Marshal(e.Prompt)
	if err != nil {
		return err
	}
	if e.Annotations == nil {
		e.Annotations = []Annotation{}
	}
	if e.Translations == nil {
		e.Translations = []string{}
	}
	anns, _ := json.Marshal(e.Annotations)
	trs, _ := json.Marshal(e.Translations)
	if _, err := q.ExecContext(ctx, `INSERT INTO translation_exercises (user_id, workspace_id, `+exerciseCols+`)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, userID, workspaceID, e.ID, e.PromptKey, string(prompt), e.Answer, string(anns), e.Summary, string(trs),
		e.Model, e.Provider, e.CreatedAt); err != nil {
		return fmt.Errorf("journal: put exercise: %w", err)
	}
	return nil
}

// trimExercises removes the oldest exercises (and their follow-ups) while the
// workspace holds more than keep.
func trimExercises(ctx context.Context, q dbx.Execer, userID, workspaceID int64, keep int) error {
	rows, err := q.QueryContext(ctx, `SELECT id FROM translation_exercises WHERE user_id = ? AND workspace_id = ?
		ORDER BY created_at DESC, id DESC LIMIT -1 OFFSET ?`, userID, workspaceID, keep)
	if err != nil {
		return fmt.Errorf("journal: trim exercises: %w", err)
	}
	var old []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		old = append(old, id)
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, id := range old {
		if err := deleteExerciseTx(ctx, q, userID, workspaceID, id); err != nil {
			return err
		}
	}
	return nil
}

// PutExercise stores a new exercise in one transaction that holds the write
// lock: an id the workspace already holds (a retry) stores nothing and
// answers the stored one; an AI prompt's draft is removed; past MaxExercises
// the oldest go. created is true when this call stored it.
func PutExercise(ctx context.Context, sqlDB *sql.DB, userID, workspaceID int64, e Exercise) (stored Exercise, created bool, err error) {
	if !ValidExerciseID(e.ID) || PromptSource(e.PromptKey) == "" {
		return Exercise{}, false, invalid("an exercise needs a ULID and a prompt key.")
	}
	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return Exercise{}, false, fmt.Errorf("journal: put exercise: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if old, err := GetExercise(ctx, tx, userID, workspaceID, e.ID); err == nil {
		return old, false, nil
	} else if !errors.Is(err, ErrNotFound) {
		return Exercise{}, false, err
	}
	if e.CreatedAt == "" {
		e.CreatedAt = stampNow()
	}
	if err := insertExercise(ctx, tx, userID, workspaceID, e); err != nil {
		return Exercise{}, false, err
	}
	if e.Prompt.Source == FromAI {
		if _, err := tx.ExecContext(ctx, `DELETE FROM translation_prompt_drafts WHERE user_id = ? AND workspace_id = ? AND id = ?`,
			userID, workspaceID, strings.TrimPrefix(e.PromptKey, "ai:")); err != nil {
			return Exercise{}, false, fmt.Errorf("journal: use draft: %w", err)
		}
	}
	if err := trimExercises(ctx, tx, userID, workspaceID, MaxExercises); err != nil {
		return Exercise{}, false, err
	}
	return e, true, tx.Commit()
}

func deleteExerciseTx(ctx context.Context, q dbx.Execer, userID, workspaceID int64, id string) error {
	res, err := q.ExecContext(ctx, `DELETE FROM translation_exercises WHERE user_id = ? AND workspace_id = ? AND id = ?`, userID, workspaceID, id)
	if err != nil {
		return fmt.Errorf("journal: delete exercise: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return deleteFollowups(ctx, q, userID, workspaceID, SourceExercise, id)
}

// DeleteExercise removes an exercise and its follow-ups; ErrNotFound when it is missing.
func DeleteExercise(ctx context.Context, sqlDB *sql.DB, userID, workspaceID int64, id string) error {
	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return fmt.Errorf("journal: delete exercise: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := deleteExerciseTx(ctx, tx, userID, workspaceID, id); err != nil {
		return err
	}
	return tx.Commit()
}

// ListDrafts returns the workspace's AI prompt drafts in their order.
func ListDrafts(ctx context.Context, q dbx.Execer, userID, workspaceID int64) ([]Draft, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, text, language, level, provider, model, created_at FROM translation_prompt_drafts
		WHERE user_id = ? AND workspace_id = ? ORDER BY seq, id`, userID, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("journal: list drafts: %w", err)
	}
	defer rows.Close()
	out := []Draft{}
	for rows.Next() {
		var d Draft
		if err := rows.Scan(&d.ID, &d.Text, &d.Language, &d.Level, &d.Provider, &d.Model, &d.CreatedAt); err != nil {
			return nil, err
		}
		d.Key = "ai:" + d.ID
		out = append(out, d)
	}
	return out, rows.Err()
}

// ReplaceDrafts stores the drafts of a new generation in place of the
// workspace's earlier ones, in one transaction, and answers them.
func ReplaceDrafts(ctx context.Context, sqlDB *sql.DB, userID, workspaceID int64, texts []string, language, level, provider, model string) ([]Draft, error) {
	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return nil, fmt.Errorf("journal: put drafts: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM translation_prompt_drafts WHERE user_id = ? AND workspace_id = ?`, userID, workspaceID); err != nil {
		return nil, fmt.Errorf("journal: put drafts: %w", err)
	}
	stamp := stampNow()
	for i, t := range texts {
		if _, err := tx.ExecContext(ctx, `INSERT INTO translation_prompt_drafts (user_id, workspace_id, id, seq, text, language, level, provider, model, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, userID, workspaceID, NewDraftID(), i+1, t, language, level, provider, model, stamp); err != nil {
			return nil, fmt.Errorf("journal: put drafts: %w", err)
		}
	}
	out, err := ListDrafts(ctx, tx, userID, workspaceID)
	if err != nil {
		return nil, err
	}
	return out, tx.Commit()
}

// exercisedKeys is the set of prompt keys the workspace has exercises of.
func exercisedKeys(ctx context.Context, q dbx.Execer, userID, workspaceID int64) (map[string]bool, error) {
	rows, err := q.QueryContext(ctx, `SELECT DISTINCT prompt_key FROM translation_exercises WHERE user_id = ? AND workspace_id = ?`, userID, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("journal: exercised keys: %w", err)
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		out[k] = true
	}
	return out, rows.Err()
}

// tatoebaPrompts are the Tatoeba sentences filed under the words of the
// workspace's live cards (one row per Tatoeba id), with a text of at most
// maxTatoebaTextRunes. Of the rows of one id (filed under several words, or
// given by two packs, #373), one row is taken whole — the one naming its
// owner and its translation's id first, then the smallest text — so a
// prompt's English text always comes with its own translator's credit.
func tatoebaPrompts(ctx context.Context, q dbx.Execer, userID, workspaceID int64, language string, where string, args ...any) ([]Prompt, error) {
	query := `SELECT credit_id, hanzi, translation, credit_owner, credit_tr_id, credit_tr_owner FROM (
		SELECT s.credit_id, s.hanzi, s.translation, s.credit_owner, s.credit_tr_id, s.credit_tr_owner,
			ROW_NUMBER() OVER (PARTITION BY s.credit_id
				ORDER BY s.credit_owner <> '' DESC, s.credit_tr_id > 0 DESC, s.hanzi, s.translation) AS pick
		FROM sentences s JOIN entries e ON e.id = s.entry_id
		WHERE s.user_id IS NULL AND s.deleted_at IS NULL AND s.credit_id > 0 AND s.translation <> '' AND e.language = ? ` + where + `
		) WHERE pick = 1 ORDER BY credit_id LIMIT ?`
	all := append([]any{language}, args...)
	all = append(all, maxTatoebaCandidates)
	rows, err := q.QueryContext(ctx, query, all...)
	if err != nil {
		return nil, fmt.Errorf("journal: tatoeba prompts: %w", err)
	}
	defer rows.Close()
	out := []Prompt{}
	for rows.Next() {
		var c PromptCredit
		var original, text string
		if err := rows.Scan(&c.ID, &original, &text, &c.Owner, &c.TranslationID, &c.TranslationOwner); err != nil {
			return nil, err
		}
		text = oneLine(text)
		if text == "" || utf8.RuneCountInString(text) > MaxPromptRunes {
			continue
		}
		cc := c
		out = append(out, Prompt{Key: fmt.Sprintf("tatoeba:%d", c.ID), ExercisePrompt: ExercisePrompt{
			Source: FromTatoeba, Text: text, Language: "en", Original: oneLine(original), Credit: &cc}})
	}
	return out, rows.Err()
}

// courseLines are the prompts of the unit texts of the language's live
// courses, line by line, for the units the filter keeps (nil keeps every
// unit); a text whose English translation has another number of lines than
// its body gives none.
func courseLines(ctx context.Context, q dbx.Execer, language string, keep func(course, unit string) bool) ([]Prompt, error) {
	texts, err := courses.ReadingTexts(ctx, q, language)
	if err != nil {
		return nil, err
	}
	out := []Prompt{}
	for _, t := range texts {
		if keep != nil && !keep(t.Course, t.Unit) {
			continue
		}
		body, tr := strings.Split(t.Body, "\n"), strings.Split(t.Translation["en"], "\n")
		if len(body) != len(tr) {
			continue
		}
		for i := range body {
			text, original := oneLine(tr[i]), oneLine(body[i])
			if text == "" || original == "" || utf8.RuneCountInString(text) > MaxPromptRunes || utf8.RuneCountInString(original) > maxOriginalRunes {
				continue
			}
			out = append(out, Prompt{Key: fmt.Sprintf("course:%s:%s:%d", t.Course, t.Unit, i+1), ExercisePrompt: ExercisePrompt{
				Source: FromCourse, Text: text, Language: "en", Original: original,
				Course: &PromptCourse{ID: t.Course, Unit: t.Unit, Title: t.CourseTitle["en"]}}})
		}
	}
	return out, nil
}

// courseUnits is the set of (course, unit) the workspace has a course event of.
func courseUnits(ctx context.Context, q dbx.Execer, userID, workspaceID int64) (map[[2]string]bool, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, ts, type, payload FROM study_events WHERE user_id = ? AND workspace_id = ? AND type = ?`,
		userID, workspaceID, courses.EventType)
	if err != nil {
		return nil, fmt.Errorf("journal: course events: %w", err)
	}
	defer rows.Close()
	out := map[[2]string]bool{}
	for rows.Next() {
		var e courses.StoredEvent
		var payload string
		if err := rows.Scan(&e.ID, &e.TS, &e.Type, &payload); err != nil {
			return nil, err
		}
		e.Payload = json.RawMessage(payload)
		if p, ok := courses.ParseProgress(e); ok && p.Unit != "" {
			out[[2]string{p.Course, p.Unit}] = true
		}
	}
	return out, rows.Err()
}

// CandidatePrompts lists at most PromptCandidates prompts of source
// (FromTatoeba or FromCourse) the workspace has no exercise of: Tatoeba
// sentences filed under the words of the workspace's cards (a random choice),
// or the lines of the course units the workspace has a course event of (in
// course order). The original is left out.
func CandidatePrompts(ctx context.Context, q dbx.Execer, userID, workspaceID int64, language, source string) ([]Prompt, error) {
	done, err := exercisedKeys(ctx, q, userID, workspaceID)
	if err != nil {
		return nil, err
	}
	var all []Prompt
	switch source {
	case FromTatoeba:
		all, err = tatoebaPrompts(ctx, q, userID, workspaceID, language,
			`AND s.entry_id IN (SELECT entry_id FROM study_cards WHERE user_id = ? AND workspace_id = ? AND deleted_at IS NULL)`, userID, workspaceID)
		all = slices.DeleteFunc(all, func(p Prompt) bool { return utf8.RuneCountInString(p.Original) > maxTatoebaTextRunes })
		mrand.Shuffle(len(all), func(i, j int) { all[i], all[j] = all[j], all[i] })
	case FromCourse:
		var units map[[2]string]bool
		if units, err = courseUnits(ctx, q, userID, workspaceID); err == nil {
			all, err = courseLines(ctx, q, language, func(c, u string) bool { return units[[2]string{c, u}] })
		}
	default:
		return nil, invalid("source must be tatoeba or course.")
	}
	if err != nil {
		return nil, err
	}
	out := []Prompt{}
	for _, p := range all {
		if done[p.Key] {
			continue
		}
		p.Original = ""
		if out = append(out, p); len(out) == PromptCandidates {
			break
		}
	}
	return out, nil
}

// ResolvePrompt is the prompt a key names, with its original: from its
// source (a Tatoeba sentence of the language, a course line, one of the
// workspace's drafts), else from the workspace's latest exercise of the key
// (the source is gone, or the draft was used). ErrNotFound when neither
// knows it.
func ResolvePrompt(ctx context.Context, q dbx.Execer, userID, workspaceID int64, language, key string) (ExercisePrompt, error) {
	var found []Prompt
	var err error
	switch PromptSource(key) {
	case FromTatoeba:
		id, _ := strconv.ParseInt(strings.TrimPrefix(key, "tatoeba:"), 10, 64)
		found, err = tatoebaPrompts(ctx, q, userID, workspaceID, language, `AND s.credit_id = ?`, id)
	case FromCourse:
		m := courseKey.FindStringSubmatch(key)
		found, err = courseLines(ctx, q, language, func(c, u string) bool { return c == m[1] && u == m[2] })
		found = slices.DeleteFunc(found, func(p Prompt) bool { return p.Key != key })
	case FromAI:
		var d Draft
		err = q.QueryRowContext(ctx, `SELECT text, language, level, provider, model FROM translation_prompt_drafts WHERE user_id = ? AND workspace_id = ? AND id = ?`,
			userID, workspaceID, strings.TrimPrefix(key, "ai:")).Scan(&d.Text, &d.Language, &d.Level, &d.Provider, &d.Model)
		switch {
		case err == nil:
			found = []Prompt{{Key: key, ExercisePrompt: ExercisePrompt{Source: FromAI, Text: d.Text, Language: d.Language,
				AI: &PromptAI{Provider: d.Provider, Model: d.Model, Level: d.Level}}}}
		case errors.Is(err, sql.ErrNoRows):
			err = nil
		}
	default:
		return ExercisePrompt{}, invalid("promptKey is not a prompt key.")
	}
	if err != nil {
		return ExercisePrompt{}, err
	}
	if len(found) > 0 {
		return found[0].ExercisePrompt, nil
	}
	e, err := scanExercise(q.QueryRowContext(ctx, `SELECT `+exerciseCols+` FROM translation_exercises WHERE user_id = ? AND workspace_id = ? AND prompt_key = ?
		ORDER BY created_at DESC, id DESC LIMIT 1`, userID, workspaceID, key))
	if errors.Is(err, sql.ErrNoRows) {
		return ExercisePrompt{}, ErrNotFound
	}
	if err != nil {
		return ExercisePrompt{}, err
	}
	return e.Prompt, nil
}

// validStoredExercise reports whether an exercise of a backup keeps the live
// rules: its id and key, a prompt of the key's source within its caps, an
// answer CheckAnswer accepts, annotations as a review stores them (ids a1..,
// quotes in the answer, the closed kind, the field caps), the summary and 1
// to MaxTranslations translations within their caps, a model and provider.
func validStoredExercise(e Exercise) bool {
	p := e.Prompt
	if !ValidExerciseID(e.ID) || PromptSource(e.PromptKey) != p.Source || CheckAnswer(e.Answer) != nil || e.Answer != strings.TrimSpace(e.Answer) ||
		strings.TrimSpace(p.Text) == "" || !fieldOK(p.Text, MaxPromptRunes) || !shortPlain(p.Language) || !fieldOK(p.Original, maxOriginalRunes) ||
		!fieldOK(e.Summary, MaxSummaryRunes) || len(e.Translations) == 0 || len(e.Translations) > MaxTranslations ||
		!shortPlain(e.Model) || !shortPlain(e.Provider) || len(e.Annotations) > maxAnnotations {
		return false
	}
	if (p.Source == FromTatoeba) != (p.Credit != nil) || (p.Source == FromCourse) != (p.Course != nil) || (p.Source == FromAI) != (p.AI != nil) {
		return false
	}
	if c := p.Credit; c != nil && (!shortPlain(c.Owner) || !shortPlain(c.TranslationOwner) || c.ID < 1 || c.TranslationID < 0) {
		return false
	}
	if c := p.Course; c != nil && (!shortPlain(c.ID) || !shortPlain(c.Unit) || !shortPlain(c.Title)) {
		return false
	}
	if a := p.AI; a != nil && (!shortPlain(a.Provider) || !shortPlain(a.Model) || !ai.ValidLevel(a.Level)) {
		return false
	}
	for _, t := range e.Translations {
		if strings.TrimSpace(t) == "" || !shortPlain(t) || utf8.RuneCountInString(t) > MaxTranslationRunes {
			return false
		}
	}
	for j, a := range e.Annotations {
		if a.ID != fmt.Sprintf("a%d", j+1) || a.Quote == "" || !strings.Contains(e.Answer, a.Quote) ||
			(a.Kind != "mistake" && a.Kind != "suggestion") || !fieldOK(a.Correction, maxFieldRunes) ||
			!fieldOK(a.Explanation, maxFieldRunes) || !fieldOK(a.Category, 40) || !fieldOK(a.Prefix, contextRunes) || !fieldOK(a.Suffix, contextRunes) {
			return false
		}
	}
	return true
}

// restoreExercise writes an exercise of a backup when it keeps the live rules
// and its id is new to the workspace, which has room under MaxExercises.
func restoreExercise(ctx context.Context, q dbx.Execer, userID, workspaceID int64, e Exercise) (bool, error) {
	if !validStoredExercise(e) {
		return false, nil
	}
	var n, dup int
	if err := q.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(id = ?3), 0) FROM translation_exercises WHERE user_id = ?1 AND workspace_id = ?2`,
		userID, workspaceID, e.ID).Scan(&n, &dup); err != nil {
		return false, fmt.Errorf("journal: restore exercise: %w", err)
	}
	if dup > 0 || n >= MaxExercises {
		return false, nil
	}
	e.CreatedAt = stampOr(e.CreatedAt, stampNow())
	if err := insertExercise(ctx, q, userID, workspaceID, e); err != nil {
		return false, err
	}
	return true, nil
}
