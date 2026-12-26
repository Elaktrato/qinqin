package courses

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/lang"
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
	if c.Mark != strings.TrimSpace(c.Mark) || len(c.Mark) > maxMarkBytes || !utf8.ValidString(c.Mark) ||
		strings.ContainsFunc(c.Mark, unicode.IsControl) {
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
			for _, lw := range u.Words {
				w := lw.Spelling
				form, reading := SplitWord(w)
				if form == "" || len(w) > maxWordBytes || !utf8.ValidString(w) || strings.TrimSpace(w) != w ||
					strings.Count(w, wordSeparator) > 1 || (strings.Contains(w, wordSeparator) && reading == "") {
					return fmt.Errorf("unit %s: the word %q is not a form or form|reading of at most %d bytes", u.ID, w, maxWordBytes)
				}
				if err := lw.check(); err != nil {
					return fmt.Errorf("unit %s: the word %q: %w", u.ID, w, err)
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
func (c *Course) listedWords() []Word {
	var out []Word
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
			for _, word := range u.Words {
				w := word.Spelling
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
				cd := candidate{w: lw, meaning: word.Meaning, order: order, topics: in.topicsOf(lw.Key)}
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
	for _, word := range words {
		w := word.Spelling
		form, reading := SplitWord(w)
		id, err := keyedWordID(ctx, store, c.Language, word)
		if errors.Is(err, lexicon.ErrNotFound) {
			id, err = store.BestWordReadingID(ctx, c.Language, form, reading)
		}
		if errors.Is(err, lexicon.ErrNotFound) && c.Language == "ja" {
			id, err = kanaWordID(ctx, store, c.Language, form)
		}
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
		e, ok := byID[id]
		if !ok {
			continue
		}
		// A named reading must be the entry's: BestWordReadingID falls back to the form's best entry when no entry
		// has it, and a mistyped reading (方|かだ) is then not in the dictionary rather than another word.
		if _, reading := SplitWord(w); reading != "" && !hasReading(e, c.Language, reading) {
			continue
		}
		in.Listed[w] = listedWord(e, c.Language, w)
	}
	return es, nil
}

// listedWord is the course word of entry e for the listed spelling w: shown as the course writes it (お茶 rather than
// 御茶, いらっしゃる rather than 居らっしゃる) when the entry has that form or that kana reading, with the reading
// the course names when the entry has it (明日|あす, not its first reading あした).
func listedWord(e lexicon.Entry, language, w string) ListWord {
	lw := wordOf(e)
	form, reading := SplitWord(w)
	has := func(v string) bool {
		return slices.ContainsFunc(e.Readings, func(r lexicon.Reading) bool { return r.Value == v })
	}
	switch {
	case form == lw.Form:
	case slices.ContainsFunc(e.Forms, func(f lexicon.Form) bool { return f.Text == form }):
		lw.Form = form
	case has(form):
		lw.Form, lw.Reading = form, form
	}
	if reading != "" {
		if r, ok := matchReading(e, language, reading); ok {
			lw.Reading, lw.Pin = r, r
		}
	}
	return lw
}

// hasReading reports whether entry e has the reading v, as written or in its plain search form of the reading's type
// (a toneless or numbered pinyin, katakana for a hiragana reading).
func hasReading(e lexicon.Entry, language, v string) bool {
	_, ok := matchReading(e, language, v)
	return ok
}

// matchReading is the entry's reading that v names, as written or in its plain search form. An article line
// (German, "das Gehalt, die Gehälter") also names the one article line of the entry with its plural: the dictionaries
// differ in the genders they list (the Croatian one's "das/der Gehalt, die Gehälter" keeps the Austrian der).
func matchReading(e lexicon.Entry, language, v string) (string, bool) {
	l := lang.For(language)
	for _, r := range e.Readings {
		if r.Value == v || (r.Plain != "" && r.Plain == l.NormalizeReading(r.Type, v)) {
			return r.Value, true
		}
	}
	if _, plural, ok := strings.Cut(v, ", "); ok {
		found := ""
		for _, r := range e.Readings {
			if _, p, ok := strings.Cut(r.Value, ", "); ok && r.Type == readingArticle && p == plural && r.Value != found {
				if found != "" {
					return "", false
				}
				found = r.Value
			}
		}
		return found, found != ""
	}
	return "", false
}

// readingArticle is the reading type of a German noun's article line ("das Haus, die Häuser").
const readingArticle = "article"

// kanaWordID (Japanese) finds a word written in kana by its first kana reading when BestWord does not (いらっしゃる: JMdict
// heads it with the rare 居らっしゃる and does not mark it usually-kana): the entry whose first reading is the
// spelling, the highest priority first, then the lowest id.
func kanaWordID(ctx context.Context, store lexicon.Store, language, form string) (int64, error) {
	plain := lang.For(language).NormalizeReading("kana", form)
	found, err := store.ByReadingKind(ctx, language, "word", []string{plain})
	if err != nil {
		return 0, err
	}
	var best *lexicon.Entry
	for i, e := range found[plain] {
		first := slices.IndexFunc(e.Readings, func(r lexicon.Reading) bool { return r.Ord == 0 })
		if first < 0 || e.Readings[first].Value != form {
			continue
		}
		if best == nil || e.Pri > best.Pri || (e.Pri == best.Pri && e.ID < best.ID) {
			best = &found[plain][i]
		}
	}
	if best == nil {
		return 0, lexicon.ErrNotFound
	}
	return best.ID, nil
}

// Word is one word a unit lists: its spelling (a written form or "form|reading", the word's name in the course),
// optionally the dictionary entry key that picks the entry among several with the spelling (Korean 약: medicine,
// anger or about; Portuguese quarto: room or fourth) and the meaning to show for it, by explanation language, when the
// entry's first sense is another (Portuguese talão: heel, then receipt). In course.json a word with neither is a
// plain string, else {"word", "key", "meaning"}.
type Word struct {
	Spelling string
	Key      string
	Meaning  Title
}

// maxKeyBytes is the longest entry key a listed word may name.
const maxKeyBytes = 200

// check checks the key and the meaning a word names.
func (w Word) check() error {
	if w.Key != strings.TrimSpace(w.Key) || len(w.Key) > maxKeyBytes || !utf8.ValidString(w.Key) {
		return fmt.Errorf("the key %q is not an entry key of at most %d bytes", w.Key, maxKeyBytes)
	}
	if w.Meaning != nil {
		if err := w.Meaning.check(); err != nil {
			return fmt.Errorf("meaning: %w", err)
		}
	}
	return nil
}

// UnmarshalJSON reads a word as a string or as {"word", "key", "meaning"}.
func (w *Word) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		*w = Word{Spelling: s}
		return nil
	}
	var v struct {
		Word    string `json:"word"`
		Key     string `json:"key,omitempty"`
		Meaning Title  `json:"meaning,omitempty"`
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&v); err != nil {
		return fmt.Errorf(`a word is a string or {"word", "key", "meaning"}: %w`, err)
	}
	if v.Key == "" && v.Meaning == nil {
		return fmt.Errorf(`the word %q names no key and no meaning: write it as a string`, v.Word)
	}
	*w = Word{Spelling: v.Word, Key: v.Key, Meaning: v.Meaning}
	return nil
}

// MarshalJSON writes a word as course.json spells it.
func (w Word) MarshalJSON() ([]byte, error) {
	if w.Key == "" && len(w.Meaning) == 0 {
		return json.Marshal(w.Spelling)
	}
	return json.Marshal(struct {
		Word    string `json:"word"`
		Key     string `json:"key,omitempty"`
		Meaning Title  `json:"meaning,omitempty"`
	}{w.Spelling, w.Key, w.Meaning})
}

// keyedWordID is the live word with the entry key, when it has the form the word is listed by; ErrNotFound without
// a key, without such a word, when the keyed entry is another word (a key from another dictionary's numbering) or
// when it lacks the reading the word names (form|reading): the spelling then resolves as without a key.
func keyedWordID(ctx context.Context, store lexicon.Store, language string, w Word) (int64, error) {
	if w.Key == "" {
		return 0, lexicon.ErrNotFound
	}
	id, err := store.KeyedWordID(ctx, language, w.Key)
	if err != nil {
		return 0, err
	}
	e, err := store.Get(ctx, id)
	if err != nil {
		return 0, err
	}
	form, reading := SplitWord(w.Spelling)
	if !slices.ContainsFunc(e.Forms, func(f lexicon.Form) bool { return f.Text == form }) && !hasReading(*e, language, form) {
		return 0, lexicon.ErrNotFound
	}
	if reading != "" && !hasReading(*e, language, reading) {
		return 0, lexicon.ErrNotFound
	}
	return id, nil
}
