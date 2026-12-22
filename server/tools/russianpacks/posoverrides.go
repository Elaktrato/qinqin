package main

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
)

// The part-of-speech corrections the teacher review decided (#842,
// pos-overrides.tsv beside stress-overrides.tsv, REVIEW.md): OpenRussian's
// export files some words under the wrong part of speech (adverbs in
// adjectives.csv, nouns and names in others.csv). The export is never
// edited: the build moves such a word to the decided part of speech, with
// the gender and animacy of a noun or the aspect of a verb the review gave
// (the export has no columns for them in the word's file). A moved word gets
// no inflection table, since its file has none of the decided part of
// speech's.

// posFileName is the file's name; the build reads it from the folder of the
// stress overrides (--overrides), when it is there.
const posFileName = "pos-overrides.tsv"

// posFix is one correction: the decided part of speech and the export
// columns it sets (gender, animate, pl_only, aspect).
type posFix struct {
	pos  string
	cols map[string]string
}

// posFixes are the corrections by the export's part of speech + tab + its
// accented form (the key stress-overrides.tsv uses).
type posFixes map[string]posFix

// posOverridesPath is pos-overrides.tsv beside the stress overrides, or ""
// when there are none or no such file.
func posOverridesPath(stressPath string) (string, error) {
	if stressPath == "" {
		return "", nil
	}
	p := filepath.Join(filepath.Dir(stressPath), posFileName)
	if _, err := os.Stat(p); errors.Is(err, fs.ErrNotExist) {
		return "", nil
	} else if err != nil {
		return "", err
	}
	return p, nil
}

// readPosOverrides reads pos-overrides.tsv: comment lines (#) and lines of
// the export's part of speech, its accented form, the decided part of
// speech, the grammar and the reason. The grammar is "-" for an adjective or
// other word, gender=<m|f|n|common|->,animate=<1|0> for a noun (- for a
// plural-only noun) and aspect=<impf|perf|both> for a verb.
func readPosOverrides(path string) (posFixes, error) {
	fixes := posFixes{}
	if path == "" {
		return fixes, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	n := 0
	for sc.Scan() {
		n++
		line := strings.TrimRight(sc.Text(), "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		c := strings.Split(line, "\t")
		if len(c) != 5 || strings.TrimSpace(c[4]) == "" {
			return nil, fmt.Errorf("%s:%d: want part of speech, accented form, decided part of speech, grammar and reason, tab-separated", path, n)
		}
		for _, p := range []string{c[0], c[2]} {
			if p != posNoun && p != posVerb && p != posAdjective && p != posOther {
				return nil, fmt.Errorf("%s:%d: part of speech %q", path, n, p)
			}
		}
		if c[0] == c[2] {
			return nil, fmt.Errorf("%s:%d: %q is already a %s", path, n, c[1], c[0])
		}
		cols, err := posColumns(c[2], c[3])
		if err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, n, err)
		}
		key := c[0] + "\t" + c[1]
		if _, dup := fixes[key]; dup {
			return nil, fmt.Errorf("%s:%d: %s %q twice", path, n, c[0], c[1])
		}
		fixes[key] = posFix{pos: c[2], cols: cols}
	}
	return fixes, sc.Err()
}

// posColumns are the export columns a grammar sets, in the export's values.
func posColumns(pos, grammar string) (map[string]string, error) {
	if pos != posNoun && pos != posVerb {
		if grammar != "-" {
			return nil, fmt.Errorf("a %s takes no grammar (%q)", pos, grammar)
		}
		return nil, nil
	}
	got := map[string]string{}
	for _, kv := range strings.Split(grammar, ",") {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			return nil, fmt.Errorf("grammar %q: want name=value pairs", grammar)
		}
		got[k] = v
	}
	cols := map[string]string{}
	if pos == posVerb {
		a, ok := map[string]string{"impf": "imperfective", "perf": "perfective", "both": "both"}[got["aspect"]]
		if !ok || len(got) != 1 {
			return nil, fmt.Errorf("a verb's grammar is aspect=<impf|perf|both>, not %q", grammar)
		}
		cols["aspect"] = a
		return cols, nil
	}
	g, ok := map[string]string{"m": "m", "f": "f", "n": "n", "common": "both", "-": ""}[got["gender"]]
	if !ok || len(got) != 2 || (got["animate"] != "1" && got["animate"] != "0") {
		return nil, fmt.Errorf("a noun's grammar is gender=<m|f|n|common|->,animate=<1|0>, not %q", grammar)
	}
	cols["gender"], cols["animate"] = g, got["animate"]
	if g == "" {
		cols["pl_only"] = "1"
	}
	return cols, nil
}

// apply is the row moved to its decided part of speech, or the row as it is.
func (p posFixes) apply(r row, accented string) (row, bool) {
	fix, ok := p[r.pos+"\t"+accented]
	if !ok {
		return r, false
	}
	col := maps.Clone(r.col)
	maps.Copy(col, fix.cols)
	return row{pos: fix.pos, line: r.line, col: col}, true
}
