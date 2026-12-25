package collocations

import (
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

// The features likeness compares, worked out once per partner.
type shape struct {
	last1   rune
	last2   string // the last two characters, "" for a one-character partner
	upper   bool
	runeLen int
}

func shapeOf(partner string) shape {
	r := []rune(partner)
	sh := shape{last1: r[len(r)-1], upper: unicode.IsUpper(r[0]), runeLen: len(r)}
	if len(r) >= 2 {
		sh.last2 = string(r[len(r)-2:])
	}
	return sh
}

// likeness is how much a candidate partner looks like the right one: the same last two characters, the same last
// one, the same capitalisation and the same length each add a point.
func likeness(right, cand shape) int {
	score := 0
	if right.last2 != "" && right.last2 == cand.last2 {
		score++
	}
	if right.last1 == cand.last1 {
		score++
	}
	if right.upper == cand.upper {
		score++
	}
	if right.runeLen == cand.runeLen {
		score++
	}
	return score
}

// poolEntry is one candidate partner of a Pool with its shape.
type poolEntry struct {
	word, partner string
	shape         shape
}

// Pool is the candidates of a pack's drill questions, split by the side of their word they stand on, with what
// likeness compares worked out once. Build it once per pack content (NewPool); it is read-only afterwards.
type Pool struct {
	before, after []poolEntry
}

// NewPool is the pool of rows (the first row of a partner decides its side).
func NewPool(rows []Row) *Pool {
	p := &Pool{}
	seen := map[string]bool{}
	for _, r := range rows {
		if r.Partner == "" || !utf8.ValidString(r.Partner) || seen[r.Partner] {
			continue
		}
		seen[r.Partner] = true
		e := poolEntry{word: r.Word, partner: r.Partner, shape: shapeOf(r.Partner)}
		if PartnerBefore(r.Phrase, r.Word, r.Partner) {
			p.before = append(p.before, e)
		} else {
			p.after = append(p.after, e)
		}
	}
	return p
}

// Choices is NewPool(pool).Choices(row, except, n).
func Choices(row Row, except []string, pool []Row, n int) []string {
	return NewPool(pool).Choices(row, except, n)
}

type cand struct {
	text  string
	score int
	tie   uint64
}

// better: a comes before b among the wrong choices.
func better(a, b cand) bool {
	if a.score != b.score {
		return a.score > b.score
	}
	if a.tie != b.tie {
		return a.tie < b.tie
	}
	return a.text < b.text
}

// Choices is the right partner of row and up to n-1 wrong ones from the pool, in an order fixed by the row: the
// wrong ones are partners of other words, on the same side of their word as row's partner, never one of except
// (every partner row's word takes) nor a text the phrase already holds, the most alike first (likeness), ties broken
// by a hash of the phrase. Fewer than n come back when the pool is short.
func (p *Pool) Choices(row Row, except []string, n int) []string {
	side := p.after
	if PartnerBefore(row.Phrase, row.Word, row.Partner) {
		side = p.before
	}
	skip := map[string]bool{row.Partner: true}
	for _, e := range except {
		skip[e] = true
	}
	right := shapeOf(row.Partner)
	prefix := fnvAdd(fnvOffset, row.Phrase+"\x00")
	k := n - 1
	top := make([]cand, 0, max(k, 0))
	for _, e := range side {
		if k <= 0 {
			break
		}
		if skip[e.partner] || e.word == row.Word || strings.Contains(row.Phrase, e.partner) {
			continue
		}
		c := cand{e.partner, likeness(right, e.shape), fnvAdd(prefix, e.partner)}
		if len(top) == k && !better(c, top[k-1]) {
			continue
		}
		// Insert c in order, dropping the last when full.
		i := len(top)
		if i < k {
			top = append(top, c)
		} else {
			i = k - 1
			top[i] = c
		}
		for ; i > 0 && better(top[i], top[i-1]); i-- {
			top[i], top[i-1] = top[i-1], top[i]
		}
	}
	out := []string{row.Partner}
	for _, c := range top {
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

// FNV-1a, 64 bit, written out so a prefix's state can be reused.
const (
	fnvOffset = 14695981039346656037
	fnvPrime  = 1099511628211
)

func fnvAdd(h uint64, s string) uint64 {
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= fnvPrime
	}
	return h
}

func hash(s string) uint64 { return fnvAdd(fnvOffset, s) }
