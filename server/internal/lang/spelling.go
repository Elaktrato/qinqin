package lang

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The written spellings of a search query in an alphabetic language
// (docs/contracts/offline/search.json, "spellings"; the device's copy is
// apps/web/src/lib/offline/spellings.ts). A dictionary stores a word as it is
// written, Haus with its capital and Straße with its ß, but a learner types
// haus, or Strasse on a keyboard without ß. Search tries these spellings
// after the query as typed: the query in lower case and capitalised, and in
// German each ae, oe, ue and ss also as ä, ö, ü and ß (and ß as ss), the
// way German is written without those letters. Only a language with a
// profile of its own that is not Han gets them (alphabetic): zh and ja write
// no case, and a language without a profile keeps the search as typed.

// maxSpellings caps the spellings of one query: each transcription doubles
// them, and a long query of many vowels must stay a short IN list.
const maxSpellings = 32

// maxPrefixes caps the spellings a written prefix search tries.
const maxPrefixes = 8

// MinWrittenPrefix is the fewest code points a query needs before search
// also finds the words it begins.
const MinWrittenPrefix = 2

// germanTranscriptions are the spellings of the letters German writes
// without them, in the order they are tried.
var germanTranscriptions = [][2]string{{"ae", "ä"}, {"oe", "ö"}, {"ue", "ü"}, {"Ae", "Ä"}, {"Oe", "Ö"}, {"Ue", "Ü"}, {"ss", "ß"}, {"ß", "ss"}}

// yoTranscriptions are the spellings of е and ё as each other (Russian
// writes ё as е in most texts).
var yoTranscriptions = [][2]string{{"е", "ё"}, {"ё", "е"}, {"Е", "Ё"}, {"Ё", "Е"}}

// WrittenSpellings returns the other spellings a query may mean as a written
// form in language, best first and without the query itself; none for a Han
// language.
func WrittenSpellings(language, query string) []string {
	if !alphabetic(language) || query == "" {
		return nil
	}
	p := ProfileOf(language)
	lower := strings.ToLower(query)
	out := []string{}
	add := func(s string) {
		if s != query && !slices.Contains(out, s) && len(out) < maxSpellings {
			out = append(out, s)
		}
	}
	cased := []string{query, lower, capitalise(lower)}
	if p.Folds(FoldStress) {
		// The written forms carry no stress marks: each case form without them.
		for i, s := range cased {
			cased[i] = StripStress(s)
		}
	}
	if p.Folds(FoldAccents) {
		// Nor Lithuanian accents (vaĩkas is written vaikas).
		for i, s := range cased {
			cased[i] = StripAccents(s)
		}
	}
	for _, s := range cased {
		add(s)
	}
	if p.Folds(FoldUmlauts) {
		// Each case form fully spelled out first (fussgaengerue is Fußgängerü), then the mixes.
		for _, s := range cased {
			add(transcribeAll(s))
		}
		for _, s := range cased {
			for _, t := range transcribe(s, germanTranscriptions) {
				add(t)
			}
		}
	}
	if p.Folds(FoldYo) {
		for _, s := range cased {
			for _, t := range transcribe(s, yoTranscriptions) {
				add(t)
			}
		}
	}
	return out
}

// WrittenPrefixes returns the spellings whose written forms a query begins:
// the query as typed, in lower case and capitalised (in German also with
// its transcriptions, in Russian without stress marks and with е and ё as
// each other), at most maxPrefixes; none for a Han language or a query
// shorter than MinWrittenPrefix.
func WrittenPrefixes(language, query string) []string {
	if !alphabetic(language) || utf8.RuneCountInString(query) < MinWrittenPrefix {
		return nil
	}
	out := []string{query}
	for _, s := range WrittenSpellings(language, query) {
		if len(out) == maxPrefixes {
			break
		}
		out = append(out, s)
	}
	return out
}

// alphabetic reports whether language has a profile of its own that is not
// Han (de, es, ko, ru); a language without a profile keeps its search as
// typed. The device lower-cases one code point at a time, as Go does.
func alphabetic(language string) bool {
	p := ProfileOf(language)
	return p.Code != "*" && p.Script != ScriptHan
}

// capitalise upper-cases the first letter of s.
func capitalise(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	if n == 0 {
		return s
	}
	return string(unicode.ToUpper(r)) + s[n:]
}

// transcribe returns every spelling of s with any of its transcriptions
// (germanTranscriptions, yoTranscriptions) replaced, s itself first: each
// occurrence is kept or replaced on its own, so Strasse gives Strasse and
// Straße, Fussgaenger gives four.
func transcribe(s string, transcriptions [][2]string) []string {
	out := []string{""}
	for i := 0; i < len(s); {
		var next []string
		step := 0
		for _, tr := range transcriptions {
			if strings.HasPrefix(s[i:], tr[0]) {
				for _, o := range out {
					next = append(next, o+tr[0], o+tr[1])
				}
				step = len(tr[0])
				break
			}
		}
		if step == 0 {
			_, step = utf8.DecodeRuneInString(s[i:])
			for j := range out {
				out[j] += s[i : i+step]
			}
		} else {
			out = next
			if len(out) > maxSpellings {
				out = out[:maxSpellings]
			}
		}
		i += step
	}
	return out
}

// transcribeAll returns s with every German transcription replaced.
func transcribeAll(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		step := 0
		for _, tr := range germanTranscriptions {
			if strings.HasPrefix(s[i:], tr[0]) {
				b.WriteString(tr[1])
				step = len(tr[0])
				break
			}
		}
		if step == 0 {
			_, step = utf8.DecodeRuneInString(s[i:])
			b.WriteString(s[i : i+step])
		}
		i += step
	}
	return b.String()
}
