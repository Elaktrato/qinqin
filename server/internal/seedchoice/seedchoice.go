// Package seedchoice is which of the bundled packs a server installs: the
// study languages it offers and the meaning languages, besides English, of
// their dictionaries. The first administrator picks them in Setup, or
// QINQIN_SEED_LANGUAGES and QINQIN_SEED_MEANINGS name them; the image build
// can download only their remote packs (datapacks fetch --languages). It
// imports nothing outside Go's standard library, so the image's data stage
// can build the datapacks tool with it and no module download.
package seedchoice

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Choice is the languages a server installs the bundled packs of. All means
// every pack (no choice made: `qinqin seed` and a server that was never
// asked). Otherwise a pack is wanted when it serves no language (a font, the
// historical forms), or one of Languages and, for a dictionary in a meaning
// language other than English, that language is one of Meanings. English
// meanings always come with a study language: the other dictionaries add to
// the English one.
type Choice struct {
	All       bool     `json:"all,omitempty"`
	Languages []string `json:"languages"`
	Meanings  []string `json:"meanings"`
}

// Every is the choice that wants every pack.
var Every = Choice{All: true}

var codeRe = regexp.MustCompile(`^[a-z]{2,3}(-[a-z0-9]{2,8})*$`)

// ValidCode reports whether code is a language code a choice may name
// (lowercase, such as zh, ja or pt-br).
func ValidCode(code string) bool { return codeRe.MatchString(code) }

// Parse reads the two comma-separated lists of the environment (or of the
// datapacks flags). An empty languages list is no choice (ok false); "all"
// is Every. Codes are lowercased, trimmed, and kept once each in the order
// given; "en" in meanings is dropped (English always comes along).
func Parse(languages, meanings string) (c Choice, ok bool, err error) {
	languages = strings.TrimSpace(languages)
	if languages == "" {
		if strings.TrimSpace(meanings) != "" {
			return Choice{}, false, fmt.Errorf("meaning languages %q are named without study languages", meanings)
		}
		return Choice{}, false, nil
	}
	if strings.EqualFold(languages, "all") {
		return Every, true, nil
	}
	if c.Languages, err = parseList(languages); err != nil {
		return Choice{}, false, err
	}
	if c.Meanings, err = parseList(meanings); err != nil {
		return Choice{}, false, err
	}
	return c.Normal(), true, nil
}

func parseList(s string) ([]string, error) {
	out := []string{}
	for _, part := range strings.Split(s, ",") {
		code := strings.ToLower(strings.TrimSpace(part))
		if code == "" {
			continue
		}
		if !ValidCode(code) {
			return nil, fmt.Errorf("%q is not a language code like zh, ja or pt-br", part)
		}
		out = append(out, code)
	}
	return out, nil
}

// Normal returns c with each list deduplicated in order and "en" dropped
// from Meanings; Every stays Every.
func (c Choice) Normal() Choice {
	if c.All {
		return Every
	}
	return Choice{Languages: uniq(c.Languages, ""), Meanings: uniq(c.Meanings, "en")}
}

func uniq(in []string, drop string) []string {
	out := []string{}
	for _, v := range in {
		if v != drop && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}

// Validate reports a code that is not a language code.
func (c Choice) Validate() error {
	for _, code := range append(append([]string{}, c.Languages...), c.Meanings...) {
		if !ValidCode(code) {
			return fmt.Errorf("%q is not a language code like zh, ja or pt-br", code)
		}
	}
	return nil
}

// Wants reports whether c installs a pack of the given study language (or
// languages, for a pack that serves several; neither: a pack of no
// language) whose meanings are in gloss ("" or "en": English).
func (c Choice) Wants(language string, languages []string, gloss string) bool {
	if c.All {
		return true
	}
	if language == "" && len(languages) == 0 {
		return true
	}
	if !slices.Contains(c.Languages, language) && !slices.ContainsFunc(languages, func(l string) bool { return slices.Contains(c.Languages, l) }) {
		return false
	}
	return gloss == "" || gloss == "en" || slices.Contains(c.Meanings, gloss)
}

// String is the choice as the log and the CLI print it: "all", or
// "zh, ja (meanings also in de)".
func (c Choice) String() string {
	if c.All {
		return "all"
	}
	s := strings.Join(c.Languages, ", ")
	if s == "" {
		s = "none"
	}
	if len(c.Meanings) > 0 {
		s += " (meanings also in " + strings.Join(c.Meanings, ", ") + ")"
	}
	return s
}

// Marshal is the stored form of c (JSON).
func (c Choice) Marshal() string {
	b, _ := json.Marshal(c.Normal())
	return string(b)
}

// Unmarshal reads a stored choice.
func Unmarshal(s string) (Choice, error) {
	var c Choice
	if err := json.Unmarshal([]byte(s), &c); err != nil {
		return Choice{}, fmt.Errorf("stored seed choice: %w", err)
	}
	if err := c.Validate(); err != nil {
		return Choice{}, err
	}
	return c.Normal(), nil
}
