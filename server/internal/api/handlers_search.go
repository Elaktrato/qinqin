package api

import (
	"errors"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/lang"
	"qinqin/internal/levels"
	"qinqin/internal/lexicon"
	"qinqin/internal/lookup"
)

// handleSearch serves GET /api/search?q=&lang=&kind=&scheme=&level=&limit=&dicts=
// with the ranked lexicon hits, each an entry's base fields plus the
// source of its match, for a signed-in caller. lang is
// required; a non-numeric or negative limit is a 400, as is a level
// without a scheme. dicts is the caller's dictionary order (ids, comma
// separated; their own, else the server's default): among the words found
// equally well by a meaning, those of an earlier dictionary come first, and
// each hit's glosses follow it; a malformed list is a 400. A query the lookup reads, whole, as an inflected form
// also finds the words it is a form of, right after the entries written as
// typed (withFormHits: comí finds comer, 먹었어요 finds 먹다).
func (s *dictAPI) handleSearch(w http.ResponseWriter, r *http.Request) {
	params := r.URL.Query()
	q := lexicon.SearchQuery{
		Text:      params.Get("q"),
		Lang:      params.Get("lang"),
		Kind:      params.Get("kind"),
		SchemeID:  params.Get("scheme"),
		LevelName: params.Get("level"),
	}
	if raw := params.Get("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil || limit < 0 {
			writeError(w, http.StatusBadRequest, "bad_request", "Invalid limit.")
			return
		}
		q.Limit = limit
	}
	order, ok := dictOrderParam(params.Get("dicts"))
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request", "Invalid dicts: dictionary ids, comma separated.")
		return
	}
	q.DictOrder = order
	store := lexicon.Store{DB: s.db}
	hits, err := store.Search(r.Context(), q)
	if errors.Is(err, lexicon.ErrInvalidQuery) {
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	if err == nil {
		hits = s.withFormHits(r, store, q, hits)
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	es := make([]lexicon.Entry, len(hits))
	for i, h := range hits {
		es[i] = h.Entry
	}
	bases, err := entryBases(r.Context(), store, es)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	ids := make([]int64, len(hits))
	for i, h := range hits {
		ids[i] = h.Entry.ID
	}
	lv, err := levels.LowestPerScheme(r.Context(), s.db, ids)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	gloss := s.glossPreference(r)
	varyGlossPreference(w)
	out := make([]searchHit, len(hits))
	for i, h := range hits {
		if h.Source == "written" && h.Entry.Language == "ja" {
			bases[i].Written = matchedForm(h.Entry, strings.TrimSpace(q.Text))
		}
		glosses := firstGlosses(h.Entry, gloss)
		if h.Mark != "" {
			if rude := rudeGlosses(h.Entry, gloss, strings.TrimSpace(q.Text)); len(rude) > 0 {
				glosses = rude
			}
		}
		glosses = inDictOrder(glosses, order)
		out[i] = searchHit{
			EntryBase: bases[i],
			Source:    h.Source,
			Mark:      h.Mark,
			Glosses:   glosses,
			Levels:    levelViews(lv[h.Entry.ID]),
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// maxDictOrder is the most dictionary ids GET /api/search's dicts takes.
const maxDictOrder = 100

// dictOrderParam reads dicts: positive dictionary ids, comma separated, a
// repeated one counted once; "" is none. ok is false for anything else.
func dictOrderParam(raw string) ([]int64, bool) {
	if raw == "" {
		return nil, true
	}
	parts := strings.Split(raw, ",")
	if len(parts) > maxDictOrder {
		return nil, false
	}
	out := make([]int64, 0, len(parts))
	for _, p := range parts {
		id, err := strconv.ParseInt(p, 10, 64)
		if err != nil || id <= 0 {
			return nil, false
		}
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out, true
}

// inDictOrder sorts a hit's glosses (one per dictionary) by the caller's
// dictionary order, those it leaves out after in their own order.
func inDictOrder(glosses []searchGloss, order []int64) []searchGloss {
	if len(order) == 0 {
		return glosses
	}
	place := func(g searchGloss) int {
		if i := slices.Index(order, g.DictionaryID); i >= 0 {
			return i
		}
		return len(order)
	}
	slices.SortStableFunc(glosses, func(a, b searchGloss) int { return place(a) - place(b) })
	return glosses
}

// withFormHits puts the words the lookup reads the whole query as an
// inflected form of (its lemma rules or form index: comí → comer, valgiau →
// valgyti, 먹었어요 → 먹다, детей → ребёнок) into a search's hits, in the
// lookup's order and with Source lexicon.SourceForm: after the leading hits
// written as typed (typedSpellings) and those #835 already put there (lemmasFirst),
// before every other hit (a prefix match such as cómic for comí, or the word
// itself found as a prefix: habla moves hablar up), within the search's
// limit. Only an inflection counts (lookup.Inflected): a word the lookup
// reaches only by another spelling or accents, a clitic's pronoun, a
// contraction's part (al → a, el) and an entry that only points at another
// word (lexicon.VariantOnly, which keeps its own place among the hits) are
// left out; a verb with an attached pronoun counts (comerlo → comer). A
// character search, one narrowed to a level list, a query with a space, a
// language with a code pack (Chinese, Japanese: their readings rank in the
// search itself) and a query the lookup matches only in part or as written
// keep their hits. The lookup spends a token of the client's "lookup"
// bucket, as GET /api/lookup does; with none left, or when the lookup
// fails, the search answers its own hits.
func (s *dictAPI) withFormHits(r *http.Request, store lexicon.Store, q lexicon.SearchQuery, hits []lexicon.SearchHit) []lexicon.SearchHit {
	ctx := r.Context()
	language := strings.ToLower(q.Lang)
	text := strings.TrimSpace(q.Text)
	if lang.ProfileOf(language).Folds(lang.FoldHangul) {
		text = lang.NormalizeHangul(text)
	}
	n := utf8.RuneCountInString(text)
	limit := lexicon.SearchLimit(q.Limit)
	typed := typedSpellings(language, text)
	head := 0
	for head < len(hits) && (hits[head].Source == lexicon.SourceForm || writtenAs(hits[head], typed)) {
		head++
	}
	if q.Kind == "character" || q.SchemeID != "" || n == 0 || n > maxLookupRunes || head >= limit ||
		strings.ContainsFunc(text, unicode.IsSpace) || lang.Registered(language) || !segmentable(language) {
		return hits
	}
	var kinds []string
	if q.Kind != "" {
		kinds = []string{q.Kind}
	}
	if ok, _ := s.authLimiter("lookup").Allow(clientKeyString(s.clientIP(r))); !ok {
		return hits
	}
	found, err := s.lookupService().Lookup(ctx, language, text, 0, kinds)
	if err != nil {
		log.Printf("search forms %s: %v", language, err)
		return hits
	}
	var ids []int64
	for _, f := range found {
		if f.Start == 0 && f.End == n && lookup.Inflected(f.Reasons) && !slices.Contains(ids, f.EntryID) &&
			!slices.ContainsFunc(hits[:head], func(h lexicon.SearchHit) bool { return h.Entry.ID == f.EntryID }) {
			ids = append(ids, f.EntryID)
		}
	}
	if len(ids) == 0 {
		return hits
	}
	entries, err := store.GetMany(ctx, ids)
	if err != nil {
		log.Printf("search forms %s: %v", language, err)
		return hits
	}
	entries = slices.DeleteFunc(entries, lexicon.VariantOnly)
	if len(entries) == 0 {
		return hits
	}
	out := make([]lexicon.SearchHit, 0, len(hits)+len(entries))
	out = append(out, hits[:head]...)
	for _, e := range entries {
		out = append(out, lexicon.SearchHit{Entry: e, Source: lexicon.SourceForm})
	}
	for _, h := range hits[head:] {
		if !slices.ContainsFunc(entries, func(e lexicon.Entry) bool { return e.ID == h.Entry.ID }) {
			out = append(out, h)
		}
	}
	return out[:min(len(out), limit)]
}

// writtenAs reports whether a search hit is an entry written as one of
// typed (typedSpellings), not a prefix, capitalised or meaning match.
func writtenAs(h lexicon.SearchHit, typed []string) bool {
	return h.Source == "written" && slices.ContainsFunc(h.Entry.Forms, func(f lexicon.Form) bool { return slices.Contains(typed, f.Text) })
}

// typedSpellings are the spellings a query counts as written exactly as:
// itself, and without the capitals or the stress and accent marks a learner
// may add that the written forms leave out (Como is como, мáма is мама,
// vaĩkas is vaikas), never with capitals the query lacks (casas is not the
// surname Casas).
func typedSpellings(language, text string) []string {
	out := []string{text}
	add := func(s string) {
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	p := lang.ProfileOf(language)
	for _, s := range []string{text, strings.ToLower(text)} {
		add(s)
		if p.Folds(lang.FoldStress) {
			add(lang.StripStress(s))
		}
		if p.Folds(lang.FoldAccents) {
			add(lang.StripAccents(s))
		}
	}
	return out
}

// firstGlosses is the first gloss of each dictionary in the display order
// of the entry's senses (docs/contracts/senses), the dictionaries glossed in
// glossLanguage first, then those in English (lexicon.PreferGlossLanguage);
// one per dictionary, so the client finds the one its person's dictionary
// order puts first. A folded sensitive unit is never one, so a dictionary
// whose only meanings are rude (vulgar, derogatory) beside another
// dictionary's plain ones is left out; slang is a normal meaning (#789).
// The arrays are never nil.
func firstGlosses(e lexicon.Entry, glossLanguage string) []searchGloss {
	senses := lexicon.PreferGlossLanguage(e.Senses, glossLanguage)
	out := []searchGloss{}
	seen := map[int64]bool{}
	for _, u := range lexicon.DisplaySenses(senses, "") {
		id := senses[u.Sense].DictionaryID
		if seen[id] || (u.Folded && u.Class == lexicon.ClassSensitive) {
			continue
		}
		seen[id] = true
		out = append(out, searchGloss{DictionaryID: id, Gloss: u.Glosses[0], GlossLanguage: senseGlossLanguage(senses[u.Sense])})
	}
	return out
}

// rudeGlosses are the glosses a hit found only by rude meanings shows
// (#789): the first sensitive gloss of each dictionary that holds text
// (lexicon.GlossHolds), in firstGlosses' order, so the row shows the
// meaning it was found by. The arrays are never nil.
func rudeGlosses(e lexicon.Entry, glossLanguage, text string) []searchGloss {
	senses := lexicon.PreferGlossLanguage(e.Senses, glossLanguage)
	out := []searchGloss{}
	seen := map[int64]bool{}
	for _, u := range lexicon.DisplaySenses(senses, "") {
		id := senses[u.Sense].DictionaryID
		if seen[id] || u.Class != lexicon.ClassSensitive {
			continue
		}
		for _, g := range u.Glosses {
			if lexicon.GlossHolds(g, text) {
				seen[id] = true
				out = append(out, searchGloss{DictionaryID: id, Gloss: g, GlossLanguage: senseGlossLanguage(senses[u.Sense])})
				break
			}
		}
	}
	return out
}

// levelViews maps the shared levels result onto the API's level rows.
func levelViews(ls []levels.Level) []lookupLevel {
	out := make([]lookupLevel, 0, len(ls))
	for _, l := range ls {
		out = append(out, lookupLevel{Scheme: l.SchemeName, Level: l.LevelName})
	}
	return out
}

// matchedForm is what a Japanese written-form hit shows: the form that
// matched (為る searched shows 為る, as a lookup does), unless it is
// search-only (sK: 之 shows の) — then the entry's display form. Chinese
// keeps the display form (a traditional match shows the simplified word).
func matchedForm(e lexicon.Entry, text string) string {
	for _, f := range e.Forms {
		if f.Text == text && !slices.Contains(f.Flags, "sK") {
			return f.Text
		}
	}
	return e.Headword()
}
