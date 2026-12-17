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
// picture; of the caller only the interface language is read (the glosses
// prefer it, glossPreference).
func (s *dictAPI) handleEntryCompounds(w http.ResponseWriter, r *http.Request) {
	e, ok := s.entryFromPath(w, r)
	if !ok {
		return
	}
	store := lexicon.Store{DB: s.db}
	written := e.Headword()
	chars := lexicon.CompoundChars(written)
	groups := make([][]lexicon.CompoundCandidate, len(chars))
	for i, c := range chars {
		found, err := store.CompoundCandidates(r.Context(), e.Language, c, written, e.ID)
		if err != nil {
			writeInternal(w, r, err)
			return
		}
		ids := make([]int64, len(found))
		for j, f := range found {
			ids[j] = f.ID
		}
		ords, err := levels.LowestOrd(r.Context(), s.db, ids)
		if err != nil {
			writeInternal(w, r, err)
			return
		}
		for j := range found {
			if ord, ok := ords[found[j].ID]; ok {
				found[j].Level = ord
			}
		}
		groups[i] = found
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
		writeInternal(w, r, err)
		return
	}
	bases, err := entryBases(r.Context(), store, loaded)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	gloss := s.glossPreferenceOf(r, userOf(r).ID)
	varyGlossPreference(w)
	byID := map[int64]compoundWord{}
	for i, le := range loaded {
		byID[le.ID] = compoundWord{EntryBase: bases[i], Glosses: firstGlosses(le, gloss)}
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
