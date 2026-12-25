package lexicon

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/lang"
	"qinqin/internal/radicals"
)

// CharacterRow is one character of a language's character universe (the
// cells of the mastery map) in compact form. A zero number or empty string
// means the field is absent.
type CharacterRow struct {
	ID   int64
	Char string // the entry's first written form (simplified for zh)

	Strokes int
	// ja (KANJIDIC2): grade, newspaper frequency rank.
	Grade, Freq int
	// zh (Unihan): 1 when in the 通用规范汉字表, GB2312 level (1|2), Hong
	// Kong primary grade. HKGrade is the lowest grade of the character and
	// its variant partners: Unihan grades the traditional form (愛), and
	// the partner shares the simplified cell (爱).
	TGHZ, GB, HKGrade int

	Reading  string   // first reading, at most MaxCharacterReading runes
	Gloss    string   // first gloss, at most MaxCharacterGloss runes
	Variants []string // written forms of the variant partners, deduplicated
	// Radical is the Kangxi number (1–214) of the character's radical
	// link (see radicalOf), 0 when it has none.
	Radical int
}

// CharacterSet is a language's character universe. Stale reports a
// database seeded before the importers kept the level attrs: the set then
// comes from the fallback rule (see characterUniverses) and lacks the
// grade/level fields.
type CharacterSet struct {
	Rows  []CharacterRow
	Stale bool
}

// Rune caps of CharacterRow.Reading and Gloss; a longer value is cut and
// ends in "…".
const (
	MaxCharacterReading = 16
	MaxCharacterGloss   = 48
)

// characterUniverse is how one language picks its characters, as
// conditions over entries e: marker is the attr condition a current seed
// sets; where selects the universe when some character carries the
// marker, stale when none does (an old database). reading is the
// expression of the first reading (scalar subqueries on e).
type characterUniverse struct {
	marker, where, stale, reading string
}

// characterUniverses are the languages with a character universe.
//   - ja: every KANJIDIC2 character (src = kd2). Stale: every character
//     with a stroke count or an on/kun reading, which KANJIDIC2 gave
//     before src existed.
//   - zh: every character on the 通用规范汉字表 (tghz = 1) or with a
//     pinyin reading (a CC-CEDICT line). Stale: the pinyin rule alone.
//
// The first reading is ja's first on reading, else its first kun; zh's
// first pinyin.
var characterUniverses = map[string]characterUniverse{
	"ja": {
		marker: `json_extract(e.attrs, '$.src') = 'kd2'`,
		where:  `json_extract(e.attrs, '$.src') = 'kd2'`,
		stale: `(json_extract(e.attrs, '$.strokes') IS NOT NULL OR EXISTS (
			SELECT 1 FROM readings r
			WHERE r.entry_id = e.id AND r.type IN ('on', 'kun') AND r.deleted_at IS NULL))`,
		reading: `COALESCE(` + fmt.Sprintf(firstReadingOf, "on") + `, ` + fmt.Sprintf(firstReadingOf, "kun") + `)`,
	},
	"zh": {
		marker: `json_extract(e.attrs, '$.tghz') = '1'`,
		where: `(json_extract(e.attrs, '$.tghz') = '1' OR EXISTS (
			SELECT 1 FROM readings r
			WHERE r.entry_id = e.id AND r.type = 'pinyin' AND r.deleted_at IS NULL))`,
		stale: `EXISTS (
			SELECT 1 FROM readings r
			WHERE r.entry_id = e.id AND r.type = 'pinyin' AND r.deleted_at IS NULL)`,
		reading: fmt.Sprintf(firstReadingOf, "pinyin"),
	},
}

// firstReadingOf is e's first live reading of type %s, in reading order:
// the walk of e's reading index stops at the first match, no sort.
// CC-CEDICT's placeholder and numbered readings (々 "xx5", 兙 "shi2ke4")
// are skipped: a cell shows a real reading or none.
const firstReadingOf = `(SELECT r.value FROM readings r
	WHERE r.entry_id = e.id AND r.deleted_at IS NULL AND r.type = '%s'
		AND r.value NOT GLOB '*[0-9]*' AND r.value NOT GLOB 'xx*'
	ORDER BY r.ord, r.id LIMIT 1)`

// senseSep separates the gloss lists of glossLists; it cannot occur in
// the JSON text of a list (control characters are escaped).
const senseSep = "\x1f"

// glossPrimary is the primary subtag of dictionary d's gloss language
// (stored lower case, "-" separated: "pt-br" -> "pt").
const glossPrimary = `substr(d.gloss_language, 1, instr(d.gloss_language || '-', '-') - 1)`

// glossLists is e's live senses of live dictionaries, those glossed in the
// bound preferred language (a primary subtag, lower case) first, then those glossed in English, then the
// rest (as lexicon.PreferGlossLanguage), each in dictionary then sense
// order, as their JSON gloss lists joined by senseSep (NULL when none): one
// seek on e's sense index. firstMeaning picks the gloss. A local dictionary
// (docs/contracts/yomitan/) never gives a gloss here: the list is one
// cached payload for every caller of a gloss language, signed in or not.
const glossLists = `(SELECT group_concat(s.glosses, char(31)
		ORDER BY ` + glossPrimary + ` <> ?, ` + glossPrimary + ` <> 'en', s.dictionary_id, s.ord, s.id)
	FROM senses s
	JOIN dictionaries d ON d.id = s.dictionary_id AND d.deleted_at IS NULL AND d.local = 0
	WHERE s.entry_id = e.id AND s.deleted_at IS NULL AND s.glosses <> '[]')`

// radicalOf is the first live form of the live target of e's first live
// radical link (by target id): the radical entry's canonical character,
// which the importers create from the Kangxi table. One seek on the
// entry_links primary key (from_id, ...).
const radicalOf = `(SELECT f.text FROM entry_links l
	JOIN entries t ON t.id = l.to_id AND t.deleted_at IS NULL
	JOIN forms f ON f.entry_id = t.id AND f.deleted_at IS NULL
	WHERE l.from_id = e.id AND l.type = 'radical' AND l.deleted_at IS NULL
	ORDER BY l.to_id, f.ord, f.id LIMIT 1)`

// HasCharacterUniverse reports whether language has a character universe
// (ja, zh); Characters of any other language is empty.
func HasCharacterUniverse(language string) bool {
	_, ok := characterUniverses[language]
	return ok
}

// liveCharacters is the prefix every universe condition extends: the
// language's live characters, a walk of the (language, kind) prefix of
// the entries key.
const liveCharacters = `
	FROM entries e
	WHERE e.language = ? AND e.kind = 'character' AND e.deleted_at IS NULL`

// firstFormOf is the first live written form of the entry aliased %s.
const firstFormOf = `(SELECT f.text FROM forms f
	WHERE f.entry_id = %[1]s.id AND f.deleted_at IS NULL
	ORDER BY f.ord, f.id LIMIT 1)`

// characterMarkerQuery reports whether any live character of the language
// (bound) carries the universe's marker; it stops at the first.
func characterMarkerQuery(language string) (string, bool) {
	u, ok := characterUniverses[language]
	if !ok {
		return "", false
	}
	return `SELECT EXISTS (SELECT 1 ` + liveCharacters + ` AND ` + u.marker + `)`, true
}

// charactersQuery is the one statement that lists a language's universe
// (the stale rule when stale), bound to the language: per character its
// attrs, first form, first reading, gloss lists (glossLists) and its
// variant partners (links of both directions, live on both ends) as a
// JSON array of [id, form, hkgrade], and its radical's character
// (radicalOf). Each per-row value is an index seek
// on the child table's entry index.
func charactersQuery(language string, stale bool) (string, bool) {
	u, ok := characterUniverses[language]
	if !ok {
		return "", false
	}
	where := u.where
	if stale {
		where = u.stale
	}
	partner := func(near, far string) string {
		return `SELECT t.id AS id, COALESCE(` + fmt.Sprintf(firstFormOf, "t") + `, t.ext_key) AS text,
				json_extract(t.attrs, '$.hkgrade') AS hk
			FROM entry_links l
			JOIN entries t ON t.id = l.` + far + ` AND t.deleted_at IS NULL
			WHERE l.` + near + ` = e.id AND l.type = 'variant' AND l.deleted_at IS NULL`
	}
	return `
		SELECT e.id,
			COALESCE(` + fmt.Sprintf(firstFormOf, "e") + `, e.ext_key),
			e.attrs,
			` + u.reading + `,
			` + glossLists + `,
			(SELECT json_group_array(json_array(v.id, v.text, v.hk)) FROM (
				` + partner("from_id", "to_id") + `
				UNION ALL
				` + partner("to_id", "from_id") + `
			) v),
			` + radicalOf + liveCharacters + `
			AND ` + where, true
}

// charactersVersionQuery reads the latest stamp and id of every table a
// character list reads from that can change without its entry's stamp:
// entries (whose Put also stamps its forms, readings and senses), links
// and dictionaries (an uninstall changes glosses but no entry). Every
// write stamps updated_at; every insert raises the max id. Each value is
// one seek at an end of an index or the rowid.
const charactersVersionQuery = `
	SELECT
		(SELECT COALESCE(MAX(updated_at), '') FROM entries),
		(SELECT COALESCE(MAX(id), 0) FROM entries),
		(SELECT COALESCE(MAX(updated_at), '') FROM entry_links),
		(SELECT COALESCE(MAX(rowid), 0) FROM entry_links),
		(SELECT COALESCE(MAX(updated_at), '') FROM dictionaries),
		(SELECT COALESCE(MAX(id), 0) FROM dictionaries)`

// CharactersVersion returns a value that changes on every write that can
// change any language's Characters result, in a few index seeks: callers
// cache a list under it. Read it before the list, so a write in between
// leaves the version older than the list, never newer. Stamps have
// second resolution: an update (not an insert) committed in the same
// second as the previous latest stamp can go unnoticed until the next
// write.
func (s Store) CharactersVersion(ctx context.Context) (string, error) {
	var (
		entryStamp, linkStamp, dictStamp string
		entryID, linkID, dictID          int64
	)
	if err := s.DB.QueryRowContext(ctx, charactersVersionQuery).Scan(
		&entryStamp, &entryID, &linkStamp, &linkID, &dictStamp, &dictID); err != nil {
		return "", fmt.Errorf("characters version: %w", err)
	}
	return fmt.Sprintf("%s/%d/%s/%d/%s/%d", entryStamp, entryID, linkStamp, linkID, dictStamp, dictID), nil
}

// Characters returns language's character universe (see
// characterUniverses) in code point order of the written form, then id.
// A language without a universe gets an empty set. Rows is never nil.
// Each row's gloss prefers the dictionaries glossed in glossLanguage, then
// English (see glossLists).
func (s Store) Characters(ctx context.Context, language, glossLanguage string) (CharacterSet, error) {
	set := CharacterSet{Rows: []CharacterRow{}}
	marker, ok := characterMarkerQuery(language)
	if !ok {
		return set, nil
	}
	var current bool
	if err := s.DB.QueryRowContext(ctx, marker, language).Scan(&current); err != nil {
		return CharacterSet{}, fmt.Errorf("characters %s: %w", language, err)
	}
	set.Stale = !current
	query, _ := charactersQuery(language, set.Stale)
	rows, err := s.DB.QueryContext(ctx, query, lang.Primary(glossLanguage), language)
	if err != nil {
		return CharacterSet{}, fmt.Errorf("characters %s: %w", language, err)
	}
	err = eachRow(rows, func() error {
		var (
			r                        CharacterRow
			attrs                    string
			reading, gloss, variants *string
			radical                  *string
		)
		if err := rows.Scan(&r.ID, &r.Char, &attrs, &reading, &gloss, &variants, &radical); err != nil {
			return err
		}
		if !isHan(r.Char) {
			return nil
		}
		var a characterAttrs
		if err := json.Unmarshal([]byte(attrs), &a); err != nil {
			return fmt.Errorf("attrs of entry %d: %w", r.ID, err)
		}
		r.Strokes = positiveInt(a.Strokes)
		r.Grade, r.Freq = positiveInt(a.Grade), positiveInt(a.Freq)
		r.TGHZ, r.GB, r.HKGrade = positiveInt(a.TGHZ), positiveInt(a.GB), positiveInt(a.HKGrade)
		if reading != nil {
			r.Reading = cutRunes(*reading, MaxCharacterReading)
		}
		if gloss != nil {
			g, err := firstMeaning(*gloss)
			if err != nil {
				return fmt.Errorf("glosses of entry %d: %w", r.ID, err)
			}
			r.Gloss = cutRunes(g, MaxCharacterGloss)
		}
		if variants != nil && *variants != "[]" {
			if err := r.addVariants(*variants); err != nil {
				return fmt.Errorf("variants of entry %d: %w", r.ID, err)
			}
		}
		if radical != nil {
			r.Radical = radicals.Number(*radical)
		}
		set.Rows = append(set.Rows, r)
		return nil
	})
	if err != nil {
		return CharacterSet{}, fmt.Errorf("characters %s: %w", language, err)
	}
	slices.SortFunc(set.Rows, func(a, b CharacterRow) int {
		return cmp.Or(strings.Compare(a.Char, b.Char), cmp.Compare(a.ID, b.ID))
	})
	return set, nil
}

// isMetaGloss reports whether g is a CC-CEDICT surname, abbreviation,
// variant, cross-reference or archaic line rather than a meaning: the sense
// display rule's minor prefixes (MinorGloss, docs/contracts/senses: "surname
// San", "old variant of 乾", "see 丁丁", "(classical) to say"), plus the
// classifier and radical lines a character's gloss list can start with
// ("CL:个[ge4]", "Kangxi radical 5"). ASCII case is ignored.
func isMetaGloss(g string) bool {
	if MinorGloss(g) {
		return true
	}
	for _, p := range []string{"cl:", "kangxi radical"} {
		if len(g) >= len(p) && strings.EqualFold(g[:len(p)], p) {
			return true
		}
	}
	return false
}

// firstMeaning picks the gloss of a glossLists value: over every gloss
// of every sense in order, the first non-empty one that is not a meta
// line nor marked vulgar or derogatory (the sense display rule's rude
// gloss marks, docs/contracts/senses; slang is a normal meaning, #789); when all are, the first non-empty
// one. Most characters stop
// at the first gloss, so the later lists are decoded only when needed.
func firstMeaning(lists string) (string, error) {
	first := ""
	for list := range strings.SplitSeq(lists, senseSep) {
		var glosses []string
		if err := json.Unmarshal([]byte(list), &glosses); err != nil {
			return "", err
		}
		for _, g := range glosses {
			if g == "" {
				continue
			}
			if !isMetaGloss(g) && glossMark(g, Sense{}) == "" {
				return g, nil
			}
			if first == "" {
				first = g
			}
		}
	}
	return first, nil
}

// characterAttrs are the attrs keys a CharacterRow reads (decoding into a
// struct skips the map allocations of a full attrs decode).
type characterAttrs struct {
	Strokes string `json:"strokes"`
	Grade   string `json:"grade"`
	Freq    string `json:"freq"`
	TGHZ    string `json:"tghz"`
	GB      string `json:"gb"`
	HKGrade string `json:"hkgrade"`
}

// addVariants sets r.Variants from the [id, form, hkgrade] partner array:
// forms in partner id order, without r itself, its own form and
// duplicates. r.HKGrade becomes the lowest grade of r and its partners.
func (r *CharacterRow) addVariants(raw string) error {
	var partners [][3]any
	if err := json.Unmarshal([]byte(raw), &partners); err != nil {
		return err
	}
	type partner struct {
		id   int64
		text string
		hk   int
	}
	list := make([]partner, 0, len(partners))
	for _, p := range partners {
		id, _ := p[0].(float64)
		text, _ := p[1].(string)
		hk, _ := p[2].(string)
		if int64(id) != r.ID {
			list = append(list, partner{int64(id), text, positiveInt(hk)})
		}
	}
	slices.SortFunc(list, func(a, b partner) int { return cmp.Compare(a.id, b.id) })
	for _, p := range list {
		if p.hk > 0 && (r.HKGrade == 0 || p.hk < r.HKGrade) {
			r.HKGrade = p.hk
		}
		if p.text != "" && p.text != r.Char && !slices.Contains(r.Variants, p.text) {
			r.Variants = append(r.Variants, p.text)
		}
	}
	return nil
}

// IsHan reports whether s is one Han character that belongs in a
// character grid (see isHan); the components packs use the same rule.
func IsHan(s string) bool { return isHan(s) }

// isHan reports whether s is one Han character that belongs in a grid.
// CC-CEDICT has a few single-letter lines (A, B, □, ○) that are character
// entries with a pinyin reading, and unicode.Han also holds the radical
// blocks (⺮, ⼀) and non-letter marks (〻, the Tangut-block Chinese
// marks): none of them is a cell. The iteration mark 々, 〇, the Suzhou
// numerals, the astral extensions and the compatibility ideographs stay.
func isHan(s string) bool {
	r, size := utf8.DecodeRuneInString(s)
	if size != len(s) || !unicode.Is(unicode.Han, r) {
		return false
	}
	switch {
	case r >= 0x2E80 && r <= 0x2FDF: // CJK Radicals Supplement, Kangxi Radicals
		return false
	case r == 0x303B: // vertical ideographic iteration mark
		return false
	case r >= 0x16FE0 && r <= 0x16FFF: // ideographic symbols and punctuation
		return false
	}
	return true
}

// positiveInt parses s as a positive decimal integer, or returns 0, so a
// malformed attr value is left out rather than sent.
func positiveInt(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return 0
	}
	return n
}

// cutRunes returns s, or its first max-1 runes and "…" when s is longer
// than max runes.
func cutRunes(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	runes := []rune(s)
	return string(runes[:max-1]) + "…"
}
