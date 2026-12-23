package main

import (
	"encoding/json"
	"slices"
	"strings"
)

// The context rule of the Portuguese packs (#744; the values in rules.json
// from the teacher review of the rules, REVIEW-pt.md). A verb form spelled
// like another word (como: comer and the adverb; gosto: gostar and the
// noun; casa: casar and the noun) is told by the word right before it, with
// no punctuation between them:
//
//   - after an article, a determiner or a preposition (nounAfter) it is the
//     noun or adjective, which must agree with that word in gender and
//     number (a casa, os gostos); an infinitive never is (para jantar, sem
//     o saber);
//   - after a subject pronoun, não or an object pronoun (verbAfter) it is
//     the verb, which must agree in person and number (eu como, ele gosta);
//   - o, a, os, as and nos are also object pronouns: after não, que or a
//     subject (Não o como, Eu a casa) they say nothing (notAfter); so does
//     a pronoun after a preposition (com ele) and um after cada;
//   - Gosto de … first in a sentence is the verb (verbFrames).
//
// Anything else is not filed: a missing example costs nothing, a wrong one
// teaches a wrong word. Some words (como, para, era) are never told this
// way (neverFiled); they get hand-picked examples.

// nominal is what a noun's or an adjective's entry says of its forms'
// gender and number (pt-words' attr grammar): a noun's gender "m" or "f"
// ("" for both: a common noun, or entries that differ), an adjective with
// one form for both genders (uniform), a plural-only noun.
type nominal struct {
	gender          string
	uniform, plural bool
}

// readNominal reads the attr grammar of an entry.
func readNominal(attr string) (nominal, bool) {
	var g struct {
		Gender  string `json:"gender"`
		Uniform bool   `json:"uniform"`
		Number  string `json:"number"`
	}
	if attr == "" || json.Unmarshal([]byte(attr), &g) != nil {
		return nominal{}, false
	}
	n := nominal{uniform: g.Uniform, plural: g.Number == "plural-only"}
	if g.Gender == "m" || g.Gender == "f" {
		n.gender = g.Gender
	}
	return n, true
}

// agreement is a non-verb row's gender ("m", "f", or "" for both) and
// number ("s" or "p"), or ok false for a word with neither (an adverb).
func (w *wordIndex) agreement(r formRow) (gender, number string, ok bool) {
	if r.pos != "noun" && r.pos != "adjective" {
		return "", "", false
	}
	tags := strings.Split(r.tags, ",")
	g, known := w.nominal[r.lemma+"\t"+r.pos]
	number = "s"
	if slices.Contains(tags, "plur") || r.tags == "" && known && g.plural {
		number = "p"
	}
	switch {
	case slices.Contains(tags, "femn"):
		gender = "f"
	case slices.Contains(tags, "masc"):
		gender = "m"
	case r.pos == "adjective" && known && !g.uniform:
		gender = "m" // the feminine forms carry femn
	case r.pos == "noun" && known:
		gender = g.gender
	}
	return gender, number, true
}

// agrees: the row matches want ("ms", "f", "p", "": gender, then number).
func (w *wordIndex) agrees(r formRow, want string) bool {
	if want == "" {
		return true
	}
	g, n, ok := w.agreement(r)
	if !ok {
		return false
	}
	for _, c := range want {
		switch c {
		case 'm', 'f':
			if g != "" && g != string(c) {
				return false
			}
		case 's', 'p':
			if n != string(c) {
				return false
			}
		}
	}
	return true
}

// person: the verb row has the person and number want ("3s"; "" any).
func person(r formRow, want string) bool {
	if want == "" {
		return true
	}
	tags := strings.Split(r.tags, ",")
	num := "sing"
	if want[1] == 'p' {
		num = "plur"
	}
	return slices.Contains(tags, want[:1]+"per") && slices.Contains(tags, num)
}

// infinitive: the row is a verb's infinitive (its headword; pt-forms has no
// row for it).
func infinitive(r formRow) bool {
	return r.pos == "verb" && strings.EqualFold(r.form, r.lemma)
}

// contextLinker is the compiled context rule.
type contextLinker struct {
	rules                          *ContextRules
	words                          *wordIndex
	neverFiled, subjects, prepos   map[string]bool
	infNotAfter, articlesBeforeInf map[string]bool
	onlyAfterSubject               map[string]bool
	articleOrPronoun               map[string]bool
	notAfter                       map[string]map[string]bool
}

func newContextLinker(c *ContextRules, w *wordIndex) *contextLinker {
	x := &contextLinker{
		rules: c, words: w, neverFiled: lowerSet(c.NeverFiled), subjects: lowerSet(c.Subjects), prepos: lowerSet(c.Prepositions),
		infNotAfter: lowerSet(c.InfinitiveNotAfter), articlesBeforeInf: lowerSet(c.ArticlesBeforeInfinitive),
		onlyAfterSubject: lowerSet(c.OnlyAfterSubject), articleOrPronoun: lowerSet(c.ArticleOrPronoun), notAfter: map[string]map[string]bool{},
	}
	for k, v := range c.NotAfter {
		x.notAfter[strings.ToLower(k)] = lowerSet(v)
	}
	return x
}

// word is the lower-cased text of toks[i], "" outside the sentence or
// across a punctuation mark from toks[i+1] (when joined).
func word(toks []wordToken, i int, joined bool) string {
	if i < 0 || i >= len(toks) || joined && i+1 < len(toks) && toks[i+1].pause {
		return ""
	}
	return strings.ToLower(toks[i].text)
}

// decide keeps the rows of toks[i] the word before it allows: the noun's
// that agree or the verb's that agree; none (not filed) when nothing
// tells, or the word is never told this way.
func (x *contextLinker) decide(toks []wordToken, i int, rows []formRow) []formRow {
	t := toks[i]
	w := strings.ToLower(t.text)
	if x.neverFiled[w] {
		return nil
	}
	verbs := func(want string) []formRow {
		return slices.DeleteFunc(slices.Clone(rows), func(r formRow) bool { return r.pos != "verb" || !person(r, want) })
	}
	if t.start || t.initial {
		for _, f := range x.rules.VerbFrames {
			if strings.ToLower(f.Word) != w {
				continue
			}
			for _, next := range f.Next {
				if x.followedBy(toks, i, strings.Fields(strings.ToLower(next))) {
					return verbs("")
				}
			}
		}
	}
	prev := word(toks, i-1, true)
	if prev == "" {
		return nil
	}
	if before := word(toks, i-2, true); before != "" && x.notAfter[prev][before] {
		return nil
	}
	if agr, ok := x.rules.NounAfter[prev]; ok {
		hasInf := slices.ContainsFunc(rows, infinitive)
		if hasInf && (x.infNotAfter[prev] || x.articlesBeforeInf[prev] && x.prepos[word(toks, i-2, true)]) {
			return nil
		}
		return slices.DeleteFunc(slices.Clone(rows), func(r formRow) bool { return r.pos == "verb" || !x.words.agrees(r, agr) })
	}
	if per, ok := x.rules.VerbAfter[prev]; ok {
		if x.onlyAfterSubject[prev] && !toks[i-1].start && !toks[i-1].initial && !x.subjects[word(toks, i-2, true)] {
			return nil
		}
		return verbs(per)
	}
	return nil
}

// followedBy: the words after toks[i] are next, with no punctuation.
func (x *contextLinker) followedBy(toks []wordToken, i int, next []string) bool {
	for k, n := range next {
		j := i + 1 + k
		if j >= len(toks) || toks[j].pause || strings.ToLower(toks[j].text) != n {
			return false
		}
	}
	return len(next) > 0
}
