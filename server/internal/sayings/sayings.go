// Package sayings holds the sayings and idioms of a language
// (docs/contracts/sayings/): Chinese chengyu (画蛇添足), Japanese
// yojijukugo (一石二鳥), proverbs and idioms (nicht die Bohne), each with
// its reading, what it says word for word, what it means and an example;
// the sayings-jsonl pack file that lists them, and the store of installed
// saying packs (registry saying_packs, rows sayings).
package sayings

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// Type and Format are the pack system's names of a saying pack.
const (
	Type   = "sayings"
	Format = "sayings-jsonl"
)

// Files are the data files a saying pack may hold, the gzip one read first.
const (
	File   = "sayings.jsonl"
	FileGz = "sayings.jsonl.gz"
)

// The kinds of saying, in the order a list offers them.
const (
	KindChengyu    = "chengyu"    // a Chinese four-character idiom (成语)
	KindYojijukugo = "yojijukugo" // a Japanese four-character compound (四字熟語)
	KindProverb    = "proverb"    // a whole sentence of folk wisdom
	KindIdiom      = "idiom"      // a fixed phrase whose meaning is not its words'
)

// Kinds is every kind, in the order a list offers them.
var Kinds = []string{KindChengyu, KindYojijukugo, KindProverb, KindIdiom}

// Limits of a sayings-jsonl file (docs/contracts/sayings/README.md).
const (
	MaxRows         = 50_000
	MaxFileBytes    = 64 << 20
	MaxLineBytes    = 16 << 10
	MaxTextBytes    = 300
	MaxVariants     = 6
	MaxMeanings     = 8
	MaxMeaningBytes = 500
	MaxExamples     = 3
	MaxExampleBytes = 600
	MaxLiteralBytes = 300
	MaxOriginBytes  = 1500
)

// Example is a sentence using the saying, with its translation when the
// source gives one.
type Example struct {
	Text        string `json:"text"`
	Translation string `json:"translation,omitempty"`
}

// Saying is one line of a pack.
type Saying struct {
	// Text is the saying as the dictionary writes it (simplified Chinese
	// for zh).
	Text string `json:"text"`
	// Variants are its other spellings (the traditional form, an older
	// spelling), matched like Text.
	Variants []string `json:"variants,omitempty"`
	// Reading is its pronunciation where the script does not show it:
	// pinyin, kana, a romanisation; "" for alphabetic languages.
	Reading string `json:"reading,omitempty"`
	Kind    string `json:"kind"`
	// Literal is what it says word for word ("one stone, two birds"), ""
	// when the source does not say.
	Literal string `json:"literal,omitempty"`
	// Meanings are what it means, in English, the main one first.
	Meanings []string  `json:"meanings"`
	Examples []Example `json:"examples,omitempty"`
	// Origin is where it comes from (a story, a book), "" when unknown.
	Origin string `json:"origin,omitempty"`
	// Rude marks a vulgar or offensive saying, which a list shows last and
	// labelled.
	Rude bool `json:"rude,omitempty"`
}

// Key is the form a saying is matched and searched by: lower case, ё read
// as е, the apostrophes and dashes of the source folded to ASCII.
func Key(s string) string {
	return keyFolds.Replace(strings.ToLower(s))
}

var keyFolds = strings.NewReplacer("ё", "е", "’", "'", "‘", "'", "–", "-", "—", "-")

// Fold is Key without the accents and tone marks of letters in the Latin,
// Greek and Cyrillic alphabets (huàlóng is hualong, ausschütten ausschutten,
// глаго́л глагол), the form a search also matches by. Kana keep their
// voicing marks and hangul its syllables.
func Fold(s string) string {
	d := norm.NFD.String(Key(s))
	var b strings.Builder
	var base rune
	for _, r := range d {
		if unicode.Is(unicode.Mn, r) && base < 0x0530 {
			continue
		}
		if !unicode.Is(unicode.Mn, r) {
			base = r
		}
		b.WriteRune(r)
	}
	return norm.NFC.String(b.String())
}

// Parse reads a sayings-jsonl file: one JSON object per line; blank lines
// are skipped. A saying listed twice (the same text) is kept once, the
// first. A line that breaks the layout (bad JSON, an unknown field or kind,
// an empty or overlong text, no meaning) is an error naming the line.
func Parse(r io.Reader) ([]Saying, error) {
	var (
		out   []Saying
		seen  = map[string]bool{}
		total int
	)
	sc := bufio.NewScanner(r)
	// The scanner takes the larger of the buffer and the max as its limit: the buffer starts below MaxLineBytes, and
	// the max leaves room for the newline.
	sc.Buffer(make([]byte, 0, 4<<10), MaxLineBytes+1)
	line := 0
	for sc.Scan() {
		line++
		b := sc.Bytes()
		total += len(b) + 1
		if total > MaxFileBytes {
			return nil, fmt.Errorf("more than %d bytes of text", MaxFileBytes)
		}
		if len(b) > MaxLineBytes {
			return nil, fmt.Errorf("line %d: line longer than %d bytes", line, MaxLineBytes)
		}
		if line == 1 {
			b = bytes.TrimPrefix(b, []byte("\uFEFF"))
		}
		b = bytes.TrimSpace(b)
		if len(b) == 0 {
			continue
		}
		var s Saying
		dec := json.NewDecoder(bytes.NewReader(b))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&s); err != nil {
			return nil, fmt.Errorf("line %d: %v", line, err)
		}
		if dec.More() {
			return nil, fmt.Errorf("line %d: more than one JSON value", line)
		}
		if err := s.Validate(); err != nil {
			return nil, fmt.Errorf("line %d: %v", line, err)
		}
		if seen[s.Text] {
			continue
		}
		if len(out) == MaxRows {
			return nil, fmt.Errorf("line %d: more than %d rows", line, MaxRows)
		}
		seen[s.Text] = true
		out = append(out, s)
	}
	if err := sc.Err(); err != nil {
		if errors.Is(err, bufio.ErrTooLong) {
			return nil, fmt.Errorf("line %d: line longer than %d bytes", line+1, MaxLineBytes)
		}
		return nil, err
	}
	if len(out) == 0 {
		return nil, errors.New("no rows")
	}
	return out, nil
}

// Validate checks one saying against the file's limits.
func (s Saying) Validate() error {
	if !validText(s.Text, MaxTextBytes, false) {
		return fmt.Errorf("bad text %q", s.Text)
	}
	if !slices.Contains(Kinds, s.Kind) {
		return fmt.Errorf("%q: unknown kind %q (want %s)", s.Text, s.Kind, strings.Join(Kinds, ", "))
	}
	if len(s.Variants) > MaxVariants {
		return fmt.Errorf("%q: more than %d variants", s.Text, MaxVariants)
	}
	for _, v := range s.Variants {
		if !validText(v, MaxTextBytes, false) || v == s.Text {
			return fmt.Errorf("%q: bad variant %q", s.Text, v)
		}
	}
	if !validText(s.Reading, MaxTextBytes, true) {
		return fmt.Errorf("%q: bad reading", s.Text)
	}
	if !validText(s.Literal, MaxLiteralBytes, true) {
		return fmt.Errorf("%q: bad literal meaning", s.Text)
	}
	if !validText(s.Origin, MaxOriginBytes, true) {
		return fmt.Errorf("%q: bad origin", s.Text)
	}
	if len(s.Meanings) == 0 || len(s.Meanings) > MaxMeanings {
		return fmt.Errorf("%q: want 1 to %d meanings, got %d", s.Text, MaxMeanings, len(s.Meanings))
	}
	for _, m := range s.Meanings {
		if !validText(m, MaxMeaningBytes, false) {
			return fmt.Errorf("%q: bad meaning %q", s.Text, m)
		}
	}
	if len(s.Examples) > MaxExamples {
		return fmt.Errorf("%q: more than %d examples", s.Text, MaxExamples)
	}
	for _, e := range s.Examples {
		if !validText(e.Text, MaxExampleBytes, false) || !validText(e.Translation, MaxExampleBytes, true) {
			return fmt.Errorf("%q: bad example %q", s.Text, e.Text)
		}
	}
	return nil
}

// validText: valid UTF-8 of at most max bytes, without control characters
// and surrounding space; empty only when optional.
func validText(s string, max int, optional bool) bool {
	if s == "" {
		return optional
	}
	return len(s) <= max && utf8.ValidString(s) && strings.IndexFunc(s, unicode.IsControl) < 0 && strings.TrimSpace(s) == s
}

// Write writes sayings as a sayings-jsonl file, in the order given.
func Write(w io.Writer, list []Saying) error {
	bw := bufio.NewWriter(w)
	var line bytes.Buffer
	enc := json.NewEncoder(&line)
	enc.SetEscapeHTML(false)
	for _, s := range list {
		if err := s.Validate(); err != nil {
			return fmt.Errorf("sayings: %w", err)
		}
		line.Reset()
		if err := enc.Encode(s); err != nil {
			return err
		}
		// Parse refuses a longer line (the newline not counted).
		if line.Len()-1 > MaxLineBytes {
			return fmt.Errorf("sayings: %q: a line of more than %d bytes", s.Text, MaxLineBytes)
		}
		if _, err := bw.Write(line.Bytes()); err != nil {
			return err
		}
	}
	return bw.Flush()
}
