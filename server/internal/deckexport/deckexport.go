// Package deckexport writes a learner's cards as a CSV file or an Anki
// package (#141, docs/contracts/export/README.md): one CSV row per card of
// every kind; vocab and reverse cards as one Anki note with two templates,
// cloze cards as Anki cloze notes, the other kinds CSV only. Meanings and
// readings come only from dictionaries that may be handed on (never a local
// Yomitan dictionary), and every row names its sources.
//
// The mapping is pure (Row, ClozeText, Revlog, Exportable); Load reads what
// an export needs from the database, a chunk of cards at a time.
package deckexport

import (
	"encoding/json"
	"html"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"qinqin/internal/lexicon"
	"qinqin/internal/study/rows"
)

// Columns is the CSV header, in order (export/cards.json "columns").
var Columns = []string{
	"card_id", "entry_id", "kind", "written", "reading", "meaning", "sentence", "sentence_translation", "decks", "tags",
	"suspended", "created", "state", "due", "interval_days", "stability", "difficulty", "reviews", "lapses",
	"last_review", "source",
}

// APKGKinds are the card kinds an Anki package holds; every other kind is
// CSV only (the owner's decision on #141).
var APKGKinds = []string{"vocab", "reverse", "cloze"}

// Limits of one export (export/cards.json "limits").
const (
	MaxCards     = 50000
	MaxBodyBytes = 8 << 20
	MaxReviews   = 500000
)

const (
	maxReadings   = 4
	maxGlosses    = 8
	maxCandidates = 8 // a cloze card's candidate sentences (cards/cloze.json)
)

// GeneralDeckID is the system deck every workspace has; it has no deck row,
// so the client names it.
const GeneralDeckID = "general"

// Schedule is a card's FSRS schedule as the client sends it: the server
// has no FSRS of its own (the plan's Ruling).
type Schedule struct {
	State      int
	Due        time.Time
	Stability  float64
	Difficulty float64
	LastReview *time.Time
	Reviews    int
	Lapses     int
}

// ParseSchedule reads a client's schedule; false for anything outside the
// contract's ranges (the card then exports as new).
func ParseSchedule(raw json.RawMessage) (*Schedule, bool) {
	var m map[string]json.RawMessage
	if json.Unmarshal(raw, &m) != nil || m == nil {
		return nil, false
	}
	for _, k := range []string{"state", "due", "stability", "difficulty", "lastReview", "reviews", "lapses"} {
		if _, ok := m[k]; !ok {
			return nil, false
		}
	}
	var s Schedule
	var ok bool
	if s.State, ok = wholeNumber(m["state"], 0, 3); !ok {
		return nil, false
	}
	if s.Reviews, ok = wholeNumber(m["reviews"], 0, math.MaxInt32); !ok {
		return nil, false
	}
	if s.Lapses, ok = wholeNumber(m["lapses"], 0, math.MaxInt32); !ok {
		return nil, false
	}
	if json.Unmarshal(m["stability"], &s.Stability) != nil || s.Stability < 0 || s.Stability > 1e6 {
		return nil, false
	}
	if json.Unmarshal(m["difficulty"], &s.Difficulty) != nil || s.Difficulty < 0 || s.Difficulty > 10 {
		return nil, false
	}
	if s.Due, ok = instant(m["due"]); !ok {
		return nil, false
	}
	if string(m["lastReview"]) != "null" {
		at, ok := instant(m["lastReview"])
		if !ok {
			return nil, false
		}
		s.LastReview = &at
	}
	return &s, true
}

func wholeNumber(raw json.RawMessage, lo, hi float64) (int, bool) {
	var f float64
	if json.Unmarshal(raw, &f) != nil || f != math.Trunc(f) || f < lo || f > hi {
		return 0, false
	}
	return int(f), true
}

func instant(raw json.RawMessage) (time.Time, bool) {
	var s string
	if json.Unmarshal(raw, &s) != nil {
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, false
	}
	return t.UTC(), true
}

// Dictionary is an installed dictionary as the licence rule reads it.
type Dictionary struct {
	ID            int64
	Name, License string
	// Local: the server's own copy of a user's Yomitan file, never handed on.
	Local bool
}

// Credit is the source line of a dictionary: its name and licence.
func (d Dictionary) Credit() string {
	if d.License == "" {
		return d.Name
	}
	return d.Name + " (" + d.License + ")"
}

// Entry is what an export may show of a dictionary entry.
type Entry struct {
	Written  string
	Readings []string
	Glosses  []string
	// Sources credit the dictionaries the glosses came from, in order.
	Sources []string
}

// Exportable is the part of e an export may hand on: senses of local
// dictionaries are dropped, and a headword a local dictionary made (key
// y:…) keeps only its written form. ownWritten and ownReadings are the
// learner's overlay (nil: none) and always count: they are the learner's.
// The glosses come from one gloss language only: the first tier of
// lexicon.GlossTiers for glossLang (the exporter's gloss preference) among
// the exportable senses that have a gloss, so an English reader's export
// does not lead with a Spanish dictionary installed first.
func Exportable(e lexicon.Entry, dicts map[int64]Dictionary, ownWritten *string, ownReadings []string, glossLang string) Entry {
	out := Entry{Written: e.Headword()}
	if ownWritten != nil && *ownWritten != "" {
		out.Written = *ownWritten
	}
	local := strings.HasPrefix(e.Key, lexicon.LocalKeyPrefix)
	readings := ownReadings
	if readings == nil && !local {
		for _, r := range e.Readings {
			readings = append(readings, r.Value)
		}
	}
	for _, r := range readings {
		r = strings.TrimSpace(r)
		if r == "" || slices.Contains(out.Readings, r) {
			continue
		}
		if len(out.Readings) == maxReadings {
			break
		}
		out.Readings = append(out.Readings, r)
	}
	if local {
		return out
	}
	var exportable []lexicon.Sense
	for _, sn := range e.Senses {
		if d, ok := dicts[sn.DictionaryID]; ok && !d.Local && slices.ContainsFunc(sn.Glosses, func(g string) bool {
			return strings.TrimSpace(g) != ""
		}) {
			exportable = append(exportable, sn)
		}
	}
	tiers := lexicon.GlossTiers(exportable, glossLang)
	if len(tiers) == 0 {
		return out
	}
	seen := map[string]bool{}
	for _, sn := range tiers[0] {
		d := dicts[sn.DictionaryID]
		for _, g := range sn.Glosses {
			g = strings.TrimSpace(g)
			if g == "" || seen[g] || len(out.Glosses) == maxGlosses {
				continue
			}
			seen[g] = true
			out.Glosses = append(out.Glosses, g)
			if c := d.Credit(); !slices.Contains(out.Sources, c) {
				out.Sources = append(out.Sources, c)
			}
		}
	}
	return out
}

// Sentence is a sentence an export may show, with its credit line ("" for
// the learner's own sentences).
type Sentence struct {
	ID, EntryID       int64
	Text, Translation string
	Credit            string
}

// Book holds the entries and sentences of a chunk of cards.
type Book struct {
	Entries   map[int64]Entry
	Sentences map[int64]Sentence // by sentence id
	// EntrySentences are an entry's sentences in server order (a cloze
	// card's candidates).
	EntrySentences map[int64][]Sentence
}

// Options are the export's settings and the workspace's decks.
type Options struct {
	Scheduling  bool
	GeneralDeck string
	Decks       map[string]string // live deck id -> name (general excluded)
	Schedules   map[string]*Schedule
}

// card members read by the study contracts (study/README.md).
type cardExtra struct {
	Tags      json.RawMessage `json:"tags"`
	Suspended json.RawMessage `json:"suspended"`
	Reset     json.RawMessage `json:"reset"`
	Reading   json.RawMessage `json:"reading"`
}

// extraOf reads the members above. An extra that is not a JSON object
// (none at all, too) has none of them: each then reads as absent, as the
// contracts say of a member that is not understood.
func extraOf(c rows.Card) cardExtra {
	var x cardExtra
	if json.Unmarshal(c.Extra, &x) != nil {
		return cardExtra{}
	}
	return x
}

// parseTags reads extra.tags (study/card-browser.json "tags"): strings,
// NFC and trimmed, without whitespace inside, 1 to 40 characters, a repeat
// in another case dropped, at most 20.
func parseTags(raw json.RawMessage) []string {
	var list []any
	if json.Unmarshal(raw, &list) != nil {
		return nil
	}
	var out []string
	keys := map[string]bool{}
	for _, item := range list {
		s, ok := item.(string)
		if !ok {
			continue
		}
		tag := strings.TrimFunc(norm.NFC.String(s), unicode.IsSpace)
		if tag == "" || strings.IndexFunc(tag, unicode.IsSpace) >= 0 || utf8.RuneCountInString(tag) > 40 {
			continue
		}
		key := strings.ToLower(tag)
		if keys[key] {
			continue
		}
		keys[key] = true
		out = append(out, tag)
		if len(out) == 20 {
			break
		}
	}
	return out
}

// parseInstant reads an object whose "at" is an RFC 3339 time: a suspension
// (study/suspend.json) or a reset (card-browser.json "reset").
func parseInstant(raw json.RawMessage) (time.Time, bool) {
	var m map[string]json.RawMessage
	if json.Unmarshal(raw, &m) != nil || m == nil {
		return time.Time{}, false
	}
	return instant(m["at"])
}

// Suspended reports whether the card is suspended (#302).
func Suspended(c rows.Card) bool {
	_, ok := parseInstant(extraOf(c).Suspended)
	return ok
}

// ResetAt is the card's reset mark (#305), if any.
func ResetAt(c rows.Card) (time.Time, bool) { return parseInstant(extraOf(c).Reset) }

// Tags are the card's tags (#305).
func Tags(c rows.Card) []string { return parseTags(extraOf(c).Tags) }

// pinnedReading is the reading the card is pinned to (extra.reading, #346).
func pinnedReading(c rows.Card) string {
	var s string
	if json.Unmarshal(extraOf(c).Reading, &s) != nil {
		return ""
	}
	return strings.TrimSpace(s)
}

// Note is everything a card shows, before it becomes a CSV row or an Anki
// note.
type Note struct {
	Written, Reading, Meaning string
	Sentence                  *Sentence
	Decks                     []string // names, sorted
	Tags                      []string
	Suspended                 bool
	Sources                   []string
}

// NoteOf assembles what card c shows.
func NoteOf(c rows.Card, b Book, o Options) Note {
	e, known := b.Entries[c.EntryID]
	n := Note{Tags: Tags(c), Suspended: Suspended(c)}
	switch {
	case c.Written != nil && *c.Written != "":
		n.Written = *c.Written
	case known:
		n.Written = e.Written
	}
	if p := pinnedReading(c); p != "" {
		n.Reading = p
	} else {
		n.Reading = strings.Join(e.Readings, "; ")
	}
	n.Meaning = strings.Join(e.Glosses, "; ")
	n.Sources = slices.Clone(e.Sources)
	switch c.Kind {
	case "sentence", "read":
		if c.SentenceID != nil {
			if s, ok := b.Sentences[*c.SentenceID]; ok {
				n.Sentence = &s
			}
		}
	case "cloze":
		if s, ok := clozeSentence(n.Written, b.EntrySentences[c.EntryID]); ok {
			n.Sentence = &s
		}
	}
	if n.Sentence != nil && n.Sentence.Credit != "" && !slices.Contains(n.Sources, n.Sentence.Credit) {
		n.Sources = append(n.Sources, n.Sentence.Credit)
	}
	for _, id := range c.DeckIDs {
		name, ok := o.Decks[id]
		if id == GeneralDeckID {
			name, ok = o.GeneralDeck, true
		}
		if ok && name != "" && !slices.Contains(n.Decks, name) {
			n.Decks = append(n.Decks, name)
		}
	}
	slices.Sort(n.Decks)
	return n
}

// clozeSentence is the first of the first 8 non-blank sentences that holds
// the written form.
func clozeSentence(written string, list []Sentence) (Sentence, bool) {
	if written == "" {
		return Sentence{}, false
	}
	seen := 0
	for _, s := range list {
		if strings.TrimSpace(s.Text) == "" {
			continue
		}
		if seen++; seen > maxCandidates {
			break
		}
		if strings.Contains(s.Text, written) {
			return s, true
		}
	}
	return Sentence{}, false
}

// Row is card c's CSV row (export/cards.json "csv"), the cells already
// guarded against spreadsheet formulas.
func Row(c rows.Card, b Book, o Options) []string {
	n := NoteOf(c, b, o)
	cells := make([]string, 0, len(Columns))
	sentence, translation := "", ""
	if n.Sentence != nil {
		sentence, translation = n.Sentence.Text, n.Sentence.Translation
	}
	cells = append(cells, c.ID, strconv.FormatInt(c.EntryID, 10), c.Kind, n.Written, n.Reading, n.Meaning,
		sentence, translation, strings.Join(n.Decks, "; "), strings.Join(n.Tags, " "),
		strconv.FormatBool(n.Suspended), c.CreatedAt)
	cells = append(cells, scheduleCells(o, c.ID)...)
	cells = append(cells, strings.Join(n.Sources, "; "))
	for i, s := range cells {
		cells[i] = guardCell(s)
	}
	return cells
}

// StateNames are the CSV names of the FSRS states 0..3.
var StateNames = []string{"new", "learning", "review", "relearning"}

func scheduleCells(o Options, id string) []string {
	if !o.Scheduling {
		return make([]string, 8)
	}
	s := o.Schedules[id]
	if s == nil || s.State == 0 {
		reviews, lapses := "0", "0"
		if s != nil {
			reviews, lapses = strconv.Itoa(s.Reviews), strconv.Itoa(s.Lapses)
		}
		return []string{"new", "", "", "", "", reviews, lapses, ""}
	}
	interval, last := "", ""
	if s.LastReview != nil {
		interval = decimal(max(0, s.Due.Sub(*s.LastReview).Hours()/24), 2)
		last = stamp(*s.LastReview)
	}
	return []string{StateNames[s.State], stamp(s.Due), interval, decimal(s.Stability, 4), decimal(s.Difficulty, 4),
		strconv.Itoa(s.Reviews), strconv.Itoa(s.Lapses), last}
}

func stamp(t time.Time) string { return t.UTC().Truncate(time.Second).Format(time.RFC3339) }

func decimal(f float64, places int) string {
	p := math.Pow(10, float64(places))
	return strconv.FormatFloat(math.Round(f*p)/p, 'f', -1, 64)
}

// guardCell prefixes a cell a spreadsheet would read as a formula with an
// apostrophe (OWASP: =, +, -, @, tab, carriage return first).
func guardCell(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

// ClozeText is the Text field of a cloze card's Anki note: the first
// candidate sentence that holds the written form, its first occurrence as
// the cloze, HTML-escaped; without one, the written form as the cloze with
// the meaning as its hint.
func ClozeText(written, meaning string, sentences []string) string {
	list := make([]Sentence, len(sentences))
	for i, s := range sentences {
		list[i] = Sentence{Text: s}
	}
	w := html.EscapeString(written)
	if s, ok := clozeSentence(written, list); ok {
		i := strings.Index(s.Text, written)
		return html.EscapeString(s.Text[:i]) + "{{c1::" + w + "}}" + html.EscapeString(s.Text[i+len(written):])
	}
	hint := meaning
	for _, m := range []string{"::", "}}", "{{"} {
		hint = strings.ReplaceAll(hint, m, " ")
	}
	hint = strings.TrimSpace(hint)
	if hint == "" {
		return "{{c1::" + w + "}}"
	}
	return "{{c1::" + w + "::" + html.EscapeString(hint) + "}}"
}

// Review is one counted review of a card, in replay order.
type Review struct {
	TS         time.Time
	Grade      int
	DurationMs int
}

// RevlogEntry is one row of Anki's revlog, without its ids.
type RevlogEntry struct {
	Ease    int `json:"ease"`
	Ivl     int `json:"ivl"`
	LastIvl int `json:"lastIvl"`
	Factor  int `json:"factor"`
	Time    int `json:"time"`
	Type    int `json:"type"`
}

// Revlog maps a card's reviews onto Anki's revlog (the plan's Ruling): ease
// the grade; type learn for the first review, relearn after an Again, else
// review; ivl the time to the next review (the last: to due), in days from
// one day on, negative seconds below; factor 2500 except for learn rows;
// time the answer's duration, at most 60 s.
func Revlog(reviews []Review, due *time.Time) []RevlogEntry {
	out := make([]RevlogEntry, len(reviews))
	last := 0
	for i, r := range reviews {
		e := RevlogEntry{Ease: r.Grade, LastIvl: last, Time: min(max(r.DurationMs, 0), 60000)}
		switch {
		case i == 0:
			e.Type = 0
		case reviews[i-1].Grade == 1:
			e.Type, e.Factor = 2, 2500
		default:
			e.Type, e.Factor = 1, 2500
		}
		var next *time.Time
		if i+1 < len(reviews) {
			next = &reviews[i+1].TS
		} else {
			next = due
		}
		if next != nil {
			e.Ivl = ankiInterval(next.Sub(r.TS))
		}
		last = e.Ivl
		out[i] = e
	}
	return out
}

func ankiInterval(d time.Duration) int {
	switch {
	case d <= 0:
		return 0
	case d < 24*time.Hour:
		return -int(d / time.Second)
	default:
		return int(math.Round(d.Hours() / 24))
	}
}
