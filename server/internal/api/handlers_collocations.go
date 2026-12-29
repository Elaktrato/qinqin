package api

import (
	"net/http"

	"qinqin/internal/collocations"
	"qinqin/internal/lexicon"
)

// Collocation answer limits (docs/contracts/collocations/README.md): the phrases an entry shows, the drill's
// entries per request, phrases per entry, the phrases tried per entry to find them and choices per question.
const (
	collocationsShown       = 40
	maxCollocationDrillBody = 16 << 10 // POST /api/drills/collocations/words: up to 500 ids
	maxCollocationDrillIDs  = 500
	collocationDrillPerWord = 3
	collocationDrillTried   = 12 // each try walks the pack's drill pool (collocations.DrillPoolSize)
	collocationDrillChoices = 4
)

// collocationsAnswer is GET /api/entries/{id}/collocations (docs/contracts/collocations/, answer.json): the
// entry's typical phrases in the pack's order, how many the pack has in all, and the pack's credit; none is
// {"collocations":[],"total":0,"source":null}.
type collocationsAnswer struct {
	Collocations []collocationBody `json:"collocations"`
	Total        int               `json:"total"`
	Source       *packCredit       `json:"source"`
}

// collocationBody is one phrase: the phrase, the part of it that goes with the word, its reading and meaning
// (both may be empty).
type collocationBody struct {
	Phrase  string `json:"phrase"`
	Partner string `json:"partner"`
	Reading string `json:"reading"`
	Meaning string `json:"meaning"`
}

// packCredit is the credit a client shows with data from a pack.
type packCredit struct {
	PackID  string `json:"packId"`
	Name    string `json:"name"`
	License string `json:"license"`
}

func bodyOf(r collocations.Row) collocationBody {
	return collocationBody{Phrase: r.Phrase, Partner: r.Partner, Reading: r.Reading, Meaning: r.Meaning}
}

// handleEntryCollocations serves GET /api/entries/{id}/collocations: the words that go together with the entry's
// headword (eine Entscheidung treffen, 打电话), up to 40 phrases from the first installed collocation pack of its
// language that lists the headword (by spelling, else lower case except in German), in the pack's order, with the total and the
// pack's credit. Signed-in only, like the word families. None is {"collocations":[],"total":0,"source":null}.
func (s *dictAPI) handleEntryCollocations(w http.ResponseWriter, r *http.Request) {
	e, ok := s.entryFromPath(w, r)
	if !ok {
		return
	}
	found, ok, err := collocations.Lookup(r.Context(), s.db, e.Language, e.Headword())
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	out := collocationsAnswer{Collocations: []collocationBody{}}
	if ok {
		for _, row := range found.Rows[:min(collocationsShown, len(found.Rows))] {
			out.Collocations = append(out.Collocations, bodyOf(row))
		}
		out.Total = len(found.Rows)
		out.Source = &packCredit{PackID: found.Pack.PackID, Name: found.Pack.Name, License: found.Pack.License}
	}
	writeJSON(w, http.StatusOK, out)
}

// collocationDrillAnswer is POST /api/drills/collocations/words: the asked entries that have phrases, in the order
// asked, each once.
type collocationDrillAnswer struct {
	Words []collocationDrillWord `json:"words"`
}

// collocationDrillWord is one entry of the drill: its id, headword and language, and up to 3 of its phrases, each
// with its choices.
type collocationDrillWord struct {
	ID           int64                    `json:"id"`
	Word         string                   `json:"word"`
	Language     string                   `json:"language"`
	Collocations []collocationDrillPhrase `json:"collocations"`
}

// collocationDrillPhrase is a phrase with the partner the question hides and 4 choices (the partner among them) in
// a fixed order.
type collocationDrillPhrase struct {
	collocationBody
	Choices []string `json:"choices"`
}

// handleCollocationDrillWords serves POST /api/drills/collocations/words {"ids":[...]}: the words of the
// collocation drill among 1 to 500 entries: each entry whose headword a collocation pack of its language lists, with
// its first 3 phrases, each with the partner and three wrong choices (partners of other words of the pack on the same
// side of their word, the most alike first; collocations.Choices). A phrase with fewer than four choices is left
// out (only the entry's first 12 phrases are tried), an entry with no phrase left too. Unknown ids are skipped. A
// request spends a token of the caller's "lookup" bucket, as GET /api/lookup does: 429 rate_limited without one.
func (s *dictAPI) handleCollocationDrillWords(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs []int64 `json:"ids"`
	}
	if !decodeBody(w, r, &req, maxCollocationDrillBody, true) {
		return
	}
	if len(req.IDs) == 0 || len(req.IDs) > maxCollocationDrillIDs {
		writeError(w, http.StatusBadRequest, "bad_request", "ids must be 1 to 500 entry ids.")
		return
	}
	for _, id := range req.IDs {
		if id <= 0 {
			writeError(w, http.StatusBadRequest, "bad_request", "ids must be 1 to 500 entry ids.")
			return
		}
	}
	// One request walks the drill pool up to 6,000 times: it spends a token of the "lookup" bucket.
	if !s.allowLookup(w, r) {
		return
	}
	ctx := r.Context()
	entries, err := lexicon.Store{DB: s.db}.GetMany(ctx, req.IDs)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	packs, err := collocations.List(ctx, s.db)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	out := collocationDrillAnswer{Words: []collocationDrillWord{}}
	pools := map[string]*collocations.Pool{}
	seen := map[int64]bool{}
	for _, e := range entries {
		if seen[e.ID] {
			continue
		}
		seen[e.ID] = true
		found, ok, err := collocations.LookupIn(ctx, s.db, packs, e.Language, e.Headword())
		if err != nil {
			writeInternal(w, r, err)
			return
		}
		if !ok {
			continue
		}
		pool, have := pools[found.Pack.PackID]
		if !have {
			if pool, err = collocations.CachedDrillPool(ctx, s.db, found.Pack); err != nil {
				writeInternal(w, r, err)
				return
			}
			pools[found.Pack.PackID] = pool
		}
		partners := make([]string, len(found.Rows))
		for i, row := range found.Rows {
			partners[i] = row.Partner
		}
		word := collocationDrillWord{ID: e.ID, Word: e.Headword(), Language: e.Language, Collocations: []collocationDrillPhrase{}}
		for _, row := range found.Rows[:min(collocationDrillTried, len(found.Rows))] {
			if len(word.Collocations) == collocationDrillPerWord {
				break
			}
			choices := pool.Choices(row, partners, collocationDrillChoices)
			if len(choices) < collocationDrillChoices {
				continue
			}
			word.Collocations = append(word.Collocations, collocationDrillPhrase{collocationBody: bodyOf(row), Choices: choices})
		}
		if len(word.Collocations) > 0 {
			out.Words = append(out.Words, word)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// collocationPackBody is one installed collocation pack as GET /api/collocation-packs serves it, with the credits
// the Sources page shows.
type collocationPackBody struct {
	PackID      string `json:"packId"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Language    string `json:"language"`
	License     string `json:"license"`
	Attribution string `json:"attribution"`
	Notice      string `json:"notice"`
}

// handleListCollocationPacks serves GET /api/collocation-packs with every installed collocation pack's credits, by
// pack id.
func (s *dictAPI) handleListCollocationPacks(w http.ResponseWriter, r *http.Request) {
	list, err := collocations.List(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	out := make([]collocationPackBody, 0, len(list))
	for _, p := range list {
		out = append(out, collocationPackBody{PackID: p.PackID, Name: p.Name, Version: p.Version, Language: p.Language,
			License: p.License, Attribution: p.Attribution, Notice: p.Notice})
	}
	writeJSON(w, http.StatusOK, out)
}
