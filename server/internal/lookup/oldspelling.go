package lookup

import (
	"context"
	"slices"
	"strings"
	"unicode"

	"qinqin/internal/lang"
	"qinqin/internal/lemmaforms"
)

// The reasons a word matched through another spelling leads its chain with:
// a spelling from before the reforms (pharmacia → farmácia), or the same
// letters with other accents (lirio → lírio, êle → ele).
const (
	olderSpellingReason = "older spelling"
	otherAccentsReason  = "other accents"
)

// contractionPartReason is the form index's label of a contraction's part
// (CNTR: al → a, el; lemmaforms labelGroups).
const contractionPartReason = "part of a contraction"

// Inflected reports whether a lookup match's reasons name an inflection,
// what search counts as a word's inflected form: not only another spelling
// or other accents, not the pronoun a clitic probe took off (chama-se → se)
// and not a contraction's part (al → a, el). A verb with an attached
// pronoun (comerlo → comer) counts.
func Inflected(reasons []string) bool {
	return slices.ContainsFunc(reasons, func(r string) bool {
		if r == olderSpellingReason || r == otherAccentsReason || r == cliticReason {
			return false
		}
		// A form-index reason joins a lemma's labels with " / ": any one that
		// is not a contraction's part is an inflection.
		return slices.ContainsFunc(strings.Split(r, " / "), func(label string) bool {
			return !strings.Contains(label, contractionPartReason)
		})
	})
}

// MaxOlderWords caps the distinct words one request (a cached segmentation)
// reads through olderParts.
const MaxOlderWords = 256

// maxFoldSpellings caps the dictionary spellings one spelling is matched by
// through its search key.
const maxFoldSpellings = 4

// olderParts reads the word [start, end) of runes, which no entry matches
// whole, through the spellings it may stand for in a text written before the
// spelling reforms (lang.OlderSpellings: Portuguese, #752; Russian before
// 1918: хлѣбъ is хлеб, новаго нового): the first of them
// that an entry matches whole, else the dictionary's spellings with the same
// search key as the word itself (êle is ele, reason "other accents") or as
// one of them (farmacia is farmácia; a form of the form index too: pharmacias
// is farmácias), in a language with such keys (Portuguese). The results
// span the word as written and lead their reasons with the reason. Nil when none matches, the language has no such spellings,
// the word is capitalised inside a sentence (a name: Thomas, Henry) without
// a letter only an older spelling writes (Россія, Петръ are read), or the
// request budget cannot pay for it: each lookup or query tried costs
// ProbeCost. A request's cache remembers each word's answer, so a word met
// again costs nothing, and reads at most MaxOlderWords distinct words.
func (s Service) olderParts(ctx context.Context, l Lang, runes []rune, start, end int, kinds []string) ([]Part, error) {
	word := string(runes[start:end])
	if word == "" || !lang.ReadsOlderSpellings(l.Code) || nameInSentence(runes, start) && !lang.PreReformLetters(l.Code, word) {
		return nil, nil
	}
	if l.Cache != nil && kinds == nil {
		if hit, ok := l.Cache.older[word]; ok {
			return placed(hit, start, end), nil
		}
		if l.Cache.olderLeft <= 0 {
			return nil, nil
		}
		l.Cache.olderLeft--
	}
	results, err := s.olderResults(ctx, l, word, kinds)
	if err != nil {
		return nil, err
	}
	if l.Cache != nil && kinds == nil {
		l.Cache.older[word] = results
	}
	return placed(results, start, end), nil
}

// olderResults are olderParts' results for word, at offsets 0 and its length.
func (s Service) olderResults(ctx context.Context, l Lang, word string, kinds []string) ([]Result, error) {
	pay := func() bool {
		if l.Budget == nil {
			return true
		}
		if l.Budget.left < ProbeCost {
			return false
		}
		l.Budget.left -= ProbeCost
		return true
	}
	n := len([]rune(word))
	tried := map[string]bool{word: true}
	try := func(c, reason string) ([]Result, error) {
		if tried[c] || !pay() {
			return nil, nil
		}
		tried[c] = true
		res, err := s.LookupIn(ctx, l, c, 0, kinds)
		if err != nil {
			return nil, err
		}
		whole := ofLength(res, len([]rune(c)))
		for i := range whole {
			whole[i].Start, whole[i].End, whole[i].Matched = 0, n, word
			whole[i].Reasons = append([]string{reason}, whole[i].Reasons...)
		}
		return whole, nil
	}
	spellings := lang.OlderSpellings(l.Code, word)
	for _, c := range spellings {
		if rs, err := try(c, olderSpellingReason); len(rs) > 0 || err != nil {
			return rs, err
		}
	}
	// A language without search keys (Russian) has no spellings to find by them.
	if lang.FormFold(l.Code, word) == "" {
		return nil, nil
	}
	for i, c := range append([]string{word}, spellings...) {
		if !pay() {
			return nil, nil
		}
		folds, err := s.foldSpellings(ctx, l, c)
		if err != nil {
			return nil, err
		}
		reason := olderSpellingReason
		if i == 0 {
			reason = otherAccentsReason
		}
		for _, f := range folds {
			if rs, err := try(f, reason); len(rs) > 0 || err != nil {
				return rs, err
			}
		}
	}
	return nil, nil
}

// placed is results as the one part [start, end), copied so a cached answer
// is never changed; nil for none.
func placed(results []Result, start, end int) []Part {
	if len(results) == 0 {
		return nil
	}
	out := slices.Clone(results)
	for i := range out {
		out[i].Start, out[i].End = start, end
	}
	return []Part{{Start: start, End: end, Results: out}}
}

// nameInSentence reports whether the word at start is capitalised and not the
// first of a sentence: a letter, a digit, a comma or a semicolon comes before
// it on its line, past spaces and quotes (a line's first word may start a verse
// or follow a heading). Such a word is a name more often than an older
// spelling. Only a segmentation sees the text before a word: a lookup the
// learner points at sends the word alone, and reads it.
func nameInSentence(runes []rune, start int) bool {
	if start >= len(runes) || !unicode.IsUpper(runes[start]) {
		return false
	}
	for i := start - 1; i >= 0; i-- {
		r := runes[i]
		switch {
		case r == '\n' || r == '\r' || r == '\u2028' || r == '\u2029':
			return false
		case unicode.IsSpace(r) || unicode.Is(unicode.Pi, r) || unicode.Is(unicode.Ps, r) || r == '"' || r == '\'':
			continue
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == ',' || r == ';':
			return true
		default:
			return false
		}
	}
	return false
}

// foldSpellings are the headwords and, when the language has a form index,
// the inflected forms whose search key is c's, at most maxFoldSpellings.
func (s Service) foldSpellings(ctx context.Context, l Lang, c string) ([]string, error) {
	out, err := s.Lexicon.SpellingsByFold(ctx, l.Code, c, maxFoldSpellings)
	if err != nil || !l.Forms || len(out) >= maxFoldSpellings {
		return out, err
	}
	others, err := lemmaforms.Others(ctx, s.DB, l.Code, c)
	if err != nil {
		return nil, err
	}
	for _, o := range others {
		if len(out) >= maxFoldSpellings {
			break
		}
		if !slices.Contains(out, o.Form) {
			out = append(out, o.Form)
		}
	}
	return out, nil
}
