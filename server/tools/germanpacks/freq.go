package main

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/lemma"
)

// formIndex maps a form, as written, to the lemmas it is a form of: the
// inflection tables and the pages of inflected forms.
func (lx *lexicon) formIndex() map[string][]string {
	idx := map[string][]string{}
	add := func(f, w string) {
		if !slices.Contains(idx[f], w) {
			idx[f] = append(idx[f], w)
		}
	}
	for _, w := range lx.order {
		for _, f := range lx.lemmas[w].allForms {
			add(f, w)
		}
	}
	for f, ws := range lx.formOf {
		for _, w := range ws {
			if _, ok := lx.lemmas[w]; ok {
				add(f, w)
			}
		}
	}
	return idx
}

// usable reports whether a lemma may take a corpus count or a sentence:
// not an abbreviation or a name alone, not written in capitals only (DAS,
// ES).
func (lx *lexicon) usable(w string) bool {
	l := lx.lemmas[w]
	if l == nil || onlyNames(l) {
		return false
	}
	return utf8.RuneCountInString(w) < 2 || strings.ToUpper(w) != w || strings.ToLower(w) == w
}

// caseKeys is the spellings a word may stand for, the likelier first:
// itself, then the capitalised form of a lower-case word (a noun in a
// lower-case list) or the lower-case form of a capitalised one. At the
// start of a sentence the lower-case form comes first.
func caseKeys(word string, start bool) []string {
	r, n := utf8.DecodeRuneInString(word)
	switch {
	case n == 0:
		return nil
	case unicode.IsLower(r):
		return []string{word, capitaliseParts(word)}
	case unicode.IsUpper(r):
		lower := string(unicode.ToLower(r)) + word[n:]
		if start {
			return []string{lower, word}
		}
		return []string{word, lower}
	}
	return []string{word}
}

// capitaliseParts writes each hyphen-joined part of a lower-case word with
// a capital, as German writes a noun of such parts (t-shirt → T-Shirt,
// e-mail → E-Mail); a word without a hyphen gets a capital first letter.
func capitaliseParts(word string) string {
	parts := strings.Split(word, "-")
	for i, p := range parts {
		if r, n := utf8.DecodeRuneInString(p); n > 0 {
			parts[i] = string(unicode.ToUpper(r)) + p[n:]
		}
	}
	return strings.Join(parts, "-")
}

// lemmasOf is the lemmas a word may be, from the first spelling
// (caseKeys) that gives any: a headword spelled so or a listed form, else
// a form the rule table leads to a headword. Only usable lemmas
// count. caseless: the word comes from a list that writes every word in
// lower case, so its capitalised spelling is as likely.
func (lx *lexicon) lemmasOf(word string, start, caseless bool, idx map[string][]string, rules *lemma.Table) []string {
	keys := caseKeys(word, start)
	var out []string
	add := func(ws ...string) {
		for _, w := range ws {
			if lx.usable(w) && !slices.Contains(out, w) {
				out = append(out, w)
			}
		}
	}
	// A headword spelled as written wins, unless the list is caseless and
	// the other spelling is a noun headword too: then the word is both, and
	// readFrequency shares its count by how the examples write it
	// (caseShare: a lower-case list's "abendessen" is mostly the noun
	// Abendessen, not the rare verb abendessen). Otherwise the forms of
	// that spelling and the headword of the other spelling compete: "ist"
	// is sein, not the noun Ist; "vater" is Vater, not a form of the rare
	// verb vatern.
	if add(keys[0]); len(out) > 0 {
		if l := lx.lemmas[keys[min(1, len(keys)-1)]]; caseless && len(keys) > 1 && l != nil && slices.Contains(l.pos, "noun") {
			add(keys[1])
		}
		return out
	}
	add(idx[keys[0]]...)
	if len(keys) > 1 {
		add(keys[1])
		if len(out) == 0 {
			add(idx[keys[1]]...)
		}
	}
	if len(out) > 0 {
		return lx.established(out)
	}
	if rules == nil {
		return nil
	}
	for _, k := range keys {
		for _, c := range rules.Deinflect(k) {
			add(c.Form)
		}
		if len(out) > 0 {
			return out
		}
	}
	return nil
}

// established keeps the candidates whose weight is at least half the
// largest one's.
func (lx *lexicon) established(ws []string) []string {
	top := 0
	for _, w := range ws {
		top = max(top, lx.lemmas[w].weight)
	}
	return slices.DeleteFunc(ws, func(w string) bool { return 2*lx.lemmas[w].weight < top })
}

// ranked is a lemma with its summed corpus count.
type ranked struct {
	word  string
	count int64
}

type freqStats struct {
	lines, mapped, unmapped, bad int
}

// readFrequency reads a FrequencyWords list ("word count" per line, lower
// case, most frequent first) and ranks the lemmas: each word's count goes
// to every lemma it may be a form of (the index, else the rule table); a
// word that is both a lower-case and a capitalised headword is shared
// between them by caseShare.
func (lx *lexicon) readFrequency(r io.Reader, idx map[string][]string, rules *lemma.Table) ([]ranked, freqStats) {
	var st freqStats
	counts := map[string]int64{}
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		st.lines++
		f := strings.Fields(sc.Text())
		if len(f) != 2 {
			st.bad++
			continue
		}
		n, err := strconv.ParseInt(f[1], 10, 64)
		if err != nil || n <= 0 {
			st.bad++
			continue
		}
		ws := lx.lemmasOf(strings.ToLower(f[0]), false, true, idx, rules)
		if len(ws) == 0 {
			st.unmapped++
			continue
		}
		st.mapped++
		lower := strings.ToLower(f[0])
		capital := capitaliseParts(lower)
		split := capital != lower && slices.Contains(ws, lower) && slices.Contains(ws, capital)
		for _, w := range ws {
			switch {
			case split && w == lower:
				counts[w] += int64(math.Round(float64(n) * (1 - lx.caseShare(lower))))
			case split && w == capital:
				counts[w] += int64(math.Round(float64(n) * lx.caseShare(lower)))
			default:
				counts[w] += n
			}
		}
	}
	out := make([]ranked, 0, len(counts))
	for w, n := range counts {
		if n <= 0 {
			continue
		}
		out = append(out, ranked{w, n})
	}
	slices.SortFunc(out, func(a, b ranked) int { return cmp.Or(cmp.Compare(b.count, a.count), cmp.Compare(a.word, b.word)) })
	return out, st
}

// freqCSV is the frequency pack's freq.csv: term,reading,rank with an
// empty reading (it matches any).
func freqCSV(rs []ranked) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{"term", "reading", "rank"}); err != nil {
		return nil, err
	}
	for i, r := range rs {
		if err := w.Write([]string{r.word, "", strconv.Itoa(i + 1)}); err != nil {
			return nil, err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, fmt.Errorf("freq.csv: %w", err)
	}
	return buf.Bytes(), nil
}
