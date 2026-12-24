package packkit

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

// GlossLine is one line of a meaning pack's glosses.json (format glosses-json): the word, its word pack key and its
// senses in one language. No reading: the key holds no IPA.
type GlossLine struct {
	Word   string     `json:"word"`
	Key    string     `json:"key"`
	Senses [][]string `json:"senses"`
}

// GlossOverride is one line of a gloss-overrides.tsv (Portuguese #799, Spanish #207): a gloss of a meaning pack
// replaced as written, for the register labels and region warnings Wiktionary leaves out (Portuguese cu's "buttocks;
// arse" unlabelled and first; rapariga's "girl" without its Brazilian warning). The lines come from a teacher review
// (the language's REVIEW.md); the extracts are never edited.
type GlossOverride struct {
	Lang, Key, Gloss, Repl, Reason string
	Line                           int
}

// The gloss-overrides.tsv values that add and remove a meaning. A gloss removed with "-" (#750, #742) goes alone; a
// sense left with no gloss goes, so a misleading first sense can give its place to the everyday one.
const (
	GlossAddFirst = "+"
	GlossAddLast  = "+last"
	GlossRemove   = "-"
)

// ReadGlossOverrides reads a gloss-overrides.tsv: a header line, then the meaning language (en, de or hr), the word's key
// (word|part of speech[|n], as the packs write it), the gloss exactly as the build writes it, its replacement and the
// reason, tab-separated. Lines starting with # are comments. "" reads none. A gloss "+" adds the new gloss as the
// word's first meaning (the lines of one word in file order), "+last" as its last, also to a word with none in the
// language; a new gloss "-" removes the gloss (a sense left with none goes, and the word's line with its last one). A
// meaning moved is removed, then added where it belongs. The other lines apply in file order, each to a gloss the
// extract wrote (#750: a replacement is final, so two lines can swap senses).
func ReadGlossOverrides(path string) ([]GlossOverride, error) {
	if path == "" {
		return nil, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	ov, err := ParseGlossOverrides(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return ov, nil
}

// ParseGlossOverrides reads the lines of a gloss-overrides.tsv (ReadGlossOverrides).
func ParseGlossOverrides(r io.Reader) ([]GlossOverride, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 1<<16), 1<<16)
	var out []GlossOverride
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
		if f[0] != "en" && f[0] != "de" && f[0] != "hr" {
			return nil, fmt.Errorf("line %d: language %q, want en, de or hr", n, f[0])
		}
		if f[2] == f[3] {
			return nil, fmt.Errorf("line %d: the new gloss is the old one", n)
		}
		if strings.HasPrefix(f[2], "+") && (f[2] != GlossAddFirst && f[2] != GlossAddLast || f[3] == GlossRemove) {
			return nil, fmt.Errorf("line %d: the gloss %q: want + or +last, and a new gloss to add", n, f[2])
		}
		if len([]rune(f[3])) > 300 {
			return nil, fmt.Errorf("line %d: the new gloss is longer than 300 characters", n)
		}
		out = append(out, GlossOverride{Lang: f[0], Key: f[1], Gloss: f[2], Repl: f[3], Reason: f[4], Line: n})
	}
	return out, sc.Err()
}

// ApplyGlossOverrides replaces, in the meaning lines of language lang, each listed gloss of the listed key, in file
// order (a replacement is final: a later line matches only a gloss the extract wrote), removes the glosses whose new
// gloss is "-", then adds the "+" and "+last" lines' glosses (a gloss the word has already moves). words names the
// word pack's keys and their words: a key with no line in the language gets one. It returns the lines, how many
// override lines applied and the lines that found no gloss or no key (the extract changed: read and update the file).
func ApplyGlossOverrides(lines []GlossLine, lang string, ovs []GlossOverride, words map[string]string) (_ []GlossLine, applied int, missed []string) {
	byKey := map[string]int{}
	for i, l := range lines {
		byKey[l.Key] = i
	}
	miss := func(o GlossOverride) {
		missed = append(missed, fmt.Sprintf("line %d: %s %s %q", o.Line, o.Lang, o.Key, o.Gloss))
	}
	// replaced marks the glosses a line already rewrote, so that a swap of two senses does not undo itself.
	type pos struct{ line, sense, gloss int }
	replaced := map[pos]bool{}
	removed := map[int]bool{}
	for _, o := range ovs {
		if o.Lang != lang || o.Gloss == GlossAddFirst || o.Gloss == GlossAddLast {
			continue
		}
		found := false
		if i, ok := byKey[o.Key]; ok {
			for si, s := range lines[i].Senses {
				for j, g := range s {
					if g == o.Gloss && !replaced[pos{i, si, j}] {
						s[j] = o.Repl
						replaced[pos{i, si, j}] = true
						found = true
						if o.Repl == GlossRemove {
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
			if s = slices.DeleteFunc(s, func(g string) bool { return g == GlossRemove }); len(s) > 0 {
				senses = append(senses, s)
			}
		}
		lines[i].Senses = senses
	}
	added := map[string]int{}
	for _, o := range ovs {
		if o.Lang != lang || o.Gloss != GlossAddFirst && o.Gloss != GlossAddLast {
			continue
		}
		i, ok := byKey[o.Key]
		if !ok {
			word, known := words[o.Key]
			if !known {
				miss(o)
				continue
			}
			lines = append(lines, GlossLine{Word: word, Key: o.Key})
			i = len(lines) - 1
			byKey[o.Key] = i
		}
		l := &lines[i]
		l.Senses = slices.DeleteFunc(l.Senses, func(s []string) bool { return slices.Contains(s, o.Repl) })
		if o.Gloss == GlossAddLast {
			l.Senses = append(l.Senses, []string{o.Repl})
		} else {
			at := min(added[o.Key], len(l.Senses))
			l.Senses = slices.Insert(l.Senses, at, []string{o.Repl})
			added[o.Key]++
		}
		applied++
	}
	// A word all of whose glosses went keeps no line (Portuguese reis, fill review G1059).
	lines = slices.DeleteFunc(lines, func(l GlossLine) bool { return len(l.Senses) == 0 })
	return lines, applied, missed
}

// GlossOverridesReport is the REPORT.md section of the gloss overrides; issue names the review ("#799").
func GlossOverridesReport(issue string, applied map[string]int, missed []string) string {
	var b strings.Builder
	hr := ""
	if n, ok := applied["hr"]; ok {
		hr = fmt.Sprintf(", hr %d", n) // a pack with Croatian meanings (English)
	}
	fmt.Fprintf(&b, "\n## Gloss overrides (gloss-overrides.tsv, %s)\n\n- applied: en %d, de %d%s; finding no gloss: %d\n", issue, applied["en"], applied["de"], hr, len(missed))
	for _, m := range missed {
		fmt.Fprintf(&b, "  - %s\n", m)
	}
	return b.String()
}
