package api

import (
	"net/http"
	"strings"

	"qinqin/internal/levels"
	"qinqin/internal/lexicon"
	"qinqin/internal/model"
	"qinqin/internal/overlay"
	"qinqin/internal/pitch"
)

const (
	maxEntryBasesBody = 16 << 10 // POST /api/entries/bases: up to 500 ids
	maxEntryBasesIDs  = 500
	// maxBaseGlosses caps the glosses a base carries with "with": ["glosses"] (#305).
	maxBaseGlosses = 8
)

// entryBaseWith is one row of POST /api/entries/bases: the base, plus the
// members the request asked for with "with" (#305, the card browser).
type entryBaseWith struct {
	model.EntryBase
	Glosses *[]string       `json:"glosses,omitempty"`
	Levels  *[]lookupLevel  `json:"levels,omitempty"`
	Pitch   *[]pitchReading `json:"pitch,omitempty"`
}

// handleEntryBases serves POST /api/entries/bases {"ids":[...]}: the base
// rows (the shape of GET /api/schemes/{id}/entries) of 1 to 500 entries in
// first-occurrence order, unknown ids omitted, duplicates once. The
// caller's own overlay is applied, exactly as GET /api/entries/{id} does,
// so a deck list and the entry page agree; nothing of it reaches another
// user. It exists so a client can read a whole deck's written forms and
// readings in a few requests instead of one per entry. An optional
// "with": ["glosses", "levels"] adds the entry's glosses (entryGlosses, in
// the caller's gloss preference; the answer then varies on it) and
// its lowest level per scheme (the entry page's badge rule); "pitch" adds
// the pitch accent of its kana readings in the shape of GET
// /api/entries/{id}/pitch, of the readings the row shows (the dictionary
// corrections and the caller's own edit applied) (the hear-the-pitch drill sorts many words by pattern); unknown names
// are ignored (docs/contracts/decks/README.md "Entry bases").
func (s *dictAPI) handleEntryBases(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	var req struct {
		IDs  []int64  `json:"ids"`
		With []string `json:"with"`
	}
	if !decodeBody(w, r, &req, maxEntryBasesBody, true) {
		return
	}
	if len(req.IDs) == 0 || len(req.IDs) > maxEntryBasesIDs {
		writeError(w, http.StatusBadRequest, "bad_request", "ids must be 1 to 500 entry ids.")
		return
	}
	seen := make(map[int64]bool, len(req.IDs))
	ids := make([]int64, 0, len(req.IDs))
	for _, id := range req.IDs {
		if id <= 0 {
			writeError(w, http.StatusBadRequest, "bad_request", "ids must be 1 to 500 entry ids.")
			return
		}
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	var withGlosses, withLevels, withPitch bool
	for _, name := range req.With {
		switch name {
		case "glosses":
			withGlosses = true
		case "levels":
			withLevels = true
		case "pitch":
			withPitch = true
		}
	}
	store := lexicon.Store{DB: s.db}
	es, err := store.GetMany(r.Context(), ids)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	// The dictionary corrections (#333) first, the caller's overlay on top.
	es, _, err = s.correctEntries(r.Context(), es)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	list, err := entryBases(r.Context(), store, es)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	for i := range list {
		if err := overlay.Apply(r.Context(), s.db, u.ID, &list[i]); err != nil {
			writeInternal(w, r, err)
			return
		}
	}
	var lv map[int64][]levels.Level
	if withLevels && len(es) > 0 {
		found := make([]int64, len(es))
		for i, e := range es {
			found[i] = e.ID
		}
		if lv, err = levels.LowestPerScheme(r.Context(), s.db, found); err != nil {
			writeInternal(w, r, err)
			return
		}
	}
	pref := ""
	if withGlosses {
		varyGlossPreference(w)
		pref = s.glossPreferenceOf(r, u.ID)
	}
	var pitchPacks []pitch.PackInfo
	if withPitch {
		if pitchPacks, err = pitch.List(r.Context(), s.db); err != nil {
			writeInternal(w, r, err)
			return
		}
	}
	out := make([]entryBaseWith, len(list))
	for i := range list {
		out[i].EntryBase = list[i]
		if withGlosses {
			g := entryGlosses(lexicon.PreferGlossLanguage(es[i].Senses, pref))
			out[i].Glosses = &g
		}
		if withLevels {
			l := levelViews(lv[es[i].ID])
			out[i].Levels = &l
		}
		if withPitch {
			p, err := s.entryPitch(r.Context(), &es[i], pitchPacks, list[i].Readings)
			if err != nil {
				writeInternal(w, r, err)
				return
			}
			out[i].Pitch = &p
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// entryGlosses are the glosses of an entry's senses in sense order, blanks
// and repeats dropped, at most maxBaseGlosses; never nil. The handler hands
// it the senses in the caller's gloss preference order
// (lexicon.PreferGlossLanguage), so a Spanish dictionary installed first
// does not fill an English reader's eight glosses.
func entryGlosses(senses []lexicon.Sense) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, sn := range senses {
		for _, g := range sn.Glosses {
			g = strings.TrimSpace(g)
			if g == "" || seen[g] {
				continue
			}
			if len(out) == maxBaseGlosses {
				return out
			}
			seen[g] = true
			out = append(out, g)
		}
	}
	return out
}
