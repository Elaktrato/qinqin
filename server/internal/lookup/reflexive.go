package lookup

import (
	"slices"
	"strings"
)

// reflexiveReasons are the clitic reasons of the reflexive pronoun se
// (plugins/data/pt-lemma: chama-se, chamar-se-á; Spanish encliticProbes:
// levantarse).
var reflexiveReasons = []string{"pronoun se", "pronoun se (inside the verb)"}

// reflexiveLabels are the labels a dictionary gives a sense of a verb used
// with a reflexive pronoun: English Wiktionary's (reflexive), (pronominal),
// German Wiktionary's (reflexiv).
var reflexiveLabels = []string{"reflexive", "pronominal", "reflexiv"}

// reflexiveFirst moves, in each result read with the reflexive pronoun se
// joined to its verb (chama-se, #752, Portuguese plan ruling P3.7), the
// senses a dictionary labels reflexive or pronominal ahead of the others of
// the same dictionary, keeping their order: chama-se shows "to be called"
// first. A result read otherwise is left as it is.
func reflexiveFirst(out []Result) {
	for i := range out {
		if !slices.ContainsFunc(out[i].Reasons, func(r string) bool { return slices.Contains(reflexiveReasons, r) }) {
			continue
		}
		senses := out[i].Senses
		for start := 0; start < len(senses); {
			end := start + 1
			for end < len(senses) && senses[end].DictionaryID == senses[start].DictionaryID {
				end++
			}
			slices.SortStableFunc(senses[start:end], func(a, b SenseOut) int {
				ra, rb := reflexiveSense(a), reflexiveSense(b)
				switch {
				case ra && !rb:
					return -1
				case rb && !ra:
					return 1
				}
				return 0
			})
			start = end
		}
	}
}

// reflexiveSense reports whether a sense is labelled reflexive or pronominal:
// by a tag, or by the parenthesised labels its first gloss starts with
// ("(pronominal, transitive) to be called").
func reflexiveSense(s SenseOut) bool {
	labels := slices.Clone(s.Tags)
	if len(s.Glosses) > 0 && strings.HasPrefix(s.Glosses[0], "(") {
		if inner, _, ok := strings.Cut(s.Glosses[0][1:], ")"); ok {
			labels = append(labels, strings.Split(inner, ",")...)
		}
	}
	return slices.ContainsFunc(labels, func(l string) bool {
		return slices.Contains(reflexiveLabels, strings.ToLower(strings.TrimSpace(l)))
	})
}
