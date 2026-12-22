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
// reason, tab-separated. Lines starting with # are comments. "" reads none.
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
		if len([]rune(f[3])) > 300 {
			return nil, fmt.Errorf("line %d: the new gloss is longer than 300 characters", n)
		}
		out = append(out, glossOverride{lang: f[0], key: f[1], gloss: f[2], repl: f[3], reason: f[4], line: n})
	}
	return out, sc.Err()
}

// dropGloss is the new gloss that removes a gloss (#750): a misleading first sense gives its place to the everyday one
// by being rewritten as it and the rest of its glosses dropped. A sense left with no gloss is dropped.
const dropGloss = "-"

// applyGlossOverrides replaces, in the meaning lines of language lang, each listed gloss of the listed key, in file
// order (a replacement is final: a later line matches only a gloss the extract wrote), and drops a gloss replaced by
// dropGloss. It returns how many lines applied and the lines that found no gloss (the extract changed: read and update
// the file).
func applyGlossOverrides(lines []glossLine, lang string, ovs []glossOverride) (applied int, missed []string) {
	byKey := map[string]int{}
	for i, l := range lines {
		byKey[l.Key] = i
	}
	// replaced marks the glosses a line already rewrote, so that a swap of two senses does not undo itself.
	type pos struct{ line, sense, gloss int }
	replaced := map[pos]bool{}
	dropped := map[int]bool{}
	for _, o := range ovs {
		if o.lang != lang {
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
						if o.repl == dropGloss {
							dropped[i] = true
						}
					}
				}
			}
		}
		if found {
			applied++
		} else {
			missed = append(missed, fmt.Sprintf("line %d: %s %s %q", o.line, o.lang, o.key, o.gloss))
		}
	}
	for i := range dropped {
		var senses [][]string
		for _, s := range lines[i].Senses {
			var kept []string
			for _, g := range s {
				if g != dropGloss {
					kept = append(kept, g)
				}
			}
			if len(kept) > 0 {
				senses = append(senses, kept)
			}
		}
		lines[i].Senses = senses
	}
	return applied, missed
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
