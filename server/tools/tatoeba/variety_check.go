package main

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// check-<lang>.tsv holds what the teachers read before the first release of
// the Portuguese packs (REVIEW-pt.md, the blocking checks of the rules
// review): the words the dictionary rule drops most sentences for, each
// with its marker and one example (a wrong one goes into neverMarkers); up
// to checkPerPhrase sentences each phrase matched (a phrase that drops a
// correct European sentence is narrowed or removed); and a sample of the
// kept and the dropped sentences with a word past the review sample's
// (nobody else reads those).
const (
	checkWords     = 300
	checkPerPhrase = 10
	checkSample    = 200
)

// checkSample is check-<lang>.tsv: part (word, phrase, kept, dropped),
// what (the word and its marker, the phrase, the entry key, the marker and
// what showed it), count (sentences dropped for the word, matched by the
// phrase, kept or dropped in all), and a sentence's id and text.
func (r *filedRun) checkSample() []byte {
	var b strings.Builder
	b.WriteString("part\twhat\tcount\tid\ttext\n")
	line := func(part, what string, count int, id int64) {
		fmt.Fprintf(&b, "%s\t%s\t%d\t%d\t%s\n", part, strings.ReplaceAll(what, "\t", " "), count, id, r.text[id])
	}
	dropped := r.varietyDropped()

	// The words of the dictionary rule, the most sentences first.
	words, first := map[string]int{}, map[string]int64{}
	for _, id := range dropped {
		seen := map[string]bool{}
		for _, w := range r.sentences[id].variety.words {
			if !seen[w] {
				seen[w] = true
				words[w]++
				if _, ok := first[w]; !ok {
					first[w] = id
				}
			}
		}
	}
	for i, w := range sortedReview(words) {
		if i == checkWords {
			break
		}
		line("word", w, words[w], first[w])
	}

	// The phrases: every sentence past the filters a phrase matched.
	rr := r.cfg.lang.section(r.cfg.Rules)
	hits := make([][]int64, len(rr.Variety.Phrases))
	for _, id := range sortedIDs(r.sentences) {
		s := r.sentences[id]
		if len(s.tokens) == 0 || s.coverage < rr.MinCoverage {
			continue
		}
		for _, h := range s.variety.phrases {
			if !slices.Contains(hits[h.phrase], id) {
				hits[h.phrase] = append(hits[h.phrase], id)
			}
		}
	}
	for k, ids := range hits {
		for _, id := range sampleIDs(ids, checkPerPhrase) {
			line("phrase", rr.Variety.Phrases[k].Pattern, len(ids), id)
		}
	}

	// Kept and dropped sentences of the words past the review sample's.
	top := map[string]bool{}
	for i, k := range r.rankedKeys() {
		if i == rr.ReviewWords {
			break
		}
		top[k] = true
	}
	keptKey := map[int64]string{}
	for _, p := range r.packs {
		for _, g := range p.groups {
			if top[g.word.key] {
				continue
			}
			for _, c := range g.sentences {
				if _, ok := keptKey[c.s.ID]; !ok {
					keptKey[c.s.ID] = g.word.key
				}
			}
		}
	}
	kept := sortedIDs(keptKey)
	for _, id := range sampleIDs(kept, checkSample) {
		line("kept", keptKey[id], len(kept), id)
	}
	var past []int64
	for _, id := range dropped {
		if slices.ContainsFunc(r.sentences[id].words, func(w entryWord) bool { return !top[w.key] }) {
			past = append(past, id)
		}
	}
	for _, id := range sampleIDs(past, checkSample) {
		v := r.sentences[id].variety
		line("dropped", v.mark+": "+v.detail, len(past), id)
	}
	return []byte(b.String())
}

// sampleIDs draws n of ids, the same ones at every run: by the SHA-256 of
// the id, then by id.
func sampleIDs(ids []int64, n int) []int64 {
	type keyed struct {
		h  string
		id int64
	}
	ks := make([]keyed, len(ids))
	for i, id := range ids {
		sum := sha256.Sum256([]byte(strconv.FormatInt(id, 10)))
		ks[i] = keyed{string(sum[:]), id}
	}
	slices.SortFunc(ks, func(a, b keyed) int { return strings.Compare(a.h, b.h) })
	var out []int64
	for i := 0; i < len(ks) && i < n; i++ {
		out = append(out, ks[i].id)
	}
	slices.Sort(out)
	return out
}
