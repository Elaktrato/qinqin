package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// overrides are the corrections the teacher review decided
// (stress-overrides.tsv, REVIEW.md): the export's text is never edited; the
// build reads its fixes from this file.
type overrides struct {
	stress map[string]stressFix // part of speech + tab + the export's accented form
	remove map[string]string    // the same key -> the reason the word is left out
	pos    posFixes             // the same key -> the decided part of speech (posoverrides.go)
}

type stressFix struct {
	written, stress string
}

// readOverrides reads stress-overrides.tsv: comment lines (#) and lines of
// part of speech, the export's accented form, the corrected stressed form in
// the export's notation (an apostrophe after the stressed vowel; ё written
// out) or "-" (the word is left out of the pack), and the reason. A
// corrected form must spell the same word (letter case, and е for ё, aside).
func readOverrides(path string) (overrides, error) {
	ov := overrides{stress: map[string]stressFix{}, remove: map[string]string{}, pos: posFixes{}}
	if path == "" {
		return ov, nil
	}
	posPath, err := posOverridesPath(path)
	if err != nil {
		return ov, err
	}
	if ov.pos, err = readPosOverrides(posPath); err != nil {
		return ov, err
	}
	f, err := os.Open(path)
	if err != nil {
		return ov, err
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
		cols := strings.Split(line, "\t")
		if len(cols) != 4 || strings.TrimSpace(cols[3]) == "" {
			return ov, fmt.Errorf("%s:%d: want part of speech, accented form, corrected form and reason, tab-separated", path, n)
		}
		pos, accented, fixed := cols[0], cols[1], cols[2]
		if pos != posNoun && pos != posVerb && pos != posAdjective && pos != posOther {
			return ov, fmt.Errorf("%s:%d: part of speech %q", path, n, pos)
		}
		key := pos + "\t" + accented
		if _, dup := ov.stress[key]; dup {
			return ov, fmt.Errorf("%s:%d: %s %q twice", path, n, pos, accented)
		}
		if _, dup := ov.remove[key]; dup {
			return ov, fmt.Errorf("%s:%d: %s %q twice", path, n, pos, accented)
		}
		if fixed == "-" {
			ov.remove[key] = cols[3]
			continue
		}
		clean, ok := cleanForm(fixed)
		if !ok {
			return ov, fmt.Errorf("%s:%d: %q is not Russian letters", path, n, fixed)
		}
		stress := stressed(clean, &stressStats{})
		srcClean, ok := cleanForm(accented)
		if !ok || fold(plain(stressed(srcClean, &stressStats{}))) != fold(plain(stress)) {
			return ov, fmt.Errorf("%s:%d: %q and %q are not the same word", path, n, accented, fixed)
		}
		ov.stress[key] = stressFix{written: plain(stress), stress: stress}
	}
	return ov, sc.Err()
}

// fold lowers a form and reads ё as е, to compare spellings of one word.
func fold(s string) string {
	return strings.NewReplacer("ё", "е", "Ё", "е").Replace(strings.ToLower(s))
}
