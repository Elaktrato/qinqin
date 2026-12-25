// Package phrasebooks stores phrasebook packs: useful sentences of one study language sorted by situation (essentials,
// transport, the pharmacy...), each with its reading, its translation into one or more explanation languages, an
// optional note, and whether the learner says it or hears it. The pack's phrasebook.json is stored as imported, like
// an exam pack, and served whole, so the app keeps it for offline use. Format: docs/contracts/phrasebooks/README.md.
package phrasebooks

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// Limits of phrasebook.json (docs/contracts/phrasebooks/README.md, "Limits").
const (
	// MaxFileBytes caps phrasebook.json.
	MaxFileBytes = 4 << 20
	// MaxPhrases caps the phrases of a pack.
	MaxPhrases = 1000
	// MaxSituationPhrases caps the phrases of one situation.
	MaxSituationPhrases = 40
	// MaxTranslations caps the explanation languages of a pack.
	MaxTranslations = 12
	maxTextBytes    = 300
	// maxTextRunes is the natural voice's longest text by default (speech.MaxTextRunes): a longer phrase could never be spoken.
	maxTextRunes    = 200
	maxReadingBytes = 400
	maxNoteBytes    = 300
	maxTipBytes     = 600
	maxMarkBytes    = 48
)

// Situations is every situation a phrasebook may hold, in the order the app shows them; the app names each one in
// the interface language (docs/contracts/phrasebooks/situations.json).
var Situations = []string{
	"essentials", "transport", "directions", "hotel", "eating", "diet", "shopping", "sightseeing", "smalltalk",
	"pharmacy", "doctor", "emergency", "phone", "problems",
}

// Text is a text per explanation language ("en", "de", ...).
type Text map[string]string

// Phrase is one sentence of a situation.
type Phrase struct {
	// Text is the phrase in the study language.
	Text string `json:"text"`
	// Reading is its romanisation, pinyin or stressed spelling; "" for a language that needs none.
	Reading string `json:"reading"`
	// Translation gives the phrase in every explanation language of the pack.
	Translation Text `json:"translation"`
	// Note is an optional line for the learner (register, a common reply) in every explanation language.
	Note Text `json:"note,omitempty"`
	// Hear marks a phrase the learner hears rather than says (what the waiter or the pharmacist says back).
	Hear bool `json:"hear,omitempty"`
}

// Situation is one situation with its phrases.
type Situation struct {
	ID string `json:"id"`
	// Tip is an optional local tip in every explanation language.
	Tip     Text     `json:"tip,omitempty"`
	Phrases []Phrase `json:"phrases"`
}

// File is a parsed phrasebook.json.
type File struct {
	Version  int    `json:"version"`
	Language string `json:"language"`
	// Mark is an optional short word in the study language the app shows on the phrasebook's card (Разговорник).
	Mark string `json:"mark,omitempty"`
	// Translations lists the explanation languages every translation, note and tip gives, "en" first.
	Translations []string    `json:"translations"`
	Situations   []Situation `json:"situations"`
}

var (
	languageRe = regexp.MustCompile(`^[a-z]{2,3}(-[A-Za-z0-9]{2,8})?$`)
)

// Parse decodes and checks phrasebook.json: unknown members, a missing language in a text, an unknown or repeated
// situation, an over-long field or a line break refuse the whole file.
func Parse(raw []byte) (*File, error) {
	if len(raw) > MaxFileBytes {
		return nil, errors.New("phrasebook: phrasebook.json is larger than 4 MiB")
	}
	if !utf8.Valid(raw) {
		return nil, errors.New("phrasebook: phrasebook.json is not UTF-8")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var f File
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("phrasebook: %v", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("phrasebook: data after the phrasebook")
	}
	if err := f.check(); err != nil {
		return nil, fmt.Errorf("phrasebook: %w", err)
	}
	return &f, nil
}

func (f *File) check() error {
	if f.Version != 1 {
		return fmt.Errorf("version %d, want 1", f.Version)
	}
	if !languageRe.MatchString(f.Language) {
		return fmt.Errorf("language %q", f.Language)
	}
	if err := checkLine("mark", f.Mark, maxMarkBytes, false); err != nil {
		return err
	}
	if len(f.Translations) == 0 || f.Translations[0] != "en" {
		return errors.New(`translations must start with "en"`)
	}
	if len(f.Translations) > MaxTranslations {
		return fmt.Errorf("%d translation languages, at most %d", len(f.Translations), MaxTranslations)
	}
	for i, l := range f.Translations {
		if !languageRe.MatchString(l) {
			return fmt.Errorf("translation language %q", l)
		}
		if slices.Contains(f.Translations[:i], l) {
			return fmt.Errorf("translation language %q twice", l)
		}
	}
	if len(f.Situations) == 0 {
		return errors.New("no situations")
	}
	last, total := -1, 0
	for _, s := range f.Situations {
		at := slices.Index(Situations, s.ID)
		if at < 0 {
			return fmt.Errorf("unknown situation %q", s.ID)
		}
		if at <= last {
			return fmt.Errorf("situation %q twice or out of order", s.ID)
		}
		last = at
		if err := f.checkSituation(s); err != nil {
			return fmt.Errorf("%s: %w", s.ID, err)
		}
		total += len(s.Phrases)
	}
	if total > MaxPhrases {
		return fmt.Errorf("%d phrases, at most %d", total, MaxPhrases)
	}
	return nil
}

func (f *File) checkSituation(s Situation) error {
	if s.Tip != nil {
		if err := f.checkText("tip", s.Tip, maxTipBytes); err != nil {
			return err
		}
	}
	if len(s.Phrases) == 0 || len(s.Phrases) > MaxSituationPhrases {
		return fmt.Errorf("%d phrases, want 1 to %d", len(s.Phrases), MaxSituationPhrases)
	}
	seen := map[string]bool{}
	for i, p := range s.Phrases {
		if n := utf8.RuneCountInString(p.Text); n > maxTextRunes {
			return fmt.Errorf("text %q: %d characters, at most %d", p.Text, n, maxTextRunes)
		}
		if err := checkLine("text", p.Text, maxTextBytes, true); err != nil {
			return fmt.Errorf("phrase %d: %w", i+1, err)
		}
		if seen[p.Text] {
			return fmt.Errorf("phrase %d: %q twice", i+1, p.Text)
		}
		seen[p.Text] = true
		if err := checkLine("reading", p.Reading, maxReadingBytes, false); err != nil {
			return fmt.Errorf("phrase %d: %w", i+1, err)
		}
		if err := f.checkText("translation", p.Translation, maxTextBytes); err != nil {
			return fmt.Errorf("phrase %d: %w", i+1, err)
		}
		if p.Note != nil {
			if err := f.checkText("note", p.Note, maxNoteBytes); err != nil {
				return fmt.Errorf("phrase %d: %w", i+1, err)
			}
		}
	}
	return nil
}

// checkText: t gives exactly the pack's explanation languages, each a valid line.
func (f *File) checkText(what string, t Text, limit int) error {
	if len(t) != len(f.Translations) {
		return fmt.Errorf("%s gives %d languages, want %s", what, len(t), strings.Join(f.Translations, ", "))
	}
	for _, l := range f.Translations {
		v, ok := t[l]
		if !ok {
			return fmt.Errorf("%s has no %q", what, l)
		}
		if err := checkLine(what+"."+l, v, limit, true); err != nil {
			return err
		}
	}
	return nil
}

func checkLine(what, v string, limit int, required bool) error {
	if required && strings.TrimSpace(v) == "" {
		return fmt.Errorf("%s is empty", what)
	}
	if len(v) > limit {
		return fmt.Errorf("%s is %d bytes, at most %d", what, len(v), limit)
	}
	if strings.ContainsAny(v, "\r\n") {
		return fmt.Errorf("%s holds a line break", what)
	}
	return nil
}

// Count is the number of phrases of f.
func (f *File) Count() int {
	n := 0
	for _, s := range f.Situations {
		n += len(s.Phrases)
	}
	return n
}
