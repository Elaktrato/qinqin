package corrections

import (
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	// ErrInput: a value out of its range; the message names it (422).
	ErrInput = errors.New("corrections: invalid input")
	// ErrNotFound: no such correction, entry or group for the caller (404).
	ErrNotFound = errors.New("corrections: not found")
	// ErrState: the correction is not in a state the action applies to (409).
	ErrState = errors.New("corrections: wrong state")
)

// Limits (docs/contracts/corrections/rules.json).
const (
	MaxReason      = 500
	MaxSource      = 500
	MaxNote        = 500
	MaxReadings    = 10
	MaxReadingText = 100
	MaxGlosses     = 20
	MaxGloss       = 300
	MaxPOS         = 10
	MaxPOSText     = 50
	MaxExample     = 300
	MaxWaiting     = 50  // waiting suggestions per person
	MaxList        = 200 // items in one list answer
)

// ProjectLicense is the licence of a correction of a dictionary that is not
// share-alike: the project's own content.
const ProjectLicense = "CC BY-SA 4.0"

// LicenseFor is the licence a correction of a dictionary under licence
// takes: the same share-alike licence, else ProjectLicense.
func LicenseFor(license string) string {
	if shareAlike(license) {
		return license
	}
	return ProjectLicense
}

func shareAlike(license string) bool {
	u := strings.ToUpper(license)
	return strings.Contains(u, "BY-SA") || strings.Contains(u, "SHARE-ALIKE") || strings.Contains(u, "SHAREALIKE")
}

// cleanLine trims s and refuses an empty value (unless optional), one over
// max code points, or a control character.
func cleanLine(name, s string, max int, optional bool) (string, error) {
	if !utf8.ValidString(s) {
		return "", fmt.Errorf("%w: %s is not UTF-8", ErrInput, name)
	}
	s = strings.TrimFunc(s, unicode.IsSpace)
	if s == "" && !optional {
		return "", fmt.Errorf("%w: %s is empty", ErrInput, name)
	}
	if n := utf8.RuneCountInString(s); n > max {
		return "", fmt.Errorf("%w: %s has %d characters, at most %d", ErrInput, name, n, max)
	}
	if strings.IndexFunc(s, unicode.IsControl) >= 0 {
		return "", fmt.Errorf("%w: %s holds a control character", ErrInput, name)
	}
	return s, nil
}

// CleanReason is the author's reason: required, plain, one paragraph.
func CleanReason(s string) (string, error) { return cleanLine("reason", s, MaxReason, false) }

// CleanNote is the reviewer's note back to the author; may be empty.
func CleanNote(s string) (string, error) { return cleanLine("note", s, MaxNote, true) }

// CleanSource is the optional source link: empty, or an http(s) URL with a
// host and no spaces.
func CleanSource(s string) (string, error) {
	s, err := cleanLine("source", s, MaxSource, true)
	if err != nil || s == "" {
		return s, err
	}
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || strings.ContainsAny(s, " \t") {
		return "", fmt.Errorf("%w: source must be an http or https link", ErrInput)
	}
	return s, nil
}

func cleanList(name string, in []string, min, maxItems, maxText int) ([]string, error) {
	if len(in) < min || len(in) > maxItems {
		return nil, fmt.Errorf("%w: %s needs %d to %d items", ErrInput, name, min, maxItems)
	}
	out := make([]string, 0, len(in))
	for _, s := range in {
		c, err := cleanLine(name, s, maxText, false)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

// ValidPatch checks a patch against its kind and returns it trimmed:
// exactly the member of the kind is set and every value is in range.
func ValidPatch(kind string, p Patch) (Patch, error) {
	if !slices.Contains(Kinds, kind) {
		return Patch{}, fmt.Errorf("%w: unknown kind", ErrInput)
	}
	set := 0
	if p.Readings != nil {
		set++
	}
	if p.Sense != nil {
		set++
	}
	if p.Example != nil {
		set++
	}
	if set > 1 {
		return Patch{}, fmt.Errorf("%w: a patch sets one field", ErrInput)
	}
	switch {
	case kind == KindReading:
		if len(p.Readings) == 0 || len(p.Readings) > MaxReadings {
			return Patch{}, fmt.Errorf("%w: readings needs 1 to %d items", ErrInput, MaxReadings)
		}
		out := Patch{Readings: make([]ReadingValue, 0, len(p.Readings))}
		for _, r := range p.Readings {
			typ, err := cleanLine("reading type", r.Type, MaxReadingText, false)
			if err != nil {
				return Patch{}, err
			}
			val, err := cleanLine("reading", r.Value, MaxReadingText, false)
			if err != nil {
				return Patch{}, err
			}
			out.Readings = append(out.Readings, ReadingValue{Type: typ, Value: val})
		}
		return out, nil
	case senseKind(kind):
		s := p.Sense
		if s == nil {
			return Patch{}, fmt.Errorf("%w: sense is required", ErrInput)
		}
		if s.DictionaryID <= 0 || s.Ord < -1 {
			return Patch{}, fmt.Errorf("%w: sense needs a dictionary and an ord of -1 or more", ErrInput)
		}
		glosses, err := cleanList("glosses", s.Glosses, 1, MaxGlosses, MaxGloss)
		if err != nil {
			return Patch{}, err
		}
		pos, err := cleanList("pos", s.POS, 0, MaxPOS, MaxPOSText)
		if err != nil {
			return Patch{}, err
		}
		return Patch{Sense: &SensePatch{DictionaryID: s.DictionaryID, Ord: s.Ord, POS: pos, Glosses: glosses}}, nil
	default: // example
		if p.Example == nil {
			return Patch{}, fmt.Errorf("%w: example is required", ErrInput)
		}
		text, err := cleanLine("example", p.Example.Text, MaxExample, false)
		if err != nil {
			return Patch{}, err
		}
		tr, err := cleanLine("translation", p.Example.Translation, MaxExample, true)
		if err != nil {
			return Patch{}, err
		}
		return Patch{Example: &Example{Text: text, Translation: tr}}, nil
	}
}
