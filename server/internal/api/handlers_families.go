package api

import (
	"cmp"
	"net/http"
	"slices"

	"qinqin/internal/families"
	"qinqin/internal/freq"
	"qinqin/internal/lexicon"
)

// Word family answer limits (docs/contracts/families/README.md, "The
// answer"): the words a family shows, and how many of its most frequent
// words are looked up in the dictionary to find them.
const (
	familyWordsShown  = 24
	familyWordsTriedN = 96
)

// familiesAnswer is GET /api/entries/{id}/families (docs/contracts/families/,
// answer.json): the entry's word families, the largest first; none is [].
type familiesAnswer struct {
	Families []familyBody `json:"families"`
}

// familyBody is one family: its root, its most frequent words with a
// dictionary entry, how many words it has in all, and the pack it comes
// from.
type familyBody struct {
	Root   familyWord   `json:"root"`
	Words  []familyWord `json:"words"`
	Total  int          `json:"total"`
	Source familySource `json:"source"`
}

// familyWord is one word of a family: its spelling in the pack, the word it
// is made from (empty for the root), and its dictionary entry with the first
// gloss of each dictionary (as a search hit), null when no dictionary has
// the word.
type familyWord struct {
	Word  string        `json:"word"`
	From  string        `json:"from"`
	Entry *compoundWord `json:"entry"`
}

// familySource is the credit a client shows with a family.
type familySource struct {
	PackID  string `json:"packId"`
	Name    string `json:"name"`
	License string `json:"license"`
}

// handleEntryFamilies serves GET /api/entries/{id}/families: the word
// families of the entry's headword from the installed family packs of its
// language (families.Lookup: up the links to the words it comes from, then
// down to every word made from them). Each family shows its root and up to
// 24 of its other words that a dictionary has, the most frequent first (by
// the installed frequency packs, then nearest the root), the entry itself
// and words whose only meanings are rude left out, with the total count of
// its words. Signed-in only, like the word map; of the caller only the
// interface language is read (the glosses prefer it). No family is
// {"families":[]}.
func (s *dictAPI) handleEntryFamilies(w http.ResponseWriter, r *http.Request) {
	e, ok := s.entryFromPath(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	found, err := families.Lookup(ctx, s.db, e.Language, e.Headword())
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	out := familiesAnswer{Families: []familyBody{}}
	if len(found) == 0 {
		writeJSON(w, http.StatusOK, out)
		return
	}
	var terms []string
	for _, f := range found {
		terms = append(terms, f.Root)
		for _, m := range f.Members {
			terms = append(terms, m.Word)
		}
	}
	hits, err := freq.Store{DB: s.db}.Lookup(ctx, terms, nil)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	rank := func(word string) int {
		if h := hits[word]; len(h) > 0 {
			return h[0].Rank
		}
		return int(^uint(0) >> 1)
	}
	tried := make([][]families.Member, len(found))
	var forms []string
	for i, f := range found {
		ms := slices.Clone(f.Members)
		slices.SortStableFunc(ms, func(a, b families.Member) int {
			return cmp.Or(cmp.Compare(rank(a.Word), rank(b.Word)), cmp.Compare(a.Depth, b.Depth))
		})
		tried[i] = ms[:min(familyWordsTriedN, len(ms))]
		forms = append(forms, f.Root)
		for _, m := range tried[i] {
			forms = append(forms, m.Word)
		}
	}
	store := lexicon.Store{DB: s.db}
	byForm, err := store.ByForm(ctx, e.Language, forms)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	// ByForm loads its entries fully: no second read.
	picked := map[string]int64{}
	var loaded []lexicon.Entry
	for _, form := range forms {
		if _, done := picked[form]; done {
			continue
		}
		picked[form] = 0
		if p := pickFamilyEntry(byForm[form], form); p != nil {
			picked[form] = p.ID
			if !slices.ContainsFunc(loaded, func(x lexicon.Entry) bool { return x.ID == p.ID }) {
				loaded = append(loaded, *p)
			}
		}
	}
	bases, err := entryBases(ctx, store, loaded)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	gloss := s.glossPreferenceOf(r, userOf(r).ID)
	varyGlossPreference(w)
	byID := map[int64]*compoundWord{}
	for i, le := range loaded {
		glosses := firstGlosses(le, gloss)
		if len(glosses) == 0 || onlyRude(le) {
			continue // only rude meanings, or none: never shown in a family
		}
		byID[le.ID] = &compoundWord{EntryBase: bases[i], Glosses: glosses}
	}
	for i, f := range found {
		body := familyBody{
			Root:   familyWord{Word: f.Root, Entry: byID[picked[f.Root]]},
			Words:  []familyWord{},
			Total:  len(f.Members),
			Source: familySource{PackID: f.Pack.PackID, Name: f.Pack.Name, License: f.Pack.License},
		}
		for _, m := range tried[i] {
			if len(body.Words) == familyWordsShown {
				break
			}
			id := picked[m.Word]
			if id == 0 || id == e.ID || byID[id] == nil {
				continue
			}
			body.Words = append(body.Words, familyWord{Word: m.Word, From: m.From, Entry: byID[id]})
		}
		out.Families = append(out.Families, body)
	}
	writeJSON(w, http.StatusOK, out)
}

// onlyRude: every meaning of the entry is rude (a sensitive unit:
// vulgar, derogatory, a slur; docs/contracts/senses/).
func onlyRude(e lexicon.Entry) bool {
	units := lexicon.DisplaySenses(e.Senses, "")
	return len(units) > 0 && !slices.ContainsFunc(units, func(u lexicon.SenseUnit) bool { return u.Class != lexicon.ClassSensitive })
}

// pickFamilyEntry is the word entry of form among the candidates: one whose
// headword is form exactly (Essen, not essen), else the first word entry,
// else nil.
func pickFamilyEntry(candidates []lexicon.Entry, form string) *lexicon.Entry {
	var first *lexicon.Entry
	for i := range candidates {
		c := &candidates[i]
		if c.Kind != "word" {
			continue
		}
		if c.Headword() == form {
			return c
		}
		if first == nil {
			first = c
		}
	}
	return first
}

// familyPackBody is one installed family pack as GET /api/family-packs
// serves it, with the credits the Sources page shows.
type familyPackBody struct {
	PackID      string `json:"packId"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Language    string `json:"language"`
	License     string `json:"license"`
	Attribution string `json:"attribution"`
	Notice      string `json:"notice"`
}

// handleListFamilyPacks serves GET /api/family-packs with every installed
// word family pack's credits, by pack id.
func (s *dictAPI) handleListFamilyPacks(w http.ResponseWriter, r *http.Request) {
	list, err := families.List(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	out := make([]familyPackBody, 0, len(list))
	for _, p := range list {
		out = append(out, familyPackBody{PackID: p.PackID, Name: p.Name, Version: p.Version, Language: p.Language,
			License: p.License, Attribution: p.Attribution, Notice: p.Notice})
	}
	writeJSON(w, http.StatusOK, out)
}
