package main

import (
	"fmt"
	"slices"
	"strings"

	"qinqin/tools/internal/packkit"
)

// gloss-overrides.tsv (#206) fixes meanings a review found wrong: a missing meaning (anūkė "granddaughter"), a wrong
// first sense (aikštė "glade" before "square", narys "joint" before "member"), a sense that belongs to no homograph (tirpti "to solidify"), a label
// Wiktionary's tags do not say (kinietis). Its format and semantics are packkit's (ReadGlossOverrides, shared with
// the Portuguese and Spanish packs); the reasons are in REVIEW-meanings.md. The extracts and the AI's answers are never
// edited for a meaning.

// splitGlossOverrides sends each override to the packs that hold the word's meanings in its language: Wiktionary's
// (enwiktionary-lt-en, dewiktionary-lt-de) when they have a line for the key, else the AI packs' (lt-en-ai, lt-de-ai)
// when they have one or the key is an lt-words-ai word; else Wiktionary's, where a "+" line gives an lt-words word its
// first meaning in that language (and a line naming no word is reported). ap is nil without the AI packs.
func splitGlossOverrides(lx *lexicon, ap *aiPacks, ovs []packkit.GlossOverride) (wikt, ai []packkit.GlossOverride) {
	wiktHas := map[string]bool{}
	for _, l := range lx.lemmas {
		if len(l.en) > 0 {
			wiktHas["en\t"+l.key] = true
		}
		if len(l.de) > 0 {
			wiktHas["de\t"+l.key] = true
		}
	}
	aiHas := func(lang, key string) bool {
		if ap == nil {
			return false
		}
		if w := ap.byKey[key]; w != nil {
			return true
		}
		return lang == "de" && ap.deWikt[key] != nil
	}
	for _, o := range ovs {
		if !wiktHas[o.Lang+"\t"+o.Key] && aiHas(o.Lang, o.Key) {
			ai = append(ai, o)
		} else {
			wikt = append(wikt, o)
		}
	}
	return wikt, ai
}

// plusOutcome is what a "+" or "+last" line of gloss-overrides.tsv did: moved a gloss the word had, or added one.
type plusOutcome struct {
	o     packkit.GlossOverride
	moved bool
}

// plusOutcomes is, for each "+" and "+last" line of language lang whose word has a line in lines (or a word of
// words: its first meaning), whether it moves a gloss the word has or adds one; called before ApplyGlossOverrides.
// A line meant to move a sense (its reason says "moved") that adds one means upstream reworded the gloss: the
// report says so, and the line needs a look.
func plusOutcomes(lines []packkit.GlossLine, lang string, ovs []packkit.GlossOverride, words map[string]string) []plusOutcome {
	byKey := map[string]int{}
	for i, l := range lines {
		byKey[l.Key] = i
	}
	var out []plusOutcome
	for _, o := range ovs {
		if o.Lang != lang || o.Gloss != packkit.GlossAddFirst && o.Gloss != packkit.GlossAddLast {
			continue
		}
		i, ok := byKey[o.Key]
		if !ok {
			if _, known := words[o.Key]; known {
				out = append(out, plusOutcome{o: o})
			}
			continue
		}
		out = append(out, plusOutcome{o: o, moved: slices.ContainsFunc(lines[i].Senses, func(s []string) bool { return slices.Contains(s, o.Repl) })})
	}
	return out
}

// meantToMove reports whether a "+" line is meant to move a gloss the word has (its reason says "moved").
func meantToMove(o packkit.GlossOverride) bool { return strings.Contains(o.Reason, "moved") }

// plusReport is the report's lines on the "+" lines: how many moved and added, each line's outcome, and the lines
// meant to move that added.
func plusReport(outs []plusOutcome) string {
	slices.SortStableFunc(outs, func(a, b plusOutcome) int { return a.o.Line - b.o.Line })
	moved, added := 0, 0
	var each, astray []string
	for _, p := range outs {
		what := "added"
		if p.moved {
			what = "moved"
			moved++
		} else {
			added++
		}
		each = append(each, fmt.Sprintf("line %d %s %s %s", p.o.Line, p.o.Lang, p.o.Key, what))
		if !p.moved && meantToMove(p.o) {
			astray = append(astray, fmt.Sprintf("line %d: %s %s %q", p.o.Line, p.o.Lang, p.o.Key, p.o.Repl))
		}
	}
	s := fmt.Sprintf("- \"+\" lines: moved %d, added %d (%s)\n", moved, added, strings.Join(each, "; "))
	if len(astray) > 0 {
		s += "- \"+\" lines meant to move a gloss that added it (the source reworded it: update the line): " + strings.Join(astray, "; ") + "\n"
	}
	return s
}
