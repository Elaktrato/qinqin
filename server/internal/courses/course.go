package courses

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/lang"
	"qinqin/internal/topics"
)

// Format limits of course.json (docs/contracts/courses/README.md "The pack").
const (
	// MaxFileBytes caps course.json.
	MaxFileBytes   = 2 << 20
	maxSections    = 50
	maxUnits       = 1000
	maxTopics      = 8
	maxGrammar     = 6
	maxCharacters  = 60
	maxTitleBytes  = 200
	maxTextBytes   = 8000
	maxIDBytes     = 64
	maxNoteIDBytes = maxIDBytes - len("note-") // a note is served as the lesson note-<id>
	choiceReading  = "reading"                 // how the sounds are shown: pinyin/bopomofo, or romaji in Japanese
	maxQuestions   = 200
	maxEstimate    = 100000
	maxNotes       = 8
	maxPages       = 8
	maxExamples    = 8
	maxChecks      = 8
	maxBuild       = 12
	maxTiles       = 12
	maxLineBytes   = 400
	maxTaiwan      = 2000
	maxSkip        = 2000
	maxAlternates  = 8
	defaultUnit    = 80
	defaultSection = 75
)

var (
	idPattern      = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	languageRe     = regexp.MustCompile(`^[a-z]{2,3}$`)
	packIDPattern  = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)
	pointPattern   = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}:[a-z0-9]+(-[a-z0-9]+)*$`)
	titleLanguage  = regexp.MustCompile(`^[a-z]{2,3}(-[A-Za-z0-9]{2,8})?$`)
	focusValues    = []string{"listening", "speaking"}
	forValues      = []string{"pinyin", "bopomofo"}
	choiceValues   = []string{"script", choiceReading}
	errNoEnglish   = errors.New("no English title")
	errEmptyTitle  = errors.New("an empty title")
	errLongTitle   = errors.New("a title longer than 200 bytes")
	errTitleLocale = errors.New("a title in an unknown language")
)

// Title is a text in the interface languages, keyed by language code; "en" is required.
type Title map[string]string

// Course is a parsed course.json: the skeleton the project writes. It names no level-list words.
type Course struct {
	Version     int         `json:"version"`
	Language    string      `json:"language"`
	Title       Title       `json:"title"`
	Levels      *Levels     `json:"levels,omitempty"`
	Checkpoints Checkpoints `json:"checkpoints"`
	Sections    []Section   `json:"sections"`
	// Taiwan gives a word's Taiwan reading where it differs from the dictionary's mainland one and the dictionary
	// does not say it (a Chinese course only): dictionary key → pinyin, as "xīng qí".
	Taiwan map[string]string `json:"taiwan,omitempty"`
	// Skip names words of the level list the fill leaves out (a level that is a frequency band, #725): their written
	// forms, as a level list names them.
	Skip []string `json:"skip,omitempty"`
	// GrammarLanguages names, per grammar pack the units' points name, the same lessons in another explanation
	// language: pack id → language code → pack id (ru-grammar → de → ru-grammar-de, #725).
	GrammarLanguages map[string]map[string]string `json:"grammarLanguages,omitempty"`
	// Kind is "base" (the default) or "special": a specialised course for one scenario beside the base course
	// (special.go).
	Kind string `json:"kind,omitempty"`
	// About is one line on what the course is for, shown on its card.
	About Title `json:"about,omitempty"`
	// Mark is a short word in the course's language its card shows while it has no picture (敬語).
	Mark string `json:"mark,omitempty"`
}

// Levels names where the words come from: the levels pack (Scheme, a pack id) and, when it is not installed, the
// frequency estimate: Estimate[i] is the largest frequency rank of level i+1.
type Levels struct {
	Scheme   string `json:"scheme,omitempty"`
	Estimate []int  `json:"estimate,omitempty"`
}

// Checkpoint is one checkpoint rule: the number of questions and, for tests and exams, the pass mark in percent.
type Checkpoint struct {
	Questions   int `json:"questions"`
	PassPercent int `json:"passPercent,omitempty"`
}

// Checkpoints are the lesson check, the unit test and the section exam.
type Checkpoints struct {
	Lesson  Checkpoint `json:"lesson"`
	Unit    Checkpoint `json:"unit"`
	Section Checkpoint `json:"section"`
}

// Section is one section: a target level (a 1-based position in the course's level scheme; nil for a start
// section, which gets no words) and its units.
type Section struct {
	ID    string `json:"id"`
	Level *int   `json:"level"`
	Title Title  `json:"title"`
	Units []Unit `json:"units"`
}

// Unit is one unit of a section. Its id is stable: progress is kept by it.
type Unit struct {
	ID         string   `json:"id"`
	Title      Title    `json:"title"`
	Topics     []string `json:"topics,omitempty"`
	Grammar    []string `json:"grammar,omitempty"`
	Characters []string `json:"characters,omitempty"`
	// Scripts names writing systems the unit's script lesson trains (hiragana, katakana …, the scripts trainer's ids).
	Scripts []string `json:"scripts,omitempty"`
	Text    *Text    `json:"text,omitempty"`
	Focus   string   `json:"focus,omitempty"`
	// Test is whether a unit test closes the unit (default true).
	Test *bool `json:"test,omitempty"`
	// For names the reading notation a unit is for ("pinyin", "bopomofo"): a client shows it only to a learner who
	// sees that notation. Empty: every learner.
	For string `json:"for,omitempty"`
	// Notes are the unit's explanation lessons: pages of text with examples, quick checks and an optional set-up
	// choice.
	Notes []Note `json:"notes,omitempty"`
	// Build is the unit's sentence-building exercises (one lesson).
	Build []BuildItem `json:"build,omitempty"`
	// Words are the words the course chose for the unit, in teaching order, in a section without a level: a written
	// form, or "form|reading", optionally naming the dictionary entry and the meaning to show (Word, special.go).
	Words []Word `json:"words,omitempty"`
}

// Note is an explanation lesson: pages, then a set-up choice (if any), then quick checks.
type Note struct {
	ID    string `json:"id"`
	Title Title  `json:"title"`
	// After "script" places the note right after the unit's script lesson; empty: first in the unit.
	After string `json:"after,omitempty"`
	// Choice is a set-up choice the note ends with: "script" (simplified or traditional) or "reading" (pinyin or
	// bopomofo).
	Choice string  `json:"choice,omitempty"`
	Pages  []Page  `json:"pages"`
	Checks []Check `json:"checks,omitempty"`
}

// Page is one page of a note: its text in the interface languages (paragraphs split by a blank line) and examples
// in the course's language. AsWritten: the page's Chinese is shown as written, never converted to the learner's
// script (a page that compares the scripts).
type Page struct {
	Body      Title     `json:"body"`
	Examples  []Example `json:"examples,omitempty"`
	AsWritten bool      `json:"asWritten,omitempty"`
}

// Example is a line in the course's language with its reading and translation. Taiwan is the line's Taiwan
// reading where it differs from Reading (星期 is xīngqī on the mainland, xīngqí in Taiwan); empty: the same.
type Example struct {
	Text        string `json:"text"`
	Reading     string `json:"reading"`
	Taiwan      string `json:"taiwan,omitempty"`
	Translation Title  `json:"translation"`
}

// Check is a quick question on a note: a prompt (or a text to hear, Say), the right answer and one to three wrong
// ones.
type Check struct {
	Prompt Title   `json:"prompt"`
	Say    string  `json:"say,omitempty"`
	Answer Title   `json:"answer"`
	Wrong  []Title `json:"wrong"`
}

// BuildItem is a sentence to put together from its tiles, given in the right order. Taiwan: as an example's.
type BuildItem struct {
	Tiles       []string `json:"tiles"`
	Reading     string   `json:"reading"`
	Taiwan      string   `json:"taiwan,omitempty"`
	Translation Title    `json:"translation"`
}

// HasTest reports whether a unit test closes the unit.
func (u Unit) HasTest() bool { return u.Test == nil || *u.Test }

// Text is a unit's reading text, in the course's language, with optional translations. In a language that writes its
// stress in the word (Russian), TitleReading and Reading are the title and the body with stress marks (U+0301), as a
// grammar example's reading (#725).
type Text struct {
	Title        string `json:"title"`
	TitleReading string `json:"titleReading,omitempty"`
	Body         string `json:"body"`
	Reading      string `json:"reading,omitempty"`
	Translation  Title  `json:"translation,omitempty"`
}

// Parse decodes and checks a course.json. Every refusal names what is wrong ("course: …").
func Parse(raw []byte) (*Course, error) {
	if len(raw) > MaxFileBytes {
		return nil, errors.New("course: course.json is larger than 2 MiB")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var c Course
	if err := dec.Decode(&c); err != nil {
		return nil, fmt.Errorf("course: %v", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("course: data after the course")
	}
	if err := c.check(); err != nil {
		return nil, fmt.Errorf("course: %w", err)
	}
	if c.Checkpoints.Unit.PassPercent == 0 {
		c.Checkpoints.Unit.PassPercent = defaultUnit
	}
	if c.Checkpoints.Section.PassPercent == 0 {
		c.Checkpoints.Section.PassPercent = defaultSection
	}
	return &c, nil
}

func (c *Course) check() error {
	if c.Version != 1 {
		return fmt.Errorf("version %d, want 1", c.Version)
	}
	if !languageRe.MatchString(c.Language) {
		return fmt.Errorf("language %q", c.Language)
	}
	if err := c.Title.check(); err != nil {
		return fmt.Errorf("course title: %w", err)
	}
	if err := c.Levels.check(); err != nil {
		return err
	}
	if err := c.Checkpoints.check(); err != nil {
		return err
	}
	if err := c.checkTaiwan(); err != nil {
		return err
	}
	if err := c.checkSkip(); err != nil {
		return err
	}
	if err := c.checkGrammarLanguages(); err != nil {
		return err
	}
	if err := c.checkSpecial(); err != nil {
		return err
	}
	if len(c.Sections) == 0 {
		return errors.New("no sections")
	}
	if len(c.Sections) > maxSections {
		return fmt.Errorf("%d sections, at most %d", len(c.Sections), maxSections)
	}
	ids := map[string]bool{}
	chars := map[string]string{}
	units, last := 0, 0
	for _, s := range c.Sections {
		if err := checkID(s.ID, ids); err != nil {
			return fmt.Errorf("section id %q%w", s.ID, err)
		}
		if err := s.Title.check(); err != nil {
			return fmt.Errorf("section %s: %w", s.ID, err)
		}
		if s.Level != nil {
			if *s.Level < 1 {
				return fmt.Errorf("section %s: level %d, levels count from 1", s.ID, *s.Level)
			}
			if *s.Level <= last {
				return fmt.Errorf("section %s: level %d after level %d, levels rise from section to section", s.ID, *s.Level, last)
			}
			last = *s.Level
		}
		if len(s.Units) == 0 {
			return fmt.Errorf("section %s has no units", s.ID)
		}
		for _, u := range s.Units {
			units++
			if err := checkID(u.ID, ids); err != nil {
				return fmt.Errorf("unit id %q%w", u.ID, err)
			}
			if err := u.check(chars, c.Language); err != nil {
				return fmt.Errorf("unit %s: %w", u.ID, err)
			}
			if err := u.checkReadings(c.Language); err != nil {
				return fmt.Errorf("unit %s: %w", u.ID, err)
			}
			if err := u.checkStress(c.Language); err != nil {
				return fmt.Errorf("unit %s: %w", u.ID, err)
			}
		}
	}
	if units > maxUnits {
		return fmt.Errorf("%d units, at most %d", units, maxUnits)
	}
	return nil
}

var errTwice = errors.New(" twice")

func checkID(id string, seen map[string]bool) error {
	if len(id) > maxIDBytes || !idPattern.MatchString(id) {
		return errors.New(": an id is lower-case letters and digits joined by single hyphens, at most 64 bytes")
	}
	if seen[id] {
		return errTwice
	}
	seen[id] = true
	return nil
}

func (t Title) check() error {
	if t["en"] == "" {
		if _, ok := t["en"]; ok {
			return errEmptyTitle
		}
		return errNoEnglish
	}
	for k, v := range t {
		if !titleLanguage.MatchString(k) {
			return errTitleLocale
		}
		if v == "" {
			return errEmptyTitle
		}
		if len(v) > maxTitleBytes || !utf8.ValidString(v) {
			return errLongTitle
		}
	}
	return nil
}

// checkLineTranslation checks the translation of an example or a sentence to build: a title, but in an English
// course (language en) it has no English, only other languages: an English line needs no English translation.
func (t Title) checkLineTranslation(language string) error {
	if language != "en" {
		return t.check()
	}
	if err := t.notEnglish(); err != nil {
		return err
	}
	return withEnglish(t).check()
}

// checkTextTranslation checks a unit text's translations as checkTranslation, without English in an English course.
func (t Title) checkTextTranslation(language string) error {
	if language != "en" {
		return t.checkTranslation()
	}
	if err := t.notEnglish(); err != nil {
		return fmt.Errorf("the text's translation: %w", err)
	}
	return withEnglish(t).checkTranslation()
}

// notEnglish: a translation in an English course has no "en" and at least one other language.
func (t Title) notEnglish() error {
	if _, ok := t["en"]; ok {
		return errors.New("an English course translates into other languages, not into English")
	}
	if len(t) == 0 {
		return errors.New("no translation")
	}
	return nil
}

// withEnglish is t with a stand-in English entry, so the other checks of a title run on it unchanged.
func withEnglish(t Title) Title {
	m := maps.Clone(t)
	m["en"] = "-"
	return m
}

// checkTranslation checks a text's translations: like a title, but each up to the text limit (#223: a translation is
// as long as its text).
func (t Title) checkTranslation() error {
	if t["en"] == "" {
		return fmt.Errorf("the text's translation: %w", errNoEnglish)
	}
	for k, v := range t {
		if !titleLanguage.MatchString(k) {
			return fmt.Errorf("the text's translation: %w", errTitleLocale)
		}
		if v == "" || !utf8.ValidString(v) {
			return errors.New("the text's translation is empty or not UTF-8")
		}
		if len(v) > maxTextBytes {
			return fmt.Errorf("the text's translation is longer than %d bytes", maxTextBytes)
		}
	}
	return nil
}

func (l *Levels) check() error {
	if l == nil {
		return nil
	}
	if l.Scheme != "" && (len(l.Scheme) > 128 || !packIDPattern.MatchString(l.Scheme)) {
		return fmt.Errorf("levels: scheme %q is not a pack id", l.Scheme)
	}
	prev := 0
	for _, r := range l.Estimate {
		if r <= prev || r > maxEstimate {
			return fmt.Errorf("levels: the estimate %v must rise, from 1 to %d", l.Estimate, maxEstimate)
		}
		prev = r
	}
	return nil
}

func (c Checkpoints) check() error {
	for _, p := range []struct {
		name string
		cp   Checkpoint
		mark bool
	}{{"lesson", c.Lesson, false}, {"unit", c.Unit, true}, {"section", c.Section, true}} {
		if p.cp.Questions < 0 || p.cp.Questions > maxQuestions {
			return fmt.Errorf("checkpoints: %s questions %d, 0 to %d", p.name, p.cp.Questions, maxQuestions)
		}
		if !p.mark && p.cp.PassPercent != 0 {
			return fmt.Errorf("checkpoints: a lesson check has no passPercent")
		}
		if p.mark && p.cp.PassPercent != 0 && (p.cp.PassPercent < 50 || p.cp.PassPercent > 100) {
			return fmt.Errorf("checkpoints: %s passPercent %d, 50 to 100", p.name, p.cp.PassPercent)
		}
	}
	return nil
}

func (u Unit) check(chars map[string]string, language string) error {
	if err := u.Title.check(); err != nil {
		return err
	}
	if len(u.Topics) > maxTopics {
		return fmt.Errorf("%d topics, at most %d", len(u.Topics), maxTopics)
	}
	for i, t := range u.Topics {
		if !topics.Known(t) {
			return fmt.Errorf("unknown topic %q", t)
		}
		for _, o := range u.Topics[:i] {
			if o == t {
				return fmt.Errorf("topic %q twice", t)
			}
		}
	}
	if len(u.Grammar) > maxGrammar {
		return fmt.Errorf("%d grammar points, at most %d", len(u.Grammar), maxGrammar)
	}
	lessons := map[string]bool{}
	for _, g := range u.Grammar {
		if !pointPattern.MatchString(g) {
			return fmt.Errorf("grammar point %q is not <packId>:<lessonId>", g)
		}
		id := grammarLessonID(g)
		if lessons[id] {
			return fmt.Errorf("grammar lesson %q twice", id)
		}
		lessons[id] = true
	}
	if len(u.Characters) > maxCharacters {
		return fmt.Errorf("%d characters, at most %d", len(u.Characters), maxCharacters)
	}
	for _, ch := range u.Characters {
		r, size := utf8.DecodeRuneInString(ch)
		if size != len(ch) || !unicode.Is(unicode.Han, r) || r == '々' {
			return fmt.Errorf("character %q is not one Han character", ch)
		}
		if other, ok := chars[ch]; ok {
			return fmt.Errorf("character %s twice in the course (also in unit %s)", ch, other)
		}
		chars[ch] = u.ID
	}
	if len(u.Scripts) > maxGrammar {
		return fmt.Errorf("%d scripts, at most %d", len(u.Scripts), maxGrammar)
	}
	for i, sc := range u.Scripts {
		if !idPattern.MatchString(sc) || len(sc) > maxIDBytes || slices.Contains(u.Scripts[:i], sc) {
			return fmt.Errorf("script %q is not an id or twice", sc)
		}
	}
	if u.Text != nil {
		if u.Text.Body == "" {
			return errors.New("the text has no body")
		}
		if u.Text.Title == "" || len(u.Text.Title) > maxTitleBytes {
			return errors.New("the text has no title or a title longer than 200 bytes")
		}
		if len(u.Text.Body) > maxTextBytes {
			return fmt.Errorf("the text is longer than %d bytes", maxTextBytes)
		}
		if u.Text.Translation != nil {
			if err := u.Text.Translation.checkTextTranslation(language); err != nil {
				return err
			}
		}
	}
	if u.Focus != "" && u.Focus != focusValues[0] && u.Focus != focusValues[1] {
		return fmt.Errorf("focus %q, want listening or speaking", u.Focus)
	}
	if u.For != "" && !slices.Contains(forValues, u.For) {
		return fmt.Errorf("for %q, want pinyin or bopomofo", u.For)
	}
	return u.checkLessons(language)
}

// checkLessons checks a unit's notes and sentence-building items.
func (u Unit) checkLessons(language string) error {
	if len(u.Notes) > maxNotes {
		return fmt.Errorf("%d notes, at most %d", len(u.Notes), maxNotes)
	}
	ids := map[string]bool{}
	for _, n := range u.Notes {
		if err := checkID(n.ID, ids); err != nil {
			return fmt.Errorf("note id %q%w", n.ID, err)
		}
		if len(n.ID) > maxNoteIDBytes {
			// The lesson is served as note-<id>, and a progress event's lesson id is at most maxIDBytes.
			return fmt.Errorf("note id %q is longer than %d bytes", n.ID, maxNoteIDBytes)
		}
		if err := n.check(language); err != nil {
			return fmt.Errorf("note %s: %w", n.ID, err)
		}
	}
	if len(u.Build) > maxBuild {
		return fmt.Errorf("%d sentences to build, at most %d", len(u.Build), maxBuild)
	}
	for i, b := range u.Build {
		if len(b.Tiles) < 2 || len(b.Tiles) > maxTiles {
			return fmt.Errorf("sentence %d to build: %d tiles, 2 to %d", i+1, len(b.Tiles), maxTiles)
		}
		for _, t := range b.Tiles {
			if t == "" || len(t) > maxTitleBytes || !utf8.ValidString(t) {
				return fmt.Errorf("sentence %d to build: an empty or long tile", i+1)
			}
		}
		if err := checkLine(b.Reading, true); err != nil {
			return fmt.Errorf("sentence %d to build: %w", i+1, err)
		}
		if err := checkTaiwanLine(b.Reading, b.Taiwan); err != nil {
			return fmt.Errorf("sentence %d to build: %w", i+1, err)
		}
		if err := b.Translation.checkLineTranslation(language); err != nil {
			return fmt.Errorf("sentence %d to build: translation: %w", i+1, err)
		}
	}
	return nil
}

// checkReadings: for and a note's choice are for a Chinese course only (a Japanese course may ask reading); in a Chinese course, every reading of a note's examples and of the sentences to build is pinyin that
// converts to bopomofo.
func (u Unit) checkReadings(language string) error {
	if language != "zh" {
		// Reading notations, the script choice and Taiwan readings are Chinese settings; a Japanese course may ask
		// about romaji (choice reading).
		if u.hasTaiwan() {
			return errors.New("a Taiwan reading is for a Chinese course only")
		}
		if u.For != "" {
			return fmt.Errorf("for %q is for a Chinese course only", u.For)
		}
		for _, n := range u.Notes {
			if n.Choice != "" && (language != "ja" || n.Choice != choiceReading) {
				return fmt.Errorf("note %s: choice %q is not for a %s course", n.ID, n.Choice, language)
			}
		}
		return nil
	}
	bad := func(r string) bool { return r != "" && bopomofoOf(r, language) == "" }
	for _, n := range u.Notes {
		for _, p := range n.Pages {
			for _, e := range p.Examples {
				if bad(e.Reading) {
					return fmt.Errorf("note %s: the reading %q is not pinyin", n.ID, e.Reading)
				}
				if bad(e.Taiwan) {
					return fmt.Errorf("note %s: the Taiwan reading %q is not pinyin", n.ID, e.Taiwan)
				}
			}
		}
	}
	for _, b := range u.Build {
		if bad(b.Reading) {
			return fmt.Errorf("the reading %q is not pinyin", b.Reading)
		}
		if bad(b.Taiwan) {
			return fmt.Errorf("the Taiwan reading %q is not pinyin", b.Taiwan)
		}
	}
	return nil
}

// hasTaiwan reports whether a unit holds a Taiwan reading (a Chinese course's only).
func (u Unit) hasTaiwan() bool {
	for _, n := range u.Notes {
		for _, p := range n.Pages {
			for _, e := range p.Examples {
				if e.Taiwan != "" {
					return true
				}
			}
		}
	}
	return slices.ContainsFunc(u.Build, func(b BuildItem) bool { return b.Taiwan != "" })
}

// checkTaiwanLine: a Taiwan reading goes with a reading, within the line limit, and differs from it.
func checkTaiwanLine(reading, taiwan string) error {
	if taiwan == "" {
		return nil
	}
	if reading == "" {
		return errors.New("a Taiwan reading without a reading")
	}
	if err := checkLine(taiwan, false); err != nil {
		return err
	}
	if taiwan == reading {
		return fmt.Errorf("the Taiwan reading %q is the reading", taiwan)
	}
	return nil
}

// checkTaiwan checks the course's Taiwan word readings: a Chinese course's, at most 2000, each key a word of at most
// 64 bytes and each reading pinyin that converts to bopomofo.
func (c *Course) checkTaiwan() error {
	if len(c.Taiwan) == 0 {
		return nil
	}
	if c.Language != "zh" {
		return errors.New("taiwan is for a Chinese course only")
	}
	if len(c.Taiwan) > maxTaiwan {
		return fmt.Errorf("taiwan: %d words, at most %d", len(c.Taiwan), maxTaiwan)
	}
	for k, v := range c.Taiwan {
		if k == "" || len(k) > maxIDBytes || !utf8.ValidString(k) || strings.ContainsFunc(k, unicode.IsSpace) {
			return fmt.Errorf("taiwan: the word %q is empty, long or has a space", k)
		}
		if checkLine(v, false) != nil || bopomofoOf(v, c.Language) == "" {
			return fmt.Errorf("taiwan: the reading %q of %s is not pinyin", v, k)
		}
	}
	return nil
}

// checkStress: a stressed title or text is for a language that writes its stress in the word (the profile's stress
// reading); there, a text's readings and every example's reading are the text with stress marks: stripping the marks
// gives it back exactly (#725, as ru-grammar's examples, ruling R14.1).
func (u Unit) checkStress(language string) error {
	stress := lang.ProfileOf(language).StressReading()
	if u.Text != nil && (u.Text.Reading != "" || u.Text.TitleReading != "") {
		if !stress {
			return fmt.Errorf("a stressed text is for a language that writes its stress in the word, not %s", language)
		}
		if u.Text.Reading != "" && (len(u.Text.Reading) > 2*maxTextBytes || lang.StripReading(language, u.Text.Reading) != u.Text.Body) {
			return errors.New("the text's reading is not the body with stress marks")
		}
		if u.Text.TitleReading != "" && (len(u.Text.TitleReading) > 2*maxTitleBytes || lang.StripReading(language, u.Text.TitleReading) != u.Text.Title) {
			return errors.New("the text's title reading is not the title with stress marks")
		}
	}
	if !stress {
		return nil
	}
	for _, n := range u.Notes {
		for i, p := range n.Pages {
			for j, e := range p.Examples {
				if e.Reading != "" && lang.StripReading(language, e.Reading) != e.Text {
					return fmt.Errorf("note %s, page %d, example %d: the reading %q is not the example with stress marks", n.ID, i+1, j+1, e.Reading)
				}
			}
		}
	}
	for i, b := range u.Build {
		if b.Reading != "" && lang.StripReading(language, b.Reading) != strings.Join(b.Tiles, " ") {
			return fmt.Errorf("sentence %d to build: the reading %q is not the tiles with stress marks", i+1, b.Reading)
		}
	}
	return nil
}

// checkSkip checks the words the fill leaves out: at most 2000 distinct written forms of at most 64 bytes, without
// stress marks.
func (c *Course) checkSkip() error {
	if len(c.Skip) > maxSkip {
		return fmt.Errorf("skip: %d words, at most %d", len(c.Skip), maxSkip)
	}
	seen := map[string]bool{}
	for _, w := range c.Skip {
		if w == "" || len(w) > maxIDBytes || !utf8.ValidString(w) || strings.TrimSpace(w) != w || lang.StripStress(w) != w || lang.StripReading(c.Language, w) != w {
			return fmt.Errorf("skip: the word %q is empty, long, padded or has stress marks", w)
		}
		if seen[w] {
			return fmt.Errorf("skip: the word %q twice", w)
		}
		seen[w] = true
	}
	return nil
}

// checkGrammarLanguages checks the grammar packs of other explanation languages: pack ids, language codes, at most 8
// of each.
func (c *Course) checkGrammarLanguages() error {
	if len(c.GrammarLanguages) > maxAlternates {
		return fmt.Errorf("grammarLanguages: %d packs, at most %d", len(c.GrammarLanguages), maxAlternates)
	}
	isPack := func(id string) bool { return id != "" && len(id) <= 128 && packIDPattern.MatchString(id) }
	for p, by := range c.GrammarLanguages {
		if !isPack(p) || len(by) == 0 || len(by) > maxAlternates {
			return fmt.Errorf("grammarLanguages: %q is not a pack id with 1 to %d languages", p, maxAlternates)
		}
		for l, alt := range by {
			if !titleLanguage.MatchString(l) || !isPack(alt) || alt == p {
				return fmt.Errorf("grammarLanguages: %s: %q → %q is not a language code and another pack id", p, l, alt)
			}
		}
	}
	return nil
}

func (n Note) check(language string) error {
	if err := n.Title.check(); err != nil {
		return err
	}
	if n.After != "" && n.After != KindScript {
		return fmt.Errorf("after %q, want script", n.After)
	}
	if n.Choice != "" && !slices.Contains(choiceValues, n.Choice) {
		return fmt.Errorf("choice %q, want script or reading", n.Choice)
	}
	if len(n.Pages) == 0 || len(n.Pages) > maxPages {
		return fmt.Errorf("%d pages, 1 to %d", len(n.Pages), maxPages)
	}
	for i, p := range n.Pages {
		if err := p.Body.checkTranslation(); err != nil {
			return fmt.Errorf("page %d: %w", i+1, err)
		}
		if len(p.Examples) > maxExamples {
			return fmt.Errorf("page %d: %d examples, at most %d", i+1, len(p.Examples), maxExamples)
		}
		for j, e := range p.Examples {
			if err := checkLine(e.Text, false); err != nil {
				return fmt.Errorf("page %d, example %d: %w", i+1, j+1, err)
			}
			if err := checkLine(e.Reading, true); err != nil {
				return fmt.Errorf("page %d, example %d: %w", i+1, j+1, err)
			}
			if err := checkTaiwanLine(e.Reading, e.Taiwan); err != nil {
				return fmt.Errorf("page %d, example %d: %w", i+1, j+1, err)
			}
			if err := e.Translation.checkLineTranslation(language); err != nil {
				return fmt.Errorf("page %d, example %d: translation: %w", i+1, j+1, err)
			}
		}
	}
	if len(n.Checks) > maxChecks {
		return fmt.Errorf("%d checks, at most %d", len(n.Checks), maxChecks)
	}
	for i, c := range n.Checks {
		if err := c.check(); err != nil {
			return fmt.Errorf("check %d: %w", i+1, err)
		}
	}
	return nil
}

func (c Check) check() error {
	if err := c.Prompt.check(); err != nil {
		return fmt.Errorf("prompt: %w", err)
	}
	if c.Say != "" {
		if err := checkLine(c.Say, false); err != nil {
			return err
		}
	}
	if err := c.Answer.check(); err != nil {
		return fmt.Errorf("answer: %w", err)
	}
	if len(c.Wrong) == 0 || len(c.Wrong) > 3 {
		return fmt.Errorf("%d wrong answers, 1 to 3", len(c.Wrong))
	}
	seen := map[string]bool{}
	for _, w := range c.Wrong {
		if err := w.check(); err != nil {
			return fmt.Errorf("wrong answer: %w", err)
		}
		if w["en"] == c.Answer["en"] {
			return errors.New("a wrong answer is the answer")
		}
		if seen[w["en"]] {
			return fmt.Errorf("the wrong answer %q is there twice", w["en"])
		}
		seen[w["en"]] = true
	}
	return nil
}

// checkLine checks one example line: non-empty (unless optional), UTF-8, at most 400 bytes.
func checkLine(s string, optional bool) error {
	if s == "" && optional {
		return nil
	}
	if s == "" || len(s) > maxLineBytes || !utf8.ValidString(s) {
		return fmt.Errorf("an empty or long line (at most %d bytes)", maxLineBytes)
	}
	return nil
}

// grammarLessonID is the lesson part of a grammar point.
func grammarLessonID(point string) string {
	for i := len(point) - 1; i >= 0; i-- {
		if point[i] == ':' {
			return point[i+1:]
		}
	}
	return point
}
