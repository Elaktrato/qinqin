package api

import (
	"net/http"

	"qinqin/internal/levels"
	"qinqin/internal/lexicon"
)

// handleEntryHomophones serves GET /api/entries/{id}/homophones (#135, the
// listening card's answer; docs/contracts/cards/listening.json): the other
// words of the entry's language that sound the same (a reading of the
// language's sound type with the same lexicon.SoundKey), ranked (a level
// list's words first, then priority), at most lexicon.MaxHomophones, each
// with its base fields and the first gloss of each dictionary (as a search
// hit). A language without sound readings answers none. Signed-in only, like
// the compounds; nothing of the caller is read.
func (s *dictAPI) handleEntryHomophones(w http.ResponseWriter, r *http.Request) {
	e, ok := s.entryFromPath(w, r)
	if !ok {
		return
	}
	store := lexicon.Store{DB: s.db}
	found, err := store.HomophoneCandidates(r.Context(), *e)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	ids := make([]int64, len(found))
	for i, f := range found {
		ids[i] = f.ID
	}
	ords, err := levels.LowestOrd(r.Context(), s.db, ids)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	for i := range found {
		if ord, ok := ords[found[i].ID]; ok {
			found[i].Level = ord
		}
	}
	picked := lexicon.RankHomophones(found)
	pickedIDs := make([]int64, len(picked))
	for i, c := range picked {
		pickedIDs[i] = c.ID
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
	out := make([]compoundWord, 0, len(picked))
	for _, c := range picked {
		if word, ok := byID[c.ID]; ok {
			out = append(out, word)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"homophones": out})
}
