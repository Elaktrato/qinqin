package main

import (
	"cmp"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

// finalAccent: subtitles write an Italian word's last accent wrongly or not at all, often more than they write it
// right (perche 489,341, perché 417,508; piu, puo, cosi, faro for più, può, così, farò; perchè and é for perché and
// è). A listed form counts for the words of the listed form it is with its last vowel accented (grave or acute, or
// the other of the two; the most frequent of them) when
//   - it has no word (piu), or
//   - it ends in no accented vowel (è keeps essere), is no headword of a word in lower case (da, la, alla keep theirs:
//     it/spellings.tsv leads the few that are mostly the unaccented spelling, pero for però), its words share none
//     with the accented form's, and none of them has, from its other forms, a twentieth of the accented form's count
//     as evidence (evidence.go: perche is perca's plural, cosi coso's; sara is the name Sara's, rare beside sarà).
//
// The accented form is one of a word in lower case (alla never counts for Allà).
//
// Italian only (language.finalAccent).
func (ix *index) finalAccent(mapped []listedForm) ([]listedForm, []string) {
	if !lg.finalAccent {
		return mapped, nil
	}
	byForm := map[string]int{}
	for k, m := range mapped {
		if len(m.words) > 0 {
			byForm[m.form] = k
		}
	}
	accented := map[int]int{} // a listed form -> the accented form it counts for
	for k, m := range mapped {
		best := -1
		for _, vs := range accentVariants(m.form) {
			for _, v := range vs {
				g, ok := byForm[v]
				if ok && g != k && slices.ContainsFunc(mapped[g].words, func(i int) bool { return ix.words[i].isLower() }) && !slices.ContainsFunc(mapped[g].words, func(i int) bool { return slices.Contains(m.words, i) }) &&
					(best < 0 || mapped[g].count > mapped[best].count) {
					best = g
				}
			}
			if best >= 0 {
				break // the first spellings that are listed: é is è, not the more frequent e
			}
		}
		if best < 0 || (len(m.words) > 0 && (accentedLast(m.form) || slices.ContainsFunc(m.words, func(i int) bool {
			return ix.words[i].isLower() && ix.isHead(i, m.form)
		}))) {
			continue
		}
		accented[k] = best
	}
	if len(accented) == 0 {
		return mapped, nil
	}
	rest := make([]listedForm, 0, len(mapped))
	for k, m := range mapped {
		if _, ok := accented[k]; !ok {
			rest = append(rest, m)
		}
	}
	evidence := ix.evidence(rest)
	out := slices.Clone(mapped)
	var moved []string
	for _, k := range slices.Sorted(maps.Keys(accented)) {
		g := mapped[accented[k]]
		own := int64(0)
		for _, i := range mapped[k].words {
			own = max(own, evidence[i])
		}
		if own*accentShare >= g.count {
			continue
		}
		out[k].words, out[k].groups = g.words, g.groups
		moved = append(moved, fmt.Sprintf("%s %d → %s", mapped[k].form, mapped[k].count, g.form))
	}
	return out, moved
}

// finalVowels pairs a plain vowel with its grave and acute forms.
var finalVowels = map[rune][2]rune{'a': {'à', 'á'}, 'e': {'è', 'é'}, 'i': {'ì', 'í'}, 'o': {'ò', 'ó'}, 'u': {'ù', 'ú'}}

// accentVariants are the spellings form may stand for, in the order they are tried: with its last vowel accented
// (piu or piu' → più, piú); with the other accent, then none (perchè → perché, then perche; é → è, then e); for a
// form with an apostrophe in place of the accent and no such spelling, the form without it (fa' → fa).
func accentVariants(form string) [][]string {
	r := []rune(strings.TrimSuffix(form, "'"))
	if len(r) == 0 {
		return nil
	}
	head, last := string(r[:len(r)-1]), r[len(r)-1]
	var out [][]string
	for _, plain := range "aeiou" {
		m := finalVowels[plain]
		switch last {
		case plain:
			out = append(out, []string{head + string(m[0]), head + string(m[1])})
		case m[0]:
			out = append(out, []string{head + string(m[1])}, []string{head + string(plain)})
		case m[1]:
			out = append(out, []string{head + string(m[0])}, []string{head + string(plain)})
		}
	}
	if len(out) > 0 && strings.HasSuffix(form, "'") {
		out = append(out, []string{string(r)})
	}
	return out
}

// accentedLast: form ends in an accented vowel (è, perché), which a word of its own keeps.
func accentedLast(form string) bool {
	r := []rune(form)
	if len(r) == 0 {
		return false
	}
	for _, m := range finalVowels {
		if r[len(r)-1] == m[0] || r[len(r)-1] == m[1] {
			return true
		}
	}
	return false
}

// pronominalBase: Italian's pronominal verbs share their tables with the verb they are made from (sono is essere's
// and esserci's, vado andare's and andarsene's, lavo lavare's and lavarsi's: romancepacks writes their tables without
// the pronouns), so a form that is a form of both counts only for the verb they are made from; the pronominal verb
// keeps the forms only it has (esserci, andarsene). Italian only (language.finalAccent).
func (ix *index) pronominalBase(mapped []listedForm) ([]listedForm, int) {
	if !lg.finalAccent {
		return mapped, 0
	}
	n := 0
	for k, m := range mapped {
		var bases []string
		for _, i := range m.words {
			if w := ix.words[i]; w.pos == "verb" {
				bases = append(bases, strings.TrimSuffix(w.written, "e"))
			}
		}
		kept := slices.DeleteFunc(slices.Clone(m.words), func(i int) bool {
			w := ix.words[i]
			return w.pos == "verb" && slices.ContainsFunc(bases, func(b string) bool {
				return len(w.written) > len(b)+1 && strings.HasPrefix(w.written, b) && strings.HasSuffix(b, "r")
			})
		})
		if len(kept) < len(m.words) {
			mapped[k].words, mapped[k].groups = kept, nil
			n++
		}
	}
	return mapped, n
}

var (
	// compoundRe is English Wiktionary's sense of an Italian verb form with its pronouns joined: "compound of the
	// infinitive fare with lo" (farlo), "compound of di', the second-person singular imperative form of dire, with mi"
	// (dimmi). The verb is the last name before "with".
	compoundRe = regexp.MustCompile(`(?i)^compound of (?:the infinitive )?([\p{L}']+)(?:,? the [^,]*? form of ([\p{L}]+))?`)
	// shortFormRe is the sense of a short form: "apocopic form of fare" (far), "(before a vowel) apocopic form of
	// quella" (quell'), "apocopic form of sono" (son).
	shortFormRe = regexp.MustCompile(`(?i)^apocopic form of ([\p{L}]+)`)
)

// shortFormOf is the words an Italian entry is a joined or short form of, when every English sense of it says so
// (farlo, dimmi of fare and dire; far, buon, po', quel of fare, buono, poco, quello; son of essere through the form
// sono): the entry takes no count and its listed form counts for those words, as a form of their tables does
// (language.shortForms). nil for another entry.
func (ix *index) shortFormOf(i int) []int {
	if !lg.shortForms || len(ix.senses[i]) == 0 {
		return nil
	}
	var out []int
	for _, s := range ix.senses[i] {
		bare := strings.TrimSpace(labelsRe.ReplaceAllString(s, ""))
		var name string
		if m := compoundRe.FindStringSubmatch(bare); m != nil {
			name = cmp.Or(m[2], strings.TrimSuffix(m[1], "'"))
		} else if m := shortFormRe.FindStringSubmatch(bare); m != nil {
			name = m[1]
		} else {
			return nil // a sense of its own
		}
		for _, j := range ix.forms[formKey(name)] {
			if w := ix.words[j]; j != i && w.taught() && w.isLower() && !slices.Contains(out, j) {
				out = append(out, j)
			}
		}
	}
	return out
}

// capitalTwin: the word is written with a capital and a word in lower case of its part of speech is written alike
// (Suo, the formal suo; Dottor beside dottor): the lower-case word takes the count (language.namesUncounted).
func (ix *index) capitalTwin(i int) bool {
	w := ix.words[i]
	if w.isLower() {
		return false
	}
	lower := strings.ToLower(w.written)
	return slices.ContainsFunc(ix.forms[formKey(lower)], func(j int) bool {
		return ix.words[j].isLower() && ix.words[j].pos == w.pos && ix.words[j].written == lower
	})
}
