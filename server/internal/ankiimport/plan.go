package ankiimport

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"qinqin/internal/lexicon"
)

// Resolver finds a word's dictionary entry (starter.Resolver: the written
// form with its reading, then a single character as a character entry).
type Resolver interface {
	BestWordReadingID(ctx context.Context, language, form, reading string) (int64, error)
	BestCharacterID(ctx context.Context, language, form string) (int64, error)
}

// Options are the learner's choices for one import.
type Options struct {
	UserID, WorkspaceID int64
	Language            string
	// Mappings by note type id; a note type without one is guessed.
	Mappings map[string]Mapping
	// Deck is the qinqin deck every card goes into; "" keeps Anki's decks.
	Deck string
	// FallbackDeck names the deck of cards without an Anki deck (a text file).
	FallbackDeck string
	Now          time.Time
}

// MaxUnmatchedListed is how many unmatched notes a preview lists.
const MaxUnmatchedListed = 100

// maxSamples is how many notes of a note type a preview shows.
const maxSamples = 3

// maxSampleRunes cuts a sample field.
const maxSampleRunes = 120

// maxDeckRunes is the longest deck name (the deck list's own limit).
const maxDeckRunes = 80

// Word is a note as matched: its written form and reading.
type Word struct {
	Written string `json:"written"`
	Reading string `json:"reading"`
}

// PlannedReview is one review event to write.
type PlannedReview struct {
	EventID    string
	At         time.Time
	Grade      int
	DurationMs int
}

// Planned is one qinqin card the import makes or joins: one per kind and
// entry, however many Anki cards match it.
type Planned struct {
	Kind      string
	EntryID   int64
	Character bool
	Written   string
	Deck      string // the deck name (Options.Deck empty) or ""
	CreatedAt time.Time
	Suspended bool
	Tags      []string
	Reset     *time.Time
	Reviews   []PlannedReview
	// NoteKinds are the kinds the matching notes have (a new vocab card
	// skips the deck's other opt-in kinds).
	NoteKinds []string
}

// Key is the card's duplicate key (cards/README.md cardKey).
func (p *Planned) Key() string { return p.Kind + ":" + strconv.FormatInt(p.EntryID, 10) }

// Counts are what a preview and an import report.
type Counts struct {
	Notes     int `json:"notes"`
	Cards     int `json:"cards"`
	Matched   int `json:"matched"`
	Unmatched int `json:"unmatched"`
	Reviews   int `json:"reviews"`
	// WithoutHistory: cards with progress in Anki but no review log.
	WithoutHistory int `json:"withoutHistory"`
	// OtherCards: cards of templates qinqin has no kind for (a third
	// template, cloze c2+).
	OtherCards int `json:"otherCards"`
	Media      int `json:"media"`
}

// Plan is the import of one file.
type Plan struct {
	Format    string
	Mappings  map[string]Mapping
	Cards     []*Planned
	Counts    Counts
	Unmatched []Word
}

// Kind is the qinqin card kind of template ord of a note type; "" for none.
func Kind(cloze bool, ord int) string {
	switch {
	case cloze && ord == 0:
		return "cloze"
	case cloze:
		return ""
	case ord == 0:
		return "vocab"
	case ord == 1:
		return "reverse"
	}
	return ""
}

// MappingFor is the mapping of note type nt: the learner's when it fits,
// else the guess.
func MappingFor(nt NoteType, given map[string]Mapping) Mapping {
	if m, ok := given[nt.ID]; ok && m.Valid(len(nt.Fields)) {
		return m
	}
	return GuessMapping(nt.Fields, nt.SortField, nt.Cloze)
}

// NoteWord is the written form and reading of note n under mapping m
// (fields.json): a cloze type's written form is its c1 text; Anki's
// furigana gives the written form without brackets and, without a reading
// field, the reading; a reading field's furigana gives its kana. ok is
// false when the note has no written form a word can have.
func NoteWord(col *Collection, n Note, m Mapping) (Word, bool) {
	nt := col.NoteTypes[n.Type]
	raw := n.Fields[m.Written]
	if nt.Cloze {
		answer, ok := ClozeAnswer(raw)
		if !ok {
			return Word{Written: cut(CleanField(raw, col.HTML), maxSampleRunes)}, false
		}
		raw = answer
	}
	written := CleanField(raw, col.HTML)
	w, kana, furi := SplitFurigana(written)
	if furi {
		written = strings.ReplaceAll(w, " ", "")
	}
	reading := ""
	if m.Reading >= 0 {
		reading = CleanField(n.Fields[m.Reading], col.HTML)
		if _, k, ok := SplitFurigana(reading); ok {
			reading = strings.ReplaceAll(k, " ", "")
		}
	} else if furi {
		reading = strings.ReplaceAll(kana, " ", "")
	}
	if utf8.RuneCountInString(reading) > MaxWordRunes {
		reading = ""
	}
	if written == "" || utf8.RuneCountInString(written) > MaxWordRunes {
		return Word{Written: cut(written, maxSampleRunes), Reading: cut(reading, maxSampleRunes)}, false
	}
	return Word{Written: written, Reading: reading}, true
}

func cut(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n]) + "…"
}

type resolved struct {
	id        int64
	character bool
	ok        bool
}

// Build matches every note and plans the cards (the import's whole
// decision; Write only applies it).
func Build(ctx context.Context, col *Collection, o Options, r Resolver) (*Plan, error) {
	p := &Plan{Format: col.Format, Mappings: map[string]Mapping{}, Unmatched: []Word{}}
	p.Counts.Notes, p.Counts.Media = len(col.Notes), col.Media
	for _, nt := range col.NoteTypes {
		p.Mappings[nt.ID] = MappingFor(nt, o.Mappings)
	}
	memo := map[Word]resolved{}
	byKey := map[string]*Planned{}
	for i, n := range col.Notes {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		nt := col.NoteTypes[n.Type]
		p.Counts.Cards += len(n.Cards)
		w, ok := NoteWord(col, n, p.Mappings[nt.ID])
		var res resolved
		if ok {
			var seen bool
			if res, seen = memo[w]; !seen {
				var err error
				if res, err = resolve(ctx, r, o.Language, w); err != nil {
					return nil, err
				}
				memo[w] = res
			}
		}
		if !res.ok {
			p.Counts.Unmatched++
			if w.Written != "" && len(p.Unmatched) < MaxUnmatchedListed {
				p.Unmatched = append(p.Unmatched, w)
			}
			continue
		}
		p.Counts.Matched++
		guid := n.GUID
		if guid == "" {
			guid = "note:" + strconv.FormatInt(n.ID, 10)
		}
		var kinds []string
		for _, c := range n.Cards {
			if k := Kind(nt.Cloze, c.Ord); k != "" && !slices.Contains(kinds, k) {
				kinds = append(kinds, k)
			}
		}
		for _, c := range n.Cards {
			kind := Kind(nt.Cloze, c.Ord)
			if kind == "" {
				p.Counts.OtherCards++
				continue
			}
			h := MapRevlog(c.Revlog, col.SchedV1, c.New, o.Now)
			if !c.New && len(h.Reviews) == 0 {
				p.Counts.WithoutHistory++
			}
			if p.Counts.Reviews+len(h.Reviews) > MaxReviews {
				return nil, tooLarge("The file has more than " + strconv.Itoa(MaxReviews) + " reviews. Export a deck at a time.")
			}
			p.Counts.Reviews += len(h.Reviews)
			key := kind + ":" + strconv.FormatInt(res.id, 10)
			pc := byKey[key]
			if pc == nil {
				pc = &Planned{Kind: kind, EntryID: res.id, Character: res.character, Written: w.Written,
					Deck: deckName(col, c.DeckID, o), CreatedAt: createdAt(n.ID, o.Now, i), Suspended: c.Suspended}
				byKey[key] = pc
				p.Cards = append(p.Cards, pc)
			}
			pc.Tags = mergeTags(pc.Tags, n.Tags)
			for _, k := range kinds {
				if !slices.Contains(pc.NoteKinds, k) {
					pc.NoteKinds = append(pc.NoteKinds, k)
				}
			}
			if h.Reset != nil && (pc.Reset == nil || h.Reset.After(*pc.Reset)) {
				pc.Reset = h.Reset
			}
			for _, rv := range h.Reviews {
				pc.Reviews = append(pc.Reviews, PlannedReview{EventID: EventID(o.UserID, o.WorkspaceID, guid, c.Ord, rv.RevlogID),
					At: rv.At, Grade: rv.Grade, DurationMs: rv.DurationMs})
			}
		}
	}
	for _, pc := range p.Cards {
		slices.SortStableFunc(pc.Reviews, func(a, b PlannedReview) int {
			if c := a.At.Compare(b.At); c != 0 {
				return c
			}
			return strings.Compare(a.EventID, b.EventID)
		})
	}
	return p, nil
}

func resolve(ctx context.Context, r Resolver, language string, w Word) (resolved, error) {
	id, err := r.BestWordReadingID(ctx, language, w.Written, w.Reading)
	if errors.Is(err, lexicon.ErrNotFound) && utf8.RuneCountInString(w.Written) == 1 {
		id, err = r.BestCharacterID(ctx, language, w.Written)
		if err == nil {
			return resolved{id: id, character: true, ok: true}, nil
		}
	}
	if errors.Is(err, lexicon.ErrNotFound) {
		return resolved{}, nil
	}
	if err != nil {
		return resolved{}, err
	}
	return resolved{id: id, ok: true}, nil
}

// deckName is the qinqin deck name of an Anki card ("" when every card goes
// into Options.Deck).
func deckName(col *Collection, did int64, o Options) string {
	if o.Deck != "" {
		return ""
	}
	name := DeckLabel(col.DeckName(did))
	if name == "" {
		name = DeckLabel(o.FallbackDeck)
	}
	if name == "" {
		name = "Anki"
	}
	return name
}

// DeckLabel is an Anki deck name as a qinqin deck name: plain text, at
// most 80 characters.
func DeckLabel(name string) string {
	r := []rune(CleanField(name, false))
	if len(r) > maxDeckRunes {
		r = r[:maxDeckRunes]
	}
	return strings.TrimSpace(string(r))
}

// createdAt is a card's creation time: the Anki note's (its id is a
// millisecond time), else the import's time plus the note's position, so
// new cards keep the file's order.
func createdAt(noteID int64, now time.Time, i int) time.Time {
	t := time.UnixMilli(noteID).UTC()
	if noteID > 0 && !t.Before(earliest) && !t.After(now) {
		return t
	}
	return now.Add(time.Duration(i) * time.Millisecond).UTC()
}

// mergeTags adds Anki tags under the card tag rules (card-browser.json):
// NFC, no white space inside, 1 to 40 characters, a repeat in another case
// dropped, at most 20.
func mergeTags(have, add []string) []string {
	for _, t := range add {
		if len(have) == 20 {
			break
		}
		t = strings.TrimFunc(norm.NFC.String(t), unicode.IsSpace)
		if t == "" || strings.IndexFunc(t, unicode.IsSpace) >= 0 || utf8.RuneCountInString(t) > 40 {
			continue
		}
		if slices.ContainsFunc(have, func(x string) bool { return strings.EqualFold(x, t) }) {
			continue
		}
		have = append(have, t)
	}
	return have
}
