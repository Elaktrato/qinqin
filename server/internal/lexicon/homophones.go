package lexicon

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"qinqin/internal/lang"
	"qinqin/internal/pack"
)

// Homophones of a listening card's answer (#135, docs/contracts/cards/listening.json):
// the other words of a language that sound the same as an entry, so the
// learner sees which meanings the sound could also have had.

// MaxHomophones is how many homophones an answer lists.
const MaxHomophones = 8

// homophoneCandidates is how many words sharing a plain reading the query
// reads before the exact sound key filters them (a toneless Chinese syllable
// such as "shi" is the plain reading of hundreds of words).
const homophoneCandidates = 2000

// SoundKey is the key two readings of a language share when they sound the
// same: NFC, lower case, without white space, apostrophes or hyphens; Japanese
// katakana is folded to hiragana (コウ and こう sound the same). Chinese
// pinyin keeps its tone marks: shì and shí are different sounds.
func SoundKey(language, value string) string {
	ja := lang.ProfileOf(language).Kana
	var b strings.Builder
	for _, r := range norm.NFC.String(strings.ToLower(value)) {
		switch {
		case unicode.IsSpace(r), r == '\'', r == '’', r == 'ʼ', r == '-', r == '‐', r == '·', r == '・':
			continue
		case ja && r >= 'ァ' && r <= 'ヶ':
			r -= 'ァ' - 'ぁ'
		}
		b.WriteRune(r)
	}
	return b.String()
}

// SoundReadings are the readings of e of its language's sound types (the
// profile's readings: pinyin for Chinese, kana for Japanese), with their
// keys; none for a language without them.
func SoundReadings(language string, readings []Reading) map[string]bool {
	types := lang.ProfileOf(language).Readings
	keys := map[string]bool{}
	for _, r := range readings {
		if slices.Contains(types, r.Type) {
			if k := SoundKey(language, r.Value); k != "" {
				keys[k] = true
			}
		}
	}
	return keys
}

// HomophoneCandidate is one word that sounds like the entry: its id, its
// priority and its lowest level order in the installed level lists (-1 when
// it is in none; the caller fills it).
type HomophoneCandidate struct {
	ID    int64
	Pri   int
	Level int
}

// HomophoneCandidates returns the live words of e's language (kind word, not
// e, with a live sense of an installed dictionary) that have a live reading of
// a sound type whose SoundKey is one of e's, once each, unranked. A caller
// who may not see local packs gets no headword a local pack made.
func (s Store) HomophoneCandidates(ctx context.Context, e Entry) ([]HomophoneCandidate, error) {
	keys := SoundReadings(e.Language, e.Readings)
	if len(keys) == 0 {
		return []HomophoneCandidate{}, nil
	}
	types := lang.ProfileOf(e.Language).Readings
	plains := map[string]bool{}
	for _, r := range e.Readings {
		if slices.Contains(types, r.Type) && r.Plain != "" {
			plains[r.Plain] = true
		}
	}
	// A caller who may not see local packs hears no headword one made.
	// A group or personal dictionary's only to its scope (#318).
	local := pack.LocalEntryCondition(ctx, "e")
	out := []HomophoneCandidate{}
	seen := map[int64]bool{}
	for _, plain := range sortedKeys(plains) {
		rows, err := s.DB.QueryContext(ctx, `
			SELECT r.entry_id, r.type, r.value, e.pri
			FROM readings r
			CROSS JOIN entries e ON e.id = r.entry_id
			WHERE r.plain = ? AND r.deleted_at IS NULL
			  AND e.language = ? AND e.kind = 'word' AND e.deleted_at IS NULL AND e.id <> ?
			  AND EXISTS (SELECT 1 FROM senses s JOIN dictionaries d ON d.id = s.dictionary_id AND d.deleted_at IS NULL`+pack.LocalCondition(ctx, "d")+`
				WHERE s.entry_id = e.id AND s.deleted_at IS NULL)`+local+`
			ORDER BY e.pri DESC, e.id
			LIMIT ?`,
			plain, e.Language, e.ID, homophoneCandidates)
		if err != nil {
			return nil, fmt.Errorf("homophones of %d: %w", e.ID, err)
		}
		err = eachRow(rows, func() error {
			var (
				c          HomophoneCandidate
				typ, value string
			)
			if err := rows.Scan(&c.ID, &typ, &value, &c.Pri); err != nil {
				return err
			}
			if seen[c.ID] || !slices.Contains(types, typ) || !keys[SoundKey(e.Language, value)] {
				return nil
			}
			seen[c.ID] = true
			c.Level = -1
			out = append(out, c)
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("homophones of %d: %w", e.ID, err)
		}
	}
	return out, nil
}

// RankHomophones orders candidates — in a level list first (the lowest level
// first), then by priority (higher first), then by id — and keeps at most
// MaxHomophones. It never returns nil.
func RankHomophones(found []HomophoneCandidate) []HomophoneCandidate {
	sorted := slices.Clone(found)
	slices.SortStableFunc(sorted, func(a, b HomophoneCandidate) int {
		if (a.Level < 0) != (b.Level < 0) {
			if a.Level < 0 {
				return 1
			}
			return -1
		}
		return cmp.Or(cmp.Compare(a.Level, b.Level), cmp.Compare(b.Pri, a.Pri), cmp.Compare(a.ID, b.ID))
	})
	if len(sorted) > MaxHomophones {
		sorted = sorted[:MaxHomophones]
	}
	if sorted == nil {
		sorted = []HomophoneCandidate{}
	}
	return sorted
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}
