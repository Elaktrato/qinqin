// Package readnext suggests what to read next (#183): it counts candidate texts — the next chapter of each library
// book, the graded readers, the course reading texts — with the server's segmenter, keeps each count (a tally: the
// tokens per dictionary entry, by the reader's coverage rule) while the dictionaries hold, and sums a tally against
// the learner's known words into the figures the client ranks. Contract: docs/contracts/readnext/.
package readnext

import (
	"cmp"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"unicode"

	"qinqin/internal/segment"
)

// TypeCount is one entry of a tally and its token count; JSON [entry, count].
type TypeCount struct {
	Entry int64
	Count int
}

// MarshalJSON writes [entry, count].
func (t TypeCount) MarshalJSON() ([]byte, error) {
	return json.Marshal([2]int64{t.Entry, int64(t.Count)})
}

// UnmarshalJSON reads [entry, count].
func (t *TypeCount) UnmarshalJSON(b []byte) error {
	var pair []int64
	if err := json.Unmarshal(b, &pair); err != nil {
		return err
	}
	if len(pair) != 2 {
		return errors.New("readnext: a type is [entry, count]")
	}
	t.Entry, t.Count = pair[0], int(pair[1])
	return nil
}

// Tally is a counted text: its tokens and the token count per entry, entries ascending.
type Tally struct {
	Tokens int         `json:"tokens"`
	Types  []TypeCount `json:"types"`
}

// Known is the learner's known entries.
type Known map[int64]bool

// Figures are a tally against the known entries (docs/contracts/readnext/figures.json).
type Figures struct {
	Tokens int `json:"tokens"`
	Known  int `json:"known"`
	// Percent is floor(100 * Known / Tokens); nil without tokens.
	Percent  *int `json:"percent"`
	NewWords int  `json:"newWords"`
}

// isWordRune: Han (and 々 〆); in Japanese also hiragana and katakana (the lone ー is neither); in any language but
// Chinese and Japanese every letter — the reader's word characters (docs/contracts/reader/coverage.json).
func isWordRune(r rune, lang string) bool {
	primary, _, _ := strings.Cut(strings.ToLower(lang), "-")
	if primary != "zh" && primary != "ja" {
		return unicode.IsLetter(r)
	}
	if unicode.Is(unicode.Han, r) || r == '々' || r == '〆' {
		return true
	}
	return primary == "ja" && (unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r))
}

// isWordToken: the surface holds a word character.
func isWordToken(surface, lang string) bool {
	for _, r := range surface {
		if isWordRune(r, lang) {
			return true
		}
	}
	return false
}

// nameMask marks the code points of every occurrence of a name in text (left to right, not overlapping).
func nameMask(text []rune, names []string) []bool {
	var mask []bool
	for _, n := range names {
		nr := []rune(n)
		if len(nr) == 0 {
			continue
		}
		for i := 0; i+len(nr) <= len(text); {
			if slices.Equal(text[i:i+len(nr)], nr) {
				if mask == nil {
					mask = make([]bool, len(text))
				}
				for j := i; j < i+len(nr); j++ {
					mask[j] = true
				}
				i += len(nr)
				continue
			}
			i++
		}
	}
	return mask
}

// Count tallies a text: paragraphs, the segmenter's matches of each paragraph and the text's names. A token is a
// match with an entry whose surface holds a word character and that is no function word; a match overlapping a name
// is left out. The type is the first candidate's entry.
func Count(lang string, paragraphs []string, matches [][]segment.Match, names []string) Tally {
	counts := map[int64]int{}
	tokens := 0
	for p, text := range paragraphs {
		if p >= len(matches) {
			break
		}
		mask := nameMask([]rune(text), names)
	next:
		for _, m := range matches[p] {
			if len(m.Entries) == 0 || m.Function || !isWordToken(m.Surface, lang) {
				continue
			}
			for i := max(m.Start, 0); i < min(m.End, len(mask)); i++ {
				if mask[i] {
					continue next
				}
			}
			tokens++
			counts[m.Entries[0].ID]++
		}
	}
	return tallyOf(tokens, counts)
}

func tallyOf(tokens int, counts map[int64]int) Tally {
	t := Tally{Tokens: tokens, Types: make([]TypeCount, 0, len(counts))}
	for id, n := range counts {
		t.Types = append(t.Types, TypeCount{Entry: id, Count: n})
	}
	slices.SortFunc(t.Types, func(a, b TypeCount) int { return cmp.Compare(a.Entry, b.Entry) })
	return t
}

// Merge adds two tallies (a book's chapters).
func Merge(a, b Tally) Tally {
	counts := make(map[int64]int, len(a.Types)+len(b.Types))
	for _, t := range a.Types {
		counts[t.Entry] += t.Count
	}
	for _, t := range b.Types {
		counts[t.Entry] += t.Count
	}
	return tallyOf(a.Tokens+b.Tokens, counts)
}

// FiguresOf sums a tally against the known entries: known tokens, floor(100 * known / tokens) (nil without
// tokens) and the entries not known.
func FiguresOf(t Tally, known Known) Figures {
	f := Figures{Tokens: t.Tokens}
	for _, tc := range t.Types {
		if known[tc.Entry] {
			f.Known += tc.Count
		} else {
			f.NewWords++
		}
	}
	if f.Tokens > 0 {
		p := 100 * f.Known / f.Tokens
		f.Percent = &p
	}
	return f
}
