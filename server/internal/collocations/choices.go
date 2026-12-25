package collocations

import (
	"hash/fnv"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The wrong choices of a collocation drill question (README "The drill's words"): partners of other words of the
// same pack that look like the right one, so the learner must know which goes with the word, not which is a verb.

// PartnerBefore: the partner stands before the word in the phrase (falsche Entscheidung, 打电话 under 电话). A phrase
// that does not write the word as the pack spells it (Ängste ausstehen under Angst) counts the partner as after the
// word unless the phrase starts with it.
func PartnerBefore(phrase, word, partner string) bool {
	p := strings.Index(phrase, partner)
	w := strings.Index(phrase, word)
	if w < 0 {
		return p == 0
	}
	return p < w
}

// likeness is how much a candidate partner looks like the right one: the same last two characters, the same last
// one, the same capitalisation and the same length each add a point.
func likeness(right, cand string) int {
	score := 0
	rr, cr := []rune(right), []rune(cand)
	if len(rr) >= 2 && len(cr) >= 2 && string(rr[len(rr)-2:]) == string(cr[len(cr)-2:]) {
		score++
	}
	if rr[len(rr)-1] == cr[len(cr)-1] {
		score++
	}
	if unicode.IsUpper(rr[0]) == unicode.IsUpper(cr[0]) {
		score++
	}
	if len(rr) == len(cr) {
		score++
	}
	return score
}

// Choices is the right partner of row and up to n-1 wrong ones from pool, in an order fixed by the row: the wrong
// ones are partners of other words, on the same side of their word as row's partner, never one of except (every
// partner row's word takes) nor a text the phrase already holds, the most alike first (likeness), ties broken by a
// hash of the phrase. Fewer than n come back when the pool is short.
func Choices(row Row, except []string, pool []Row, n int) []string {
	before := PartnerBefore(row.Phrase, row.Word, row.Partner)
	skip := map[string]bool{row.Partner: true}
	for _, e := range except {
		skip[e] = true
	}
	type cand struct {
		text  string
		score int
		tie   uint64
	}
	var cands []cand
	for _, p := range pool {
		if skip[p.Partner] || p.Word == row.Word || strings.Contains(row.Phrase, p.Partner) || !utf8.ValidString(p.Partner) ||
			PartnerBefore(p.Phrase, p.Word, p.Partner) != before {
			continue
		}
		skip[p.Partner] = true
		cands = append(cands, cand{p.Partner, likeness(row.Partner, p.Partner), hash(row.Phrase + "\x00" + p.Partner)})
	}
	slices.SortFunc(cands, func(a, b cand) int {
		if a.score != b.score {
			return b.score - a.score
		}
		switch {
		case a.tie < b.tie:
			return -1
		case a.tie > b.tie:
			return 1
		}
		return strings.Compare(a.text, b.text)
	})
	out := []string{row.Partner}
	for _, c := range cands {
		if len(out) == n {
			break
		}
		out = append(out, c.text)
	}
	slices.SortFunc(out, func(a, b string) int {
		ha, hb := hash(row.Phrase+"\x01"+a), hash(row.Phrase+"\x01"+b)
		switch {
		case ha < hb:
			return -1
		case ha > hb:
			return 1
		}
		return strings.Compare(a, b)
	})
	return out
}

func hash(s string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(s))
	return h.Sum64()
}
