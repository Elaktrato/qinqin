package api

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"qinqin/internal/lang"
	"qinqin/internal/lexicon"
	"qinqin/internal/sayings"
)

// entrySayingsLimit is how many sayings an entry page shows
// (docs/contracts/sayings/README.md, "An entry's sayings").
const entrySayingsLimit = 12

// sayingsPage is GET /api/sayings (docs/contracts/sayings/, answer.json): a
// page of a language's sayings, how many match in all, and how many each
// kind has (the kinds with none left out, in the order of sayings.Kinds).
type sayingsPage struct {
	Total   int          `json:"total"`
	Kinds   []sayingKind `json:"kinds"`
	Sayings []sayingBody `json:"sayings"`
}

// sayingKind is one kind with the count of its sayings that match.
type sayingKind struct {
	Kind  string `json:"kind"`
	Count int    `json:"count"`
}

// entrySayingsAnswer is GET /api/entries/{id}/sayings: the sayings that use
// the entry's word; none is [].
type entrySayingsAnswer struct {
	Sayings []sayingBody `json:"sayings"`
}

// sayingBody is one saying as a client shows it: the pack's fields, its
// id (pack id and line), its dictionary entry (null when no dictionary has
// it), the characters of a chengyu or yojijukugo with their first meaning
// (else []), and the pack it comes from.
type sayingBody struct {
	ID         string            `json:"id"`
	Text       string            `json:"text"`
	Variants   []string          `json:"variants"`
	Reading    string            `json:"reading"`
	Kind       string            `json:"kind"`
	Literal    string            `json:"literal"`
	Meanings   []string          `json:"meanings"`
	Examples   []sayings.Example `json:"examples"`
	Origin     string            `json:"origin"`
	Rude       bool              `json:"rude"`
	EntryID    *int64            `json:"entryId"`
	Characters []sayingChar      `json:"characters"`
	Source     sayingSource      `json:"source"`
}

// sayingChar is one character of a chengyu or yojijukugo: its entry and the
// entry's first meaning, null and "" when no dictionary has it.
type sayingChar struct {
	Char    string `json:"char"`
	EntryID *int64 `json:"entryId"`
	Gloss   string `json:"gloss"`
}

// sayingSource is the credit a client shows with a saying.
type sayingSource struct {
	PackID  string `json:"packId"`
	Name    string `json:"name"`
	License string `json:"license"`
}

// handleListSayings serves GET /api/sayings?language=&kind=&q=&offset=&limit=:
// a page of the sayings and idioms of a study language from its installed
// saying packs (chengyu, yojijukugo, proverbs, idioms), the not rude first
// and then the most notable, each with its dictionary entry and, for a
// chengyu or yojijukugo, its characters' meanings. kind keeps one kind; q
// keeps those whose spelling, reading, literal meaning or meanings contain
// it (folded for case, accents and tone marks; a reading also matches it
// without its spaces). limit is 1 to 100 (default 30). language is
// required; an unknown kind, a bad number or a q over 100 characters is a
// 400. Signed-in only; of the caller
// only the interface language is read (the characters' meanings prefer it).
func (s *dictAPI) handleListSayings(w http.ResponseWriter, r *http.Request) {
	params := r.URL.Query()
	q := sayings.Query{Language: lang.Primary(params.Get("language")), Kind: params.Get("kind"), Q: params.Get("q")}
	if q.Language == "" || len(q.Language) > 16 {
		writeError(w, http.StatusBadRequest, "bad_request", "A language is required.")
		return
	}
	if q.Kind != "" && !slices.Contains(sayings.Kinds, q.Kind) {
		writeError(w, http.StatusBadRequest, "bad_request", "Unknown kind.")
		return
	}
	if utf8.RuneCountInString(q.Q) > sayings.MaxQuery {
		writeError(w, http.StatusBadRequest, "bad_request", "Search too long.")
		return
	}
	for _, p := range []struct {
		name     string
		to       *int
		min, max int
	}{{"offset", &q.Offset, 0, 1 << 30}, {"limit", &q.Limit, 1, sayings.MaxLimit}} {
		if raw := params.Get(p.name); raw != "" {
			n, err := strconv.Atoi(raw)
			if err != nil || n < p.min || n > p.max {
				writeError(w, http.StatusBadRequest, "bad_request", "Invalid "+p.name+".")
				return
			}
			*p.to = n
		}
	}
	ctx := r.Context()
	page, err := sayings.Search(ctx, s.db, q)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	bodies, err := s.sayingBodies(ctx, r, q.Language, page.Items)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	varyGlossPreference(w)
	out := sayingsPage{Total: page.Total, Kinds: []sayingKind{}, Sayings: bodies}
	for _, k := range sayings.Kinds {
		if n := page.Kinds[k]; n > 0 {
			out.Kinds = append(out.Kinds, sayingKind{Kind: k, Count: n})
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// handleEntrySayings serves GET /api/entries/{id}/sayings: up to 12
// sayings of the entry's language that use its word (sayings.Containing: a
// Chinese or Japanese saying holding its characters, a Japanese word only
// with a kanji; in Korean a saying with a word that starts with it;
// elsewhere a saying with it as a whole word, in French, Italian and
// Portuguese also after an elided l', d'), the not rude first, the saying that is the
// entry itself left out. Signed-in only, like the word families. None is
// {"sayings":[]}.
func (s *dictAPI) handleEntrySayings(w http.ResponseWriter, r *http.Request) {
	e, ok := s.entryFromPath(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	items, err := sayings.Containing(ctx, s.db, e.Language, e.Headword(), entrySayingsLimit)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	bodies, err := s.sayingBodies(ctx, r, e.Language, items)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	varyGlossPreference(w)
	writeJSON(w, http.StatusOK, entrySayingsAnswer{Sayings: bodies})
}

// sayingBodies looks up the dictionary entries of the sayings (by their
// spellings) and of the characters of their chengyu and yojijukugo, and
// builds the answer's sayings in the order given.
func (s *dictAPI) sayingBodies(ctx context.Context, r *http.Request, language string, items []sayings.Item) ([]sayingBody, error) {
	out := make([]sayingBody, 0, len(items))
	if len(items) == 0 {
		return out, nil
	}
	packs, err := sayings.List(ctx, s.db)
	if err != nil {
		return nil, err
	}
	var forms []string
	for _, it := range items {
		forms = append(append(forms, it.Text), it.Variants...)
		forms = append(forms, charsOf(it)...)
	}
	byForm, err := lexicon.Store{DB: s.db}.ByForm(ctx, language, uniq(forms))
	if err != nil {
		return nil, err
	}
	gloss := s.glossPreferenceOf(r, userOf(r).ID)
	for _, it := range items {
		b := sayingBody{ID: it.PackID + ":" + strconv.Itoa(it.Ord), Text: it.Text, Variants: nonNilStrings(it.Variants),
			Reading: it.Reading, Kind: it.Kind, Literal: it.Literal, Meanings: it.Meanings, Examples: it.Examples,
			Origin: it.Origin, Rude: it.Rude, Characters: []sayingChar{}}
		if b.Examples == nil {
			b.Examples = []sayings.Example{}
		}
		for _, form := range append([]string{it.Text}, it.Variants...) {
			if p := pickFamilyEntry(byForm[form], form); p != nil {
				id := p.ID
				b.EntryID = &id
				break
			}
		}
		for _, c := range charsOf(it) {
			sc := sayingChar{Char: c}
			if p := pickCharEntry(byForm[c], c); p != nil {
				id := p.ID
				sc.EntryID = &id
				if gs := firstGlosses(*p, gloss); len(gs) > 0 {
					sc.Gloss = gs[0].Gloss
				}
			}
			b.Characters = append(b.Characters, sc)
		}
		for _, p := range packs {
			if p.PackID == it.PackID {
				b.Source = sayingSource{PackID: p.PackID, Name: p.Name, License: p.License}
			}
		}
		out = append(out, b)
	}
	return out, nil
}

// charsOf is the characters a chengyu or yojijukugo shows with their
// meanings, each once; none for the other kinds.
func charsOf(it sayings.Item) []string {
	if it.Kind != sayings.KindChengyu && it.Kind != sayings.KindYojijukugo {
		return nil
	}
	var out []string
	for _, r := range it.Text {
		if c := string(r); lexicon.IsHan(c) && !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	return out
}

// pickCharEntry is a character's entry: a character entry of it, else a
// word entry written with it alone, else nil.
func pickCharEntry(candidates []lexicon.Entry, char string) *lexicon.Entry {
	var word *lexicon.Entry
	for i := range candidates {
		c := &candidates[i]
		if c.Headword() != char {
			continue
		}
		if c.Kind == "character" {
			return c
		}
		if word == nil && c.Kind == "word" {
			word = c
		}
	}
	return word
}

func uniq(list []string) []string {
	seen := map[string]bool{}
	out := list[:0:0]
	for _, s := range list {
		if s = strings.TrimSpace(s); s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func nonNilStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// sayingPackBody is one installed saying pack as GET /api/saying-packs
// serves it, with the credits the Sources page shows.
type sayingPackBody struct {
	PackID      string `json:"packId"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Language    string `json:"language"`
	License     string `json:"license"`
	Attribution string `json:"attribution"`
	Notice      string `json:"notice"`
}

// handleListSayingPacks serves GET /api/saying-packs with every installed
// saying pack's credits, by pack id.
func (s *dictAPI) handleListSayingPacks(w http.ResponseWriter, r *http.Request) {
	list, err := sayings.List(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	out := make([]sayingPackBody, 0, len(list))
	for _, p := range list {
		out = append(out, sayingPackBody{PackID: p.PackID, Name: p.Name, Version: p.Version, Language: p.Language,
			License: p.License, Attribution: p.Attribution, Notice: p.Notice})
	}
	writeJSON(w, http.StatusOK, out)
}
