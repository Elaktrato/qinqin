// Package lang holds the language pack registry. A pack carries one
// language's reading behavior: how readings normalize to a plain search
// form, how search queries normalize, and which extra readings derive
// from the imported ones. Code packs (zh, ja) are compile-time modules
// registered at startup; every other code falls back to the generic pack.
package lang

import (
	"regexp"
	"sort"
	"strings"
	"sync"

	"qinqin/internal/lemma"
	"qinqin/internal/model"
)

// Pack is the behavior of one language.
type Pack interface {
	// Code is the language code, e.g. "zh".
	Code() string
	// NormalizeReading returns the plain search form of one reading:
	// the same form a query must take to match it.
	NormalizeReading(readType, value string) string
	// SearchPlain returns the normalized form of a search query.
	SearchPlain(query string) string
	// DeriveReadings returns readings supplemented with derived ones —
	// the zh pack appends a bopomofo reading when a pinyin reading
	// exists. The input slice is never mutated.
	DeriveReadings(readings []model.Reading) []model.Reading
}

// ToneRanker is implemented by packs whose readings carry tones (zh). Search
// ranks the readings that also have a query's tones before the ones that
// only share its plain form.
type ToneRanker interface {
	// ToneMatch returns the test of whether a reading (its type and value)
	// has the tones query gives, the reading matching the query's plain
	// form exactly or, with prefix, starting with it; nil when the query
	// gives no tone.
	ToneMatch(query string) func(readType, value string, prefix bool) bool
}

// Deinflection is one possible dictionary form of an inflected surface.
type Deinflection struct {
	Form string
	// Reason is the inflection chain innermost first, space-joined, e.g.
	// "causative passive negative past" — Reasons reversed.
	Reason string
	// Reasons is the inflection chain in application order: the rule
	// applied to the surface first, the one producing Form last, e.g.
	// negative past, passive, causative for 食べさせられなかった.
	Reasons []string
	// Class is the word class Form must have to be this deinflection
	// (ClassV1, ClassV5, …); see lemma.Table.ClassMatches. An intermediate form that
	// is no dictionary form (飲みます) has a class no POS tag matches.
	Class string
}

// Deinflector is implemented by packs whose surface forms inflect: every
// pack with a lemmatizer rule table (docs/contracts/lemma/). Deinflect
// returns possible dictionary forms for surface (never surface itself),
// most specific first; Rules is the table behind it, whose word classes,
// compounds and ranking hints the lookup and the segmenter read.
type Deinflector interface {
	Deinflect(surface string) []Deinflection
	Rules() *lemma.Table
}

var (
	mu    sync.RWMutex
	packs = map[string]Pack{}
)

// Register adds p to the registry under its code, replacing any pack
// registered for the same code. Registration happens at startup, before
// requests are served.
func Register(p Pack) {
	mu.Lock()
	defer mu.Unlock()
	packs[strings.ToLower(p.Code())] = p
}

// Registered reports whether code has a registered code pack (zh, ja, …),
// as opposed to falling back to the generic pack.
func Registered(code string) bool {
	mu.RLock()
	defer mu.RUnlock()
	_, ok := packs[strings.ToLower(code)]
	return ok
}

// codePattern is the shape of a language code: a 2-3 letter primary tag
// and up to two subtags, e.g. es, pt-br, zh-hant-tw.
var codePattern = regexp.MustCompile(`^[a-z]{2,3}(-[a-z0-9]{2,8}){0,2}$`)

// ValidCode normalizes raw (trim, lowercase, "_" to "-") and reports
// whether the result is a well-formed language code.
func ValidCode(raw string) (string, bool) {
	code := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(raw)), "_", "-")
	return code, codePattern.MatchString(code)
}

// Codes returns the codes of the registered code packs, sorted.
func Codes() []string {
	mu.RLock()
	defer mu.RUnlock()
	codes := make([]string, 0, len(packs))
	for c := range packs {
		codes = append(codes, c)
	}
	sort.Strings(codes)
	return codes
}

// For returns the pack registered under code, matched case-insensitively.
// Unknown codes fall back to the generic pack — with deinflection when
// the language has a lemmatizer rule table (lemma.For), so a language
// gets lemmatization from its table alone.
func For(code string) Pack {
	mu.RLock()
	p, ok := packs[strings.ToLower(code)]
	mu.RUnlock()
	if ok {
		return p
	}
	if t := lemma.For(code); t != nil {
		return tablePack{Generic: Generic{Language: code}, t: t}
	}
	return Generic{Language: code}
}

// tablePack is the generic pack of a language that has a rule table.
type tablePack struct {
	Generic
	t *lemma.Table
}

// Code is the table's language.
func (p tablePack) Code() string { return p.t.Language }

// Deinflect runs the language's rule table.
func (p tablePack) Deinflect(surface string) []Deinflection { return deinflect(p.t, surface) }

// Rules is the language's rule table.
func (p tablePack) Rules() *lemma.Table { return p.t }

// Generic is the fallback pack for languages without a code pack: plain
// forms and search queries are lowercased and folded as the language's
// profile says (FoldPlain: Russian stress marks and ё, #709), and readings
// never derive anything.
type Generic struct {
	// Language is the code the pack stands in for ("" folds nothing).
	Language string
}

// Code is empty: the generic pack stands in for any unregistered code.
func (Generic) Code() string { return "" }

// NormalizeReading lowercases and folds the reading's value: a Russian
// stressed reading молоко́ is found as молоко, ещё as еще.
func (g Generic) NormalizeReading(readType, value string) string {
	return FoldPlain(g.Language, strings.ToLower(value))
}

// SearchPlain lowercases and folds the query.
func (g Generic) SearchPlain(query string) string {
	return FoldPlain(g.Language, strings.ToLower(query))
}

// DeriveReadings returns its input unchanged.
func (Generic) DeriveReadings(readings []model.Reading) []model.Reading {
	return readings
}
