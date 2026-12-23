package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

// glossOverride is one line of gloss-overrides.tsv (#799): a gloss of a meaning pack replaced as written, for the
// register labels and region warnings Wiktionary leaves out (cu's "buttocks; arse" unlabelled and first; rapariga's
// "girl" without its Brazilian warning). Reviewed by agents acting as native European Portuguese teachers and an
// adjudicator (REVIEW.md); the extracts are never edited.
type glossOverride struct {
	lang, key, gloss, repl, reason string
	line                           int
}

// readGlossOverrides reads gloss-overrides.tsv: a header line, then the meaning language (en or de), the word's key
// (word|part of speech[|n], as the packs write it), the gloss exactly as the build writes it, its replacement and the
// reason, tab-separated. Lines starting with # are comments. "" reads none. A gloss "+" adds the new gloss as the
// word's first meaning (the lines of one word in file order), "+last" as its last, also to a word with none in the
// language; a new gloss "-" removes the gloss (a sense left with none goes, and the word's line with its last one). A
// meaning moved is removed, then added where it belongs. The other lines apply in file order, each to a gloss the
// extract wrote (#750: a replacement is final, so two lines can swap senses).
func readGlossOverrides(path string) ([]glossOverride, error) {
	if path == "" {
		return nil, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	ov, err := parseGlossOverrides(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return ov, nil
}

func parseGlossOverrides(r io.Reader) ([]glossOverride, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 1<<16), 1<<16)
	var out []glossOverride
	header := false
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimRight(sc.Text(), "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if !header {
			if line != "lang\tkey\tgloss\tnew\treason" {
				return nil, fmt.Errorf("line %d: want the header lang, key, gloss, new, reason", n)
			}
			header = true
			continue
		}
		if len(f) != 5 || slices.Contains(f, "") {
			return nil, fmt.Errorf("line %d: want five non-empty fields", n)
		}
		if f[0] != "en" && f[0] != "de" {
			return nil, fmt.Errorf("line %d: language %q, want en or de", n, f[0])
		}
		if f[2] == f[3] {
			return nil, fmt.Errorf("line %d: the new gloss is the old one", n)
		}
		if strings.HasPrefix(f[2], "+") && (f[2] != addFirst && f[2] != addLast || f[3] == removeGloss) {
			return nil, fmt.Errorf("line %d: the gloss %q: want + or +last, and a new gloss to add", n, f[2])
		}
		if len([]rune(f[3])) > 300 {
			return nil, fmt.Errorf("line %d: the new gloss is longer than 300 characters", n)
		}
		out = append(out, glossOverride{lang: f[0], key: f[1], gloss: f[2], repl: f[3], reason: f[4], line: n})
	}
	return out, sc.Err()
}

// The gloss-overrides.tsv values that add and remove a meaning. A gloss removed with "-" (#750, #742) goes alone; a
// sense left with no gloss goes, so a misleading first sense can give its place to the everyday one.
const (
	addFirst    = "+"
	addLast     = "+last"
	removeGloss = "-"
)

// applyGlossOverrides replaces, in the meaning lines of language lang, each listed gloss of the listed key, in file
// order (a replacement is final: a later line matches only a gloss the extract wrote), removes the glosses whose new
// gloss is "-", then adds the "+" and "+last" lines' glosses (a gloss the word has already moves). words names
// pt-words' keys and their words: a key with no line in the language gets one. It returns the lines, how many
// override lines applied and the lines that found no gloss or no key (the extract changed: read and update the file).
func applyGlossOverrides(lines []glossLine, lang string, ovs []glossOverride, words map[string]string) (_ []glossLine, applied int, missed []string) {
	byKey := map[string]int{}
	for i, l := range lines {
		byKey[l.Key] = i
	}
	miss := func(o glossOverride) {
		missed = append(missed, fmt.Sprintf("line %d: %s %s %q", o.line, o.lang, o.key, o.gloss))
	}
	// replaced marks the glosses a line already rewrote, so that a swap of two senses does not undo itself.
	type pos struct{ line, sense, gloss int }
	replaced := map[pos]bool{}
	removed := map[int]bool{}
	for _, o := range ovs {
		if o.lang != lang || o.gloss == addFirst || o.gloss == addLast {
			continue
		}
		found := false
		if i, ok := byKey[o.key]; ok {
			for si, s := range lines[i].Senses {
				for j, g := range s {
					if g == o.gloss && !replaced[pos{i, si, j}] {
						s[j] = o.repl
						replaced[pos{i, si, j}] = true
						found = true
						if o.repl == removeGloss {
							removed[i] = true
						}
					}
				}
			}
		}
		if found {
			applied++
		} else {
			miss(o)
		}
	}
	for i := range removed {
		var senses [][]string
		for _, s := range lines[i].Senses {
			if s = slices.DeleteFunc(s, func(g string) bool { return g == removeGloss }); len(s) > 0 {
				senses = append(senses, s)
			}
		}
		lines[i].Senses = senses
	}
	added := map[string]int{}
	for _, o := range ovs {
		if o.lang != lang || o.gloss != addFirst && o.gloss != addLast {
			continue
		}
		i, ok := byKey[o.key]
		if !ok {
			word, known := words[o.key]
			if !known {
				miss(o)
				continue
			}
			lines = append(lines, glossLine{Word: word, Key: o.key})
			i = len(lines) - 1
			byKey[o.key] = i
		}
		l := &lines[i]
		l.Senses = slices.DeleteFunc(l.Senses, func(s []string) bool { return slices.Contains(s, o.repl) })
		if o.gloss == addLast {
			l.Senses = append(l.Senses, []string{o.repl})
		} else {
			at := min(added[o.key], len(l.Senses))
			l.Senses = slices.Insert(l.Senses, at, []string{o.repl})
			added[o.key]++
		}
		applied++
	}
	// A word all of whose glosses went keeps no line (reis, fill review G1059).
	lines = slices.DeleteFunc(lines, func(l glossLine) bool { return len(l.Senses) == 0 })
	return lines, applied, missed
}

// glossOverridesReport is the REPORT.md section of the gloss overrides.
func glossOverridesReport(applied map[string]int, missed []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\n## Gloss overrides (gloss-overrides.tsv, #799)\n\n- applied: en %d, de %d; finding no gloss: %d\n", applied["en"], applied["de"], len(missed))
	for _, m := range missed {
		fmt.Fprintf(&b, "  - %s\n", m)
	}
	return b.String()
}
