// Package corrections is the shared correction layer of the dictionaries
// (#333, docs/contracts/corrections/): a learner suggests a correction of
// one field of an entry for the whole server or one of their groups; the
// scope's reviewers (server admins, or the group's group admins) approve,
// edit and approve, reject or revert it. Approved corrections are applied
// on top of the dictionary packs at read time — never written into them, so
// a pack update never clobbers them — in the order pack, server
// corrections, group corrections, and then the personal overlay
// (internal/overlay). Each correction keeps the pack value it was approved
// over (Base): when a pack update changes that value the correction stops
// applying and the review queue flags it.
package corrections

import (
	"slices"

	"qinqin/internal/lexicon"
)

// The kinds of correction (the issue's five fields).
const (
	KindReading      = "reading"
	KindMeaning      = "meaning"
	KindPartOfSpeech = "partOfSpeech"
	KindMeasureWord  = "measureWord"
	KindExample      = "example"
)

// Kinds lists every kind in the contract's order.
var Kinds = []string{KindReading, KindMeaning, KindPartOfSpeech, KindMeasureWord, KindExample}

// senseKind reports whether a kind corrects a sense.
func senseKind(kind string) bool {
	return kind == KindMeaning || kind == KindPartOfSpeech || kind == KindMeasureWord
}

// ReadingValue is one reading of a reading correction.
type ReadingValue struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

// SensePatch corrects sense Ord (0-based, the dictionary's order on the
// entry) of dictionary DictionaryID, or adds a sense to it (Ord -1).
type SensePatch struct {
	DictionaryID int64    `json:"dictionaryId"`
	Ord          int      `json:"ord"`
	POS          []string `json:"pos"`
	Glosses      []string `json:"glosses"`
}

// SenseValue is a sense's part of speech and glosses (a base).
type SenseValue struct {
	POS     []string `json:"pos"`
	Glosses []string `json:"glosses"`
}

// Example is an example sentence a correction adds.
type Example struct {
	Text        string `json:"text"`
	Translation string `json:"translation"`
}

// Patch is the new value; exactly the member of its kind is set.
type Patch struct {
	Readings []ReadingValue `json:"readings,omitempty"`
	Sense    *SensePatch    `json:"sense,omitempty"`
	Example  *Example       `json:"example,omitempty"`
}

// Base is the pack's value a correction was approved over: the readings of
// a reading correction, the sense of a sense correction (nil for an added
// sense); empty for an example.
type Base struct {
	Readings []ReadingValue `json:"readings,omitempty"`
	Sense    *SenseValue    `json:"sense,omitempty"`
}

// Correction is an approved correction as the layer applies it.
type Correction struct {
	ID        int64
	EntryID   int64
	Kind      string
	GroupID   *int64 // nil: the server scope
	GroupName string
	Patch     Patch
	Base      Base
	DecidedAt string
}

// Applied is a correction the layer applied to an entry. SenseIndex is the
// index of the corrected sense in the corrected entry's Senses (-1 for a
// reading or an example).
type Applied struct {
	Correction
	SenseIndex int
}

// Order sorts corrections in layer order: the server's first, then each
// group's by group id, each scope in approval order.
func Order(list []Correction) {
	slices.SortStableFunc(list, func(a, b Correction) int {
		if c := scopeRank(a) - scopeRank(b); c != 0 {
			if c < 0 {
				return -1
			}
			return 1
		}
		if a.DecidedAt != b.DecidedAt {
			if a.DecidedAt < b.DecidedAt {
				return -1
			}
			return 1
		}
		switch {
		case a.ID < b.ID:
			return -1
		case a.ID > b.ID:
			return 1
		}
		return 0
	})
}

func scopeRank(c Correction) int64 {
	if c.GroupID == nil {
		return 0
	}
	return *c.GroupID
}

// readingsOf is the type and value of each reading.
func readingsOf(rs []lexicon.Reading) []ReadingValue {
	out := make([]ReadingValue, 0, len(rs))
	for _, r := range rs {
		out = append(out, ReadingValue{Type: r.Type, Value: r.Value})
	}
	return out
}

// senseAt is the index in senses of sense ord of dictionary dict, or -1.
func senseAt(senses []lexicon.Sense, dict int64, ord int) int {
	n := 0
	for i, s := range senses {
		if s.DictionaryID != dict {
			continue
		}
		if n == ord {
			return i
		}
		n++
	}
	return -1
}

// lastOf is the index of dictionary dict's last sense in senses, or -1.
func lastOf(senses []lexicon.Sense, dict int64) int {
	last := -1
	for i, s := range senses {
		if s.DictionaryID == dict {
			last = i
		}
	}
	return last
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func valueOf(s lexicon.Sense) *SenseValue {
	return &SenseValue{POS: nonNil(s.POS), Glosses: nonNil(s.Glosses)}
}

// BaseOf is the pack value of the field the patch corrects on entry e: false
// when the field is not there (a sense ord the dictionary lacks, or an added
// sense of a dictionary without a sense on the entry).
func BaseOf(e lexicon.Entry, kind string, p Patch) (Base, bool) {
	switch {
	case kind == KindReading:
		return Base{Readings: readingsOf(e.Readings)}, true
	case senseKind(kind) && p.Sense != nil:
		if p.Sense.Ord < 0 {
			return Base{}, lastOf(e.Senses, p.Sense.DictionaryID) >= 0
		}
		i := senseAt(e.Senses, p.Sense.DictionaryID, p.Sense.Ord)
		if i < 0 {
			return Base{}, false
		}
		return Base{Sense: valueOf(e.Senses[i])}, true
	case kind == KindExample:
		return Base{}, true
	}
	return Base{}, false
}

// Current reports whether c's base still equals the pack value on pack:
// false is a conflict (a pack update changed the corrected field).
func Current(pack lexicon.Entry, c Correction) bool {
	b, ok := BaseOf(pack, c.Kind, c.Patch)
	if !ok {
		return false
	}
	switch {
	case c.Kind == KindReading:
		return slices.Equal(b.Readings, c.Base.Readings)
	case senseKind(c.Kind):
		if b.Sense == nil || c.Base.Sense == nil {
			return b.Sense == nil && c.Base.Sense == nil
		}
		return slices.Equal(b.Sense.POS, nonNil(c.Base.Sense.POS)) && slices.Equal(b.Sense.Glosses, nonNil(c.Base.Sense.Glosses))
	}
	return true
}

// Apply layers the approved corrections on the pack entry e (never changed:
// the result has its own reading and sense slices). Corrections are taken
// in layer order (Order); one whose base no longer matches the pack is left
// out and its id returned in conflicts. An added sense of a dictionary
// without a sense on the entry (one the viewer does not see) is skipped.
func Apply(e lexicon.Entry, list []Correction) (out lexicon.Entry, applied []Applied, conflicts []int64) {
	ordered := slices.Clone(list)
	Order(ordered)
	out = e
	out.Readings = slices.Clone(e.Readings)
	out.Senses = slices.Clone(e.Senses)
	applied = []Applied{}
	for _, c := range ordered {
		if c.Kind == KindExample {
			applied = append(applied, Applied{Correction: c, SenseIndex: -1})
			continue
		}
		if senseKind(c.Kind) && c.Patch.Sense != nil && c.Patch.Sense.Ord < 0 && lastOf(e.Senses, c.Patch.Sense.DictionaryID) < 0 {
			continue
		}
		if !Current(e, c) {
			conflicts = append(conflicts, c.ID)
			continue
		}
		switch {
		case c.Kind == KindReading:
			out.Readings = make([]lexicon.Reading, 0, len(c.Patch.Readings))
			for i, r := range c.Patch.Readings {
				out.Readings = append(out.Readings, lexicon.Reading{Type: r.Type, Value: r.Value, Plain: plainOf(e.Readings, r), Ord: i})
			}
			applied = append(applied, Applied{Correction: c, SenseIndex: -1})
		case senseKind(c.Kind):
			p := c.Patch.Sense
			if p.Ord < 0 {
				at := lastOf(out.Senses, p.DictionaryID)
				s := lexicon.Sense{DictionaryID: p.DictionaryID, Ord: out.Senses[at].Ord + 1, POS: nonNil(p.POS), Glosses: nonNil(p.Glosses),
					GlossLanguage: out.Senses[at].GlossLanguage}
				out.Senses = slices.Insert(out.Senses, at+1, s)
				for i := range applied {
					if applied[i].SenseIndex > at {
						applied[i].SenseIndex++
					}
				}
				applied = append(applied, Applied{Correction: c, SenseIndex: at + 1})
				continue
			}
			i := senseAt(out.Senses, p.DictionaryID, p.Ord)
			s := out.Senses[i]
			s.POS, s.Glosses, s.Rich = nonNil(p.POS), nonNil(p.Glosses), ""
			out.Senses[i] = s
			applied = append(applied, Applied{Correction: c, SenseIndex: i})
		}
	}
	return out, applied, conflicts
}

// plainOf keeps the pack's plain form of a reading the correction keeps;
// a new reading's plain form is its value.
func plainOf(pack []lexicon.Reading, r ReadingValue) string {
	for _, p := range pack {
		if p.Type == r.Type && p.Value == r.Value && p.Plain != "" {
			return p.Plain
		}
	}
	return r.Value
}
