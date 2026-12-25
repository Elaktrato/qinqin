package main

import (
	"fmt"
	"maps"
	"slices"

	"qinqin/internal/lang"
)

// accentShare: a listed form written without marks that is also another listed form without its marks (historia,
// história) counts for that form's words when none of its own words has, from its other forms, a twentieth of the
// accented form's count as evidence (#812).
const accentShare = 20

// unaccented gives the decontaminated count the P3 adjudicator asked for (#812; Portuguese plan P3.9): subtitles write
// historia for história and numero for número, so a form with no marks that is a rarer word's form (numerar's), or a
// form of pt-words whose entries take no count (historia, "obsolete spelling of história": formentries.go), and also
// a listed form with marks written without them counts for the accented form's words instead, when
//   - it is less frequent than the accented form (pais, more frequent than país, is pai's plural);
//   - it is no headword of its words (secretaria, the noun, beside secretária), but for a spelling from before 1990
//     (pt-words keeps historia as one of história);
//   - its words share none with the accented form's (pode and pôde are both poder's);
//   - none of its words has, from its other forms, a twentieth of the accented form's count as evidence (evidence.go;
//     pratica stays praticar's, esta este's).
//
// mapped holds the forms that found no word too, with no words. It returns them with those forms' words replaced and
// the moves, for the report, in the list's order.
func (ix *index) unaccented(mapped []listedForm) ([]listedForm, []string) {
	byBare := map[string][]int{} // a form without marks -> the listed forms with marks written so
	for k, m := range mapped {
		if b := lang.StripDiacritics(m.form); b != m.form && len(m.words) > 0 {
			byBare[b] = append(byBare[b], k)
		}
	}
	accented := map[int]int{} // a candidate form -> its most frequent accented form
	for k, m := range mapped {
		if len(m.words) == 0 && len(ix.forms[m.form]) == 0 {
			continue // no form of pt-words: maybe a word it lacks (estas, este's), not estás without its accent
		}
		best := -1
		for _, g := range byBare[m.form] {
			if !slices.ContainsFunc(mapped[g].words, func(i int) bool { return slices.Contains(m.words, i) }) &&
				(best < 0 || mapped[g].count > mapped[best].count) {
				best = g
			}
		}
		if best < 0 || m.count >= mapped[best].count || slices.ContainsFunc(m.words, func(i int) bool {
			return ix.isHead(i, m.form) && ix.words[i].variety != lg.old
		}) {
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
