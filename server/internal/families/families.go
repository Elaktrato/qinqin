// Package families holds word families (docs/contracts/families/): which
// word of a language is made from which (Fahrer from fahren, учительница
// from учитель), the families-tsv pack file that lists them, and the store
// of installed family packs (registry family_packs, rows family_links).
//
// A pack lists links, not families: one line per word and a word it is
// made from. A word's families are found by walking the links: up to the
// words it comes from that come from nothing (the roots), then down from
// each root to every word made from it (Lookup).
package families

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Type and Format are the pack system's names of a family pack.
const (
	Type   = "families"
	Format = "families-tsv"
)

// Files are the data files a family pack may hold, the gzip one read first.
const (
	File   = "families.tsv"
	FileGz = "families.tsv.gz"
)

// Limits of a families-tsv file (docs/contracts/families/README.md).
const (
	MaxRows      = 1_000_000
	MaxFileBytes = 64 << 20
	MaxWordBytes = 100
)

// Link is one line of a pack: Word is made from From.
type Link struct {
	Word string `json:"word"`
	From string `json:"from"`
}

// Key is the form a word is matched by when its exact spelling is not
// found: lower case, with ё read as е (a Russian dictionary may write
// either), so Essen finds essen's family when no noun Essen is listed.
func Key(word string) string {
	return strings.NewReplacer("ё", "е").Replace(strings.ToLower(word))
}

// ParseLinks reads a families-tsv file: two tab-separated columns per line,
// the word and the word it is made from; blank lines and lines starting
// with # are skipped. A repeated line is kept once. A line that breaks the
// layout (a missing column, an empty or overlong word, a word made from
// itself) is an error naming the line.
func ParseLinks(r io.Reader) ([]Link, error) {
	var (
		out   []Link
		seen  = map[Link]bool{}
		total int
	)
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1<<20)
	line := 0
	for sc.Scan() {
		line++
		text := sc.Text()
		total += len(text) + 1
		if total > MaxFileBytes {
			return nil, fmt.Errorf("more than %d bytes of text", MaxFileBytes)
		}
		if line == 1 {
			text = strings.TrimPrefix(text, "\uFEFF")
		}
		text = strings.TrimSuffix(text, "\r")
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		cols := strings.Split(text, "\t")
		if len(cols) != 2 {
			return nil, fmt.Errorf("line %d: want 2 tab-separated columns, got %d", line, len(cols))
		}
		l := Link{Word: cols[0], From: cols[1]}
		for _, w := range cols {
			if !validWord(w) {
				return nil, fmt.Errorf("line %d: bad word %q", line, w)
			}
		}
		if l.Word == l.From {
			return nil, fmt.Errorf("line %d: %q is made from itself", line, l.Word)
		}
		if seen[l] {
			continue
		}
		if len(out) == MaxRows {
			return nil, fmt.Errorf("line %d: more than %d rows", line, MaxRows)
		}
		seen[l] = true
		out = append(out, l)
	}
	if err := sc.Err(); err != nil {
		if errors.Is(err, bufio.ErrTooLong) {
			return nil, fmt.Errorf("line %d: line too long", line+1)
		}
		return nil, err
	}
	if len(out) == 0 {
		return nil, errors.New("no rows")
	}
	return out, nil
}

// validWord: a word is non-empty, at most MaxWordBytes of valid UTF-8,
// without control characters and without surrounding space.
func validWord(w string) bool {
	return w != "" && len(w) <= MaxWordBytes && utf8.ValidString(w) && strings.IndexFunc(w, unicode.IsControl) < 0 &&
		strings.TrimSpace(w) == w
}

// WriteLinks writes links as a families-tsv file, after a header comment
// naming the columns, in the order given.
func WriteLinks(w io.Writer, links []Link) error {
	bw := bufio.NewWriter(w)
	if _, err := bw.WriteString("# word\tfrom\n"); err != nil {
		return err
	}
	for _, l := range links {
		if !validWord(l.Word) || !validWord(l.From) || l.Word == l.From {
			return fmt.Errorf("families: bad link %q from %q", l.Word, l.From)
		}
		if _, err := fmt.Fprintf(bw, "%s\t%s\n", l.Word, l.From); err != nil {
			return err
		}
	}
	return bw.Flush()
}
