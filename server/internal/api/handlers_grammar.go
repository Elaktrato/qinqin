package api

import (
	"errors"
	"net/http"

	"qinqin/internal/grammar"
	"qinqin/internal/lexicon"
)

// handleListGrammar serves GET /api/grammar?language=<code>: the
// installed grammar packs of the language (every language when omitted)
// with credits, levels and lesson summaries. Public, like
// GET /api/schemes.
func (s *dictAPI) handleListGrammar(w http.ResponseWriter, r *http.Request) {
	packs, err := grammar.ListPacks(r.Context(), s.db, r.URL.Query().Get("language"))
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, packs)
}

// lessonResponse is the body of GET /api/grammar/{pack}/{lesson}: the
// lesson view plus the dictionary entries of its key words.
type lessonResponse struct {
	grammar.LessonView
	// WordEntries are the lesson's key words (Lesson.Words) that a
	// dictionary of the pack's language has, in the lesson's order, each
	// with the entry lookup picks for it (lexicon.BestWord); never nil.
	WordEntries []lessonWord `json:"wordEntries"`
}

// lessonWord is one key word of a lesson and its entry.
type lessonWord struct {
	Word    string `json:"word"`
	EntryID int64  `json:"entryId"`
}

// handleGrammarLesson serves GET /api/grammar/{pack}/{lesson}: the full
// lesson with its pack's credits, neighbouring lessons and the entries of
// its key words; 404 for an unknown or removed lesson. Public.
func (s *dictAPI) handleGrammarLesson(w http.ResponseWriter, r *http.Request) {
	view, err := grammar.LessonByID(r.Context(), s.db, r.PathValue("pack"), r.PathValue("lesson"))
	if errors.Is(err, grammar.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "No such grammar lesson.")
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	resp := lessonResponse{LessonView: view, WordEntries: []lessonWord{}}
	store := lexicon.Store{DB: s.db}
	for _, word := range view.Lesson.Words {
		e, err := store.BestWord(r.Context(), view.Pack.Language, word)
		if errors.Is(err, lexicon.ErrNotFound) {
			continue
		}
		if err != nil {
			writeInternal(w, r, err)
			return
		}
		resp.WordEntries = append(resp.WordEntries, lessonWord{Word: word, EntryID: e.ID})
	}
	writeJSON(w, http.StatusOK, resp)
}
