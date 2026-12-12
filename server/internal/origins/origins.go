// Package origins is the character-origin record (docs/contracts/origins/,
// contract 74): what a Han character's shape comes from, as English
// Wiktionary's "Glyph origin" sections explain it. server/tools/wiktionary
// writes origins packs through it and the pack import reads them through it.
//
// An origins pack (manifest type Type, format Format) holds File: one JSON
// record per line, in code point order, each character once. A pack file is
// untrusted: nothing is read beyond MaxFileBytes, and every record is
// validated (Record.Validate).
package origins

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/lexicon"
)

// The pack's manifest type and format, and its data file.
const (
	Type   = "origins"
	Format = "origins-jsonl"
	File   = "origins.jsonl"
)

// Limits (docs/contracts/origins/origins.json "limits").
const (
	MaxTextBytes  = 1000
	MaxGlossBytes = 200
	MaxComponents = 16
	MaxLineBytes  = 8 << 10
	MaxFileBytes  = 24 << 20
)

// maxFileBytes is the cap Parse applies; tests lower it.
var maxFileBytes int64 = MaxFileBytes

// SetMaxFileBytes lowers the file cap for a test and returns the restore.
func SetMaxFileBytes(n int64) (restore func()) {
	old := maxFileBytes
	maxFileBytes = n
	return func() { maxFileBytes = old }
}

// Kinds are the kinds of origin, in the contract's order: the six
// traditional categories (六書) as English Wiktionary names them, a
// simplified form, and other (an explanation that fits none of them).
var Kinds = []string{
	"pictogram",               // 象形
	"ideogram",                // 指事
	"ideogrammic-compound",    // 會意
	"phono-semantic-compound", // 形聲
	"phonetic-loan",           // 假借
	"derivative-cognate",      // 轉注
	"simplified",              // a simplified form of another character
	"other",
}

// Roles are a component's roles: the meaning part, the sound part, or a
// part whose role the source does not state.
var Roles = []string{"semantic", "phonetic", "part"}

// ErrInvalid wraps every error of a malformed record or file.
var ErrInvalid = errors.New("invalid origins data")

// Component is one part of a character's origin.
type Component struct {
	Char  string `json:"char"`
	Role  string `json:"role"`
	Gloss string `json:"gloss,omitempty"`
}

// Record is one character's origin. Components is nil when the source
// gives no breakdown (never an empty list).
type Record struct {
	Char       string      `json:"char"`
	Kind       string      `json:"kind"`
	Components []Component `json:"components,omitempty"`
	Text       string      `json:"text"`
}

// Validate checks a record against the contract.
func (r Record) Validate() error {
	if !lexicon.IsHan(r.Char) {
		return fmt.Errorf("%w: char %q is not one Han character", ErrInvalid, r.Char)
	}
	if !slices.Contains(Kinds, r.Kind) {
		return fmt.Errorf("%w: %s: kind %q is not one of %v", ErrInvalid, r.Char, r.Kind, Kinds)
	}
	if r.Components != nil && len(r.Components) == 0 {
		return fmt.Errorf("%w: %s: empty components (leave the key out)", ErrInvalid, r.Char)
	}
	if len(r.Components) > MaxComponents {
		return fmt.Errorf("%w: %s: %d components, at most %d", ErrInvalid, r.Char, len(r.Components), MaxComponents)
	}
	for i, c := range r.Components {
		if !IsComponent(c.Char) {
			return fmt.Errorf("%w: %s: component %d %q is not one Han, radical or stroke code point", ErrInvalid, r.Char, i, c.Char)
		}
		if !slices.Contains(Roles, c.Role) {
			return fmt.Errorf("%w: %s: component %d role %q is not one of %v", ErrInvalid, r.Char, i, c.Role, Roles)
		}
		if c.Gloss != "" {
			if err := checkText(c.Gloss, MaxGlossBytes); err != nil {
				return fmt.Errorf("%w: %s: component %d gloss: %v", ErrInvalid, r.Char, i, err)
			}
		}
	}
	if err := checkText(r.Text, MaxTextBytes); err != nil {
		return fmt.Errorf("%w: %s: text: %v", ErrInvalid, r.Char, err)
	}
	return nil
}

// IsComponent reports whether s is one code point a component may be: a
// Han character (radical forms included) or a CJK stroke.
func IsComponent(s string) bool {
	r, size := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError || size != len(s) {
		return false
	}
	return unicode.Is(unicode.Han, r) || (r >= 0x31C0 && r <= 0x31EF)
}

// checkText: non-empty, trimmed, at most max bytes of valid UTF-8, one
// line, no control or bidi formatting characters.
func checkText(s string, max int) error {
	switch {
	case strings.TrimSpace(s) == "":
		return errors.New("empty")
	case strings.TrimSpace(s) != s:
		return errors.New("leading or trailing space")
	case len(s) > max:
		return fmt.Errorf("%d bytes, at most %d", len(s), max)
	case !utf8.ValidString(s):
		return errors.New("not valid UTF-8")
	}
	for _, r := range s {
		if unicode.IsControl(r) || isBidiControl(r) {
			return fmt.Errorf("character U+%04X is not allowed", r)
		}
	}
	return nil
}

func isBidiControl(r rune) bool {
	return (r >= 0x202A && r <= 0x202E) || (r >= 0x2066 && r <= 0x2069)
}

// Marshal writes a record as one line (no newline): keys in contract
// order, no HTML escaping, components left out when there are none.
func Marshal(r Record) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(r); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

// Write validates the records and writes them in code point order, one
// line each; a character listed twice is an error.
func Write(w io.Writer, recs []Record) error {
	sorted := slices.Clone(recs)
	slices.SortStableFunc(sorted, func(a, b Record) int { return compareChars(a.Char, b.Char) })
	bw := bufio.NewWriter(w)
	for i, r := range sorted {
		if err := r.Validate(); err != nil {
			return err
		}
		if i > 0 && sorted[i-1].Char == r.Char {
			return fmt.Errorf("%w: %s listed twice", ErrInvalid, r.Char)
		}
		line, err := Marshal(r)
		if err != nil {
			return err
		}
		if len(line) > MaxLineBytes {
			return fmt.Errorf("%w: %s: line of %d bytes, at most %d", ErrInvalid, r.Char, len(line), MaxLineBytes)
		}
		// bufio keeps the first error for Flush below.
		_, _ = bw.Write(line)
		_ = bw.WriteByte('\n')
	}
	return bw.Flush()
}

func compareChars(a, b string) int {
	ra, _ := utf8.DecodeRuneInString(a)
	rb, _ := utf8.DecodeRuneInString(b)
	return int(ra) - int(rb)
}

// Parse reads an origins.jsonl file strictly: every non-blank line one
// record with exactly the contract's keys, valid, each character once. A
// leading byte order mark and trailing CR are ignored. Errors wrap
// ErrInvalid and name the line.
func Parse(r io.Reader) ([]Record, error) {
	limited := &io.LimitedReader{R: r, N: maxFileBytes + 1}
	sc := bufio.NewScanner(limited)
	sc.Buffer(make([]byte, 0, 64<<10), MaxLineBytes+3)
	var (
		out  []Record
		seen = map[string]bool{}
		n    int
	)
	for sc.Scan() {
		n++
		line := sc.Bytes()
		if n == 1 {
			line = bytes.TrimPrefix(line, []byte("\xef\xbb\xbf"))
		}
		line = bytes.TrimSuffix(line, []byte("\r"))
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		if len(line) > MaxLineBytes {
			return nil, fmt.Errorf("%w: line %d: %d bytes, at most %d", ErrInvalid, n, len(line), MaxLineBytes)
		}
		rec, err := parseLine(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", n, err)
		}
		if seen[rec.Char] {
			return nil, fmt.Errorf("%w: line %d: %s listed twice", ErrInvalid, n, rec.Char)
		}
		seen[rec.Char] = true
		out = append(out, rec)
	}
	if err := sc.Err(); err != nil {
		if errors.Is(err, bufio.ErrTooLong) {
			return nil, fmt.Errorf("%w: line %d: longer than %d bytes", ErrInvalid, n+1, MaxLineBytes)
		}
		return nil, err
	}
	if limited.N <= 0 {
		return nil, fmt.Errorf("%w: %s is larger than %d bytes", ErrInvalid, File, maxFileBytes)
	}
	return out, nil
}

func parseLine(line []byte) (Record, error) {
	if !utf8.Valid(line) {
		return Record{}, fmt.Errorf("%w: not valid UTF-8", ErrInvalid)
	}
	dec := json.NewDecoder(bytes.NewReader(line))
	dec.DisallowUnknownFields()
	var raw struct {
		Char       *string `json:"char"`
		Kind       *string `json:"kind"`
		Components *[]struct {
			Char  string  `json:"char"`
			Role  string  `json:"role"`
			Gloss *string `json:"gloss"`
		} `json:"components"`
		Text *string `json:"text"`
	}
	if err := dec.Decode(&raw); err != nil {
		return Record{}, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if dec.More() {
		return Record{}, fmt.Errorf("%w: more than one value on the line", ErrInvalid)
	}
	if raw.Char == nil || raw.Kind == nil || raw.Text == nil {
		return Record{}, fmt.Errorf("%w: char, kind and text are required", ErrInvalid)
	}
	rec := Record{Char: *raw.Char, Kind: *raw.Kind, Text: *raw.Text}
	if raw.Components != nil {
		if len(*raw.Components) == 0 {
			return Record{}, fmt.Errorf("%w: %s: empty components (leave the key out)", ErrInvalid, rec.Char)
		}
		for i, c := range *raw.Components {
			comp := Component{Char: c.Char, Role: c.Role}
			if c.Gloss != nil {
				if *c.Gloss == "" {
					return Record{}, fmt.Errorf("%w: %s: component %d: empty gloss (leave the key out)", ErrInvalid, rec.Char, i)
				}
				comp.Gloss = *c.Gloss
			}
			rec.Components = append(rec.Components, comp)
		}
	}
	if err := rec.Validate(); err != nil {
		return Record{}, err
	}
	return rec, nil
}

// PageURL is the Wiktionary page a record credits and links:
// https://en.wiktionary.org/wiki/<char, percent-encoded>#<section>.
func PageURL(char, section string) string {
	return "https://en.wiktionary.org/wiki/" + url.PathEscape(char) + "#" + section
}
