package lookup

import (
	"context"
	"slices"
	"strings"
	"unicode"

	"qinqin/internal/lang"
	"qinqin/internal/lemma"
)

// Word mode (docs/contracts/lemma/README.md, "Alphabetic languages"): text in
// an alphabet (Latin, Greek, Cyrillic) outside Chinese and Japanese is read a
// whole word at a time, the word being the letters between spaces and
// punctuation. A word matches an entry only as a whole — its written form, the
// form with other capitals (Der → der, HAUS → Haus) or a deinflection of either
// — never by a prefix (Kinder in Kindergarten). A word no entry matches whole is
// read as a compound when parts of at least MinPartRunes code points cover it
// (Hundehütte → Hunde | hütte, Hund and Hütte), unless the language's profile
// reads no compounds (Portuguese, #735). Han, kana and Hangul text keeps the
// prefix rules.
const (
	// MaxWordRunes is the longest word, in code points, word mode reads: a
	// longer run of letters is cut there. The web client sends and caches
	// exactly the word (LOOKUP_WORD in apps/web/src/lib/api/lookup.ts).
	MaxWordRunes = 48
	// MinPartRunes is the shortest compound part.
	MinPartRunes = 3
	// MaxCoverRunes is the longest word read as a compound: a longer one
	// that matches no entry whole stays unmatched.
	MaxCoverRunes = 32
)

// alphabetic reports whether r is a letter of an alphabet that writes spaces
// between inflected words: Latin, Greek or Cyrillic.
func alphabetic(r rune) bool {
	return unicode.IsLetter(r) && unicode.In(r, unicode.Latin, unicode.Greek, unicode.Cyrillic)
}

// wordRune reports whether r is part of a word in word mode: a letter or a
// combining mark (a decomposed umlaut).
func wordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.Is(unicode.Mn, r)
}

// joiner reports whether r joins two letters into one word (E-Mail).
func joiner(r rune) bool {
	return r == '-' || r == '\u2011'
}

// apostrophe reports whether r is an apostrophe a language with elision
// writes (lang.Profile.Elision): the typewriter one or the typographic one
// (U+2019). The modifier letter apostrophe (U+02BC) is a letter, part of any
// word already, and stays as written.
func apostrophe(r rune) bool {
	return r == '\'' || r == '\u2019'
}

// plainApostrophes writes every typographic apostrophe of s as the
// typewriter one, the one the dictionaries write (l', dell', po').
func plainApostrophes(s string) string {
	return strings.ReplaceAll(s, "\u2019", "'")
}

// WordMode reports whether a lookup at offset of runes reads whole words:
// the language is not Chinese or Japanese and the code point there is an
// alphabetic letter.
//
// In a language with elision (lang.Profile.Elision) an apostrophe after an
// alphabetic letter is in word mode too: it is part of the word (l' of
// l'uomo), and a lookup there answers the piece it ends (in English the
// clitic it starts, 's of it's: PieceOffset).
func WordMode(language string, runes []rune, offset int) bool {
	if offset < 0 || offset >= len(runes) {
		return false
	}
	if !alphabetic(runes[offset]) {
		if !apostrophe(runes[offset]) || offset == 0 || !alphabetic(runes[offset-1]) || !lang.ProfileOf(language).Elision {
			return false
		}
	}
	primary := lang.Primary(language)
	return primary != "zh" && primary != "ja"
}

// inWord reports whether runes[i] belongs to the word: a word rune, or a
// joiner between two word runes; with elision (lang.Profile.Elision) also an
// apostrophe after a word rune (l'uomo, po').
func inWord(runes []rune, i int, elision bool) bool {
	if i < 0 || i >= len(runes) {
		return false
	}
	if wordRune(runes[i]) {
		return true
	}
	if elision && apostrophe(runes[i]) && i > 0 && wordRune(runes[i-1]) {
		return true
	}
	return joiner(runes[i]) && i > 0 && i+1 < len(runes) && wordRune(runes[i-1]) && wordRune(runes[i+1])
}

// WordSpan is the word of language around offset, [start, end) in code
// points: the run of word runes holding it, at most MaxWordRunes long (a
// longer run is cut at the offset's side). start == end when offset is not in
// a word.
func WordSpan(language string, runes []rune, offset int) (int, int) {
	elision := lang.ProfileOf(language).Elision
	if !inWord(runes, offset, elision) {
		return offset, offset
	}
	start, end := offset, offset+1
	for start > 0 && inWord(runes, start-1, elision) && end-start < MaxWordRunes {
		start--
	}
	for inWord(runes, end, elision) && end-start < MaxWordRunes {
		end++
	}
	return start, end
}

// caseVariants are the spellings a word-mode prefix is looked up by, as
// written first: the text, then in lower case, then capitalised (a noun in
// the middle of a compound, a word in a capitalised heading).
func caseVariants(s string) []string {
	out := []string{s}
	lower := strings.ToLower(s)
	if lower != s {
		out = append(out, lower)
	}
	r := []rune(lower)
	if len(r) > 0 {
		r[0] = unicode.ToTitle(r[0])
		if title := string(r); !slices.Contains(out, title) {
			out = append(out, title)
		}
	}
	return out
}

// buildWordProbes lists the probes of a word-mode window (the word from the
// offset to its end): every prefix of at least MinPartRunes code points and
// the whole window, longest first, each in its case variants, each variant
// followed by its deinflections. A variant other than the text as written is
// folded (it ranks after the rest), except at the start of a sentence
// (sentenceStart), where the capital says nothing and the lower case is the
// unfolded one: Dort is dort, not Dorn (Dort read as a present of dornen), Ich
// is ich before the noun das Ich, In is in, not the letter I (learner test
// 2026-12-29). Bounds as buildProbes; the longest prefixes
// come first so MaxProbes drops the short ones. With wholeOnly (a language
// whose profile reads no compounds, Portuguese: only a whole match counts,
// Parts) only the whole window is probed, so no work goes to prefixes.
func buildWordProbes(rules *lemma.Table, window []rune, limit int, wholeOnly, elision, sentenceStart bool) ([]probe, int) {
	var probes []probe
	work := 0
	deinflectMax := min(MaxWindowWork, max(0, limit))
	extra := 0
	add := func(p probe) bool {
		if len(probes) >= MaxProbes {
			return false
		}
		if p.reasons != nil || p.folded {
			extra++
		}
		probes = append(probes, p)
		return true
	}
	for n := len(window); n >= 1; n-- {
		if n < MinPartRunes && n != len(window) || joiner(window[n-1]) || wholeOnly && n != len(window) {
			continue
		}
		text := string(window[:n])
		if elision {
			text = plainApostrophes(text)
		}
		variants := caseVariants(text)
		lowerAt := 0 // the variant that is not folded
		if sentenceStart && len(variants) > 1 && variants[1] == strings.ToLower(text) {
			lowerAt = 1
		}
		for i, v := range variants {
			folded := i != lowerAt
			if !add(probe{term: v, form: v, length: n, folded: folded}) {
				return probes, work + ProbeCost*extra
			}
			if rules == nil || work >= deinflectMax {
				continue
			}
			// A rule table writes the hyphen as "-": a non-breaking hyphen (U+2011) joins a word the same way.
			cs, spent := rules.DeinflectBudget(strings.ReplaceAll(v, "\u2011", "-"), min(lemma.MaxWork, deinflectMax-work))
			work += spent
			for _, d := range cs {
				if !add(probe{term: d.Form, form: d.Form, length: n, reasons: d.Reasons, class: d.Class, folded: folded}) {
					return probes, work + ProbeCost*extra
				}
			}
		}
	}
	return probes, work + ProbeCost*extra
}

// Part is one dictionary word of a word-mode word: the whole word, or one
// part of a compound. Start and End are code-point offsets of the text;
// Results are the entries matching exactly that text, best first.
type Part struct {
	Start, End int
	Results    []Result
}

// Parts reads the word [start, end) of runes as dictionary words: the whole
// word when an entry matches it whole, else the fewest parts of at least
// MinPartRunes code points that each match (on a tie, the longer first part),
// joiners between them left out, when the language's profile reads compounds.
// Nil when neither: the word stays unmatched.
// Results carry offsets of runes.
func (s Service) Parts(ctx context.Context, l Lang, runes []rune, start, end int, kinds []string) ([]Part, error) {
	if start >= end {
		return nil, nil
	}
	word := string(runes[start:end])
	n := end - start
	at := make([][]Result, n)
	var err error
	// The word is looked up out of its text: whether it starts a sentence is told, not read from the word.
	whole := l
	whole.StartKnown, whole.SentenceStart = true, atSentenceStart(runes, start)
	if at[0], err = s.LookupIn(ctx, whole, word, 0, kinds); err != nil {
		return nil, err
	}
	if whole := ofLength(at[0], n); len(whole) > 0 {
		return []Part{{Start: start, End: end, Results: shifted(whole, start)}}, nil
	}
	// A word of a text written before the spelling reforms (Portuguese,
	// #752: pharmacia, theatro, elle, acção) by the spelling it stands for.
	if older, err := s.olderParts(ctx, l, runes, start, end, kinds); older != nil || err != nil {
		return older, err
	}
	// A word with an apostrophe or a hyphen of a language with elision
	// (l'uomo, po', dit-il): its pieces (English: an apostrophe only, cut the
	// other way, pieceBounds).
	if lang.ProfileOf(l.Code).Elision && strings.ContainsFunc(word, func(r rune) bool { return apostrophe(r) || joiner(r) && !contracts(l.Code) }) {
		return s.elidedParts(ctx, l, runes, start, end, kinds)
	}
	// A language whose profile reads no compounds (Portuguese, #735) keeps
	// an unmatched word unmatched.
	if n > MaxCoverRunes || !lang.ProfileOf(l.Code).Compounds {
		return nil, nil
	}
	for i := 1; i < n; i++ {
		if !wordRune(runes[start+i]) || !wordRune(runes[start+i-1]) && !joiner(runes[start+i-1]) {
			continue
		}
		inner := l
		inner.StartKnown, inner.SentenceStart = true, false
		if at[i], err = s.LookupIn(ctx, inner, word, i, kinds); err != nil {
			return nil, err
		}
	}
	// fewest[i]: the fewest parts covering the word from i, -1 when none
	// does; next[i]: the length of the first of them (0: a joiner skipped).
	fewest, next := make([]int, n+1), make([]int, n+1)
	for i := n - 1; i >= 0; i-- {
		fewest[i] = -1
		if joiner(runes[start+i]) {
			fewest[i], next[i] = fewest[i+1], 0
			continue
		}
		for _, length := range lengths(at[i]) {
			if length < MinPartRunes || i+length > n || fewest[i+length] < 0 {
				continue
			}
			if c := fewest[i+length] + 1; fewest[i] < 0 || c < fewest[i] {
				fewest[i], next[i] = c, length
			}
		}
	}
	if fewest[0] < 2 {
		return nil, nil
	}
	var parts []Part
	for i := 0; i < n; {
		if next[i] == 0 {
			i++
			continue
		}
		parts = append(parts, Part{Start: start + i, End: start + i + next[i], Results: shifted(ofLength(at[i], next[i]), start)})
		i += next[i]
	}
	return parts, nil
}

// maxElidedPieces is the most pieces of one word read apart: a longer chain
// of them is read whole only.
const maxElidedPieces = 6

// pieceBounds are the pieces of the word [start, end) of a language with
// elision: it is cut after each apostrophe followed by a letter, the
// apostrophe kept with the piece before it (l' | uomo), and at each hyphen
// between two letters, the hyphen in neither piece (dit | il of dit-il, a | t
// | il of a-t-il). starts[k] and ends[k] are the offsets of piece k; nil when
// the word has no cut.
//
// English (contractions) cuts the other way: before an apostrophe between two
// letters, the apostrophe kept with the piece after it, as en-words writes
// the clitics ('s, 'll, 've, 'm of it's, we'll, they've, I'm), and n't before
// its n when a verb that takes it is left (did | n't of didn't; ain't and
// shan't are not cut, ntStems). Only those clitics cut (enClitics): another
// apostrophe (O'Brien, ma'am, rock'n'roll) leaves the word whole. A contraction en-words has whole (don't,
// can't, o'clock) is found whole before the pieces are read. English cuts at
// no hyphen: a hyphenated word no entry has stays unmatched, as before.
func pieceBounds(runes []rune, start, end int, contractions bool) (starts, ends []int) {
	starts = []int{start}
	for i := start + 1; i < end; i++ {
		switch {
		case contractions && apostrophe(runes[i]) && wordRune(runes[i-1]) && i+1 < end && wordRune(runes[i+1]):
			cut := i
			k := i + 1
			for k < end && wordRune(runes[k]) {
				k++
			}
			after := strings.ToLower(string(runes[i+1 : k]))
			if after != "t" && !enClitics[after] {
				continue // no clitic (O'Brien, ma'am, rock'n'roll): read whole or not at all
			}
			if after == "t" {
				if runes[i-1] != 'n' && runes[i-1] != 'N' {
					continue
				}
				// n't goes off a verb that takes it (did of didn't); ain't, shan't, can't and won't, whose
				// stem is no word, are read whole or not at all (no ai, sha, ca or wo)
				if !ntStems[strings.ToLower(string(runes[starts[len(starts)-1]:i-1]))] {
					continue
				}
				cut = i - 1
			}
			ends, starts = append(ends, cut), append(starts, cut)
		case !contractions && apostrophe(runes[i-1]) && wordRune(runes[i]):
			ends, starts = append(ends, i), append(starts, i)
		case !contractions && joiner(runes[i]) && wordRune(runes[i-1]) && i+1 < end && wordRune(runes[i+1]):
			ends, starts = append(ends, i), append(starts, i+1)
		}
	}
	ends = append(ends, end)
	// The euphonic t between two hyphens (French mange-t-il, a-t-on) is part
	// of the joiner, no piece, though fr-words has a t (the contraction of
	// te): that t is written t' before a vowel (va-t'en) or stands alone. A t
	// that starts or ends the word (t-shirt) stays a piece.
	for k := len(starts) - 2; k > 0; k-- {
		if ends[k]-starts[k] == 1 && (runes[starts[k]] == 't' || runes[starts[k]] == 'T') &&
			joiner(runes[starts[k]-1]) && joiner(runes[ends[k]]) {
			starts, ends = slices.Delete(starts, k, k+1), slices.Delete(ends, k, k+1)
		}
	}
	if len(starts) == 1 {
		return nil, nil
	}
	return starts, ends
}

// elidedParts reads the word [start, end) of a language with elision that
// matches nothing whole as its pieces (lang.Profile.Elision, pieceBounds):
// the apostrophe kept with the piece before it, as the dictionary writes an
// elided word (l' + uomo, dell' + acqua, qu' + aujourd'hui), and a hyphen
// between pieces left out (French dit + il, est + ce; the euphonic t of
// mange-t-il is no piece: mange + il); English the other way, before its
// clitics, and never at a hyphen (it + 's: pieceBounds). From the
// first piece on, the longest run of pieces that an entry matches whole is a
// part (aujourd'hui and peut-être stay one); a piece no run starting with it
// matches is skipped. A run ending the word in an apostrophe that no entry
// keeps (a closing quotation mark: parola') is also tried without it.
func (s Service) elidedParts(ctx context.Context, l Lang, runes []rune, start, end int, kinds []string) ([]Part, error) {
	starts, ends := pieceBounds(runes, start, end, contracts(l.Code))
	if starts == nil {
		starts, ends = []int{start}, []int{end}
	}
	if len(starts) > maxElidedPieces {
		return nil, nil
	}
	var parts []Part
	for i := 0; i < len(starts); {
		found := false
		for j := len(starts) - 1; j >= i && !found; j-- {
			from, to := starts[i], ends[j]
			tries := []int{to}
			if to == end && apostrophe(runes[to-1]) && to-1 > from {
				tries = append(tries, to-1)
			}
			for _, e := range tries {
				if from == start && e == end {
					continue // the whole word: Parts tried it
				}
				got, err := s.lookupIn(ctx, l, string(runes[from:e]), 0, kinds, true)
				if err != nil {
					return nil, err
				}
				whole := ofLength(got, e-from)
				if len(whole) == 0 && i == j {
					// An English clitic no entry is written as (n't, 're, 'd) reads as its full word.
					if whole, err = s.cliticResults(ctx, l, runes[from:e], kinds); err != nil {
						return nil, err
					}
				}
				if len(whole) > 0 {
					parts = append(parts, Part{Start: from, End: e, Results: shifted(whole, from)})
					i, found = j+1, true
					break
				}
			}
		}
		if !found {
			i++
		}
	}
	return parts, nil
}

// elidedPieces are the pieces of a word that elidedParts reads one by one,
// each on its own (l' and uomo of l'uomo, dit and il of dit-il, and parola of
// parola'); none for a word without a cut (pieceBounds) or a last apostrophe.
func elidedPieces(code string, word []rune) [][]rune {
	starts, ends := pieceBounds(word, 0, len(word), contracts(code))
	if starts == nil {
		if len(word) > 1 && apostrophe(word[len(word)-1]) {
			return [][]rune{word[:len(word)-1]}
		}
		return nil
	}
	if len(starts) > maxElidedPieces {
		return nil
	}
	var out [][]rune
	for k := range starts {
		out = append(out, word[starts[k]:ends[k]])
		if k == len(starts)-1 && apostrophe(word[ends[k]-1]) && ends[k]-1 > starts[k] {
			out = append(out, word[starts[k]:ends[k]-1])
		}
	}
	return out
}

// PieceOffset is the offset a word-mode lookup at offset answers for: the
// letter before an apostrophe (only a language with elision has a word-mode
// lookup there, WordMode), so that a lookup at the apostrophe answers the
// piece it ends, also when elidedParts dropped a last apostrophe (parola').
// In English an apostrophe before a letter starts its piece ('s of it's) and
// stays.
func PieceOffset(code string, runes []rune, offset int) int {
	if offset > 0 && offset < len(runes) && apostrophe(runes[offset]) {
		if contracts(code) && offset+1 < len(runes) && wordRune(runes[offset+1]) {
			return offset
		}
		return offset - 1
	}
	return offset
}

// cliticWords are the full words an English clitic stands for (n't: not;
// 'd: would or had), read when the dictionary has no entry written as the
// clitic itself: the clitics en-words lacks (it has 's, 'll, 'm and 've). 's
// is not among them: it is a possessive as often as is or has.
var cliticWords = map[string][]string{"n't": {"not"}, "'re": {"are"}, "'d": {"would", "had"}}

// cliticFull is the full words of an English clitic piece (typewriter or
// typographic apostrophe); none for another piece or language.
func cliticFull(code string, piece []rune) []string {
	if !contracts(code) {
		return nil
	}
	return cliticWords[strings.ToLower(strings.ReplaceAll(string(piece), "’", "'"))]
}

// cliticResults looks up the full words of an English clitic piece (cliticFull)
// whole, each result moved onto the clitic: offsets [0, len(piece)), Matched
// the clitic as written.
func (s Service) cliticResults(ctx context.Context, l Lang, piece []rune, kinds []string) ([]Result, error) {
	var out []Result
	for _, w := range cliticFull(l.Code, piece) {
		got, err := s.lookupIn(ctx, l, w, 0, kinds, true)
		if err != nil {
			return nil, err
		}
		for _, r := range ofLength(got, len([]rune(w))) {
			r.Start, r.End, r.Matched = 0, len(piece), string(piece)
			out = append(out, r)
		}
	}
	return out, nil
}

// enClitics are the English clitics a contraction is cut before, written
// after the apostrophe (it's, we'll, they've, I'm, you're, I'd: pieceBounds).
var enClitics = map[string]bool{"s": true, "ll": true, "ve": true, "m": true, "re": true, "d": true}

// ntStems are the English verbs n't is cut off (didn't: did | n't, pieceBounds).
var ntStems = map[string]bool{"do": true, "does": true, "did": true, "is": true, "are": true, "was": true, "were": true,
	"has": true, "have": true, "had": true, "could": true, "would": true, "should": true, "must": true, "need": true,
	"might": true, "dare": true, "ought": true, "may": true}

// contracts reports whether the language writes contractions whose clitic
// starts at the apostrophe (English it's, we'll, didn't), the other way round
// from elision (Italian l'uomo): pieceBounds.
func contracts(code string) bool {
	return lang.Primary(code) == "en"
}

// lookupWord is Lookup in word mode: the results of the word part holding
// offset, with offsets of text.
func (s Service) lookupWord(ctx context.Context, l Lang, runes []rune, offset int, kinds []string) ([]Result, error) {
	start, end := WordSpan(l.Code, runes, offset)
	offset = PieceOffset(l.Code, runes, offset)
	parts, err := s.Parts(ctx, l, runes, start, end, kinds)
	if err != nil {
		return nil, err
	}
	if p, ok := PartAt(parts, offset); ok {
		if len(parts) > 1 {
			return p.Results, nil
		}
		return s.withSeparable(ctx, l, runes, start, end, p.Results, kinds)
	}
	return []Result{}, nil
}

// PartAt is the part holding offset (PieceOffset's).
func PartAt(parts []Part, offset int) (Part, bool) {
	for _, p := range parts {
		if offset >= p.Start && offset < p.End {
			return p, true
		}
	}
	return Part{}, false
}

// withSeparable puts the separable verbs the word's clause makes of it
// (separable.go) before the word's own results.
func (s Service) withSeparable(ctx context.Context, l Lang, runes []rune, start, end int, results []Result, kinds []string) ([]Result, error) {
	sep, err := s.separableResults(ctx, l, runes, start, end, results, kinds)
	if err != nil || len(sep) == 0 {
		return results, err
	}
	for _, r := range results {
		if !slices.ContainsFunc(sep, func(x Result) bool { return x.EntryID == r.EntryID }) {
			sep = append(sep, r)
		}
	}
	return sep, nil
}

// lengths are the distinct matched lengths of results, longest first.
func lengths(results []Result) []int {
	var out []int
	for _, r := range results {
		if n := r.End - r.Start; !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	slices.SortFunc(out, func(a, b int) int { return b - a })
	return out
}

// ofLength keeps the results that matched n code points, in order.
func ofLength(results []Result, n int) []Result {
	var out []Result
	for _, r := range results {
		if r.End-r.Start == n {
			out = append(out, r)
		}
	}
	return out
}

// shifted moves results by by code points.
func shifted(results []Result, by int) []Result {
	for i := range results {
		results[i].Start += by
		results[i].End += by
	}
	return results
}

// atSentenceStart reports whether runes[offset] starts a sentence: nothing but white space, opening quotes or
// brackets and dashes stands between it and the start of the text, a line break or the end of a sentence (. ! ? …
// or a colon).
func atSentenceStart(runes []rune, offset int) bool {
	for i := min(offset, len(runes)) - 1; i >= 0; i-- {
		r := runes[i]
		switch {
		case r == '\n' || r == '\r' || r == '.' || r == '!' || r == '?' || r == '…' || r == ':':
			return true
		case unicode.IsSpace(r) || unicode.In(r, unicode.Pi, unicode.Pf, unicode.Ps, unicode.Pd) || r == '"' || r == '\'' ||
			r == '¿' || r == '¡':
			continue
		default:
			return false
		}
	}
	return true
}
