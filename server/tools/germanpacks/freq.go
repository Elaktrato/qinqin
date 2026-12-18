package main

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/csv"
	"fmt"
	"io"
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

// caseKeys is the spellings a word may stand for: itself, and the
// capitalised form of a lower-case word (a noun in a lower-case list) or
// the lower-case form of a capitalised one (a sentence start).
func caseKeys(word string) []string {
	keys := []string{word}
	r, n := utf8.DecodeRuneInString(word)
	switch {
	case n == 0:
		return nil
	case unicode.IsLower(r):
		keys = append(keys, string(unicode.ToUpper(r))+word[n:])
	case unicode.IsUpper(r):
		keys = append(keys, string(unicode.ToLower(r))+word[n:])
	}
	return keys
}

// lemmasOf is the lemmas a word may be: a headword spelled so (or with the
// first letter's case changed), else a listed form, else a form the rule
// table leads to a headword.
func (lx *lexicon) lemmasOf(word string, idx map[string][]string, rules *lemma.Table) []string {
	keys := caseKeys(word)
	var out []string
	add := func(ws ...string) {
		for _, w := range ws {
			if lx.usable(w) && !slices.Contains(out, w) {
				out = append(out, w)
			}
		}
	}
	for _, k := range keys {
		add(k)
	}
	if len(out) > 0 {
		return out
	}
	for _, k := range keys {
		add(idx[k]...)
	}
	if len(out) > 0 || rules == nil {
		return out
	}
	for _, k := range keys {
		for _, c := range rules.Deinflect(k) {
			add(c.Form)
		}
		if len(out) > 0 {
			return out
		}
	}
	return out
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
// to every lemma it may be a form of (the index, else the rule table).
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
		ws := lx.lemmasOf(strings.ToLower(f[0]), idx, rules)
		if len(ws) == 0 {
			st.unmapped++
			continue
		}
		st.mapped++
		for _, w := range ws {
			counts[w] += n
		}
	}
	out := make([]ranked, 0, len(counts))
	for w, n := range counts {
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
