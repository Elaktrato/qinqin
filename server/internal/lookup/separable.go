package lookup

import (
	"context"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/lang"
)

// Separable verbs (lemma/README.md, "Separable verbs"): in a main clause a
// German separable verb leaves its particle at the end of the clause ("Er
// steht um sieben auf" is aufstehen). A word-mode lookup of a language whose
// profile lists separable particles reads the clause around the word (the
// client sends it, lookupWindow.ts): when the clause ends in a particle, a
// lookup of a verb in it also lists the verb written with the particle
// (stehen → aufstehen), and a lookup of the particle lists the verb of the
// clause written with it. These come first, each with the reason
// ReasonSeparable after the verb's own.
const (
	// ReasonSeparable is the reason of a separable verb read from its
	// clause.
	ReasonSeparable = "separable verb"
	// MaxClauseWords is how many words the clause is read on each side of
	// the looked-up word; a longer clause counts as ending past them.
	MaxClauseWords = 16
	// maxSeparableVerbs is how many words before a particle are tried as
	// its verb.
	maxSeparableVerbs = 8
)

// clauseBreak reports whether r ends a clause: punctuation that ends a
// sentence or part of one, a bracket, a quotation mark or a line break.
func clauseBreak(r rune) bool {
	return strings.ContainsRune(".,;:!?…()[]{}\"„“”«»‹›–—\n\r", r)
}

// clauseConjunctions start a new clause without a comma ("Er steht auf und
// geht"): the clause read stops before them.
var clauseConjunctions = []string{"und", "oder", "aber", "sondern", "denn", "dass", "weil", "wenn", "ob", "obwohl", "damit", "bevor", "nachdem", "sobald", "falls"}

// wordSpan is a word of the clause, [start, end) in code points.
type wordSpan struct{ start, end int }

// clauseWords are the words of the clause holding the word [start, end) of
// runes, in order, and the word's index among them. The clause ends at a
// clauseBreak or a clauseConjunction, and at MaxClauseWords on each side.
func clauseWords(runes []rune, start, end int) ([]wordSpan, int) {
	var before []wordSpan
	for i := start - 1; i >= 0 && len(before) < MaxClauseWords; i-- {
		if clauseBreak(runes[i]) {
			break
		}
		if !inWord(runes, i, false) {
			continue
		}
		s, e := WordSpan("", runes, i)
		if slices.Contains(clauseConjunctions, string(runes[s:e])) {
			break
		}
		before = append(before, wordSpan{s, e})
		i = s
	}
	slices.Reverse(before)
	words := append(before, wordSpan{start, end})
	at := len(before)
	for i := end; i < len(runes) && len(words)-at-1 < MaxClauseWords; i++ {
		if clauseBreak(runes[i]) {
			break
		}
		if !inWord(runes, i, false) {
			continue
		}
		s, e := WordSpan("", runes, i)
		if slices.Contains(clauseConjunctions, string(runes[s:e])) {
			break
		}
		words = append(words, wordSpan{s, e})
		i = e - 1
	}
	return words, at
}

// verbLike reports whether a headword may be a German verb's infinitive: it
// starts in lower case and ends in n (gehen, sammeln, tun).
func verbLike(term string) bool {
	r, _ := utf8.DecodeRuneInString(term)
	return utf8.RuneCountInString(term) >= 3 && unicode.IsLower(r) && strings.HasSuffix(term, "n")
}

// separableResults are the separable verbs the clause around the word
// [start, end) of runes makes of it (the package comment above), with
// offsets of runes; results are the word's own. Nil when the language has
// no separable particles or the clause does not end in one.
func (s Service) separableResults(ctx context.Context, l Lang, runes []rune, start, end int, results []Result, kinds []string) ([]Result, error) {
	particles := lang.ProfileOf(l.Code).SeparableParticles
	if len(particles) == 0 {
		return nil, nil
	}
	words, at := clauseWords(runes, start, end)
	if len(words) < 2 {
		return nil, nil
	}
	last := words[len(words)-1]
	particle := strings.ToLower(string(runes[last.start:last.end]))
	if !slices.Contains(particles, particle) {
		return nil, nil
	}
	if at < len(words)-1 {
		// The word is a verb of the clause: its infinitives with the particle.
		if at > 0 && !lowerStart(runes[start]) {
			return nil, nil // a noun
		}
		return s.withParticle(ctx, l, particle, string(runes[start:end]), results, start, end, kinds)
	}
	// The word is the particle: the first word before it that makes a verb
	// with it.
	for i, w := range words[:min(at, maxSeparableVerbs)] {
		if i > 0 && !lowerStart(runes[w.start]) {
			continue
		}
		verb := string(runes[w.start:w.end])
		own, err := s.LookupIn(ctx, l, verb, 0, kinds)
		if err != nil {
			return nil, err
		}
		found, err := s.withParticle(ctx, l, particle, verb, ofLength(own, w.end-w.start), start, end, kinds)
		if err != nil || len(found) > 0 {
			for j := range found {
				found[j].Matched = string(runes[start:end])
			}
			return found, err
		}
	}
	return nil, nil
}

func lowerStart(r rune) bool { return unicode.IsLower(r) }

// withParticle finds the verbs the particle makes of the verb word written
// verb, whose own results are results, placed at [start, end) with the
// reasons of the match and ReasonSeparable: the particle written before
// the word (steht → aufsteht, a form of aufstehen; stand → aufstand, a form
// line of it) and before each verb-like headword of results (steh, stehen →
// aufstehen), keeping only lower-case headwords that start with the
// particle (not the noun Aufstand).
func (s Service) withParticle(ctx context.Context, l Lang, particle, verb string, results []Result, start, end int, kinds []string) ([]Result, error) {
	var out []Result
	add := func(text string, before []string) error {
		found, err := s.LookupIn(ctx, l, text, 0, kinds)
		if err != nil {
			return err
		}
		for _, f := range ofLength(found, utf8.RuneCountInString(text)) {
			if !strings.HasPrefix(f.Term, particle) || f.Term == particle || !lowerStart([]rune(f.Term)[0]) ||
				slices.ContainsFunc(out, func(o Result) bool { return o.EntryID == f.EntryID }) {
				continue
			}
			f.Start, f.End, f.Matched = start, end, verb
			f.Reasons = append(append(slices.Clone(before), f.Reasons...), ReasonSeparable)
			f.Stressed = nil
			out = append(out, f)
		}
		return nil
	}
	if err := add(particle+strings.ToLower(verb), nil); err != nil {
		return nil, err
	}
	var tried []string
	for _, r := range results {
		if !verbLike(r.Term) || strings.HasPrefix(r.Term, particle) || slices.Contains(tried, r.Term) {
			continue
		}
		tried = append(tried, r.Term)
		if err := add(particle+r.Term, r.Reasons); err != nil {
			return nil, err
		}
	}
	return out, nil
}
