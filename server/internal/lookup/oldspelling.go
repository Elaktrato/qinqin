package lookup

import (
	"context"
	"slices"

	"qinqin/internal/lang"
	"qinqin/internal/lemmaforms"
)

// olderSpellingReason is the reason a word matched through an older spelling
// leads its chain with (pharmacia → farmácia).
const olderSpellingReason = "older spelling"

// maxFoldSpellings caps the dictionary spellings one older spelling is
// matched by through its search key.
const maxFoldSpellings = 4

// olderParts reads the word [start, end) of runes, which no entry matches
// whole, through the spellings it may stand for in a text written before the
// spelling reforms (lang.OlderSpellings: Portuguese, #752): the first of them
// that an entry matches whole, else the dictionary's spellings with the same
// search key (farmacia is farmácia; a form of the form index too: pharmacias
// is farmácias, and the word itself: êle is ele). The results span the word
// as written and lead their reasons with "older spelling". Nil when none
// matches, or the language has no older spellings.
func (s Service) olderParts(ctx context.Context, l Lang, runes []rune, start, end int, kinds []string) ([]Part, error) {
	word := string(runes[start:end])
	spellings := lang.OlderSpellings(l.Code, word)
	if len(spellings) == 0 && lang.FormFold(l.Code, word) == "" {
		return nil, nil
	}
	tried := map[string]bool{word: true}
	try := func(c string) ([]Part, error) {
		if tried[c] {
			return nil, nil
		}
		tried[c] = true
		res, err := s.LookupIn(ctx, l, c, 0, kinds)
		if err != nil {
			return nil, err
		}
		whole := ofLength(res, len([]rune(c)))
		if len(whole) == 0 {
			return nil, nil
		}
		for i := range whole {
			whole[i].Start, whole[i].End, whole[i].Matched = start, end, word
			whole[i].Reasons = append([]string{olderSpellingReason}, whole[i].Reasons...)
		}
		return []Part{{Start: start, End: end, Results: whole}}, nil
	}
	for _, c := range spellings {
		if parts, err := try(c); parts != nil || err != nil {
			return parts, err
		}
	}
	// The accents an older spelling wrote otherwise, or left out.
	for _, c := range append([]string{word}, spellings...) {
		folds, err := s.foldSpellings(ctx, l, c)
		if err != nil {
			return nil, err
		}
		for _, f := range folds {
			if parts, err := try(f); parts != nil || err != nil {
				return parts, err
			}
		}
	}
	return nil, nil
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
