package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// The files of the OpenRussian export (github.com/Badestrand/russian-dictionary):
// tab-separated, a header line, one word per line, in the order of
// OpenRussian's own word list (frequent words first).
var sourceFiles = []struct {
	name, pos string
}{
	{"nouns.csv", posNoun},
	{"verbs.csv", posVerb},
	{"adjectives.csv", posAdjective},
	{"others.csv", posOther},
}

// Parts of speech, as the export's files sort them: others.csv holds every
// word that is not a noun, verb or adjective (pronouns, adverbs,
// prepositions, conjunctions, particles, numerals, phrases).
const (
	posNoun      = "noun"
	posVerb      = "verb"
	posAdjective = "adjective"
	posOther     = "other"
)

// sourceLicence is how the export's LICENSE file starts: the build refuses
// a clone whose licence reads otherwise (licensing first).
const sourceLicence = "Attribution-ShareAlike 4.0 International"

// Limits of the reader: an export line and the whole of one file.
const (
	maxLineBytes = 64 << 10
	maxFileBytes = 64 << 20
)

// row is one line of an export file: its columns by header name.
type row struct {
	pos  string
	line int // 1-based line in its file, for messages
	col  map[string]string
}

func (r row) get(name string) string { return strings.TrimSpace(r.col[name]) }

// readStats counts what the reader met.
type readStats struct {
	lines      map[string]int // per part of speech
	extraTabs  int            // lines with more fields than the header: the extra ones joined to the last column
	shortLines int            // lines with fewer fields than the header: the missing ones empty
}

// checkLicence reads the clone's LICENSE and refuses anything but CC BY-SA 4.0.
func checkLicence(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "LICENSE"))
	if err != nil {
		return fmt.Errorf("the OpenRussian clone has no LICENSE: %w", err)
	}
	if !strings.HasPrefix(strings.TrimSpace(string(b)), sourceLicence) {
		return fmt.Errorf("%s/LICENSE does not start with %q: read the licence again before building", dir, sourceLicence)
	}
	return nil
}

// readExport reads the four files of the export in dir, in file order.
func readExport(dir string) ([]row, readStats, error) {
	st := readStats{lines: map[string]int{}}
	if err := checkLicence(dir); err != nil {
		return nil, st, err
	}
	var out []row
	for _, f := range sourceFiles {
		rows, err := readFile(filepath.Join(dir, f.name), f.pos, &st)
		if err != nil {
			return nil, st, err
		}
		out = append(out, rows...)
	}
	return out, st, nil
}

func readFile(path, pos string, st *readStats) ([]row, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.Size() > maxFileBytes {
		return nil, fmt.Errorf("%s: %d bytes, more than %d", path, info.Size(), maxFileBytes)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64<<10), maxLineBytes)
	var header []string
	var out []row
	n := 0
	for sc.Scan() {
		n++
		line := strings.TrimSuffix(strings.TrimPrefix(sc.Text(), "\ufeff"), "\r")
		fields := strings.Split(line, "\t")
		if header == nil {
			header = fields
			if len(header) < 4 || header[0] != "bare" || header[1] != "accented" {
				return nil, fmt.Errorf("%s: the header %q is not the export's (bare, accented, ...)", path, line)
			}
			continue
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		if len(fields) > len(header) {
			st.extraTabs++
			last := len(header) - 1
			fields = append(fields[:last], strings.Join(fields[last:], " "))
		}
		if len(fields) < len(header) {
			st.shortLines++
		}
		r := row{pos: pos, line: n, col: make(map[string]string, len(header))}
		for i, h := range header {
			if i < len(fields) {
				r.col[h] = fields[i]
			}
		}
		out = append(out, r)
		st.lines[pos]++
	}
	if err := sc.Err(); err != nil {
		if errors.Is(err, bufio.ErrTooLong) {
			return nil, fmt.Errorf("%s: line %d is longer than %d bytes", path, n+1, maxLineBytes)
		}
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if header == nil {
		return nil, fmt.Errorf("%s: empty", path)
	}
	return out, nil
}
