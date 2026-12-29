// Package explain keeps Explain this sentence's answers
// (docs/contracts/explain/README.md): it chooses the grammar lessons the
// model may link to, checks and cleans the model's answer against them, and
// saves it per user, language, explanation language and sentence, so asking
// about the same sentence again costs nothing.
package explain

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/ai"
	"qinqin/internal/grammar"
)

// Limits of a cleaned answer.
const (
	MaxTranslationRunes = 600
	MaxWords            = 80
	MaxWordRunes        = 40
	MaxWordFieldRunes   = 120
	MaxPoints           = 6
	MaxPointRunes       = 100
	MaxNoteRunes        = 500
)

// Word is one word or set phrase of the sentence.
type Word struct {
	Text    string `json:"text"`
	Reading string `json:"reading"`
	Meaning string `json:"meaning"`
	Role    string `json:"role"`
}

// GrammarPoint is one grammar point. Pack and Lesson name the installed lesson that
// teaches it and Title its title; all three are "" when no installed lesson
// does.
type GrammarPoint struct {
	Point  string `json:"point"`
	Note   string `json:"note"`
	Pack   string `json:"pack"`
	Lesson string `json:"lesson"`
	Title  string `json:"title"`
}

// Answer is a checked explanation.
type Answer struct {
	Translation string         `json:"translation"`
	Words       []Word         `json:"words"`
	Grammar     []GrammarPoint `json:"grammar"`
}

// Saved is an answer as kept, with what wrote it and when (RFC 3339, UTC).
type Saved struct {
	Answer
	Provider  string `json:"provider"`
	Model     string `json:"model"`
	CreatedAt string `json:"createdAt"`
}

// Lessons are the grammar lessons of a language the model may link to, by
// point ("<packId>:<lessonId>"), in the order they are listed.
type Lessons struct {
	List   []ai.ExplainLesson
	titles map[string]string
}

// Title is the title of a listed point and whether it is listed.
func (l Lessons) Title(point string) (string, bool) {
	t, ok := l.titles[point]
	return t, ok
}

// chosenPacks keeps one pack of each family (an own pack and the packs that
// explain it in another language): the one explained in explLang, else the
// own pack.
func chosenPacks(packs []grammar.PackInfo, explLang string) []grammar.PackInfo {
	inLang := map[string]bool{} // own pack ids with a pack explained in explLang
	for _, p := range packs {
		if p.GlossLanguage == explLang {
			inLang[cmpOr(p.TranslationOf, p.PackID)] = true
		}
	}
	var out []grammar.PackInfo
	for _, p := range packs {
		own := cmpOr(p.TranslationOf, p.PackID)
		if (inLang[own] && p.GlossLanguage == explLang) || (!inLang[own] && p.TranslationOf == "") {
			out = append(out, p)
		}
	}
	return out
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// LessonsFor lists the installed grammar lessons of language for sentence:
// one pack of each family (the one explained in explLang, "" meaning
// English, else the own pack), the lessons whose form the sentence holds
// first, then the rest in pack order, at most ai.MaxExplainLessons.
func LessonsFor(ctx context.Context, sqlDB *sql.DB, language, explLang, sentence string) (Lessons, error) {
	packs, err := grammar.ListPacks(ctx, sqlDB, language)
	if err != nil {
		return Lessons{}, err
	}
	packs = chosenPacks(packs, cmpOr(explLang, "en"))
	var all []grammar.PointTitle
	for _, p := range packs {
		for _, l := range p.Lessons {
			all = append(all, grammar.PointTitle{Point: p.PackID + ":" + l.ID, Title: l.Title, SameAs: l.SameAs})
		}
	}
	hits := grammar.NewFormIndex(language, all).Within(sentence)
	out := Lessons{titles: map[string]string{}}
	add := func(p grammar.PointTitle) {
		if _, seen := out.titles[p.Point]; seen || len(out.List) >= ai.MaxExplainLessons {
			return
		}
		out.titles[p.Point] = p.Title
		out.List = append(out.List, ai.ExplainLesson{Point: p.Point, Title: p.Title})
	}
	for _, p := range all {
		if slices.Contains(hits, p.Point) {
			add(p)
		}
	}
	for _, p := range all {
		add(p)
	}
	return out, nil
}

// clean is s with control characters as spaces, runs of white space as one,
// trimmed and cut to max runes.
func clean(s string, max int) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == utf8.RuneError {
			return ' '
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > max {
		s = strings.TrimSpace(string(r[:max]))
	}
	return s
}

// Clean checks a reply: the translation and at least one word are required
// (else ok is false); a word's text must be the sentence's own (a word that
// is not is dropped), a grammar point needs a name, and a lesson link stays
// only when lessons lists it.
func Clean(sentence string, reply ai.ExplainReply, lessons Lessons) (Answer, bool) {
	a := Answer{Translation: clean(reply.Translation, MaxTranslationRunes), Words: []Word{}, Grammar: []GrammarPoint{}}
	for _, w := range reply.Words {
		text := clean(w.Text, MaxWordRunes)
		if text == "" || !strings.Contains(sentence, text) || len(a.Words) >= MaxWords {
			continue
		}
		a.Words = append(a.Words, Word{Text: text, Reading: clean(w.Reading, MaxWordFieldRunes),
			Meaning: clean(w.Meaning, MaxWordFieldRunes), Role: clean(w.Role, MaxWordFieldRunes)})
	}
	for _, g := range reply.Grammar {
		p := GrammarPoint{Point: clean(g.Point, MaxPointRunes), Note: clean(g.Note, MaxNoteRunes)}
		if p.Point == "" || len(a.Grammar) >= MaxPoints {
			continue
		}
		point := strings.TrimSpace(g.Lesson)
		if title, ok := lessons.Title(point); ok {
			p.Pack, p.Lesson, _ = grammar.SplitPoint(point)
			p.Title = title
		}
		a.Grammar = append(a.Grammar, p)
	}
	return a, a.Translation != "" && len(a.Words) > 0
}

// Key names one saved answer.
type Key struct {
	UserID                                  int64
	Language, ExplanationLanguage, Sentence string
}

// Get is the saved answer of k with its lesson links checked against the
// installed lessons (a link to one no longer installed is dropped), and
// whether there is one.
func Get(ctx context.Context, sqlDB *sql.DB, k Key) (Saved, bool, error) {
	var s Saved
	var raw string
	err := sqlDB.QueryRowContext(ctx, `SELECT answer, provider, model, created_at FROM sentence_explanations
		WHERE user_id = ? AND language = ? AND explanation_language = ? AND sentence = ?`,
		k.UserID, k.Language, k.ExplanationLanguage, k.Sentence).Scan(&raw, &s.Provider, &s.Model, &s.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Saved{}, false, nil
	}
	if err != nil {
		return Saved{}, false, fmt.Errorf("explain: read: %w", err)
	}
	if err := json.Unmarshal([]byte(raw), &s.Answer); err != nil {
		return Saved{}, false, fmt.Errorf("explain: decode: %w", err)
	}
	if s.Words == nil {
		s.Words = []Word{}
	}
	if s.Grammar == nil {
		s.Grammar = []GrammarPoint{}
	}
	for i, g := range s.Grammar {
		if g.Pack == "" {
			continue
		}
		v, err := grammar.LessonByID(ctx, sqlDB, g.Pack, g.Lesson)
		if errors.Is(err, grammar.ErrNotFound) {
			s.Grammar[i].Pack, s.Grammar[i].Lesson, s.Grammar[i].Title = "", "", ""
			continue
		}
		if err != nil {
			return Saved{}, false, err
		}
		s.Grammar[i].Title = v.Lesson.Title
	}
	return s, true, nil
}

// MaxSavedPerUser is how many saved answers one user keeps: past it, Save
// drops the oldest (a generous bound on what a user's key can store).
const MaxSavedPerUser = 10000

// maxSaved is MaxSavedPerUser; a test lowers it.
var maxSaved = MaxSavedPerUser

// Save keeps a as k's answer (replacing an older one), written by provider
// and model now, drops the user's oldest answers past MaxSavedPerUser, and
// answers it as saved.
func Save(ctx context.Context, sqlDB *sql.DB, k Key, a Answer, provider, model string, now time.Time) (Saved, error) {
	raw, err := json.Marshal(a)
	if err != nil {
		return Saved{}, fmt.Errorf("explain: encode: %w", err)
	}
	s := Saved{Answer: a, Provider: provider, Model: model, CreatedAt: now.UTC().Format(time.RFC3339)}
	_, err = sqlDB.ExecContext(ctx, `INSERT INTO sentence_explanations
		(user_id, language, explanation_language, sentence, answer, provider, model, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (user_id, language, explanation_language, sentence) DO UPDATE SET
		answer = excluded.answer, provider = excluded.provider, model = excluded.model, created_at = excluded.created_at`,
		k.UserID, k.Language, k.ExplanationLanguage, k.Sentence, string(raw), provider, model, s.CreatedAt)
	if err != nil {
		return Saved{}, fmt.Errorf("explain: save: %w", err)
	}
	if _, err := sqlDB.ExecContext(ctx, `DELETE FROM sentence_explanations WHERE user_id = ?1 AND id NOT IN (
		SELECT id FROM sentence_explanations WHERE user_id = ?1 ORDER BY created_at DESC, id DESC LIMIT ?2)`,
		k.UserID, maxSaved); err != nil {
		return Saved{}, fmt.Errorf("explain: trim: %w", err)
	}
	return s, nil
}
