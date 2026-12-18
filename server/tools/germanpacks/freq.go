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

	"qinqin/internal/lemma"
)

// lowerIndex maps a lower-cased form or headword to the lemmas it may be.
func (lx *lexicon) lowerIndex() map[string][]string {
	idx := map[string][]string{}
	add := func(k, w string) {
		k = strings.ToLower(k)
		if !slices.Contains(idx[k], w) {
			idx[k] = append(idx[k], w)
		}
	}
	for _, w := range lx.order {
		add(w, w)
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
		ws := lx.lemmasOf(f[0], idx, rules)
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

// lemmasOf is the lemmas a lower-case word may be: from the index, else
// from the rule table's candidates that are lemmas.
func (lx *lexicon) lemmasOf(word string, idx map[string][]string, rules *lemma.Table) []string {
	word = strings.ToLower(word)
	if ws := idx[word]; len(ws) > 0 {
		return ws
	}
	if rules == nil {
		return nil
	}
	var out []string
	for _, c := range rules.Deinflect(word) {
		for _, w := range idx[c.Form] {
			if strings.ToLower(w) == c.Form && !slices.Contains(out, w) {
				out = append(out, w)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	return out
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
