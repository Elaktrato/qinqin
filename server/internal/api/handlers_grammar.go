package api

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"qinqin/internal/grammar"
)

// grammarListFormat versions the list's shape inside the ETag: a change
// to the fields bumps it, so a validator issued for the old shape over
// unchanged packs never earns a 304.
const grammarListFormat = 1

// grammarListPayloads keeps the encoded GET /api/grammar answers per
// language and form (with or without the lesson summaries) under
// grammar.Version: a repeat load reads a few index ends instead of every
// lesson's content (#1050).
type grammarListPayloads struct{ payloadCache }

func (c *grammarListPayloads) get(ctx context.Context, sqlDB *sql.DB, language string, lessons bool) (*charactersPayload, error) {
	form := "credits"
	if lessons {
		form = "lessons"
	}
	// Only well-formed codes are kept, so arbitrary values cannot grow the
	// cache; any other value lists nothing, as the query would.
	return c.payloadCache.get(language+"/"+form, language == "" || validLanguageParam(language),
		func() (string, error) { return grammar.Version(ctx, sqlDB) },
		func(version string) (*charactersPayload, error) {
			list := grammar.ListPackCredits
			if lessons {
				list = grammar.ListPacks
			}
			packs, err := list(ctx, sqlDB, language)
			if err != nil {
				return nil, err
			}
			sum := sha256.Sum256([]byte(version))
			return encodePayload(packs, version, fmt.Sprintf(`W/"grammar%d-%s-%s-%d-%s"`,
				grammarListFormat, language, form, len(packs), hex.EncodeToString(sum[:8])))
		})
}

// handleListGrammar serves GET /api/grammar?language=<code>&lessons=0:
// the installed grammar packs of the language (every language when
// omitted) with credits, levels and lesson summaries; lessons=0 leaves the
// summaries out (the Sources page lists only the credits). Public, like
// GET /api/schemes.
//
// The body is gzip-compressed when Accept-Encoding allows and carries a
// weak ETag with `Cache-Control: private, max-age=0, must-revalidate`, as
// GET /api/characters: a revalidation over unchanged packs gets a bodyless
// 304.
func (s *dictAPI) handleListGrammar(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	language := strings.ToLower(strings.TrimSpace(q.Get("language")))
	p, err := s.grammarList.get(r.Context(), s.db, language, q.Get("lessons") != "0")
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	servePayload(w, r, p)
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
// its key words, for a signed-in caller; 404 for an unknown or removed lesson.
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
	for _, word := range view.Lesson.Words {
		id, ok, err := grammar.KeyWordEntry(r.Context(), s.db, view.Pack.Language, word)
		if err != nil {
			writeInternal(w, r, err)
			return
		}
		if ok {
			resp.WordEntries = append(resp.WordEntries, lessonWord{Word: word, EntryID: id})
		}
	}
	writeJSON(w, http.StatusOK, resp)
}
