package main

import (
	"cmp"
	"slices"

	"qinqin/internal/lemma"
	"qinqin/internal/lemmaforms"
)

// How a Korean sentence's words are filed (#209). Korean has no form
// index: a word (an eojeol, as written between spaces: 학교에서는, 갔어요)
// is led back to the ko-words headwords by the ko-lemma rules, as the
// frequency list of server/tools/koreanpacks reads its forms:
//
//   - the word itself when it is a headword (그런데), and every candidate
//     of the rules that is a headword of the candidate's class (갔어요:
//     가다, a verb; 학교에서는: 학교, a noun, with its particles);
//   - of several readings, the one whose entry has the most basic krdict
//     level wins, then the one fewer rules lead to, then a main word
//     before an auxiliary or bound one (봤어요: the verb 보다), then a
//     noun before a verb (나는: the pronoun 나); readings equal on all of
//     them are ambiguous and not filed (있어요: the verb and the adjective
//     있다), and rules.json's preferLemmas names the lemma of a form the
//     ranking reads wrongly (가요: 가다, not 가요 "song");
//   - of several entries of one headword and part of speech (사과 "apple"
//     and 사과 "apology"), the one with the most basic level wins; entries
//     of the same level are homographs and not filed.
//
// The levels are the Basic Korean Dictionary's (초급 beginner, 중급
// intermediate, 고급 advanced; an entry without one ranks last). A wrong
// example teaches a wrong word: the teacher review's skip list
// (skip-ko.tsv) catches what the ranking gets wrong.

// levelRank orders ko-words' attr level: 0 beginner … 3 no level.
func levelRank(level string) int {
	switch level {
	case "beginner":
		return 0
	case "intermediate":
		return 1
	case "advanced":
		return 2
	}
	return 3
}

// tableForms leads every needed word to the headwords the lemma rules
// read it as: one row per headword and part of speech, with the fewest
// rules that lead there. The word itself as a headword comes from the
// words index (filedLang.headwords).
func tableForms(t *lemma.Table, pack string, words *wordIndex, need map[string]bool) *formIndex {
	f := &formIndex{byKey: map[string][]formRow{}, packs: []string{pack}}
	for _, key := range sortedKeys(need) {
		var rows []formRow
		for _, c := range t.Deinflect(key) {
			for _, hr := range words.headwords[lemmaforms.Key(words.language, c.Form)] {
				if !t.ClassMatches(c.Class, []string{hr.pos}) {
					continue
				}
				r := formRow{form: key, lemma: hr.lemma, pos: hr.pos, steps: len(c.Reasons)}
				i := slices.IndexFunc(rows, func(o formRow) bool { return o.lemma == r.lemma && o.pos == r.pos })
				switch {
				case i < 0:
					rows = append(rows, r)
				case r.steps < rows[i].steps:
					rows[i] = r
				}
			}
		}
		if len(rows) > 0 {
			f.byKey[key] = rows
			f.rows += len(rows)
		}
	}
	return f
}

// dependentPOS are the parts of speech of words that stand only after
// another word: a reading as one ranks after the same form's main word
// (봤어요 is the verb 보다, not the auxiliary).
var dependentPOS = map[string]bool{"auxiliary verb": true, "auxiliary adjective": true, "bound noun": true}

// rankFirst keeps the readings ranked first: the most basic level of their
// entries, then the fewest rules, then a main word before an auxiliary or
// bound one, then a noun before a verb. Several left are ambiguous.
func (l *wordLinker) rankFirst(rows []formRow, pairs []pair) []pair {
	type ranked struct {
		p                        pair
		level, steps, aux, class int
	}
	var rs []ranked
	for _, p := range pairs {
		r := ranked{p: p, level: 3, steps: -1, class: 1}
		for _, w := range l.words.byLemma[p.lemma+"\t"+p.pos] {
			r.level = min(r.level, w.level)
		}
		for _, row := range rows {
			if row.lemma == p.lemma && row.pos == p.pos && (r.steps < 0 || row.steps < r.steps) {
				r.steps = row.steps
			}
		}
		if l.table.ClassMatches("n", []string{p.pos}) {
			r.class = 0
		}
		if dependentPOS[p.pos] {
			r.aux = 1
		}
		rs = append(rs, r)
	}
	order := func(a, b ranked) int {
		return cmp.Or(cmp.Compare(a.level, b.level), cmp.Compare(a.steps, b.steps), cmp.Compare(a.aux, b.aux), cmp.Compare(a.class, b.class))
	}
	best := slices.MinFunc(rs, order)
	var out []pair
	for _, r := range rs {
		if order(r, best) == 0 {
			out = append(out, r.p)
		}
	}
	return out
}

// basicFirst keeps the entries of the most basic level.
func basicFirst(ws []entryWord) []entryWord {
	best := slices.MinFunc(ws, func(a, b entryWord) int { return cmp.Compare(a.level, b.level) }).level
	return slices.DeleteFunc(slices.Clone(ws), func(w entryWord) bool { return w.level != best })
}
