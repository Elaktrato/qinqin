package courses

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"qinqin/internal/lexicon"
)

// Course kinds: a language's base course follows its levels; a specialised course mixes words and grammar for one
// scenario (keigo, business, travel) beside it.
const (
	KindBase    = "base"
	KindSpecial = "special"
)

// Listed-word limits (docs/contracts/courses/README.md "The pack").
const (
	maxUnitWords  = 40
	maxWordBytes  = 100
	maxMarkBytes  = 24
	wordSeparator = "|"
)

// ReasonNotInDictionary: a word the course lists that no dictionary entry of this server has.
const ReasonNotInDictionary = "not-in-dictionary"

// SourceListed: the words are the ones the course lists itself (a specialised course).
const SourceListed = "listed"

// IsSpecial reports whether the course is a specialised course.
func (c *Course) IsSpecial() bool { return c.Kind == KindSpecial }

// SplitWord splits a listed word into its written form and its reading ("" when it names none).
func SplitWord(w string) (form, reading string) {
	form, reading, _ = strings.Cut(w, wordSeparator)
	return form, reading
}

// checkSpecial checks the kind, the about line and the listed words: words only in a section without a level, each
// listed once in the course; a specialised course has no levelled section and no level scheme.
func (c *Course) checkSpecial() error {
	switch c.Kind {
	case "", KindBase, KindSpecial:
	default:
		return fmt.Errorf("kind %q, want base or special", c.Kind)
	}
	if c.About != nil {
		if err := c.About.check(); err != nil {
			return fmt.Errorf("about: %w", err)
		}
	}
	if c.Mark != strings.TrimSpace(c.Mark) || len(c.Mark) > maxMarkBytes || !utf8.ValidString(c.Mark) {
		return fmt.Errorf("mark %q: a short word of at most %d bytes", c.Mark, maxMarkBytes)
	}
	if c.IsSpecial() && c.Levels != nil {
		return errors.New("a specialised course has no levels")
	}
	seen := map[string]string{}
	for _, s := range c.Sections {
		if c.IsSpecial() && s.Level != nil {
			return fmt.Errorf("section %s: a specialised course has no levelled sections", s.ID)
		}
		for _, u := range s.Units {
			if len(u.Words) == 0 {
				continue
			}
			if s.Level != nil {
				return fmt.Errorf("unit %s: listed words are for a section without a level", u.ID)
			}
			if len(u.Words) > maxUnitWords {
				return fmt.Errorf("unit %s: %d words, at most %d", u.ID, len(u.Words), maxUnitWords)
			}
			for _, w := range u.Words {
				form, reading := SplitWord(w)
				if form == "" || len(w) > maxWordBytes || !utf8.ValidString(w) || strings.TrimSpace(w) != w ||
					strings.Count(w, wordSeparator) > 1 || (strings.Contains(w, wordSeparator) && reading == "") {
					return fmt.Errorf("unit %s: the word %q is not a form or form|reading of at most %d bytes", u.ID, w, maxWordBytes)
				}
				if other, ok := seen[w]; ok {
					return fmt.Errorf("unit %s: the word %q twice in the course (also in unit %s)", u.ID, w, other)
				}
				seen[w] = u.ID
			}
		}
	}
	return nil
}

// listedWords is the course's listed words in course order.
func (c *Course) listedWords() []string {
	var out []string
	for _, s := range c.Sections {
		for _, u := range s.Units {
			out = append(out, u.Words...)
		}
	}
	return out
}

// topicsOf is a dictionary key's topics, best first; empty without labels.
func (in Input) topicsOf(key string) []string {
	if in.Topics == nil {
		return []string{}
	}
	if t := in.Topics(key); t != nil {
		return t
	}
	return []string{}
}

// ranks is the best frequency rank of each dictionary key.
func (in Input) ranks() map[string]int {
	ranks := map[string]int{}
	if in.Frequency != nil {
		for _, r := range in.Frequency.Rows {
			if old, ok := ranks[r.Key]; !ok || r.Rank < old {
				ranks[r.Key] = r.Rank
			}
		}
	}
	return ranks
}

// listed is the course's listed words resolved: the words of each unit of a section without a level (by section id,
// then unit position), how many the course lists, and those in no dictionary.
type listed struct {
	units   map[string][][]candidate
	count   int
	missing []Unplaced
}

// listedUnits resolves the listed words of every section without a level, in the order the course lists them. A
// word whose dictionary entry an earlier listed word already took is taught once, where it comes first.
func listedUnits(c *Course, in Input) listed {
	out := listed{units: map[string][][]candidate{}, missing: []Unplaced{}}
	ranks := in.ranks()
	seen := map[string]bool{}
	order := 0
	for _, s := range c.Sections {
		if s.Level != nil {
			continue
		}
		units := make([][]candidate, len(s.Units))
		for i, u := range s.Units {
			for _, w := range u.Words {
				out.count++
				lw, ok := in.Listed[w]
				if !ok {
					form, reading := SplitWord(w)
					out.missing = append(out.missing, Unplaced{Key: "", Form: form, Reading: reading, Level: 0, Reason: ReasonNotInDictionary})
					continue
				}
				if seen[lw.Key] {
					continue
				}
				seen[lw.Key] = true
				cd := candidate{w: lw, order: order, topics: in.topicsOf(lw.Key)}
				order++
				if r, ok := ranks[lw.Key]; ok {
					cd.rank = &r
				}
				units[i] = append(units[i], cd)
			}
		}
		out.units[s.ID] = units
	}
	return out
}

// resolveListed looks up the course's listed words in the dictionary (the best entry with the form and, when the
// course names one, the reading) into in.Listed, and returns their entries.
func resolveListed(ctx context.Context, store lexicon.Store, c *Course, in *Input) ([]lexicon.Entry, error) {
	words := c.listedWords()
	if len(words) == 0 {
		return nil, nil
	}
	in.Listed = map[string]ListWord{}
	ids := make([]int64, 0, len(words))
	idOf := map[string]int64{}
	for _, w := range words {
		form, reading := SplitWord(w)
		id, err := store.BestWordReadingID(ctx, c.Language, form, reading)
		if errors.Is(err, lexicon.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		idOf[w] = id
		ids = append(ids, id)
	}
	es, err := entries(ctx, store, ids)
	if err != nil {
		return nil, err
	}
	byID := map[int64]lexicon.Entry{}
	for _, e := range es {
		byID[e.ID] = e
	}
	for w, id := range idOf {
		if e, ok := byID[id]; ok {
			lw := wordOf(e)
			if form, _ := SplitWord(w); form != lw.Form && slices.ContainsFunc(e.Forms, func(f lexicon.Form) bool { return f.Text == form }) {
				lw.Form = form // shown as the course writes it (お茶 rather than 御茶)
			}
			in.Listed[w] = lw
		}
	}
	return es, nil
}
