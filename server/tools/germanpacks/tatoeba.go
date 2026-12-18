package main

import (
	"bufio"
	"cmp"
	"io"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/lemma"
)

// tSentence is one sentence of a Tatoeba per-language export
// (<lang>_sentences_detailed.tsv: id, lang, text, username, added,
// modified).
type tSentence struct {
	id   int64
	text string
	by   string
}

// maxSentenceRunes bounds a kept sentence and its translation.
const maxSentenceRunes = 200

// readSentences reads a sentences_detailed TSV into id → sentence; rows of
// another language (a full export) are skipped.
func readSentences(r io.Reader, lang string) (map[int64]tSentence, int) {
	out := map[int64]tSentence{}
	bad := 0
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 1<<16), 1<<20)
	for sc.Scan() {
		f := strings.Split(sc.Text(), "\t")
		if len(f) < 3 {
			bad++
			continue
		}
		id, err := strconv.ParseInt(f[0], 10, 64)
		if err != nil || id <= 0 || f[1] != lang {
			bad++
			continue
		}
		text := cleanText(f[2])
		if text == "" || utf8.RuneCountInString(text) > maxSentenceRunes {
			continue
		}
		s := tSentence{id: id, text: text}
		if len(f) > 3 && f[3] != `\N` {
			s.by = cleanText(f[3])
		}
		out[id] = s
	}
	return out, bad
}

// readLinks reads a links file (two ids per line, tab separated) and
// keeps the pairs from a German sentence to a translation: each German id
// with its translations' ids, sorted.
func readLinks(r io.Reader, de, hr map[int64]tSentence) map[int64][]int64 {
	out := map[int64][]int64{}
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		f := strings.Split(sc.Text(), "\t")
		if len(f) < 2 {
			continue
		}
		a, err1 := strconv.ParseInt(f[0], 10, 64)
		b, err2 := strconv.ParseInt(f[1], 10, 64)
		if err1 != nil || err2 != nil {
			continue
		}
		if _, ok := de[a]; !ok {
			a, b = b, a
		}
		if _, ok := de[a]; !ok {
			continue
		}
		if _, ok := hr[b]; !ok || slices.Contains(out[a], b) {
			continue
		}
		out[a] = append(out[a], b)
	}
	for _, ids := range out {
		slices.Sort(ids)
	}
	return out
}

// tokens splits a German sentence into its words (letters, with inner
// hyphens).
func tokens(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && r != '-' })
}

// sentenceLemmas is the lemmas a sentence's words are forms of: a word as
// written is a headword or a listed form, else its lower-case form is
// (sentence start, nouns), else the rule table leads to one.
func (lx *lexicon) sentenceLemmas(text string, idx map[string][]string, rules *lemma.Table) []string {
	var out []string
	add := func(ws ...string) {
		for _, w := range ws {
			if l := lx.lemmas[w]; l != nil && !slices.Equal(l.pos, []string{"name"}) && !slices.Contains(out, w) {
				out = append(out, w)
			}
		}
	}
	for _, t := range tokens(text) {
		t = strings.Trim(t, "-")
		if t == "" {
			continue
		}
		switch {
		case lx.lemmas[t] != nil:
			add(t)
		case len(lx.formOf[t]) > 0:
			add(lx.formOf[t]...)
		default:
			add(lx.lemmasOf(t, idx, rules)...)
		}
	}
	return out
}

// outSentence is one sentence of sentences.json with its Tatoeba credit:
// id and by of the German sentence, tid and tby of its translation.
type outSentence struct {
	ID          int64  `json:"id"`
	Hanzi       string `json:"hanzi"`
	Translation string `json:"translation"`
	By          string `json:"by,omitempty"`
	TID         int64  `json:"tid,omitempty"`
	TBy         string `json:"tby,omitempty"`
}

type outGroup struct {
	Word      string        `json:"word"`
	Sentences []outSentence `json:"sentences"`
}

type sentenceStats struct {
	german, translations, pairs, words, filed int
}

// fileSentences files every German sentence that has a translation under
// the lemmas of its words, at most perWord per lemma, shortest first.
func (lx *lexicon) fileSentences(de, hr map[int64]tSentence, links map[int64][]int64, perWord int, idx map[string][]string, rules *lemma.Table) ([]outGroup, sentenceStats) {
	st := sentenceStats{german: len(de), translations: len(hr)}
	ids := make([]int64, 0, len(links))
	for id := range links {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(a, b int64) int {
		return cmp.Or(cmp.Compare(utf8.RuneCountInString(de[a].text), utf8.RuneCountInString(de[b].text)), cmp.Compare(a, b))
	})
	groups := map[string][]outSentence{}
	for _, id := range ids {
		st.pairs++
		s, t := de[id], hr[links[id][0]]
		o := outSentence{ID: s.id, Hanzi: s.text, Translation: t.text, By: s.by, TID: t.id, TBy: t.by}
		for _, w := range lx.sentenceLemmas(s.text, idx, rules) {
			if len(groups[w]) < perWord {
				groups[w] = append(groups[w], o)
				st.filed++
			}
		}
	}
	out := make([]outGroup, 0, len(groups))
	for w, ss := range groups {
		out = append(out, outGroup{w, ss})
	}
	slices.SortFunc(out, func(a, b outGroup) int { return cmp.Compare(a.Word, b.Word) })
	st.words = len(out)
	return out, st
}
