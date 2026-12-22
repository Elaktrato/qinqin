package main

import (
	"bufio"
	_ "embed"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// The teacher review's corrections to the meaning packs (#778; REVIEW.md,
// "Meanings of the Top 2000"): the export's and Wiktionary's text is never
// edited, but a meaning that is wrong (a false friend, a word in another
// language, a gloss of another word), a missing core meaning or a rare sense
// in front is corrected here, per pack and entry key, and the build applies
// the lines to the pack's lines before it writes them. A vulgar, slang or
// derogatory meaning is never removed: it is labelled and put after the
// neutral senses, and never comes first (owner, 2026-12-21).
//
//go:embed gloss-overrides.tsv
var glossOverridesTSV string

// The actions of a gloss-overrides.tsv line.
const (
	glossRemove  = "remove"  // drop the gloss; a sense left empty, and a word left without senses, go
	glossReplace = "replace" // put the new text in the gloss's place
	glossAdd     = "add"     // add a sense of the new glosses (separated by " ; ") at the end
	glossFirst   = "first"   // move the gloss to the front of its sense, and that sense to the front (#799)
	glossLabel   = "label"   // write the label in front of the gloss; unless it is slang, move it to a sense after the neutral ones
)

// A label is written in front of every gloss it labels, even when several
// share a sense: the senses rule (docs/contracts/senses) marks each gloss by
// its own parenthesised note, so an unlabelled gloss in a labelled sense would
// count as an everyday one.

// registerLabels are the labels a label line may write, by the pack's
// language: the English and German Wiktionaries' register labels, and the
// slur and offensive labels of the hand notes on glosses that are themselves
// offensive (slur, diskriminierend, beleidigend: негр "Neger", #799), which
// the senses rule (docs/contracts/senses) reads as its slur and derogatory
// marks.
var registerLabels = map[string][]string{
	"en": {"vulgar", "slang", "derogatory", "offensive", "rude", "colloquial", "slur"},
	"de": {"vulgär", "derb", "salopp", "abwertend", "umgangssprachlich", "Slang", "diskriminierend", "beleidigend"},
}

// packLang is the language of a meaning pack's glosses.
func packLang(pack string) string {
	if pack == idMeaningDE || pack == idWiktDE {
		return "de"
	}
	return "en"
}

// inPlaceLabels are the labels of common slang and colloquial speech: a normal
// meaning (owner, 2026-12-21), so the label is written where the gloss stands
// and the gloss is not moved. Every other label (vulgar, obscene, derogatory,
// offensive) moves its gloss after the neutral senses, never first.
var inPlaceLabels = []string{"slang", "colloquial", "Slang", "umgangssprachlich"}

// labelledSense: the sense starts with one of the language's labels that go
// last.
func labelledSense(lang string, sense []string) bool {
	return len(sense) > 0 && slices.ContainsFunc(registerLabels[lang], func(l string) bool {
		return !slices.Contains(inPlaceLabels, l) && strings.HasPrefix(sense[0], "("+l+") ")
	})
}

// glossOverride is one line: the pack, the entry key, the action, the
// gloss it acts on and the new text.
type glossOverride struct {
	pack, key, action, gloss, value string
	line                            int
}

type glossOverrides struct {
	lines      []glossOverride
	applied    map[int]bool
	labelFirst map[string]bool // pack and key of a line whose first sense is a labelled one
}

// readGlossOverrides reads the file: comment lines (#) and lines of pack id,
// ru-words key, action, gloss (- for add), new text (- for remove and first)
// and the reason, tab-separated.
func readGlossOverrides(src string) (glossOverrides, error) {
	g := glossOverrides{applied: map[int]bool{}, labelFirst: map[string]bool{}}
	seen := map[string]bool{}
	sc := bufio.NewScanner(strings.NewReader(src))
	n := 0
	for sc.Scan() {
		n++
		line := strings.TrimRight(sc.Text(), "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		c := strings.Split(line, "\t")
		if len(c) != 6 || strings.TrimSpace(c[5]) == "" || !strings.Contains(c[1], "|") {
			return g, fmt.Errorf("gloss-overrides.tsv:%d: want pack, key, action, gloss, new text and reason, tab-separated", n)
		}
		o := glossOverride{pack: c[0], key: c[1], action: c[2], gloss: c[3], value: c[4], line: n}
		if !slices.Contains([]string{idMeaningEN, idMeaningDE, idWiktEN, idWiktDE}, o.pack) {
			return g, fmt.Errorf("gloss-overrides.tsv:%d: %q is not a Russian meaning pack", n, o.pack)
		}
		switch o.action {
		case glossRemove, glossFirst:
			if o.gloss == "-" || o.value != "-" {
				return g, fmt.Errorf("gloss-overrides.tsv:%d: %s takes a gloss and - as the new text", n, o.action)
			}
		case glossReplace:
			if o.gloss == "-" || o.value == "-" || o.value == "" {
				return g, fmt.Errorf("gloss-overrides.tsv:%d: replace takes a gloss and its new text", n)
			}
		case glossLabel:
			if o.gloss == "-" || !slices.Contains(registerLabels[packLang(o.pack)], o.value) {
				return g, fmt.Errorf("gloss-overrides.tsv:%d: label takes a gloss and one of the labels %s",
					n, strings.Join(registerLabels[packLang(o.pack)], ", "))
			}
		case glossAdd:
			if o.gloss != "-" || len(splitAdded(o.value)) == 0 {
				return g, fmt.Errorf("gloss-overrides.tsv:%d: add takes - as the gloss and the new glosses", n)
			}
		default:
			return g, fmt.Errorf("gloss-overrides.tsv:%d: unknown action %q (remove, replace, add, first or label)", n, o.action)
		}
		id := strings.Join(c[:5], "\t")
		if seen[id] {
			return g, fmt.Errorf("gloss-overrides.tsv:%d: the same line twice", n)
		}
		seen[id] = true
		g.lines = append(g.lines, o)
	}
	return g, sc.Err()
}

// splitAdded splits an add line's new text into glosses.
func splitAdded(v string) []string {
	var out []string
	for _, s := range strings.Split(v, " ; ") {
		if s = strings.TrimSpace(s); s != "" && s != "-" {
			out = append(out, s)
		}
	}
	return out
}

// apply corrects a pack's lines: each line of the file for the pack whose
// key has a line here and whose gloss it finds. Lines that find nothing stay
// unapplied (report names them).
func (g glossOverrides) apply(pack string, lines []glossLine) []glossLine {
	return g.run(pack, lines, func(string) bool { return false }, false)
}

// addMissing gives a word without a line in the pack one, from the file's
// add lines (its written form and stress from the key; later lines for the
// key then apply to it), when known says the key is a word with no meaning
// from another source (a Wiktionary pack): the build calls it after the
// Wiktionary packs are made, so the review's meaning fills a gap only where
// Wiktionary leaves one.
func (g glossOverrides) addMissing(pack string, lines []glossLine, known func(key string) bool) []glossLine {
	return g.run(pack, lines, known, true)
}

func (g glossOverrides) run(pack string, lines []glossLine, known func(key string) bool, missingOnly bool) []glossLine {
	byKey := map[string]int{}
	for i, l := range lines {
		byKey[l.Key] = i
	}
	had := maps.Clone(byKey)
	labelled := map[int]bool{}
	for _, o := range g.lines {
		if o.pack != pack {
			continue
		}
		if _, ok := had[o.key]; ok == missingOnly {
			continue
		}
		i, ok := byKey[o.key]
		if !ok {
			if o.action != glossAdd || !known(o.key) {
				continue
			}
			stress := strings.SplitN(o.key, "|", 2)[0]
			lines = append(lines, glossLine{Word: plain(stress), Reading: stress, Key: o.key})
			i = len(lines) - 1
			byKey[o.key] = i
		}
		if g.applyOne(o, &lines[i]) {
			g.applied[o.line] = true
			if o.action == glossLabel {
				labelled[i] = true
			}
		}
	}
	// A labelled meaning comes after the neutral ones, and never first.
	lang := packLang(pack)
	for i := range labelled {
		l := &lines[i]
		l.Senses = append(slices.DeleteFunc(slices.Clone(l.Senses), func(s []string) bool { return labelledSense(lang, s) }),
			slices.DeleteFunc(slices.Clone(l.Senses), func(s []string) bool { return !labelledSense(lang, s) })...)
		if len(l.Senses) > 0 && labelledSense(lang, l.Senses[0]) {
			g.labelFirst[pack+" "+l.Key] = true
		}
	}
	return slices.DeleteFunc(lines, func(l glossLine) bool { return len(l.Senses) == 0 })
}

func (g glossOverrides) applyOne(o glossOverride, l *glossLine) bool {
	if o.action == glossAdd {
		l.Senses = append(l.Senses, splitAdded(o.value))
		return true
	}
	for si, sense := range l.Senses {
		gi := slices.Index(sense, o.gloss)
		if gi < 0 {
			continue
		}
		switch o.action {
		case glossRemove:
			l.Senses[si] = slices.Delete(slices.Clone(sense), gi, gi+1)
			if len(l.Senses[si]) == 0 {
				l.Senses = slices.Delete(l.Senses, si, si+1)
			}
		case glossReplace:
			s := slices.Clone(sense)
			s[gi] = o.value
			l.Senses[si] = s
		case glossFirst:
			moved := slices.Insert(slices.Delete(slices.Clone(sense), gi, gi+1), 0, o.gloss)
			l.Senses = slices.Insert(slices.Delete(l.Senses, si, si+1), 0, moved)
		case glossLabel:
			if slices.Contains(inPlaceLabels, o.value) {
				s := slices.Clone(sense)
				s[gi] = "(" + o.value + ") " + o.gloss
				l.Senses[si] = s
				return true
			}
			l.Senses[si] = slices.Delete(slices.Clone(sense), gi, gi+1)
			if len(l.Senses[si]) == 0 {
				l.Senses = slices.Delete(l.Senses, si, si+1)
			}
			prefix := "(" + o.value + ") "
			for ti, t := range l.Senses {
				if strings.HasPrefix(t[0], prefix) {
					l.Senses[ti] = append(slices.Clone(t), prefix+o.gloss)
					return true
				}
			}
			l.Senses = append(l.Senses, []string{prefix + o.gloss})
		}
		return true
	}
	return false
}

// check fails the build when a labelled meaning would be a word's first.
func (g glossOverrides) check() error {
	if len(g.labelFirst) == 0 {
		return nil
	}
	return fmt.Errorf("gloss-overrides.tsv: a labelled meaning would come first (it must follow a neutral one): %s",
		strings.Join(slices.Sorted(maps.Keys(g.labelFirst)), "; "))
}

// count is how many lines the file applied to a pack.
func (g glossOverrides) count(pack string) int {
	n := 0
	for _, o := range g.lines {
		if o.pack == pack && g.applied[o.line] {
			n++
		}
	}
	return n
}

// report is REPORT.md's line: what applied, and the lines that found
// nothing (the first ten).
func (g glossOverrides) report() string {
	var unapplied []string
	for _, o := range g.lines {
		if !g.applied[o.line] {
			unapplied = append(unapplied, fmt.Sprintf("%s %s %s %s", o.pack, o.key, o.action, o.gloss))
		}
	}
	shown := unapplied[:min(10, len(unapplied))]
	return fmt.Sprintf("- gloss-overrides.tsv: %d lines, %d applied; finding nothing: %d %s\n",
		len(g.lines), len(g.lines)-len(unapplied), len(unapplied), strings.Join(shown, "; "))
}

// glossReviewNote is added to a meaning pack's notice when the file corrected it.
const glossReviewNote = " qinqin removed or corrected a few meanings and added a few missing ones after a review by agents " +
	"acting as native-speaker teachers of Russian, not yet by a person (server/tools/russianpacks/gloss-overrides.tsv)."

// reviewedNotice is a meaning pack's notice once the file corrected it.
func reviewedNotice(notice string) string {
	return strings.Replace(notice, "nothing was rewritten.", "nothing else was rewritten.", 1) + glossReviewNote
}
