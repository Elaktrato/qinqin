// Package collocations holds the words that go together (docs/contracts/collocations/): a word's typical partners
// in short phrases (eine Entscheidung treffen, 打电话, 電話を切る), the collocations-tsv pack file that lists them,
// and the store of installed collocation packs (registry collocation_packs, rows collocations).
//
// A pack lists one phrase per line under the word it belongs to, with the part of the phrase that is the word's
// partner (treffen in eine Entscheidung treffen): an entry page shows the phrases of its headword, and the
// collocation drill hides the partner and asks for it among others.
package collocations

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Type and Format are the pack system's names of a collocation pack.
const (
	Type   = "collocations"
	Format = "collocations-tsv"
)

// Files are the data files a collocation pack may hold, the gzip one read first.
const (
	File   = "collocations.tsv"
	FileGz = "collocations.tsv.gz"
)

// Limits of a collocations-tsv file (docs/contracts/collocations/README.md).
const (
	MaxRows        = 1_000_000
	MaxWordRows    = 1000 // phrases of one word: the largest real list (de machen) has under 400
	MaxFileBytes   = 64 << 20
	MaxWordBytes   = 100
	MaxPhraseBytes = 200
	MaxNoteBytes   = 300
)

// Row is one line of a pack: Phrase is a typical phrase of Word, Partner the part of Phrase that goes with the word
// (written in Phrase exactly as here), Reading the phrase's reading (pinyin, kana; may be empty) and Meaning what it
// means in English (may be empty).
type Row struct {
	Word    string `json:"word"`
	Phrase  string `json:"phrase"`
	Partner string `json:"partner"`
	Reading string `json:"reading"`
	Meaning string `json:"meaning"`
}

// Key is the form a word is matched by when its exact spelling is not found: lower case, with ё read as е.
func Key(word string) string {
	return strings.NewReplacer("ё", "е").Replace(strings.ToLower(word))
}

// ParseRows reads a collocations-tsv file: five tab-separated columns per line (word, phrase, partner, reading,
// meaning); blank lines and lines starting with # are skipped. A repeated word and phrase is kept once (the first
// line). A line that breaks the layout (a missing column, an empty or overlong text, a partner the phrase does not
// contain, a phrase that is only its word or only its partner) is an error naming the line.
func ParseRows(r io.Reader) ([]Row, error) {
	type key struct{ word, phrase string }
	var (
		out   []Row
		seen  = map[key]bool{}
		per   = map[string]int{}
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
		if len(cols) != 5 {
			return nil, fmt.Errorf("line %d: want 5 tab-separated columns, got %d", line, len(cols))
		}
		row := Row{Word: cols[0], Phrase: cols[1], Partner: cols[2], Reading: cols[3], Meaning: cols[4]}
		if err := row.Check(); err != nil {
			return nil, fmt.Errorf("line %d: %v", line, err)
		}
		k := key{row.Word, row.Phrase}
		if seen[k] {
			continue
		}
		if len(out) == MaxRows {
			return nil, fmt.Errorf("line %d: more than %d rows", line, MaxRows)
		}
		if per[row.Word] == MaxWordRows {
			return nil, fmt.Errorf("line %d: more than %d phrases of %q", line, MaxWordRows, row.Word)
		}
		per[row.Word]++
		seen[k] = true
		out = append(out, row)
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

// Check is a row's layout rule (ParseRows).
func (r Row) Check() error {
	switch {
	case !validText(r.Word, MaxWordBytes, false):
		return fmt.Errorf("bad word %q", r.Word)
	case !validText(r.Phrase, MaxPhraseBytes, false):
		return fmt.Errorf("bad phrase %q", r.Phrase)
	case !validText(r.Partner, MaxWordBytes, false):
		return fmt.Errorf("bad partner %q", r.Partner)
	case !validText(r.Reading, MaxPhraseBytes, true):
		return fmt.Errorf("bad reading %q", r.Reading)
	case !validText(r.Meaning, MaxNoteBytes, true):
		return fmt.Errorf("bad meaning %q", r.Meaning)
	case !strings.Contains(r.Phrase, r.Partner):
		return fmt.Errorf("the phrase %q does not contain its partner %q", r.Phrase, r.Partner)
	case r.Phrase == r.Partner || r.Phrase == r.Word || r.Partner == r.Word:
		return fmt.Errorf("the phrase %q is no word with a partner", r.Phrase)
	}
	return nil
}

// validText: at most max bytes of valid UTF-8, without control characters and without surrounding space; empty
// only when allowed.
func validText(s string, max int, emptyOK bool) bool {
	if s == "" {
		return emptyOK
	}
	return len(s) <= max && utf8.ValidString(s) && strings.IndexFunc(s, unicode.IsControl) < 0 && strings.TrimSpace(s) == s
}

// WriteRows writes rows as a collocations-tsv file, after a header comment naming the columns, in the order given.
func WriteRows(w io.Writer, rows []Row) error {
	bw := bufio.NewWriter(w)
	if _, err := bw.WriteString("# word\tphrase\tpartner\treading\tmeaning\n"); err != nil {
		return err
	}
	for _, r := range rows {
		if err := r.Check(); err != nil {
			return fmt.Errorf("collocations: %v", err)
		}
		if _, err := fmt.Fprintf(bw, "%s\t%s\t%s\t%s\t%s\n", r.Word, r.Phrase, r.Partner, r.Reading, r.Meaning); err != nil {
			return err
		}
	}
	return bw.Flush()
}
