// Package lemmaforms is the form index of a language whose words inflect
// beyond what suffix rules can say (Russian: stress shifts, vowel
// alternations, suppletion such as шёл → идти, лучше → хороший; #716): a
// pack of type lemma-forms lists every inflected form with its lemma, the
// lemma's part of speech and the form's grammemes
// (docs/contracts/lemma/README.md, "Form index packs"). The rows are kept in
// SQLite (migration 142), read per lookup by the folded form (Key); nothing
// of a pack is held in memory but the set of languages that have one (Live).
package lemmaforms

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"qinqin/internal/lang"
)

// Type and Format are the pack system's names of a form index pack.
const (
	Type   = "lemma-forms"
	Format = "forms-tsv"
)

// The data files a form index pack may hold, the gzip one read first.
const (
	File   = "forms.tsv"
	FileGz = "forms.tsv.gz"
)

// Limits of a forms-tsv file (README "Form index packs", Limits): a file
// over any of them is refused as a whole.
const (
	MaxFileBytes     = 512 << 20 // the file, uncompressed
	MaxLineBytes     = 1024      // one line without its newline
	MaxRows          = 8_000_000
	MaxLemmas        = 1_000_000 // distinct (lemma, part of speech) pairs
	MaxTagSets       = 4096      // distinct grammeme lists
	MaxFormRunes     = 48        // a form or a lemma: lookup.MaxWordRunes, the longest word a lookup reads
	MaxStressedRunes = 96        // the stressed form, marks included
	MaxPOSRunes      = 32
	MaxTags          = 16 // grammemes of one line
	MaxTagRunes      = 16 // one grammeme
)

// MaxLemmasPerKey bounds one key's answer: the first this many (lemma, part
// of speech) pairs in pack and file order; the others are dropped.
const MaxLemmasPerKey = 16

// Row is one line of a forms-tsv file.
type Row struct {
	// Form is the inflected form as written (ё kept, no stress mark).
	Form string
	// Lemma is the dictionary form, as the dictionary writes its word.
	Lemma string
	// POS is the lemma's part of speech, in the vocabulary of the
	// language's dictionaries (ru: noun, verb, adjective, other).
	POS string
	// Tags are the form's grammemes, in the file's order.
	Tags []string
	// Stressed is the form with its stress marks (U+0301), "" when the
	// line gives none.
	Stressed string
}

// Stats counts what Scan read.
type Stats struct {
	Rows, Lemmas, TagSets int
}

// Key is what a form is stored and looked up by: NFC, lower case, folded as
// the language's profile says (Russian: stress marks stripped, ё as е), so
// еще finds ещё and Стали finds стали.
func Key(language, s string) string {
	return lang.FoldPlain(language, strings.ToLower(norm.NFC.String(s)))
}

// Scan reads a forms-tsv file for language and calls fn with every row in
// file order. A file that breaks a rule or a limit is an error naming the
// line; fn is called only for the rows before it, so a caller that must not
// act on a bad file scans it twice (Import does). fn's error stops the scan
// and is returned as it is.
func Scan(language string, r io.Reader, fn func(Row) error) (Stats, error) {
	var st Stats
	lemmas := map[string]bool{}
	tagSets := map[string]bool{}
	br := bufio.NewReaderSize(io.LimitReader(r, MaxFileBytes+1), 64*1024)
	var read int64
	for line := 1; ; line++ {
		raw, err := br.ReadSlice('\n')
		if errors.Is(err, bufio.ErrBufferFull) {
			return st, fmt.Errorf("line %d: longer than %d bytes", line, MaxLineBytes)
		}
		if err != nil && !errors.Is(err, io.EOF) {
			return st, err
		}
		read += int64(len(raw))
		if read > MaxFileBytes {
			return st, fmt.Errorf("the file is larger than %d MiB", MaxFileBytes>>20)
		}
		if len(raw) == 0 {
			return st, nil
		}
		text, newline := bytes.CutSuffix(raw, []byte("\n"))
		if !newline {
			return st, fmt.Errorf("line %d: the file does not end with a newline", line)
		}
		if len(text) > MaxLineBytes {
			return st, fmt.Errorf("line %d: longer than %d bytes", line, MaxLineBytes)
		}
		row, err := parseLine(language, text)
		if err != nil {
			return st, fmt.Errorf("line %d: %w", line, err)
		}
		st.Rows++
		if st.Rows > MaxRows {
			return st, fmt.Errorf("more than %d lines", MaxRows)
		}
		if lk := row.Lemma + "\t" + row.POS; !lemmas[lk] {
			if len(lemmas) == MaxLemmas {
				return st, fmt.Errorf("line %d: more than %d lemmas", line, MaxLemmas)
			}
			lemmas[lk] = true
		}
		if tk := strings.Join(row.Tags, ","); !tagSets[tk] {
			if len(tagSets) == MaxTagSets {
				return st, fmt.Errorf("line %d: more than %d grammeme lists", line, MaxTagSets)
			}
			tagSets[tk] = true
		}
		st.Lemmas, st.TagSets = len(lemmas), len(tagSets)
		if err := fn(row); err != nil {
			return st, err
		}
	}
}

// parseLine reads one line: form, lemma, part of speech, grammemes and an
// optional stressed form, separated by tabs.
func parseLine(language string, text []byte) (Row, error) {
	if !utf8.Valid(text) {
		return Row{}, errors.New("not UTF-8")
	}
	fields := strings.Split(string(text), "\t")
	if len(fields) != 4 && len(fields) != 5 {
		return Row{}, fmt.Errorf("%d fields, want 4 or 5 (form, lemma, part of speech, grammemes, stressed form)", len(fields))
	}
	r := Row{Form: fields[0], Lemma: fields[1], POS: fields[2]}
	if err := checkWord(language, "form", r.Form); err != nil {
		return Row{}, err
	}
	if err := checkWord(language, "lemma", r.Lemma); err != nil {
		return Row{}, err
	}
	if n := utf8.RuneCountInString(r.POS); n == 0 || n > MaxPOSRunes || strings.ContainsFunc(r.POS, func(c rune) bool {
		return !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-')
	}) {
		return Row{}, fmt.Errorf("part of speech %q: 1 to %d of a-z, 0-9 and -", r.POS, MaxPOSRunes)
	}
	if fields[3] != "" {
		r.Tags = strings.Split(fields[3], ",")
	}
	if len(r.Tags) > MaxTags {
		return Row{}, fmt.Errorf("%d grammemes, at most %d", len(r.Tags), MaxTags)
	}
	for i, t := range r.Tags {
		if n := len(t); n == 0 || n > MaxTagRunes || strings.ContainsFunc(t, func(c rune) bool {
			return !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-')
		}) {
			return Row{}, fmt.Errorf("grammeme %q: 1 to %d of A-Z, a-z, 0-9 and -", t, MaxTagRunes)
		}
		for _, u := range r.Tags[:i] {
			if u == t {
				return Row{}, fmt.Errorf("grammeme %q twice", t)
			}
		}
	}
	if len(fields) == 5 {
		r.Stressed = fields[4]
		switch {
		case r.Stressed == "":
			return Row{}, errors.New("an empty stressed form (leave the field out)")
		case utf8.RuneCountInString(r.Stressed) > MaxStressedRunes:
			return Row{}, fmt.Errorf("stressed form longer than %d code points", MaxStressedRunes)
		case !norm.NFC.IsNormalString(r.Stressed):
			return Row{}, errors.New("stressed form not in NFC")
		case lang.StripReading(language, r.Stressed) != r.Form:
			return Row{}, fmt.Errorf("stressed form %q is not the form %q with stress marks", r.Stressed, r.Form)
		}
	}
	return r, nil
}

// checkWord checks a form or a lemma: 1 to MaxFormRunes code points in NFC,
// letters and combining marks, a hyphen only between two of them, and no
// stress mark in a language that folds them.
func checkWord(language, what, s string) error {
	switch n := utf8.RuneCountInString(s); {
	case n == 0 || n > MaxFormRunes:
		return fmt.Errorf("%s %q: 1 to %d code points", what, s, MaxFormRunes)
	case !norm.NFC.IsNormalString(s):
		return fmt.Errorf("%s %q: not in NFC", what, s)
	}
	rs := []rune(s)
	for i, c := range rs {
		switch {
		case unicode.IsLetter(c) || unicode.Is(unicode.Mn, c):
		case (c == '-' || c == '\u2011') && i > 0 && i < len(rs)-1 && isWordRune(rs[i-1]) && isWordRune(rs[i+1]):
		default:
			return fmt.Errorf("%s %q: only letters, combining marks and a hyphen between two letters", what, s)
		}
	}
	if p := lang.ProfileOf(language); (p.Folds(lang.FoldStress) && lang.StripStress(s) != s) || (p.Folds(lang.FoldAccents) && lang.StripAccents(s) != s) {
		return fmt.Errorf("%s %q: a stress mark (the fifth field holds the stressed form)", what, s)
	}
	return nil
}

func isWordRune(c rune) bool { return unicode.IsLetter(c) || unicode.Is(unicode.Mn, c) }
