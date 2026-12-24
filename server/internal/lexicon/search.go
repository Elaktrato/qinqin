package lexicon

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/lang"
	"qinqin/internal/pack"
)

// defaultSearchLimit caps a search whose query sets no Limit.
const defaultSearchLimit = 50

// maxSearchLimit caps any requested Limit: search is a public route, and
// every hit loads its entry.
const maxSearchLimit = 200

// SearchLimit is the number of hits a search with Limit asks for returns
// at most: defaultSearchLimit for 0 or less, never over maxSearchLimit.
func SearchLimit(asked int) int {
	if asked <= 0 {
		return defaultSearchLimit
	}
	return min(asked, maxSearchLimit)
}

// ErrInvalidQuery reports a search query that cannot be run: no language,
// or a level name without a scheme.
var ErrInvalidQuery = errors.New("invalid search query")

// SearchQuery is one language-scoped lexicon search.
type SearchQuery struct {
	Text string
	// Lang is the language code candidates are scoped to; required.
	Lang string
	// Kind optionally narrows candidates to "character" or "word".
	Kind string
	// SchemeID is the manifest id (pack id) of a level scheme, e.g.
	// "hsk-mini". With LevelName it narrows candidates to that level's
	// members; alone it narrows them to any level of the scheme.
	SchemeID  string
	LevelName string
	// Limit caps the hits returned; 0 means 50, and at most 200 are
	// returned.
	Limit int
}

// SearchHit is one search result: the matching entry, fully loaded, and
// why it matched. Source is "written" (a form matched), "gloss",
// "origin" (Korean: the Hanja of the word's origin attr hold the query,
// originTier), or the type of the matching reading ("pinyin", "bopomofo",
// "kana", ...).
type SearchHit struct {
	Entry  Entry
	Source string
	// Mark is the rude mark (MarkSlur, MarkVulgar, MarkDerogatory) of a gloss hit
	// found only by rude meanings (#789); "" otherwise.
	Mark string
}

// rankOrder orders one tier's entries: usually-kana entries that carry a
// priority first, then priority (higher first), then entry id — the
// order Best uses.
const rankOrder = ` ORDER BY (e.uk = 1 AND e.pri > 0) DESC, e.pri DESC, e.id`

// Search returns the entries matching q.Text, best match first. Candidates
// are scoped to q.Lang (and Kind and the scheme level, when set) before
// any text matching. Matches rank in tiers — exact form; in an alphabetic
// language the query's other spellings (lang.WrittenSpellings); in
// Portuguese the forms whose key is the query's (lang.FormFold: cafe finds
// café) and, only when nothing was found so far, the current spellings of a
// spelling from before 1990 (lang.CurrentSpellings: acção finds ação); in
// Russian, only when nothing was found so far, today's spellings of a word
// printed before the 1918 reform (lang.PreReformSearchSpellings: хлѣбъ finds
// хлеб); when the query
// gives tones (lang.ToneRanker: "ma3", "wo3men"), the exact plain readings
// with those tones; exact plain reading; when the query gives tones, the
// plain-reading prefixes with them; plain-reading prefix (bopomofo
// excluded); bopomofo prefix;
// gloss substring over active senses of active dictionaries — and within
// a tier by rank (see rankOrder). An entry appears once, at its best
// tier, with Source naming that match. The query text normalizes through
// the language pack's SearchPlain, so zh matches toneless pinyin and ja
// accepts romaji or kana; the bopomofo tier matches the lowercased query
// as typed, since bopomofo plain forms are the reading itself. In a
// language with a live form index, a query written as an entry that only
// points at another word (VariantOnly) and as an inflected form of a word,
// or written as no entry at all, finds that word first (lemmasFirst, #835).
func (s Store) Search(ctx context.Context, q SearchQuery) ([]SearchHit, error) {
	hits, err := s.search(ctx, q)
	if err != nil {
		return hits, err
	}
	return s.lemmasFirst(ctx, q, hits)
}

// search is Search without lemmasFirst.
func (s Store) search(ctx context.Context, q SearchQuery) ([]SearchHit, error) {
	text := strings.TrimSpace(q.Text)
	q.Lang = strings.ToLower(q.Lang)
	if lang.ProfileOf(q.Lang).Folds(lang.FoldHangul) {
		// Korean typed or pasted as conjoining jamo is the syllable blocks the forms store (#209).
		text = lang.NormalizeHangul(text)
	}
	if q.Lang == "" {
		return nil, fmt.Errorf("%w: language required", ErrInvalidQuery)
	}
	if q.LevelName != "" && q.SchemeID == "" {
		return nil, fmt.Errorf("%w: level %q needs a scheme", ErrInvalidQuery, q.LevelName)
	}
	if text == "" {
		return []SearchHit{}, nil
	}
	limit := SearchLimit(q.Limit)

	var (
		order  []int64
		source = map[int64]string{}
		marks  = map[int64]string{}
	)
	for _, t := range searchTiers(q, text, pack.LocalCondition(ctx, "d"), pack.LocalEntryCondition(ctx, "e")) {
		if len(order) >= limit {
			break
		}
		if t.fallback && len(order) > 0 {
			continue
		}
		// At most limit new ids can be needed, plus those already
		// collected by earlier tiers that this tier may repeat.
		rows, err := s.DB.QueryContext(ctx, t.query+` LIMIT ?`, append(t.args, t.rowLimit(limit+len(order)))...)
		if err != nil {
			return nil, fmt.Errorf("search: %w", err)
		}
		if t.meaning != "" {
			found, err := rudeLast(rows, t.meaning)
			if err != nil {
				return nil, fmt.Errorf("search: %w", err)
			}
			for _, f := range found {
				if _, seen := source[f.id]; !seen && len(order) < limit {
					source[f.id] = "gloss"
					order = append(order, f.id)
					if f.mark != "" {
						marks[f.id] = f.mark
					}
				}
			}
			continue
		}
		err = eachRow(rows, func() error {
			var (
				id  int64
				src string
			)
			if t.keep != nil {
				var value string
				if err := rows.Scan(&id, &src, &value); err != nil {
					return err
				}
				if !t.keep(src, value) {
					return nil
				}
			} else if err := rows.Scan(&id, &src); err != nil {
				return err
			}
			if _, seen := source[id]; !seen && len(order) < limit {
				source[id] = src
				order = append(order, id)
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("search: %w", err)
		}
	}

	found, err := s.GetMany(ctx, order)
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}
	hits := make([]SearchHit, 0, len(found))
	for _, e := range found {
		hits = append(hits, SearchHit{Entry: e, Source: source[e.ID], Mark: marks[e.ID]})
	}
	return hits, nil
}

// searchTier is one ranked match query selecting (entry id, source),
// ordered best first; Search appends the LIMIT.
type searchTier struct {
	query string
	args  []any
	// keep, when set, filters the tier's rows in Go: the query then selects
	// (entry id, reading type, reading value) row by row, not grouped, and
	// reads at most toneScan of them.
	keep func(readType, value string) bool
	// fallback: the tier runs only when the tiers before it found nothing
	// (a spelling from before 1990 that may be no word: pacto gives pato).
	fallback bool
	// meaning, when set, is the text of the gloss tier: the query selects
	// (entry id, sense tags, sense glosses) per matching sense, best ranked
	// first, at most glossScan of them, and rudeLast orders the entries.
	meaning string
}

// toneScan caps the readings a tone tier reads: the exact or prefix
// readings of a short query ("a1", "ma3") can be thousands, and they come
// best ranked first; a toned reading past the cap ranks in the plain tiers.
// The device's search reads as many (TIER_CAP) but in key order, so past
// the cap the two can differ, as in the plain-prefix tier.
const toneScan = 2000

// glossScan caps the matching senses the gloss tier reads (#789): it reads
// senses, not entries, so that it can tell a rude match from a plain one,
// and they come best ranked first.
const glossScan = 2000

// rowLimit is the LIMIT of a tier that needs want more ids.
func (t searchTier) rowLimit(want int) int {
	switch {
	case t.keep != nil:
		return toneScan
	case t.meaning != "":
		return glossScan
	}
	return want
}

// meaningHit is an entry the gloss tier found and the rude mark of its
// match ("" when a plain meaning matched).
type meaningHit struct {
	id   int64
	mark string
}

// rudeLast reads the gloss tier's rows (entry id, sense tags, sense
// glosses; best ranked first) and returns their entries in that order, those
// found only by a rude meaning (GlossRudeMark: a slur, vulgar, obscene,
// derogatory, offensive; #789) after all the others, each with the strongest
// mark of its matching glosses. A gloss matches when it holds text, ASCII
// letters compared without case as SQLite's LIKE does.
func rudeLast(rows *sql.Rows, text string) ([]meaningHit, error) {
	// match is what an entry's matching glosses say so far.
	type match struct {
		plain bool
		rude  string
		fit   int
	}
	var ids []int64
	seen := map[int64]*match{}
	want := text
	err := eachRow(rows, func() error {
		var (
			id            int64
			tags, glosses string
			sense         Sense
		)
		if err := rows.Scan(&id, &tags, &glosses); err != nil {
			return err
		}
		if err := decodeList(tags, &sense.Tags); err != nil {
			return err
		}
		if err := decodeList(glosses, &sense.Glosses); err != nil {
			return err
		}
		m := seen[id]
		if m == nil {
			m = &match{fit: fitPartial}
			seen[id] = m
			ids = append(ids, id)
		}
		for _, g := range sense.Glosses {
			if !GlossHolds(g, want) {
				continue
			}
			if r := GlossRudeMark(sense, g); r != "" {
				m.rude = stronger(m.rude, r)
			} else {
				m.plain = true
				m.fit = min(m.fit, glossFit(g, want))
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	out := make([]meaningHit, 0, len(ids))
	var rude []meaningHit
	for _, id := range ids {
		// A match only LIKE's folding finds (no gloss judged here) counts
		// as plain.
		if m := seen[id]; m.plain || m.rude == "" {
			out = append(out, meaningHit{id: id})
		} else {
			rude = append(rude, meaningHit{id: id, mark: m.rude})
		}
	}
	// A whole meaning before a labelled one before whole words before a mere
	// substring (hola, "hello, hi, hey", before ese, "(Mexico, informal)
	// hello", before sí, "hello? (used when answering a phone call)", before
	// a word whose gloss only holds the letters, "othello"; for "eat", 먹다
	// before 외식하다, "eat out", before 가열하다, "heat"); rank order within each.
	slices.SortStableFunc(out, func(a, b meaningHit) int { return cmp.Compare(seen[a.id].fit, seen[b.id].fit) })
	return append(out, rude...), nil
}

// How well a gloss fits the text searched for (glossFit), best first.
const (
	fitWhole    = iota // one of the gloss's comma- or semicolon-separated meanings is the text
	fitLabelled        // so after a leading label in brackets ("(Mexico, informal) hello")
	fitWord            // the gloss holds the text as whole words ("eat" in "eat out", not in "great")
	fitPartial         // the gloss holds the text some other way
)

// glossFit is how well gloss g fits text: whether one of its meanings, the
// parts between commas and semicolons, is text (ASCII letters compared
// without case, as GlossHolds), with or without a leading label, else
// whether g holds text as whole words.
func glossFit(g, text string) int {
	want := asciiLower(strings.TrimSpace(text))
	g = asciiLower(strings.TrimSpace(g))
	fit := fitWhole
	if m := leadingLabel.FindStringIndex(g); m != nil {
		g, fit = g[m[1]:], fitLabelled
	}
	for part := range strings.FieldsFuncSeq(g, func(r rune) bool { return r == ',' || r == ';' }) {
		if strings.TrimSpace(part) == want {
			return fit
		}
	}
	if holdsWord(g, want) {
		return fitWord
	}
	return fitPartial
}

// holdsWord reports whether g holds want with no letter or digit right
// before or after it.
func holdsWord(g, want string) bool {
	if want == "" {
		return false
	}
	for from := 0; from < len(g); {
		i := strings.Index(g[from:], want)
		if i < 0 {
			return false
		}
		i += from
		before, _ := utf8.DecodeLastRuneInString(g[:i])
		after, _ := utf8.DecodeRuneInString(g[i+len(want):])
		if !wordRune(before) && !wordRune(after) {
			return true
		}
		_, size := utf8.DecodeRuneInString(g[i:])
		from = i + size
	}
	return false
}

// wordRune reports whether r is part of a word (utf8.RuneError, the rune
// before the start or after the end, is not).
func wordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// leadingLabel is a gloss's leading label in brackets.
var leadingLabel = regexp.MustCompile(`^\([^()]*\)`)

// GlossHolds reports whether gloss g holds text as the gloss tier matches
// it: anywhere, ASCII letters compared without case as SQLite's LIKE does.
func GlossHolds(g, text string) bool { return strings.Contains(asciiLower(g), asciiLower(text)) }

// asciiLower lower-cases the ASCII letters of s only, as SQLite's LIKE
// compares them.
func asciiLower(s string) string {
	return strings.Map(func(r rune) rune {
		if 'A' <= r && r <= 'Z' {
			return r + ('a' - 'A')
		}
		return r
	}, s)
}

// searchTiers builds the tier queries of a validated query whose trimmed
// text is text. The form and reading tiers are driven from the
// forms / readings text indexes: CROSS JOIN fixes the child table
// as the outer loop so the planner cannot switch to scanning every entry
// of the language (see byFormQuery). The gloss tier is a substring match
// driven from the trigram index of glosses (see glossTier).
func searchTiers(q SearchQuery, text, local, localEntry string) []searchTier {
	filter, base := candidateFilter(q)
	// A caller finds no headword of a local pack they may not see (#299,
	// #318: pack.LocalEntryCondition).
	filter += localEntry
	with := func(args ...any) []any {
		return append(slices.Clone(args), base...)
	}
	readingTier := func(cond string, args ...any) searchTier {
		return searchTier{
			query: `SELECT e.id, MIN(r.type) FROM readings r
				CROSS JOIN entries e ON e.id = r.entry_id
				WHERE ` + cond + ` AND r.deleted_at IS NULL` + filter + `
				GROUP BY e.id` + rankOrder,
			args: with(args...),
		}
	}

	tiers := []searchTier{{
		query: `SELECT e.id, 'written' FROM forms f
			CROSS JOIN entries e ON e.id = f.entry_id
			WHERE f.text = ? AND f.deleted_at IS NULL` + filter + `
			GROUP BY e.id` + rankOrder,
		args: with(text),
	}}
	// An alphabetic language's other spellings of the query (haus for Haus,
	// Strasse for Straße: lang.WrittenSpellings) rank after the form as typed.
	if spellings := lang.WrittenSpellings(q.Lang, text); len(spellings) > 0 {
		tiers = append(tiers, searchTier{
			query: `SELECT e.id, 'written' FROM forms f
			CROSS JOIN entries e ON e.id = f.entry_id
			WHERE f.text IN (` + placeholders(len(spellings)) + `) AND f.deleted_at IS NULL` + filter + `
			GROUP BY e.id` + rankOrder,
			args: with(anys(spellings)...),
		})
	}
	// Portuguese (#735): the forms whose search key is the query's (cafe
	// finds café, acao ação: lang.FormFold), after the spellings; then, only
	// when nothing was found, the current spellings of a spelling from before
	// the 1990 agreement (acção finds ação: lang.CurrentSpellings).
	if fold := lang.QueryFold(q.Lang, text); fold != "" {
		tiers = append(tiers, writtenTier(`f.fold = ? AND f.fold != ''`, filter, with(fold)))
	}
	// Korean (#209): a query of initial consonants finds the forms that
	// begin with syllables of them (ㅅㄹ finds 사랑, lang.HangulInitialQuery).
	if t := initialTier(q.Lang, text, filter, with); t != nil {
		tiers = append(tiers, *t)
	}
	// Korean (#209, K9): a query of Han characters finds the words whose
	// Hanja (the origin attr) hold it (學 finds 학교 and 학생).
	if t := originTier(q.Lang, text, filter, with); t != nil {
		tiers = append(tiers, *t)
	}
	if current := lang.CurrentSpellings(q.Lang, text); len(current) > 0 {
		var folds []string
		for _, c := range current {
			if f := lang.FormFold(q.Lang, c); f != "" && !slices.Contains(folds, f) {
				folds = append(folds, f)
			}
		}
		t := writtenTier(`f.text IN (`+placeholders(len(current))+`)`, filter, with(anys(current)...))
		if len(folds) > 0 {
			t = writtenTier(`f.fold IN (`+placeholders(len(folds))+`) AND f.fold != ''`, filter, with(anys(folds)...))
		}
		t.fallback = true
		tiers = append(tiers, t)
	}
	// Russian: only when nothing was found, the spellings of today of a word
	// printed before the 1918 reform (хлѣбъ finds хлеб, разсказъ рассказ:
	// lang.PreReformSearchSpellings).
	if older := lang.PreReformSearchSpellings(q.Lang, text); len(older) > 0 {
		t := writtenTier(`f.text IN (`+placeholders(len(older))+`)`, filter, with(anys(older)...))
		t.fallback = true
		tiers = append(tiers, t)
	}
	writtenPrefix := writtenPrefixTier(q.Lang, text, filter, with)
	pk := lang.For(q.Lang)
	if plain := pk.SearchPlain(text); plain != "" {
		lo, hi := prefixRange(plain)
		var match func(readType, value string, prefix bool) bool
		if tr, ok := pk.(lang.ToneRanker); ok {
			match = tr.ToneMatch(text)
		}
		exact := readingTier(`r.plain = ?`, plain)
		prefixed := readingTier(`r.plain >= ? AND r.plain < ? AND r.type != 'bopomofo'`, lo, hi)
		if match == nil {
			tiers = append(tiers, exact)
			if writtenPrefix != nil {
				tiers = append(tiers, *writtenPrefix)
				writtenPrefix = nil
			}
			tiers = append(tiers, prefixed)
		} else {
			// A query that gives tones ranks the readings with those tones
			// first: the exact ones before the other exact ones, the
			// prefix ones before the other prefixes. Every exact reading
			// still comes before the prefixes, so a toned syllable ("ma3")
			// keeps its other tones in the first hits (the search page's
			// tone picker groups them).
			toneTier := func(prefix bool, cond string, args ...any) searchTier {
				return searchTier{
					query: `SELECT e.id, r.type, r.value FROM readings r
						CROSS JOIN entries e ON e.id = r.entry_id
						WHERE ` + cond + ` AND r.deleted_at IS NULL` + filter + rankOrder + `, r.id`,
					args: with(args...),
					keep: func(readType, value string) bool { return match(readType, value, prefix) },
				}
			}
			tiers = append(tiers,
				toneTier(false, `r.plain = ?`, plain),
				exact,
				toneTier(true, `r.plain >= ? AND r.plain < ? AND r.type != 'bopomofo'`, lo, hi),
				prefixed,
			)
		}
	}
	if writtenPrefix != nil {
		tiers = append(tiers, *writtenPrefix)
	}
	lo, hi := prefixRange(strings.ToLower(text))
	tiers = append(tiers,
		readingTier(`r.plain >= ? AND r.plain < ? AND r.type = 'bopomofo'`, lo, hi),
		glossTier(filter, with, text, local),
	)
	return tiers
}

// glossTier matches text as a substring of any gloss of an active sense
// of an active dictionary. Glosses are stored as a JSON array, so the
// cheap LIKE over the column text (with text JSON-escaped the way the
// column stores it) prefilters, and json_each confirms the match lies
// within one gloss, not across the array's punctuation.
// local is the local-pack condition over the dictionaries alias d
// (pack.LocalCondition).
//
// A text of at least three characters first finds its candidate senses in
// the trigram index sense_glosses_fts (#588) and the senses queued for it
// (IndexGlosses), so the tier reads only senses holding the text instead
// of every entry of the language. The index finds the senses holding every
// trigram of the JSON-escaped text (trigramQuery), more than hold the text
// itself, and the two checks above still decide each match. A shorter text
// has no trigram to look up and scans as before.
func glossTier(filter string, with func(...any) []any, text, local string) searchTier {
	encoded, _ := json.Marshal(text) // a string always marshals
	column := string(encoded[1 : len(encoded)-1])
	inColumn := "%" + likeEscape(column) + "%"
	inGloss := "%" + likeEscape(text) + "%"
	const match = `
			WHERE s.glosses LIKE ? ESCAPE '\'
			  AND EXISTS (SELECT 1 FROM json_each(s.glosses) g WHERE g.value LIKE ? ESCAPE '\')`
	if utf8.RuneCountInString(column) < trigram {
		return searchTier{
			query: `SELECT e.id, s.tags, s.glosses FROM entries e
			JOIN senses s ON s.entry_id = e.id AND s.deleted_at IS NULL
			JOIN dictionaries d ON d.id = s.dictionary_id AND d.deleted_at IS NULL` + local + match + filter +
				rankOrder + `, s.id`,
			args:    with(inColumn, inGloss),
			meaning: text,
		}
	}
	// CROSS JOIN keeps the candidates the outer loop.
	return searchTier{
		query: `SELECT e.id, s.tags, s.glosses FROM (
				SELECT rowid AS id FROM sense_glosses_fts WHERE sense_glosses_fts MATCH ?
				UNION ALL SELECT id FROM sense_glosses_pending) x
			CROSS JOIN senses s ON s.id = x.id AND s.deleted_at IS NULL
			JOIN entries e ON e.id = s.entry_id
			JOIN dictionaries d ON d.id = s.dictionary_id AND d.deleted_at IS NULL` + local + match + filter +
			rankOrder + `, s.id`,
		args:    with(trigramQuery(column), inColumn, inGloss),
		meaning: text,
	}
}

// trigramQuery is the FTS5 query that finds the glosses holding a set of
// trigrams of text: each a quoted string, so FTS5 reads none of the text
// as syntax. Every row holding text holds all its trigrams, so any of them
// find every match; MATCH, unlike the index's LIKE, does not read each
// candidate's glosses again (the gloss tier's own checks do). The
// trigrams are taken side by side (and the last one) and at most
// maxTrigramTerms of them: FTS5's work grows with the square of the terms,
// and a search text on a public route can be long.
func trigramQuery(text string) string {
	r := []rune(text)
	starts := []int{}
	for i := 0; i+trigram <= len(r); i += trigram {
		starts = append(starts, i)
	}
	if last := len(r) - trigram; starts[len(starts)-1] != last {
		starts = append(starts, last)
	}
	seen := map[string]bool{}
	var terms []string
	for _, i := range starts {
		t := `"` + strings.ReplaceAll(string(r[i:i+trigram]), `"`, `""`) + `"`
		if !seen[t] {
			seen[t] = true
			terms = append(terms, t)
		}
		if len(terms) == maxTrigramTerms {
			break
		}
	}
	return strings.Join(terms, " ")
}

// maxTrigramTerms caps the terms of trigramQuery.
const maxTrigramTerms = 16

// trigram is the shortest text the trigram index can look up.
const trigram = 3

// candidateFilter returns the conditions (each starting with AND, over
// alias e) and their arguments that scope candidates to q's language,
// kind, and scheme level, excluding soft-deleted entries.
func candidateFilter(q SearchQuery) (string, []any) {
	where := ` AND e.language = ? AND e.deleted_at IS NULL`
	args := []any{q.Lang}
	if q.Kind != "" {
		where += ` AND e.kind = ?`
		args = append(args, q.Kind)
	}
	if q.SchemeID != "" {
		where += ` AND e.id IN (
			SELECT m.entry_id FROM level_members m
			JOIN levels l ON l.id = m.level_id AND l.deleted_at IS NULL
			JOIN schemes sc ON sc.id = l.scheme_id AND sc.deleted_at IS NULL
			WHERE m.deleted_at IS NULL AND sc.pack_id = ?`
		args = append(args, q.SchemeID)
		if q.LevelName != "" {
			where += ` AND l.name = ?`
			args = append(args, q.LevelName)
		}
		where += `)`
	}
	return where, args
}

// writtenPrefixTier finds the written forms an alphabetic language's query
// begins (Hau finds Haus, lang.WrittenPrefixes), after the exact readings and
// before the reading prefixes: within it by rank, then the shortest form, so
// the nearest words come first where a dictionary ranks none. Nil for a Han
// language or a short query.
func writtenPrefixTier(language, text, filter string, with func(...any) []any) *searchTier {
	prefixes := lang.WrittenPrefixes(language, text)
	if len(prefixes) == 0 {
		return nil
	}
	conds := make([]string, 0, len(prefixes)+1)
	args := make([]any, 0, 2*len(prefixes)+2)
	for _, p := range prefixes {
		lo, hi := prefixRange(p)
		conds = append(conds, `(f.text >= ? AND f.text < ?)`)
		args = append(args, lo, hi)
	}
	// Portuguese (#735): the forms whose search key the query's begins (caf
	// finds café); Korean (#209): whose romanization it begins (sar finds 사랑).
	if fold := lang.QueryFold(language, text); fold != "" {
		lo, hi := prefixRange(fold)
		conds = append(conds, `(f.fold >= ? AND f.fold < ? AND f.fold != '')`)
		args = append(args, lo, hi)
	}
	return &searchTier{
		query: `SELECT e.id, 'written' FROM forms f
			CROSS JOIN entries e ON e.id = f.entry_id
			WHERE (` + strings.Join(conds, " OR ") + `) AND f.deleted_at IS NULL` + filter + `
			GROUP BY e.id ORDER BY (e.uk = 1 AND e.pri > 0) DESC, e.pri DESC, MIN(length(f.text)), e.id`,
		args: with(args...),
	}
}

// initialTier finds the written forms a Korean initial-consonant query
// stands for (lang.HangulInitialQuery: ㅅㄹ finds 사랑 and 사람, 사ㄹ 사랑): the
// first syllable's range seeks the forms index, each further one is checked
// on its own character. The forms as long as the query first, then by rank,
// then the shortest. Nil for any other query or language.
func initialTier(language, text, filter string, with func(...any) []any) *searchTier {
	if !lang.ProfileOf(language).Folds(lang.FoldHangul) {
		return nil
	}
	ranges := lang.HangulInitialQuery(text)
	if ranges == nil {
		return nil
	}
	conds := []string{`f.text >= ? AND f.text < ?`, `length(f.text) >= ?`}
	args := []any{string(ranges[0].From), string(ranges[0].To + 1), len(ranges)}
	for i, r := range ranges[1:] {
		conds = append(conds, `substr(f.text, `+strconv.Itoa(i+2)+`, 1) BETWEEN ? AND ?`)
		args = append(args, string(r.From), string(r.To))
	}
	return &searchTier{
		query: `SELECT e.id, 'written' FROM forms f
			CROSS JOIN entries e ON e.id = f.entry_id
			WHERE ` + strings.Join(conds, " AND ") + ` AND f.deleted_at IS NULL` + filter + `
			GROUP BY e.id ORDER BY MIN(length(f.text)) > ? , (e.uk = 1 AND e.pri > 0) DESC, e.pri DESC, MIN(length(f.text)), e.id`,
		args: append(with(args...), len(ranges)),
	}
}

// originTier finds the words of a language that keeps the Hanja of its
// words in their origin attr (lang.Profile.Hanja: Korean's 學校 on 학교)
// whose origin holds a query of Han characters only: the origins that
// begin with the query first, then by rank, then the shortest origin. Nil
// for any other query or language.
func originTier(language, text, filter string, with func(...any) []any) *searchTier {
	if !lang.ProfileOf(language).Hanja || !allHan(text) {
		return nil
	}
	const origin = `json_extract(e.attrs, '$.origin')`
	return &searchTier{
		query: `SELECT e.id, 'origin' FROM entries e
			WHERE instr(` + origin + `, ?) > 0` + filter + `
			ORDER BY instr(` + origin + `, ?) != 1, (e.uk = 1 AND e.pri > 0) DESC, e.pri DESC, length(` + origin + `), e.id`,
		args: append(with(text), text),
	}
}

// allHan reports whether text is one or more Han characters and nothing else.
func allHan(text string) bool {
	if text == "" {
		return false
	}
	for _, r := range text {
		if !unicode.Is(unicode.Han, r) {
			return false
		}
	}
	return true
}

// writtenTier is a tier of the written forms matching cond (over alias f),
// by rank.
func writtenTier(cond, filter string, args []any) searchTier {
	return searchTier{
		query: `SELECT e.id, 'written' FROM forms f
			CROSS JOIN entries e ON e.id = f.entry_id
			WHERE ` + cond + ` AND f.deleted_at IS NULL` + filter + `
			GROUP BY e.id` + rankOrder,
		args: args,
	}
}

// anys converts strings to query arguments.
func anys(ss []string) []any {
	out := make([]any, len(ss))
	for i, s := range ss {
		out[i] = s
	}
	return out
}

// prefixRange returns the half-open text range [lo, hi) holding every
// string that starts with prefix, so a prefix match can seek an index
// (LIKE with ESCAPE cannot). U+10FFFF is the greatest code point, so
// prefix followed by it bounds all the prefix's extensions.
func prefixRange(prefix string) (lo, hi string) {
	return prefix, prefix + "\U0010FFFF"
}

// likeEscape escapes LIKE wildcards in s for use with ESCAPE '\'.
func likeEscape(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// CharsUnder returns the active entries linked to the radical entry
// radicalID by a radical link (from the character to the radical), fully
// loaded, ordered by headword (first form, else first reading) then id.
// It returns a non-nil (possibly empty) slice.
func (s Store) CharsUnder(ctx context.Context, radicalID int64) ([]Entry, error) {
	ids, err := queryIDs(ctx, s.DB, `
		SELECT from_id FROM entry_links
		WHERE to_id = ? AND type = 'radical' AND deleted_at IS NULL
		ORDER BY from_id`, radicalID)
	if err != nil {
		return nil, fmt.Errorf("characters under %d: %w", radicalID, err)
	}
	es, err := s.GetMany(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("characters under %d: %w", radicalID, err)
	}
	slices.SortStableFunc(es, func(a, b Entry) int {
		return strings.Compare(a.Headword(), b.Headword())
	})
	return es, nil
}

// Radicals returns, for each of ids that has an active radical link to
// an active entry, the id of that radical entry; a character with several
// gets the lowest id. Ids without one are absent.
func (s Store) Radicals(ctx context.Context, ids []int64) (map[int64]int64, error) {
	out := make(map[int64]int64)
	for start := 0; start < len(ids); start += childChunk {
		chunk := ids[start:min(start+childChunk, len(ids))]
		args := make([]any, len(chunk))
		for i, id := range chunk {
			args[i] = id
		}
		rows, err := s.DB.QueryContext(ctx, `
			SELECT l.from_id, MIN(l.to_id) FROM entry_links l
			JOIN entries r ON r.id = l.to_id AND r.deleted_at IS NULL
			WHERE l.from_id IN (`+placeholders(len(chunk))+`)
			  AND l.type = 'radical' AND l.deleted_at IS NULL
			GROUP BY l.from_id`, args...)
		if err != nil {
			return nil, fmt.Errorf("radicals: %w", err)
		}
		err = eachRow(rows, func() error {
			var from, to int64
			if err := rows.Scan(&from, &to); err != nil {
				return err
			}
			out[from] = to
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("radicals: %w", err)
		}
	}
	return out, nil
}
