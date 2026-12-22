package api

import (
	"context"
	"net/http"
	"strings"
	"unicode/utf8"

	"qinqin/internal/ai"
	"qinqin/internal/library"
	"qinqin/internal/randx"
	"qinqin/internal/story"
)

// A story from the learner's due words (docs/contracts/story/): the client
// picks the words of the cards due next; the learner's AI provider (or the
// server's, #342) writes a short graded story around them in the workspace's
// language; the server checks it (internal/story) and keeps it as a book of
// the workspace (source "story"), so the reader's lookups, read-aloud and
// questions all work on it.

const (
	// maxStoryBody bounds a body: ai.MaxStoryWords words and readings of
	// ai.MaxStoryWordRunes, a topic and the short fields (4 bytes a rune, escaped).
	maxStoryBody = 16 << 10
	// storySource is the source of a book written from due words.
	storySource = "story"
	// maxStoryStoredBytes bounds the stored chapter of any story the checks
	// let through: story.MaxTextRunes and a title at 6 bytes a rune (a JSON
	// escape such as \u003c is the longest form) plus the paragraphs' JSON.
	maxStoryStoredBytes = (story.MaxTextRunes+story.MaxTitleRunes)*6 + story.MaxParagraphs*32 + 256
)

var (
	errStoryFewWords  = &apiError{"empty", "Pick at least two words for the story."}
	errStoryManyWords = &apiError{"too_long", "Too many words for one story."}
)

// storyAnswer is POST /api/reader/story's answer: the new book, the words the
// story uses and those it left out, and the provider and model that wrote it.
type storyAnswer struct {
	Book     library.Book `json:"book"`
	Used     []string     `json:"used"`
	Missed   []string     `json:"missed"`
	Provider string       `json:"provider"`
	Model    string       `json:"model"`
}

// storyWordIn is one word of a request.
type storyWordIn struct {
	Written string `json:"written"`
	Reading string `json:"reading,omitempty"`
}

// storyWords checks the words: each on one line, the empty ones and repeats
// (by written form) dropped; 400 for one over ai.MaxStoryWordRunes, 422 empty
// for fewer than ai.MinStoryWords and too_long for more than ai.MaxStoryWords.
func storyWords(w http.ResponseWriter, r *http.Request, in []storyWordIn) ([]ai.StoryWord, bool) {
	var out []ai.StoryWord
	seen := map[string]bool{}
	for _, word := range in {
		written := strings.Join(strings.Fields(word.Written), " ")
		reading := strings.Join(strings.Fields(word.Reading), " ")
		if utf8.RuneCountInString(written) > ai.MaxStoryWordRunes || utf8.RuneCountInString(reading) > ai.MaxStoryWordRunes {
			writeError(w, http.StatusBadRequest, "bad_request", "A word or reading is too long.")
			return nil, false
		}
		if written == "" || seen[written] {
			continue
		}
		seen[written] = true
		out = append(out, ai.StoryWord{Written: written, Reading: reading})
	}
	switch {
	case len(out) < ai.MinStoryWords:
		writeAIError(w, r, errStoryFewWords)
		return nil, false
	case len(out) > ai.MaxStoryWords:
		writeAIError(w, r, errStoryManyWords)
		return nil, false
	}
	return out, true
}

// handleStory serves POST /api/reader/story {workspaceId, level, words,
// topic?, explanationLanguage?}: a story around the words, kept as a book of
// the workspace (201).
func (s *studyAPI) handleStory(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	var in struct {
		WorkspaceID         int64         `json:"workspaceId"`
		Level               string        `json:"level"`
		Words               []storyWordIn `json:"words"`
		Topic               string        `json:"topic,omitempty"`
		ExplanationLanguage string        `json:"explanationLanguage,omitempty"`
	}
	if !decodeBody(w, r, &in, maxStoryBody, true) || !explanationLanguageOK(w, in.ExplanationLanguage) {
		return
	}
	switch {
	case in.WorkspaceID <= 0:
		writeError(w, http.StatusBadRequest, "bad_request", "workspaceId required.")
		return
	case !ai.ValidLevel(in.Level):
		writeError(w, http.StatusBadRequest, "bad_request", "level must be one of "+strings.Join(ai.Levels, ", ")+".")
		return
	case utf8.RuneCountInString(in.Topic) > ai.MaxStoryTopicRunes:
		writeError(w, http.StatusBadRequest, "bad_request", "topic is too long.")
		return
	}
	words, ok := storyWords(w, r, in.Words)
	if !ok {
		return
	}
	store := s.library()
	lang, err := store.WorkspaceLanguage(r.Context(), u.ID, in.WorkspaceID)
	if err != nil {
		libraryError(w, r, err)
		return
	}
	// A learner without room for the longest story is refused before the
	// provider is paid; a story that was paid for is always kept.
	if s.refuseOverQuota(w, r, u.ID, sourceBookRule, maxStoryStoredBytes) {
		return
	}
	written := make([]string, len(words))
	for i, word := range words {
		written[i] = word.Written
	}
	var st story.Story
	var model string
	run, err := s.runAI(r, u.ID, "story", func(ctx context.Context, p ai.Provider, spec ai.ProviderSpec, cr ai.Credentials) (ai.CallResult, error) {
		reply, err := p.Story(ctx, cr, ai.StoryRequest{Language: lang, Level: in.Level, Topic: strings.TrimSpace(in.Topic),
			ExplanationLanguage: in.ExplanationLanguage, Words: words})
		call := ai.CallResult{Model: reply.Model, Usage: reply.Usage, Calls: reply.Calls}
		if err != nil {
			return call, err
		}
		var ok bool
		if st, ok = story.Clean(lang, written, reply); !ok {
			return call, ai.ErrBadReply
		}
		model = firstNonEmpty(reply.Model, cr.Model)
		return call, nil
	})
	if err != nil {
		writeAIError(w, r, err)
		return
	}
	// The provider was paid: the story is kept even when the client has gone
	// meanwhile (a closed tab, a phone put away), as the journal keeps a review.
	r = r.WithContext(context.WithoutCancel(r.Context()))
	chapter := library.Chapter{Title: st.Title}
	for _, p := range st.Paragraphs {
		chapter.Paragraphs = append(chapter.Paragraphs, library.Paragraph{{Text: p}})
	}
	chapters := []library.Chapter{chapter}
	book, err := store.Create(r.Context(), library.Book{
		UserID:      u.ID,
		WorkspaceID: in.WorkspaceID,
		Language:    lang,
		Title:       st.Title,
		Author:      st.TitleTranslation,
		Source:      storySource,
		SourceID:    randx.Hex(16),
		Attribution: strings.Join(written, " · "),
	}, chapters)
	if err != nil {
		libraryError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, storyAnswer{Book: book, Used: nonNil(st.Used), Missed: nonNil(st.Missed),
		Provider: run.Spec.ID, Model: model})
}
