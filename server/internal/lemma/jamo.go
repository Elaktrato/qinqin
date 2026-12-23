package lemma

import (
	"strings"
	"unicode/utf8"
)

// Hangul syllables and conjoining jamo (Unicode §3.12): a precomposed
// syllable is a leading consonant L, a vowel V and an optional trailing
// consonant T.
const (
	sBase, lBase, vBase, tBase = 0xAC00, 0x1100, 0x1161, 0x11A7
	lCount, vCount, tCount     = 19, 21, 28
	sCount                     = lCount * vCount * tCount
)

// Decompose takes every precomposed Hangul syllable of s apart into its
// conjoining jamo (갔 → ᄀ ᅡ ᆻ), the canonical decomposition; every other
// code point stays as it is.
func Decompose(s string) string {
	if !strings.ContainsFunc(s, isSyllable) {
		return s
	}
	var b strings.Builder
	b.Grow(len(s) * 2)
	for _, r := range s {
		if !isSyllable(r) {
			b.WriteRune(r)
			continue
		}
		i := r - sBase
		b.WriteRune(lBase + i/(vCount*tCount))
		b.WriteRune(vBase + i%(vCount*tCount)/tCount)
		if t := i % tCount; t != 0 {
			b.WriteRune(tBase + t)
		}
	}
	return b.String()
}

// Compose joins every leading consonant followed by a vowel, and a
// trailing consonant after them, into its precomposed syllable (ᄀ ᅡ ᆻ →
// 갔); a jamo that does not start such a sequence stays as it is.
func Compose(s string) string {
	if !strings.ContainsFunc(s, isJamo) {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		r, n := utf8.DecodeRuneInString(s[i:])
		i += n
		if r < lBase || r >= lBase+lCount || i >= len(s) {
			b.WriteRune(r)
			continue
		}
		v, vn := utf8.DecodeRuneInString(s[i:])
		if v < vBase || v >= vBase+vCount {
			b.WriteRune(r)
			continue
		}
		i += vn
		syl := sBase + ((r-lBase)*vCount+(v-vBase))*tCount
		if i < len(s) {
			if t, tn := utf8.DecodeRuneInString(s[i:]); t > tBase && t < tBase+tCount {
				syl += t - tBase
				i += tn
			}
		}
		b.WriteRune(syl)
	}
	return b.String()
}

func isSyllable(r rune) bool { return r >= sBase && r < sBase+sCount }

func isJamo(r rune) bool { return r >= lBase && r < tBase+tCount }

// decomposed is a copy of p with every notSuffix entry decomposed (a jamo
// table's rule predicates read the decomposed stem); nil stays nil.
func (p *Pred) decomposed() *Pred {
	if p == nil {
		return nil
	}
	q := *p
	q.NotSuffix = make([]string, len(p.NotSuffix))
	for i, s := range p.NotSuffix {
		q.NotSuffix[i] = Decompose(s)
	}
	if len(p.NotSuffix) == 0 {
		q.NotSuffix = nil
	}
	q.AllOf, q.AnyOf = nil, nil
	for i := range p.AllOf {
		q.AllOf = append(q.AllOf, *p.AllOf[i].decomposed())
	}
	for i := range p.AnyOf {
		q.AnyOf = append(q.AnyOf, *p.AnyOf[i].decomposed())
	}
	return &q
}
