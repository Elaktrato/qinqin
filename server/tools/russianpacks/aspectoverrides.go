package main

import (
	"bufio"
	_ "embed"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// The aspect partners the teacher review decided (REVIEW.md, "Course follow-ups and aspect partners";
// follow-up of round 5, #721): the word page shows a verb's partner only when
// the pairing is mutual (the first partner lists the verb first in turn), and
// the export's lists leave many frequent verbs without such a pair (ви́деть
// lists зави́деть first, a partner written without its stress, a delimitative
// verb in front). The export is never edited: a line of
// aspect-overrides.tsv replaces a verb's whole list, main partner first, or
// empties it (-) where a learner should be shown none.
//
//go:embed aspect-overrides.tsv
var aspectOverridesTSV string

// aspectFixes are the decided partner lists by the verb's stressed form; an
// empty list is "no partner".
type aspectFixes map[string][]string

// aspectStats counts what the lines did in a build: verbs whose list they
// set, lines whose verb the pack lacks, and partners that are no verb of it.
type aspectStats struct {
	applied  int
	noVerb   []string
	noTarget []string
}

// readAspectOverrides reads the file: comment lines (#) and lines of the
// verb's stressed form, its partners (stressed, ";"-separated, the main
// partner first) or "-", and the reason.
func readAspectOverrides(text string) (aspectFixes, error) {
	fixes := aspectFixes{}
	sc := bufio.NewScanner(strings.NewReader(text))
	n := 0
	for sc.Scan() {
		n++
		line := strings.TrimRight(sc.Text(), "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		c := strings.Split(line, "\t")
		if len(c) != 3 || strings.TrimSpace(c[2]) == "" {
			return nil, fmt.Errorf("aspect-overrides.tsv:%d: want verb, partners (or -) and reason, tab-separated", n)
		}
		verb := c[0]
		if _, dup := fixes[verb]; dup {
			return nil, fmt.Errorf("aspect-overrides.tsv:%d: %q twice", n, verb)
		}
		if !isStressed(verb) {
			return nil, fmt.Errorf("aspect-overrides.tsv:%d: %q is not a stressed Russian form", n, verb)
		}
		list := []string{}
		if c[1] != "-" {
			for _, p := range strings.Split(c[1], ";") {
				if !isStressed(p) {
					return nil, fmt.Errorf("aspect-overrides.tsv:%d: partner %q is not a stressed Russian form", n, p)
				}
				if p == verb || slices.Contains(list, p) {
					return nil, fmt.Errorf("aspect-overrides.tsv:%d: partner %q of %q repeated", n, p, verb)
				}
				list = append(list, p)
			}
		}
		fixes[verb] = list
	}
	return fixes, sc.Err()
}

// isStressed: Russian letters with the stress written as ru-words writes it
// (U+0301 after the vowel, none needed on ё or a word of one vowel).
func isStressed(s string) bool {
	clean, ok := cleanForm(strings.ReplaceAll(s, "\u0301", ""))
	if !ok || clean != plain(s) {
		return false
	}
	return marks(s) == 1 || (marks(s) == 0 && (strings.ContainsRune(s, 'ё') || vowelCount(s) == 1))
}

// apply sets the partner lists of the pack's verbs. A partner must be a verb
// of the pack (its key's stressed form); a line whose verb or partner the pack
// lacks changes nothing and is counted, so the build report shows it.
func (a aspectFixes) apply(lines []dictLine) aspectStats {
	var st aspectStats
	verbs := map[string]int{}
	for i, l := range lines {
		if stress, ok := strings.CutSuffix(l.Key, "|"+posVerb); ok {
			verbs[stress] = i
		}
	}
	for _, verb := range slices.Sorted(maps.Keys(a)) {
		i, ok := verbs[verb]
		if !ok {
			st.noVerb = append(st.noVerb, verb)
			continue
		}
		missing := false
		for _, p := range a[verb] {
			if _, ok := verbs[p]; !ok {
				st.noTarget = append(st.noTarget, verb+" → "+p)
				missing = true
			}
		}
		if missing {
			continue
		}
		var g grammar
		if err := json.Unmarshal([]byte(lines[i].Attrs["grammar"]), &g); err != nil {
			panic(err) // the build wrote it
		}
		g.AspectPartners = a[verb]
		lines[i].Attrs["grammar"] = encode(g)
		st.applied++
	}
	return st
}

// report is the build report's lines for the aspect overrides.
func (s aspectStats) report() string {
	var b strings.Builder
	fmt.Fprintf(&b, "- aspect partner lists from the teacher review: %d (aspect-overrides.tsv)\n", s.applied)
	if len(s.noVerb) > 0 {
		fmt.Fprintf(&b, "  - lines whose verb the pack lacks: %d (%s)\n", len(s.noVerb), strings.Join(atMost(s.noVerb, 10), ", "))
	}
	if len(s.noTarget) > 0 {
		fmt.Fprintf(&b, "  - lines left out, a partner is no verb of the pack: %d (%s)\n", len(s.noTarget), strings.Join(atMost(s.noTarget, 10), ", "))
	}
	return b.String()
}

// atMost is s cut to its first n items.
func atMost(s []string, n int) []string {
	return s[:min(n, len(s))]
}
