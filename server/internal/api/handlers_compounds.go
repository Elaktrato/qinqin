package api

import (
	"net/http"

	"qinqin/internal/levels"
	"qinqin/internal/lexicon"
	"qinqin/internal/model"
)

// compoundWord is one word of a word map's compounds: the entry's base
// fields and the first gloss of each dictionary (as a search hit).
type compoundWord struct {
	model.EntryBase
	Glosses []searchGloss `json:"glosses"`
}

// compoundGroup is the words that contain one character.
type compoundGroup struct {
	Char  string         `json:"char"`
	Words []compoundWord `json:"words"`
}

// handleEntryCompounds serves GET /api/entries/{id}/compounds (#276, the
// word map; docs/contracts/aids/word-map.json): for each Han character of
// the entry's written form, the words of its language that contain it,
// ranked (lexicon.RankCompounds: a level list's words first). A word with
// no Han character answers no groups. Signed-in only, like the entry's
// picture; nothing of the caller is read.
func (s *server) handleEntryCompounds(w http.ResponseWriter, r *http.Request) {
	if s.requireUser(w, r) == nil {
		return
	}
	e, ok := s.entryFromPath(w, r)
	if !ok {
		return
	}
	store := lexicon.Store{DB: s.db}
	written := e.Headword()
	chars := lexicon.CompoundChars(written)
	groups := make([][]lexicon.CompoundCandidate, len(chars))
	var ids []int64
	for i, c := range chars {
		found, err := store.CompoundCandidates(r.Context(), e.Language, c, written, e.ID)
		if err != nil {
			writeInternal(w, r)
			return
		}
		groups[i] = found
		for _, f := range found {
			ids = append(ids, f.ID)
		}
	}
	ords, err := levels.LowestOrd(r.Context(), s.db, ids)
	if err != nil {
		writeInternal(w, r)
		return
	}
	for _, g := range groups {
		for j := range g {
			if ord, ok := ords[g[j].ID]; ok {
				g[j].Level = ord
			}
		}
	}
	picked := lexicon.RankCompounds(groups, lexicon.CompoundsPerChar(len(chars)))
	var pickedIDs []int64
	for _, g := range picked {
		for _, c := range g {
			pickedIDs = append(pickedIDs, c.ID)
		}
	}
	loaded, err := store.GetMany(r.Context(), pickedIDs)
	if err != nil {
		writeInternal(w, r)
		return
	}
	bases, err := entryBases(r.Context(), store, loaded)
	if err != nil {
		writeInternal(w, r)
		return
	}
	byID := map[int64]compoundWord{}
	for i, le := range loaded {
		byID[le.ID] = compoundWord{EntryBase: bases[i], Glosses: firstGlosses(le)}
	}
	out := make([]compoundGroup, 0, len(chars))
	for i, g := range picked {
		group := compoundGroup{Char: chars[i], Words: []compoundWord{}}
		for _, c := range g {
			if word, ok := byID[c.ID]; ok {
				group.Words = append(group.Words, word)
			}
		}
		out = append(out, group)
	}
	writeJSON(w, http.StatusOK, map[string]any{"compounds": out})
}
