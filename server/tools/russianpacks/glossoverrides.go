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
// edited, but a meaning that must not reach learners (a vulgar gloss on a
// neutral word, a word in another language, a gloss of another word), a
// missing core meaning or a rare sense in front is corrected here, per pack
// and entry key, and the build applies the lines to the pack's lines before
// it writes them.
//
//go:embed gloss-overrides.tsv
var glossOverridesTSV string

// The actions of a gloss-overrides.tsv line.
const (
	glossRemove  = "remove"  // drop the gloss; a sense left empty, and a word left without senses, go
	glossReplace = "replace" // put the new text in the gloss's place
	glossAdd     = "add"     // add a sense of the new glosses (separated by " ; ") at the end
	glossFirst   = "first"   // move the sense that holds the gloss to the front
)

// glossOverride is one line: the pack, the entry key, the action, the
// gloss it acts on and the new text.
type glossOverride struct {
	pack, key, action, gloss, value string
	line                            int
}

type glossOverrides struct {
	lines   []glossOverride
	applied map[int]bool
}

// readGlossOverrides reads the file: comment lines (#) and lines of pack id,
// ru-words key, action, gloss (- for add), new text (- for remove and first)
// and the reason, tab-separated.
func readGlossOverrides(src string) (glossOverrides, error) {
	g := glossOverrides{applied: map[int]bool{}}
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
		case glossAdd:
			if o.gloss != "-" || len(splitAdded(o.value)) == 0 {
				return g, fmt.Errorf("gloss-overrides.tsv:%d: add takes - as the gloss and the new glosses", n)
			}
		default:
			return g, fmt.Errorf("gloss-overrides.tsv:%d: unknown action %q (remove, replace, add or first)", n, o.action)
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
			moved := l.Senses[si]
			l.Senses = slices.Insert(slices.Delete(l.Senses, si, si+1), 0, moved)
		}
		return true
	}
	return false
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
