// Package pitch holds Japanese pitch accent (#182, docs/contracts/pitch/):
// the mora and pattern rules, the accents column, the pitch-tsv pack file,
// and the store of installed pitch packs (registry pitch_packs, rows
// pitch_accents).
package pitch

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Type and Format are the pack system's names of a pitch pack.
const (
	Type   = "pitch"
	Format = "pitch-tsv"
)

// The kinds of a pattern (patterns.json).
const (
	KindHeiban    = "heiban"
	KindAtamadaka = "atamadaka"
	KindNakadaka  = "nakadaka"
	KindOdaka     = "odaka"
)

// Limits of the accents column (accents.json).
const (
	MaxAccents  = 16
	MaxDownstep = 99
	MaxTagRunes = 16
)

// Accent is one accent of a reading: its downstep and the source's
// part-of-speech tag, if any.
type Accent struct {
	Downstep int    `json:"downstep"`
	Tag      string `json:"tag,omitempty"`
}

// isKana reports a character a reading may hold: hiragana U+3041-U+3096,
// katakana U+30A1-U+30FA and the long-vowel mark U+30FC.
func isKana(c rune) bool {
	return (c >= 0x3041 && c <= 0x3096) || (c >= 0x30a1 && c <= 0x30fa) || c == 0x30fc
}

// joins are the small kana that join the mora before them.
var joins = map[rune]bool{}

func init() {
	for _, c := range "ぁぃぅぇぉゃゅょゎァィゥェォャュョヮ" {
		joins[c] = true
	}
}

// Morae splits a kana reading into its morae (morae.json); ok is false for
// a reading that is empty or holds anything but kana.
func Morae(reading string) ([]string, bool) {
	if reading == "" {
		return nil, false
	}
	var out []string
	for _, c := range reading {
		if !isKana(c) {
			return nil, false
		}
		if joins[c] && len(out) > 0 {
			out[len(out)-1] += string(c)
			continue
		}
		out = append(out, string(c))
	}
	return out, true
}

// IsReading reports a valid reading (Morae accepts it).
func IsReading(s string) bool {
	_, ok := Morae(s)
	return ok
}

// Key is a reading's lookup key: katakana U+30A1-U+30F6 as hiragana.
func Key(reading string) string {
	return strings.Map(func(c rune) rune {
		if c >= 0x30a1 && c <= 0x30f6 {
			return c - 0x60
		}
		return c
	}, reading)
}

// Pattern is the H/L letters of a word of morae morae with downstep
// downstep, one per mora and one for a following particle, and its kind
// (patterns.json). ok is false for no morae or a downstep outside 0..morae.
func Pattern(morae, downstep int) (pattern, kind string, ok bool) {
	if morae < 1 || downstep < 0 || downstep > morae {
		return "", "", false
	}
	b := make([]byte, morae+1)
	for i := range b {
		pos := i + 1 // 1-based mora; morae+1 is the particle
		switch {
		case downstep == 0:
			b[i] = 'H'
			if pos == 1 {
				b[i] = 'L'
			}
		case downstep == 1:
			b[i] = 'L'
			if pos == 1 {
				b[i] = 'H'
			}
		default:
			b[i] = 'L'
			if pos >= 2 && pos <= downstep {
				b[i] = 'H'
			}
		}
	}
	switch {
	case downstep == 0:
		kind = KindHeiban
	case downstep == 1:
		kind = KindAtamadaka
	case downstep == morae:
		kind = KindOdaka
	default:
		kind = KindNakadaka
	}
	return string(b), kind, true
}

// errEmptyItem is the error of an empty accents item ("1,", ",1", "").
var errEmptyItem = errors.New("empty item")

// ParseAccents reads an accents column (accents.json): items separated by
// commas, each a downstep optionally after a (tag) that carries over to the
// untagged items after it; exact repeats are dropped.
func ParseAccents(s string) ([]Accent, error) {
	items := strings.Split(s, ",")
	if len(items) > MaxAccents {
		return nil, fmt.Errorf("more than %d items", MaxAccents)
	}
	var out []Accent
	tag := ""
	for _, item := range items {
		if item == "" {
			return nil, errEmptyItem
		}
		if strings.HasPrefix(item, "(") {
			end := strings.IndexByte(item, ')')
			if end < 0 {
				return nil, fmt.Errorf("item %q: unclosed tag", item)
			}
			t := item[1:end]
			if !validTag(t) {
				return nil, fmt.Errorf("item %q: bad tag", item)
			}
			tag, item = t, item[end+1:]
		}
		n, ok := downstep(item)
		if !ok {
			return nil, fmt.Errorf("bad downstep %q", item)
		}
		a := Accent{Downstep: n, Tag: tag}
		if !contains(out, a) {
			out = append(out, a)
		}
	}
	return out, nil
}

func contains(list []Accent, a Accent) bool {
	for _, x := range list {
		if x == a {
			return true
		}
	}
	return false
}

// downstep reads 0 or a decimal number without a leading zero, at most
// MaxDownstep.
func downstep(s string) (int, bool) {
	if s == "" || (len(s) > 1 && s[0] == '0') {
		return 0, false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
	}
	n, err := strconv.Atoi(s)
	if err != nil || n > MaxDownstep {
		return 0, false
	}
	return n, true
}

func validTag(t string) bool {
	if t == "" || !utf8.ValidString(t) || utf8.RuneCountInString(t) > MaxTagRunes {
		return false
	}
	for _, c := range t {
		if c == '(' || c == ')' || c == ',' || c == '\t' || unicode.IsControl(c) {
			return false
		}
	}
	return true
}

// FormatAccents writes accents in canonical form: items in order, a tag
// only where it differs from the item before.
func FormatAccents(list []Accent) string {
	var b strings.Builder
	prev := ""
	for i, a := range list {
		if i > 0 {
			b.WriteByte(',')
		}
		if a.Tag != "" && a.Tag != prev {
			b.WriteString("(" + a.Tag + ")")
		}
		prev = a.Tag
		b.WriteString(strconv.Itoa(a.Downstep))
	}
	return b.String()
}

// Merge appends to list the accents of more it does not hold yet. Untagged
// accents then move before tagged ones (keeping their order), so the
// canonical form, where a tag carries over, reads back the same.
func Merge(list, more []Accent) []Accent {
	for _, a := range more {
		if !contains(list, a) {
			list = append(list, a)
		}
	}
	out := make([]Accent, 0, len(list))
	for _, a := range list {
		if a.Tag == "" {
			out = append(out, a)
		}
	}
	for _, a := range list {
		if a.Tag != "" {
			out = append(out, a)
		}
	}
	return out
}
