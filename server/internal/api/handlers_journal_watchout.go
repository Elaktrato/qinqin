package api

import (
	"errors"
	"net/http"
	"slices"
	"strings"

	"qinqin/internal/grammar"
	"qinqin/internal/journal"
	"qinqin/internal/workspaces"
)

// watchOutAnswer is the answer of GET /api/journal/watch-out/{pack}/{lesson}
// (#375, docs/contracts/journal/watch-out.json).
type watchOutAnswer struct {
	Point string                   `json:"point"`
	Items []journal.GrammarMistake `json:"items"`
	More  int                      `json:"more"`
}

// handleJournalWatchOut serves GET /api/journal/watch-out/{pack}/{lesson}
// ?workspace=: the caller's own journal corrections in that workspace that
// match the grammar point, newest entries first, at most
// journal.WatchOutItems with the rest counted in more. Computed on read;
// nothing is stored. An unknown point is 404 not_found; a point of another
// language than the workspace's has no items.
func (s *studyAPI) handleJournalWatchOut(w http.ResponseWriter, r *http.Request) {
	userID, ws, ok := s.journalScope(w, r)
	if !ok {
		return
	}
	view, err := grammar.LessonByID(r.Context(), s.db, r.PathValue("pack"), r.PathValue("lesson"))
	if errors.Is(err, grammar.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "No such grammar lesson.")
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	point := view.Pack.PackID + ":" + view.Lesson.ID
	answer := watchOutAnswer{Point: point, Items: []journal.GrammarMistake{}}
	language, err := workspaces.Language(r.Context(), s.db, userID, ws)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	if primarySubtag(language) != primarySubtag(view.Pack.Language) {
		writeJSON(w, http.StatusOK, answer)
		return
	}
	mistakes, err := journal.GrammarMistakes(r.Context(), s.db, userID, ws)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	if len(mistakes) > 0 {
		ix, err := grammar.LoadFormIndex(r.Context(), s.db, view.Pack.Language)
		if err != nil {
			writeInternal(w, r, err)
			return
		}
		for _, m := range mistakes {
			if !slices.Contains(ix.Match(m.Quote, m.Correction), point) {
				continue
			}
			if len(answer.Items) < journal.WatchOutItems {
				answer.Items = append(answer.Items, m)
			} else {
				answer.More++
			}
		}
	}
	writeJSON(w, http.StatusOK, answer)
}

// primarySubtag is a language code's first subtag, lower case (zh-Hant: zh).
func primarySubtag(code string) string {
	p, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(code)), "-")
	return p
}
