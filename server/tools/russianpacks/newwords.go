package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// ru-words-wiktionary (#717): the Wiktionary lemmas ru-words lacks.

type newWordStats struct {
	words, fromDE, homographs, names, removed, inRuWords, unmarkedSeveral, tooLong, labelled, noAnimacy int
}

// newWord is a ru-words-wiktionary word as it is merged over its lemmas.
type newWord struct {
	key, stress, pos string
	homograph        bool
	g                grammar
	tables           map[string]string
	lemmas           []*wLemma
}

// exportWord is what the new words are checked against: an export word's
// stressed form and whether that stress is decided.
type exportWord struct {
	stress  string
	decided bool
}

// isNew tells whether lemma l is a word the export lacks (D19). A spelling
// no export word has (е = ё) is new. A spelling the export has is new only
// when every export word of it knows its pronunciation (a mark, ё or one
// vowel) and l's stressed form differs from all of them in stress or ё: a
// homograph (замо́к next to за́мок, нёбо next to не́бо), if l is no variant
// stress. An export word with neither is the same word, matched and filled
// through fillStress.
func isNew(l *wLemma, exports []exportWord) (isNew, homograph bool) {
	if len(exports) == 0 {
		return true, false
	}
	if !l.marked() || l.variant {
		return false, false
	}
	for _, e := range exports {
		if !e.decided || strings.EqualFold(e.stress, l.stress) {
			return false, false
		}
	}
	return true, true
}

// addNewWords makes ru-words-wiktionary: the new lemmas (isNew) that are
// no names, were not removed by the teacher review and have a sense that is
// not obsolete, archaic or dialectal (D17; vulgar, offensive and slang words
// stay, owner 2026-12-21), one entry per stressed form and
// part of speech over both extracts (English first). A new lemma without a
// stress mark joins the one stressed form its spelling and part of speech
// have; when Wiktionary gives several, it is left out. A noun needs its
// animacy (D20). The build fails if a new word repeats an export word
// (D18).
func (wk *wikt) addNewWords(words []word) error {
	exports := map[string][]exportWord{}
	for _, w := range words {
		f := fold(w.written)
		exports[f] = append(exports[f], exportWord{w.stress, decided(w.stress)})
	}
	type group struct {
		marked   []string
		unmarked []*wLemma
	}
	groups := map[string]*group{}
	byKey := map[string]*newWord{}
	var order []string
	add := func(stress string, l *wLemma, homograph bool) {
		k := key(stress, l.pos)
		nw := byKey[k]
		if nw == nil {
			nw = &newWord{key: k, stress: stress, pos: l.pos, homograph: homograph, g: grammar{POS: l.pos}, tables: map[string]string{}}
			byKey[k] = nw
			order = append(order, k)
		}
		nw.lemmas = append(nw.lemmas, l)
		mergeGrammar(&nw.g, l.g)
		for a, v := range l.tables {
			if nw.tables[a] == "" {
				nw.tables[a] = v
			}
		}
	}
	for _, x := range wk.extracts {
		for _, l := range x.lemmas {
			f := fold(plain(l.stress))
			fresh, homograph := isNew(l, exports[f])
			switch {
			case !fresh:
				wk.newSt.inRuWords++
				continue
			case wk.removed[f]:
				wk.newSt.removed++
				continue
			case l.name:
				wk.newSt.names++
				continue
			case l.marked1:
				wk.newSt.labelled++
				continue
			case utf8.RuneCountInString(key(l.stress, l.pos)) > maxKeyRunes:
				wk.newSt.tooLong++
				continue
			}
			gk := f + "\t" + l.pos
			g := groups[gk]
			if g == nil {
				g = &group{}
				groups[gk] = g
			}
			if !l.marked() {
				g.unmarked = append(g.unmarked, l)
				continue
			}
			if !contains(g.marked, l.stress) {
				g.marked = append(g.marked, l.stress)
			}
			add(l.stress, l, homograph)
		}
	}
	// The unmarked new lemmas, in extract order.
	for _, x := range wk.extracts {
		for _, l := range x.lemmas {
			g := groups[fold(plain(l.stress))+"\t"+l.pos]
			if g == nil || l.marked() || !containsLemma(g.unmarked, l) {
				continue
			}
			switch len(g.marked) {
			case 0:
				add(l.stress, l, false)
			case 1:
				add(g.marked[0], l, false)
			default:
				wk.newSt.unmarkedSeveral++
			}
		}
	}
	for _, k := range order {
		nw := byKey[k]
		if nw.pos == posNoun && nw.g.Animate == nil && !nw.g.Indeclinable {
			wk.newSt.noAnimacy++
			continue
		}
		if err := repeatsExport(nw.key, nw.stress, exports[fold(plain(nw.stress))]); err != nil {
			return err
		}
		wk.addNewWord(nw)
	}
	return nil
}

// repeatsExport is D18's check: a new word must not be an export word of its
// spelling (letter case aside; е = ё where the export word has no known
// stress), which isNew already keeps out; an error here is a bug.
func repeatsExport(key, stress string, exports []exportWord) error {
	for _, e := range exports {
		if !e.decided || strings.EqualFold(e.stress, stress) {
			return fmt.Errorf("%s: ru-words-wiktionary would repeat the export's %s", key, e.stress)
		}
	}
	return nil
}

// addNewWord writes one new word's entry and its meaning lines.
func (wk *wikt) addNewWord(nw *newWord) {
	attrs := map[string]string{"grammar": encode(nw.g)}
	for a, v := range nw.tables {
		attrs[a] = v
	}
	written := plain(nw.stress)
	wk.newWords = append(wk.newWords, dictLine{
		Written: written, Key: nw.key, Kind: "word", POS: []string{nw.pos},
		Readings: []dictReading{{readingStress, nw.stress}}, Attrs: attrs,
	})
	wk.newSt.words++
	w := word{written: written, stress: nw.stress, key: nw.key, row: row{pos: nw.pos}}
	if nw.homograph {
		wk.newSt.homographs++
		wk.gap("homograph-added", "-", w, "a homograph of an export word")
	}
	onlyDE := true
	for _, p := range pairs {
		var ls []*wLemma
		for _, l := range nw.lemmas {
			if l.edition == p.gloss {
				ls = append(ls, l)
				if l.dimOnly {
					wk.gap("diminutive-only", p.gloss, w, joinSenses(l.senses, 3))
				}
			}
		}
		if p.gloss == "en" && len(ls) > 0 {
			onlyDE = false
		}
		st := wk.meanSt[p.gloss]
		if senses := wk.mergeSenses(ls, st); len(senses) > 0 {
			st.newWords++
			wk.lines[p.gloss] = append(wk.lines[p.gloss], glossLine{Word: written, Reading: nw.stress, Key: nw.key, Senses: senses})
		} else if x := wk.edition(p.gloss); x != nil && x.definitions[fold(written)] {
			wk.gap("definition", p.gloss, w, "German Wiktionary describes it rather than translating it")
		}
	}
	if onlyDE {
		wk.newSt.fromDE++
	}
}

func containsLemma(ls []*wLemma, l *wLemma) bool {
	for _, o := range ls {
		if o == l {
			return true
		}
	}
	return false
}

// mergeGrammar fills the members g lacks from o.
func mergeGrammar(g *grammar, o grammar) {
	if g.Gender == "" {
		g.Gender = o.Gender
	}
	if g.Animate == nil {
		g.Animate = o.Animate
	}
	g.Indeclinable = g.Indeclinable || o.Indeclinable
	if g.Number == "" {
		g.Number = o.Number
	}
	if g.Aspect == "" {
		g.Aspect = o.Aspect
	}
	for _, p := range o.AspectPartners {
		if !contains(g.AspectPartners, p) {
			g.AspectPartners = append(g.AspectPartners, p)
		}
	}
}

// gapRanks: gaps.tsv lists the words without a meaning among the first
// this many of each export file (the export lists each part of speech most
// frequent first).
const gapRanks = 2000

// gapsHeader is gaps.tsv's first line. Each line gives why it is listed
// (no-meaning, and for the next review: surname, mismatch, other-pos,
// homographs, stress-conflict, alternative-form, definition,
// diminutive-only, homograph-added; D27), the pair ("-" when it is not about one), the
// word's place in its export file ("-" for a new word), its part of speech,
// written and stressed forms, its key, and the details (for no-meaning, its
// meanings in the other pair: senses joined with "; ", glosses with ", ").
const gapsHeader = "reason\tpair\trank\tpos\tword\tstress\tkey\tdetails"

// gap adds a gaps.tsv line once per reason, pair and word.
func (wk *wikt) gap(reason, pair string, w word, details string) {
	id := reason + "\t" + pair + "\t" + w.key
	if wk.gapSeen[id] {
		return
	}
	wk.gapSeen[id] = true
	rank := "-"
	if w.line > 0 {
		rank = fmt.Sprint(w.line - 1)
	}
	wk.gaps = append(wk.gaps, strings.Join([]string{reason, pair, rank, w.pos, w.written, w.stress, w.key, tsvField(details)}, "\t"))
	wk.gapCount[reason]++
}

// noMeaningGaps lists the frequent export words with no meaning in a pair
// once both of its packs are counted.
func (wk *wikt) noMeaningGaps(words []word, have map[string]map[string][][]string) {
	for _, p := range pairs {
		meant := map[string]bool{}
		for _, l := range wk.lines[p.gloss] {
			meant[l.Key] = true
		}
		other := "de"
		if p.gloss == "de" {
			other = "en"
		}
		otherSenses := map[string][][]string{}
		for k, s := range have[other] {
			otherSenses[k] = s
		}
		for _, l := range wk.lines[other] {
			if otherSenses[l.Key] == nil {
				otherSenses[l.Key] = l.Senses
			}
		}
		for _, w := range words {
			if w.line-1 > gapRanks || have[p.gloss][w.key] != nil || meant[w.key] {
				continue
			}
			wk.gap("no-meaning", p.gloss, w, joinSenses(otherSenses[w.key], maxSenses))
		}
	}
}

// gapsFile is gaps.tsv.
func (wk *wikt) gapsFile() []byte {
	return []byte(strings.Join(append([]string{gapsHeader}, wk.gaps...), "\n") + "\n")
}
