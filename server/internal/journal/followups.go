package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"qinqin/internal/ai"
	"qinqin/internal/dbx"
)

// Follow-up questions about corrections (#298, docs/contracts/journal/followups.json):
// one document per entry or conversation holds a thread per annotation (and,
// for an entry, one about the whole review) and the annotations the learner
// marked as not a mistake. A question and its answer are stored together.

// Sources of a follow-ups document.
const (
	SourceEntry        = "entry"
	SourceConversation = "conversation"
)

// Limits of the follow-ups (the contract's `limits`).
const (
	MaxQuestionRunes     = 500
	MaxAnswerRunes       = 1500
	MaxThreadQuestions   = 5
	MaxDocumentQuestions = 30
)

// Follow-up errors.
var (
	ErrNoReview           = errors.New("journal: the entry has no review")
	ErrAnnotationNotFound = errors.New("journal: no such annotation")
	ErrThreadFull         = errors.New("journal: the thread is full")
	ErrFollowupsFull      = errors.New("journal: the follow-ups are full")
	ErrReviewChanged      = errors.New("journal: the review was replaced")
	ErrEmptyQuestion      = errors.New("journal: the question is empty")
	ErrQuestionTooLong    = errors.New("journal: the question is too long")
	// ErrAnswerEmpty refuses an empty answer of the model (TutorAnswer).
	ErrAnswerEmpty = errors.New("journal: the answer is empty")
)

// FollowupMessage is one question ("learner") or answer ("tutor") of a
// thread. TextHash is the TextHash of the text the question was about.
type FollowupMessage struct {
	Seq        int    `json:"seq"`
	Role       string `json:"role"`
	Text       string `json:"text"`
	TextHash   string `json:"textHash"`
	OriginalOK *bool  `json:"originalOk,omitempty"`
	Model      string `json:"model,omitempty"`
	Provider   string `json:"provider,omitempty"`
	TurnID     string `json:"turnId"`
	CreatedAt  string `json:"createdAt"`
}

// Thread is the questions about one annotation; AnnotationID "" is the
// thread about the whole review.
type Thread struct {
	AnnotationID string            `json:"annotationId"`
	Messages     []FollowupMessage `json:"messages"`
}

// Followups is the follow-ups document of one entry or conversation.
type Followups struct {
	Source      string   `json:"source"`
	SourceID    string   `json:"sourceId"`
	ReviewAt    string   `json:"reviewAt"`
	Threads     []Thread `json:"threads"`
	NotMistakes []string `json:"notMistakes"`
	UpdatedAt   string   `json:"updatedAt"`
}

func validSource(s string) bool {
	return s == SourceEntry || s == SourceConversation || s == SourceExercise
}

func emptyFollowups(source, id, reviewAt string) Followups {
	return Followups{Source: source, SourceID: id, ReviewAt: reviewAt, Threads: []Thread{}, NotMistakes: []string{}}
}

// QuestionCount is the number of questions in the document.
func QuestionCount(doc Followups) int {
	n := 0
	for _, th := range doc.Threads {
		n += questionsIn(th)
	}
	return n
}

func questionsIn(th Thread) int {
	n := 0
	for _, m := range th.Messages {
		if m.Role == "learner" {
			n++
		}
	}
	return n
}

func threadOf(doc Followups, annotationID string) (Thread, int) {
	for i, th := range doc.Threads {
		if th.AnnotationID == annotationID {
			return th, i
		}
	}
	return Thread{AnnotationID: annotationID}, -1
}

// HasFollowupTurn reports whether the document holds a question of the turn.
func HasFollowupTurn(doc Followups, turnID string) bool {
	for _, th := range doc.Threads {
		for _, m := range th.Messages {
			if m.TurnID == turnID {
				return true
			}
		}
	}
	return false
}

// CheckQuestion checks the learner's question: blank is ErrEmptyQuestion,
// control characters an InvalidError, longer than MaxQuestionRunes
// ErrQuestionTooLong.
func CheckQuestion(text string) error {
	switch {
	case strings.TrimSpace(text) == "":
		return ErrEmptyQuestion
	case !utf8.ValidString(text) || !plainText(text):
		return invalid("text must be plain text.")
	case utf8.RuneCountInString(strings.TrimSpace(text)) > MaxQuestionRunes:
		return ErrQuestionTooLong
	}
	return nil
}

// CheckAsk applies the rules of a question to the document as it is: the
// question itself (CheckQuestion), no whole-review thread on a conversation,
// and the caps of the thread and the document.
func CheckAsk(doc Followups, annotationID, text string) error {
	if annotationID == "" && doc.Source == SourceConversation {
		return invalid("a conversation has no thread about the whole review.")
	}
	if err := CheckQuestion(text); err != nil {
		return err
	}
	th, _ := threadOf(doc, annotationID)
	switch {
	case questionsIn(th) >= MaxThreadQuestions:
		return ErrThreadFull
	case QuestionCount(doc) >= MaxDocumentQuestions:
		return ErrFollowupsFull
	}
	return nil
}

// CheckMark refuses marking an annotation that is not a mistake.
func CheckMark(kind string, notMistake bool) error {
	if notMistake && kind != "mistake" {
		return invalid("only a mistake can be marked as not a mistake.")
	}
	return nil
}

// FollowupCode is the API error code of a follow-up rule or store error
// ("" for none; "internal" for an unexpected one).
func FollowupCode(err error) string {
	var inv *InvalidError
	switch {
	case err == nil:
		return ""
	case errors.Is(err, ErrEmptyQuestion):
		return "empty"
	case errors.Is(err, ErrQuestionTooLong):
		return "too_long"
	case errors.Is(err, ErrThreadFull):
		return "thread_full"
	case errors.Is(err, ErrFollowupsFull):
		return "followups_full"
	case errors.Is(err, ErrNoReview):
		return "no_review"
	case errors.Is(err, ErrAnnotationNotFound):
		return "annotation_not_found"
	case errors.Is(err, ErrReviewChanged):
		return "review_changed"
	case errors.Is(err, ErrNotFound):
		return "not_found"
	case errors.As(err, &inv):
		return "bad_request"
	}
	return "internal"
}

// TutorAnswer is the model's answer as stored: control characters other than
// line breaks and tabs removed, trimmed, cut to MaxAnswerRunes.
// ErrAnswerEmpty for an empty one.
func TutorAnswer(raw string) (string, error) {
	a := strings.TrimSpace(cutRunes(plainOnly(raw), MaxAnswerRunes))
	if a == "" {
		return "", ErrAnswerEmpty
	}
	return a, nil
}

// AskTarget is what a question is about: the text (the entry's current text
// or the learner message), the annotation (nil for the whole review), every
// annotation and the overall summary of the review, the review's stamp and
// the document as stored.
type AskTarget struct {
	Text        string
	Annotation  *Annotation
	Annotations []Annotation
	Overall     ai.Overall
	ReviewAt    string
	Doc         Followups
	// Prompt is the sentence an exercise asked to translate ("" otherwise).
	Prompt string
}

// loadSource reads what a document belongs to: the entry text, its review's
// annotations and stamp (reviewOK false when it has no review), or the
// conversation's learner messages. ErrNotFound when the source is missing.
func loadSource(ctx context.Context, q dbx.Execer, userID, workspaceID int64, source, id string) (target AskTarget, msgs []Message, reviewOK bool, err error) {
	switch source {
	case SourceEntry:
		e, err := GetEntry(ctx, q, userID, workspaceID, id)
		if err != nil {
			return AskTarget{}, nil, false, err
		}
		r, err := GetReview(ctx, q, userID, workspaceID, id)
		if err != nil {
			return AskTarget{}, nil, false, err
		}
		t := AskTarget{Text: e.Text}
		if r == nil {
			return t, nil, false, nil
		}
		t.Annotations, t.Overall, t.ReviewAt = r.Annotations, r.Overall, r.CreatedAt
		return t, nil, true, nil
	case SourceConversation:
		c, err := GetConversation(ctx, q, userID, workspaceID, id)
		if err != nil {
			return AskTarget{}, nil, false, err
		}
		var anns []Annotation
		for _, m := range c.Messages {
			anns = append(anns, m.Annotations...)
		}
		return AskTarget{Annotations: anns}, c.Messages, true, nil
	case SourceExercise:
		e, err := GetExercise(ctx, q, userID, workspaceID, id)
		if err != nil {
			return AskTarget{}, nil, false, err
		}
		return AskTarget{Text: e.Answer, Annotations: e.Annotations, Overall: ai.Overall{Summary: e.Summary}, Prompt: e.Prompt.Text}, nil, true, nil
	}
	return AskTarget{}, nil, false, invalid("unknown source.")
}

// readStored returns the stored document of the source, or an empty one;
// an entry's document of another review than reviewAt reads as empty.
func readStored(ctx context.Context, q dbx.Execer, userID, workspaceID int64, source, id, reviewAt string) (Followups, error) {
	var threads, marks, at, updated string
	err := q.QueryRowContext(ctx, `SELECT threads, not_mistakes, review_at, updated_at FROM journal_followups
		WHERE user_id = ? AND workspace_id = ? AND source = ? AND source_id = ?`, userID, workspaceID, source, id).Scan(&threads, &marks, &at, &updated)
	if errors.Is(err, sql.ErrNoRows) || err == nil && at != reviewAt {
		return emptyFollowups(source, id, reviewAt), nil
	}
	if err != nil {
		return Followups{}, fmt.Errorf("journal: get follow-ups: %w", err)
	}
	doc := emptyFollowups(source, id, reviewAt)
	doc.UpdatedAt = updated
	if err := errors.Join(json.Unmarshal([]byte(threads), &doc.Threads), json.Unmarshal([]byte(marks), &doc.NotMistakes)); err != nil {
		return Followups{}, fmt.Errorf("journal: decode follow-ups: %w", err)
	}
	if doc.Threads == nil {
		doc.Threads = []Thread{}
	}
	if doc.NotMistakes == nil {
		doc.NotMistakes = []string{}
	}
	return doc, nil
}

// GetFollowups returns the follow-ups of an entry (of its current review)
// or a conversation; an empty document when none is stored. ErrNotFound
// when the entry or conversation is missing.
func GetFollowups(ctx context.Context, q dbx.Execer, userID, workspaceID int64, source, id string) (Followups, error) {
	t, _, _, err := loadSource(ctx, q, userID, workspaceID, source, id)
	if err != nil {
		return Followups{}, err
	}
	return readStored(ctx, q, userID, workspaceID, source, id, t.ReviewAt)
}

// LoadAskTarget reads what a question about annotationID ("" the whole
// review) would be about. ErrNotFound for a missing source, ErrNoReview for
// an entry without a review, ErrAnnotationNotFound for an id the review or
// the conversation does not hold, an InvalidError for "" on a conversation.
func LoadAskTarget(ctx context.Context, q dbx.Execer, userID, workspaceID int64, source, id, annotationID string) (AskTarget, error) {
	t, msgs, reviewOK, err := loadSource(ctx, q, userID, workspaceID, source, id)
	if err != nil {
		return AskTarget{}, err
	}
	if !reviewOK {
		return AskTarget{}, ErrNoReview
	}
	switch {
	case annotationID == "" && source == SourceConversation:
		return AskTarget{}, invalid("a conversation has no thread about the whole review.")
	case annotationID != "":
		i := slices.IndexFunc(t.Annotations, func(a Annotation) bool { return a.ID == annotationID })
		if i < 0 {
			return AskTarget{}, ErrAnnotationNotFound
		}
		a := t.Annotations[i]
		t.Annotation = &a
		if source == SourceConversation {
			for _, m := range msgs {
				if slices.ContainsFunc(m.Annotations, func(x Annotation) bool { return x.ID == annotationID }) {
					t.Text = m.Text
				}
			}
		}
	}
	doc, err := readStored(ctx, q, userID, workspaceID, source, id, t.ReviewAt)
	if err != nil {
		return AskTarget{}, err
	}
	t.Doc = doc
	return t, nil
}

func putFollowups(ctx context.Context, q dbx.Execer, userID, workspaceID int64, doc Followups) error {
	threads, marks := doc.Threads, doc.NotMistakes
	if threads == nil {
		threads = []Thread{}
	}
	if marks == nil {
		marks = []string{}
	}
	tb, err := json.Marshal(threads)
	if err != nil {
		return err
	}
	mb, err := json.Marshal(marks)
	if err != nil {
		return err
	}
	if doc.UpdatedAt == "" {
		doc.UpdatedAt = stampNow()
	}
	if _, err := q.ExecContext(ctx, `
		INSERT INTO journal_followups (user_id, workspace_id, source, source_id, review_at, threads, not_mistakes, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (user_id, workspace_id, source, source_id) DO UPDATE SET
			review_at = excluded.review_at, threads = excluded.threads, not_mistakes = excluded.not_mistakes, updated_at = excluded.updated_at`,
		userID, workspaceID, doc.Source, doc.SourceID, doc.ReviewAt, string(tb), string(mb), doc.UpdatedAt); err != nil {
		return fmt.Errorf("journal: put follow-ups: %w", err)
	}
	return nil
}

func deleteFollowups(ctx context.Context, q dbx.Execer, userID, workspaceID int64, source, id string) error {
	if _, err := q.ExecContext(ctx, `DELETE FROM journal_followups WHERE user_id = ? AND workspace_id = ? AND source = ? AND source_id = ?`,
		userID, workspaceID, source, id); err != nil {
		return fmt.Errorf("journal: delete follow-ups: %w", err)
	}
	return nil
}

// AppendFollowup stores one question and its answer in one transaction that
// holds the write lock, numbered after the thread's last message, both marked
// with turnID and with the hash of the text the question was about. A turn id
// already stored (a retry) stores nothing and answers the document as it is.
// reviewAt is the stamp of the review the question was asked about: when the
// entry's review is another one now, ErrReviewChanged. ErrNotFound when the
// source is gone, ErrThreadFull or ErrFollowupsFull when the question does
// not fit.
func AppendFollowup(ctx context.Context, sqlDB *sql.DB, userID, workspaceID int64, source, id, reviewAt, annotationID, turnID string, question, answer FollowupMessage) (Followups, error) {
	if !ValidEntryID(turnID) {
		return Followups{}, invalid("turnId must be 1 to 64 letters, digits, '-' or '_'.")
	}
	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return Followups{}, fmt.Errorf("journal: append follow-up: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	t, err := LoadAskTarget(ctx, tx, userID, workspaceID, source, id, annotationID)
	switch {
	case errors.Is(err, ErrNoReview), errors.Is(err, ErrAnnotationNotFound) && source == SourceEntry:
		return Followups{}, ErrReviewChanged
	case err != nil:
		return Followups{}, err
	case t.ReviewAt != reviewAt:
		return Followups{}, ErrReviewChanged
	case HasFollowupTurn(t.Doc, turnID):
		return t.Doc, nil
	}
	if err := CheckAsk(t.Doc, annotationID, question.Text); err != nil {
		return Followups{}, err
	}
	doc := t.Doc
	th, at := threadOf(doc, annotationID)
	stamp, hash := stampNow(), TextHash(t.Text)
	for i, m := range []FollowupMessage{question, answer} {
		m.Seq, m.TurnID, m.CreatedAt, m.TextHash = len(th.Messages)+1, turnID, stamp, hash
		if i == 0 {
			m.Role, m.Model, m.Provider, m.OriginalOK = "learner", "", "", nil
		} else {
			m.Role = "tutor"
		}
		th.Messages = append(th.Messages, m)
	}
	if at < 0 {
		doc.Threads = append(doc.Threads, th)
	} else {
		doc.Threads[at] = th
	}
	doc.UpdatedAt = stamp
	if err := putFollowups(ctx, tx, userID, workspaceID, doc); err != nil {
		return Followups{}, err
	}
	return doc, tx.Commit()
}

// SetNotMistake marks annotationID as not a mistake (on) or clears the mark,
// in one transaction that holds the write lock. Only a mistake can be marked
// (an InvalidError otherwise); ErrNoReview, ErrAnnotationNotFound and
// ErrNotFound as LoadAskTarget.
func SetNotMistake(ctx context.Context, sqlDB *sql.DB, userID, workspaceID int64, source, id, annotationID string, on bool) (Followups, error) {
	if annotationID == "" {
		return Followups{}, invalid("annotationId is required.")
	}
	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return Followups{}, fmt.Errorf("journal: mark: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	t, err := LoadAskTarget(ctx, tx, userID, workspaceID, source, id, annotationID)
	if err != nil {
		return Followups{}, err
	}
	if err := CheckMark(t.Annotation.Kind, on); err != nil {
		return Followups{}, err
	}
	doc := t.Doc
	marked := slices.Contains(doc.NotMistakes, annotationID)
	switch {
	case on && !marked:
		doc.NotMistakes = append(doc.NotMistakes, annotationID)
	case !on && marked:
		doc.NotMistakes = slices.DeleteFunc(doc.NotMistakes, func(s string) bool { return s == annotationID })
	default:
		return doc, nil
	}
	doc.UpdatedAt = stampNow()
	if err := putFollowups(ctx, tx, userID, workspaceID, doc); err != nil {
		return Followups{}, err
	}
	return doc, tx.Commit()
}

// validStoredFollowups reports whether a document of a backup keeps the live
// rules against what was restored (t): every thread names an annotation of
// it ("" only for an entry) once, its messages are numbered 1..n, a question
// and an answer in turns sharing a valid turn id, texts within their caps, a
// question without model, provider and originalOk; the caps of a thread and
// of the document; every mark names a mistake once.
func validStoredFollowups(doc Followups, t AskTarget) bool {
	kinds := map[string]string{}
	for _, a := range t.Annotations {
		kinds[a.ID] = a.Kind
	}
	if QuestionCount(doc) > MaxDocumentQuestions {
		return false
	}
	seenThread, seenTurn := map[string]bool{}, map[string]bool{}
	for _, th := range doc.Threads {
		if _, ok := kinds[th.AnnotationID]; seenThread[th.AnnotationID] || !ok && (th.AnnotationID != "" || doc.Source == SourceConversation) {
			return false
		}
		seenThread[th.AnnotationID] = true
		if len(th.Messages) == 0 || len(th.Messages)%2 != 0 || len(th.Messages) > 2*MaxThreadQuestions {
			return false
		}
		for i, m := range th.Messages {
			role, limit := "learner", MaxQuestionRunes
			if i%2 == 1 {
				role, limit = "tutor", MaxAnswerRunes
			}
			if m.Seq != i+1 || m.Role != role || !ValidEntryID(m.TurnID) || strings.TrimSpace(m.Text) == "" || !fieldOK(m.Text, limit) ||
				!shortPlain(m.TextHash) {
				return false
			}
			if role == "learner" && (m.Model != "" || m.Provider != "" || m.OriginalOK != nil || seenTurn[m.TurnID]) {
				return false
			}
			if role == "tutor" && (m.TurnID != th.Messages[i-1].TurnID || !shortPlain(m.Model) || !shortPlain(m.Provider)) {
				return false
			}
			seenTurn[m.TurnID] = true
		}
	}
	seenMark := map[string]bool{}
	for _, id := range doc.NotMistakes {
		if kinds[id] != "mistake" || seenMark[id] {
			return false
		}
		seenMark[id] = true
	}
	return true
}

// restoreFollowups writes a document of a backup when its source was
// restored, it belongs to the restored review, and it keeps the live rules.
func restoreFollowups(ctx context.Context, q dbx.Execer, userID, workspaceID int64, source, id string, doc Followups) (bool, error) {
	if doc.Source != source || doc.SourceID != id || !ValidEntryID(id) {
		return false, nil
	}
	t, _, reviewOK, err := loadSource(ctx, q, userID, workspaceID, source, id)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !reviewOK || t.ReviewAt != doc.ReviewAt || !validStoredFollowups(doc, t) {
		return false, nil
	}
	var dup int
	if err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM journal_followups WHERE user_id = ? AND workspace_id = ? AND source = ? AND source_id = ?`,
		userID, workspaceID, source, id).Scan(&dup); err != nil {
		return false, err
	}
	if dup > 0 {
		return false, nil
	}
	if doc.NotMistakes == nil {
		doc.NotMistakes = []string{}
	}
	for i := range doc.Threads {
		for j := range doc.Threads[i].Messages {
			m := &doc.Threads[i].Messages[j]
			m.CreatedAt = stampOr(m.CreatedAt, stampNow())
		}
	}
	doc.UpdatedAt = stampOr(doc.UpdatedAt, stampNow())
	if err := putFollowups(ctx, q, userID, workspaceID, doc); err != nil {
		return false, err
	}
	return true, nil
}

// eachStoredFollowups lists the sources of the workspace's stored documents.
func eachStoredFollowups(ctx context.Context, q dbx.Execer, userID, workspaceID int64) ([][2]string, error) {
	rows, err := q.QueryContext(ctx, `SELECT source, source_id FROM journal_followups WHERE user_id = ? AND workspace_id = ?
		ORDER BY source DESC, source_id`, userID, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("journal: list follow-ups: %w", err)
	}
	defer rows.Close()
	var out [][2]string
	for rows.Next() {
		var s [2]string
		if err := rows.Scan(&s[0], &s[1]); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
