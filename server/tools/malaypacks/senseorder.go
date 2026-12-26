package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

// senseFirst names, per word, the meaning enwiktionary-ms-en lists first when
// Wiktionary's own order starts with a rarer one (buku: "book" before "a lumpy
// joint"; teh: the drink before the plant): the first card and the popup show
// the first meaning. A line is word, the start of the meaning's gloss as the
// extract writes it, and the reviewers' reason (sense-first.tsv, REVIEW-senses.md).
type senseFirst map[string]string

// readSenseFirst reads sense-first.tsv; # starts a comment line.
func readSenseFirst(path string) (senseFirst, error) {
	if path == "" {
		return senseFirst{}, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := senseFirst{}
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) < 2 || cols[0] == "" || strings.TrimSpace(cols[1]) == "" {
			return nil, fmt.Errorf("%s:%d: want word, the start of a gloss and a reason", path, n)
		}
		if _, dup := out[cols[0]]; dup {
			return nil, fmt.Errorf("%s:%d: %s is listed twice", path, n, cols[0])
		}
		out[cols[0]] = cols[1]
	}
	return out, sc.Err()
}

// apply moves the named meaning of word k to the front of ss and reports
// whether one was found.
func (sf senseFirst) apply(k string, ss []sense) bool {
	start, ok := sf[k]
	if !ok {
		return false
	}
	i := slices.IndexFunc(ss, func(s sense) bool { return names(start, s) })
	if i < 0 {
		return false
	}
	s := ss[i]
	copy(ss[1:i+1], ss[:i])
	ss[0] = s
	return true
}

// names reports whether a sense-first line's start names s: the start of
// its gloss, with or without the heading the gloss is grouped under.
func names(start string, s sense) bool {
	return strings.HasPrefix(s.gloss, start) || strings.HasPrefix(s.plain, start)
}

// named reports whether sense-first.tsv names s as word k's first meaning.
func (sf senseFirst) named(k string, s sense) bool {
	start, ok := sf[k]
	return ok && names(start, s)
}
