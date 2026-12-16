package lexicon

import (
	"qinqin/internal/pack"

	"cmp"
	"context"
	"fmt"
	"slices"
	"unicode"
	"unicode/utf8"
)

// Compounds of a word map (#276, docs/contracts/aids/word-map.json): the
// words of a language that contain a Han character of an entry's written
// form, ranked so a learner sees the common ones first.
const (
	maxCompoundChars  = 4
	maxCompounds      = 12
	minCompoundLength = 2
	maxCompoundLength = 6
	// compoundCandidates is how many words per character the query reads
	// before ranking (the shortest first): enough that every two-character
	// compound of a common character is among them, so the level lists can
	// put the common ones first.
	compoundCandidates = 3000
)

// CompoundCandidate is one word that contains a character: its entry id,
// the matching form, the entry's priority and its lowest level order in the
// installed level lists (-1 when it is in none).
type CompoundCandidate struct {
	ID    int64
	Text  string
	Pri   int
	Level int
}

// CompoundChars returns the distinct Han characters of written in order, at
// most maxCompoundChars; kana and other letters are not characters.
func CompoundChars(written string) []string {
	out := []string{}
	for _, r := range written {
		if len(out) == maxCompoundChars {
			break
		}
		if !unicode.Is(unicode.Han, r) || slices.Contains(out, string(r)) {
			continue
		}
		out = append(out, string(r))
	}
	return out
}

// CompoundsPerChar is how many words each character keeps: 8 for one
// character, else maxCompounds shared out, at most 4 each.
func CompoundsPerChar(chars int) int {
	if chars <= 1 {
		return 8
	}
	return min(4, maxCompounds/chars)
}

// RankCompounds orders each character's candidates — in a level list first
// (the lowest level first), then by priority (higher first), then shorter,
// then by text and id — drops a word an earlier character already shows and
// keeps perChar of each. It returns one non-nil slice per group.
func RankCompounds(groups [][]CompoundCandidate, perChar int) [][]CompoundCandidate {
	seen := map[int64]bool{}
	out := make([][]CompoundCandidate, len(groups))
	for i, g := range groups {
		sorted := slices.Clone(g)
		slices.SortStableFunc(sorted, func(a, b CompoundCandidate) int {
			if (a.Level < 0) != (b.Level < 0) {
				if a.Level < 0 {
					return 1
				}
				return -1
			}
			return cmp.Or(
				cmp.Compare(a.Level, b.Level),
				cmp.Compare(b.Pri, a.Pri),
				cmp.Compare(utf8.RuneCountInString(a.Text), utf8.RuneCountInString(b.Text)),
				cmp.Compare(a.Text, b.Text),
				cmp.Compare(a.ID, b.ID),
			)
		})
		out[i] = []CompoundCandidate{}
		for _, c := range sorted {
			if len(out[i]) == perChar {
				break
			}
			if seen[c.ID] {
				continue
			}
			seen[c.ID] = true
			out[i] = append(out[i], c)
		}
	}
	return out
}

// compoundForm reports whether a form can be a compound: Han characters and
// kana only (CC-CEDICT's "K人" or "e人" are not).
func compoundForm(text string) bool {
	for _, r := range text {
		if !unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana) && r != 'ー' {
			return false
		}
	}
	return true
}

// CompoundCandidates returns the live words of language (kind word, not the
// entry excludeID, no form equal to exclude) with a live form of 2 to 6
// Han characters and kana that contains char and a live sense of an
// installed dictionary (lookup hides the rest, an uninstalled dictionary's
// words among them): one per entry (its shortest
// matching form), the shortest first, at most compoundCandidates. Level is
// -1; the caller fills it from the level lists.
func (s Store) CompoundCandidates(ctx context.Context, language, char, exclude string, excludeID int64) ([]CompoundCandidate, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT f.entry_id, f.text, e.pri
		FROM forms f
		JOIN entries e ON e.id = f.entry_id
		WHERE e.language = ? AND e.kind = 'word' AND e.deleted_at IS NULL AND f.deleted_at IS NULL
		  AND f.text LIKE ? ESCAPE '\' AND f.text <> ? AND f.entry_id <> ?
		  AND length(f.text) BETWEEN ? AND ?
		  AND NOT EXISTS (SELECT 1 FROM forms x WHERE x.entry_id = f.entry_id AND x.deleted_at IS NULL AND x.text = ?)
		  AND EXISTS (SELECT 1 FROM senses s JOIN dictionaries d ON d.id = s.dictionary_id AND d.deleted_at IS NULL`+pack.LocalCondition(ctx, "d")+`
			WHERE s.entry_id = f.entry_id AND s.deleted_at IS NULL)`+pack.LocalEntryCondition(ctx, "e")+`
		ORDER BY length(f.text), f.pri DESC, f.text, f.entry_id
		LIMIT ?`,
		language, "%"+likeEscape(char)+"%", exclude, excludeID, minCompoundLength, maxCompoundLength, exclude,
		compoundCandidates*2)
	if err != nil {
		return nil, fmt.Errorf("compounds of a %d-byte character: %w", len(char), err)
	}
	out := []CompoundCandidate{}
	seen := map[int64]bool{}
	err = eachRow(rows, func() error {
		var c CompoundCandidate
		if err := rows.Scan(&c.ID, &c.Text, &c.Pri); err != nil {
			return err
		}
		if !seen[c.ID] && len(out) < compoundCandidates && compoundForm(c.Text) {
			seen[c.ID] = true
			c.Level = -1
			out = append(out, c)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("compounds of a %d-byte character: %w", len(char), err)
	}
	return out, nil
}
