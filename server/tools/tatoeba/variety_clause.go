package main

import (
	"slices"
	"strings"
)

// nounSubject is the compiled nounSubjectProclisis rule (rules round 4,
// #837): the pronoun before the verb after a noun subject with no
// attractor, at the start of a sentence (As coisas se acalmaram, A saúde
// mental de Tom se deteriorou; European As coisas acalmaram-se). Only a
// finite past tense counts and never a subjunctive, because se also means
// "if" (A casa se fosse minha); se calhar ("perhaps") is European.
type nounSubject struct {
	rules                                  *NounSubjectProclisis
	articles, links, attractors, notBefore map[string]bool
	tenses                                 []string
}

func newNounSubject(r *NounSubjectProclisis) *nounSubject {
	if r == nil {
		return nil
	}
	return &nounSubject{
		rules: r, articles: lowerSet(r.Articles), links: lowerSet(r.Links), attractors: lowerSet(r.Attractors),
		notBefore: lowerSet(r.NotBefore), tenses: r.Tenses,
	}
}

// proclitic finds the rule's words starting at toks[i]: what it found, or
// "".
func (n *nounSubject) proclitic(toks []wordToken, rows [][]formRow, i int) string {
	if n == nil || !toks[i].start || !n.articles[strings.ToLower(toks[i].text)] {
		return ""
	}
	nominal := func(r formRow) bool { return r.pos == "noun" || r.pos == "adjective" || r.pos == "name" }
	for k := i + 1; k < len(toks) && k <= i+n.rules.MaxWords+1; k++ {
		if toks[k].pause {
			return ""
		}
		w := strings.ToLower(toks[k].text)
		if w == n.rules.Pronoun {
			if k == i+1 || k+1 >= len(toks) || toks[k+1].pause || n.notBefore[strings.ToLower(toks[k+1].text)] || !n.pastVerb(rows[k+1]) {
				return ""
			}
			var ws []string
			for _, t := range toks[i : k+2] {
				ws = append(ws, t.text)
			}
			return strings.Join(ws, " ")
		}
		switch {
		case n.attractors[w]:
			return ""
		case n.links[w] && k > i+1, toks[k].capital, slices.ContainsFunc(rows[k], nominal):
		default:
			return ""
		}
	}
	return ""
}

// pastVerb: every reading of the word is a verb form in one of the tenses
// and none a subjunctive (pt-forms' grammemes: pret, plupf, imperf, subj);
// a headword's row, which has no grammemes, says nothing.
func (n *nounSubject) pastVerb(rows []formRow) bool {
	past := false
	for _, r := range rows {
		if r.pos == "verb" && r.tags == "" {
			continue
		}
		tags := strings.Split(r.tags, ",")
		if r.pos != "verb" || slices.Contains(tags, "subj") || !slices.ContainsFunc(n.tenses, func(t string) bool { return slices.Contains(tags, t) }) {
			return false
		}
		past = true
	}
	return past
}
