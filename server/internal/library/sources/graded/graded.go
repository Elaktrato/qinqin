// Package graded holds the graded readers (#231): short stories, dialogues and informational texts written for
// qinqin at each level of a word level list (≈ HSK 1–4, ≈ N5–N3, A1–B1 for German, Russian, Portuguese, Malay,
// Spanish, Lithuanian, French, Italian and English, Beginner and Intermediate for Korean), five a level, CC BY-SA 4.0, reviewed by agents acting
// as teachers. They are embedded project data (texts/*.json, the format in docs/contracts/graded/), served as the
// library source "graded": a text is added to a workspace's library as a book (a short text as one chapter, a story
// in chapters chapter by chapter). The level rule (rule.go)
// is what the level check (level_test.go) holds every text to.
package graded

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/lang"
)

// FormatVersion is the text file format of docs/contracts/graded/README.md.
const FormatVersion = 1

// License is the licence every text file carries: the project's own text (CC BY-SA 4.0).
const License = "CC-BY-SA-4.0"

// The kinds of text.
const (
	KindStory    = "story"
	KindDialogue = "dialogue"
	KindInfo     = "info"
)

// Limits of the format.
const (
	maxTitleRunes     = 40
	maxParagraphs     = 80
	maxParagraphRunes = 600
	maxNames          = 10
	maxStoryNames     = 20
	minChapters       = 2
	maxChapters       = 12
	maxNameRunes      = 20
	maxGlosses        = 8
	maxWordRunes      = 20
	maxReadingRunes   = 60
	maxMeaningRunes   = 120
	maxLevels         = 12
	maxLevelNameRunes = 20
)

// File is one language's text file.
type File struct {
	Version       int      `json:"version"`
	Language      string   `json:"language"`
	Scheme        string   `json:"scheme"`
	Levels        []string `json:"levels"`
	License       string   `json:"license"`
	Attribution   string   `json:"attribution"`
	HumanReviewed bool     `json:"humanReviewed"`
	Texts         []Text   `json:"texts"`
}

// Text is one graded text: a short text (paragraphs and glosses) or a longer story in chapters (chapters, each
// with its own paragraphs and glosses; the text's own paragraphs and glosses are then empty).
type Text struct {
	ID         string    `json:"id"`
	Level      int       `json:"level"`
	Kind       string    `json:"kind"`
	Title      string    `json:"title"`
	Paragraphs []string  `json:"paragraphs,omitempty"`
	Chapters   []Chapter `json:"chapters,omitempty"`
	Names      []string  `json:"names"`
	Glosses    []Gloss   `json:"glosses"`
	// Questions about a short text (questions.go); a story keeps them in its chapters.
	Questions []Question `json:"questions,omitempty"`
}

// Chapter is one chapter of a story: read in one sitting, held to the story's level on its own with its own
// glosses.
type Chapter struct {
	Title      string     `json:"title"`
	Paragraphs []string   `json:"paragraphs"`
	Glosses    []Gloss    `json:"glosses"`
	Questions  []Question `json:"questions,omitempty"`
}

// Story reports whether a text is a story in chapters.
func (t Text) Story() bool { return len(t.Chapters) > 0 }

// Parts are the parts a text is read and checked in: its chapters, or the short text itself as one part.
func (t Text) Parts() []Chapter {
	if t.Story() {
		return t.Chapters
	}
	return []Chapter{{Title: t.Title, Paragraphs: t.Paragraphs, Glosses: t.Glosses, Questions: t.Questions}}
}

// AllParagraphs are a text's paragraphs, chapter after chapter.
func (t Text) AllParagraphs() []string {
	var out []string
	for _, c := range t.Parts() {
		out = append(out, c.Paragraphs...)
	}
	return out
}

// AllGlosses are the glosses of every part, each word once (Parse holds a word to one gloss in a story).
func (t Text) AllGlosses() []Gloss {
	out := []Gloss{}
	seen := map[string]bool{}
	for _, c := range t.Parts() {
		for _, g := range c.Glosses {
			if !seen[g.Word] {
				seen[g.Word] = true
				out = append(out, g)
			}
		}
	}
	return out
}

// Gloss is a word above the text's level, with its reading and a short English meaning.
type Gloss struct {
	Word    string `json:"word"`
	Reading string `json:"reading"`
	Meaning string `json:"meaning"`
}

var (
	languageRe = regexp.MustCompile(`^[a-z]{2,3}$`)
	idRe       = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
)

// Parse reads and checks a text file; every refusal says what is wrong.
func Parse(raw []byte) (File, error) {
	var f File
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return File{}, fmt.Errorf("graded: %w", err)
	}
	if err := f.check(); err != nil {
		return File{}, fmt.Errorf("graded: %w", err)
	}
	return f, nil
}

func (f *File) check() error {
	if f.Version != FormatVersion {
		return fmt.Errorf("version %d, want %d", f.Version, FormatVersion)
	}
	if !languageRe.MatchString(f.Language) {
		return fmt.Errorf("language %q is not a language code", f.Language)
	}
	if strings.TrimSpace(f.Scheme) == "" {
		return errors.New("no scheme")
	}
	if len(f.Levels) == 0 || len(f.Levels) > maxLevels {
		return fmt.Errorf("levels: %d, want 1 to %d", len(f.Levels), maxLevels)
	}
	for i, l := range f.Levels {
		if !plain(l, maxLevelNameRunes) || slices.Contains(f.Levels[:i], l) {
			return fmt.Errorf("levels: %q is empty, too long or repeated", l)
		}
	}
	if f.License != License {
		return fmt.Errorf("license %q, want %s", f.License, License)
	}
	if strings.TrimSpace(f.Attribution) == "" {
		return errors.New("no attribution")
	}
	if len(f.Texts) == 0 {
		return errors.New("no texts")
	}
	seen := map[string]bool{}
	for i := range f.Texts {
		t := &f.Texts[i]
		if t.Names == nil {
			t.Names = []string{}
		}
		if t.Glosses == nil {
			t.Glosses = []Gloss{}
		}
		if err := f.checkText(t); err != nil {
			return fmt.Errorf("text %q: %w", t.ID, err)
		}
		if seen[t.ID] {
			return fmt.Errorf("text %q: id repeated", t.ID)
		}
		seen[t.ID] = true
	}
	return nil
}

func (f *File) checkText(t *Text) error {
	if len(t.ID) > 40 || !idRe.MatchString(t.ID) || !strings.HasPrefix(t.ID, f.Language+"-") {
		return fmt.Errorf("id must be %s- and lowercase letters, digits and hyphens (at most 40)", f.Language)
	}
	if t.Level < 0 || t.Level >= len(f.Levels) {
		return fmt.Errorf("level %d is not one of the %d levels", t.Level, len(f.Levels))
	}
	switch t.Kind {
	case KindStory, KindDialogue, KindInfo:
	default:
		return fmt.Errorf("kind %q is not story, dialogue or info", t.Kind)
	}
	if !plain(t.Title, maxTitleRunes) {
		return fmt.Errorf("title must be 1 to %d characters without control characters", maxTitleRunes)
	}
	if t.Story() {
		if t.Kind != KindStory {
			return fmt.Errorf("kind %q: only a story has chapters", t.Kind)
		}
		if len(t.Paragraphs) > 0 || len(t.Glosses) > 0 || len(t.Questions) > 0 {
			return errors.New("a story keeps its paragraphs, glosses and questions in its chapters")
		}
		if len(t.Chapters) < minChapters || len(t.Chapters) > maxChapters {
			return fmt.Errorf("chapters: %d, want %d to %d", len(t.Chapters), minChapters, maxChapters)
		}
	}
	for i := range t.Chapters {
		c := &t.Chapters[i]
		if c.Glosses == nil {
			c.Glosses = []Gloss{}
		}
		if !plain(c.Title, maxTitleRunes) || slices.ContainsFunc(t.Chapters[:i], func(o Chapter) bool { return o.Title == c.Title }) {
			return fmt.Errorf("chapter %d: title must be 1 to %d characters without control characters, not repeated", i+1, maxTitleRunes)
		}
	}
	for i, c := range t.Parts() {
		if err := f.checkPart(c); err != nil {
			if t.Story() {
				return fmt.Errorf("chapter %d: %w", i+1, err)
			}
			return err
		}
	}
	// The catalogue lists a story's glosses once per word, so a word is glossed the same way in every chapter.
	first := map[string]Gloss{}
	for i, c := range t.Parts() {
		for _, g := range c.Glosses {
			if o, ok := first[g.Word]; ok && o != g {
				return fmt.Errorf("chapter %d: gloss %q differs from an earlier chapter's", i+1, g.Word)
			}
			first[g.Word] = g
		}
	}
	body := Body(t.AllParagraphs())
	limit := maxNames
	if t.Story() {
		limit = maxStoryNames
	}
	if len(t.Names) > limit {
		return fmt.Errorf("names: %d, at most %d", len(t.Names), limit)
	}
	for _, n := range t.Names {
		if !plain(n, maxNameRunes) || !strings.Contains(body, n) {
			return fmt.Errorf("name %q is empty, too long or not in the text", n)
		}
	}
	return nil
}

// checkPart checks the paragraphs and glosses of a short text or of one chapter.
func (f *File) checkPart(c Chapter) error {
	words := WordLanguage(f.Language)
	if len(c.Paragraphs) == 0 || len(c.Paragraphs) > maxParagraphs {
		return fmt.Errorf("paragraphs: %d, want 1 to %d", len(c.Paragraphs), maxParagraphs)
	}
	for _, p := range c.Paragraphs {
		if strings.TrimSpace(p) != p || p == "" || utf8.RuneCountInString(p) > maxParagraphRunes {
			return fmt.Errorf("paragraph %q is empty, padded or longer than %d characters", short(p), maxParagraphRunes)
		}
		if problem := f.scriptProblem(p); problem != "" {
			return fmt.Errorf("paragraph %q has %s", short(p), problem)
		}
	}
	if len(c.Glosses) > maxGlosses {
		return fmt.Errorf("gloss: %d glosses, at most %d", len(c.Glosses), maxGlosses)
	}
	glossed := map[string]bool{}
	for _, g := range c.Glosses {
		reading := plain(g.Reading, maxReadingRunes) || (words && g.Reading == "")
		if !plain(g.Word, maxWordRunes) || !reading || !plain(g.Meaning, maxMeaningRunes) {
			return fmt.Errorf("gloss %q needs a word, a reading and a meaning (at most %d, %d and %d characters)",
				g.Word, maxWordRunes, maxReadingRunes, maxMeaningRunes)
		}
		if glossed[g.Word] {
			return fmt.Errorf("gloss %q repeated", g.Word)
		}
		glossed[g.Word] = true
	}
	return f.checkQuestions(c.Questions)
}

// scriptProblem says what a paragraph, question or option has that the language's text may not ("" when nothing):
// a control character; in Chinese and Japanese ASCII letters or digits; in a word language digits or a letter outside
// its script.
func (f *File) scriptProblem(s string) string {
	words := WordLanguage(f.Language)
	for _, r := range s {
		switch {
		case unicode.IsControl(r):
			return "a control character"
		case !words && r < utf8.RuneSelf && (unicode.IsLetter(r) || unicode.IsDigit(r)):
			return "Latin letters or digits"
		case words && unicode.IsDigit(r):
			return "digits"
		case words && unicode.IsLetter(r) && !lang.FitsScript(f.Language, string(r)):
			return "a letter outside the language's script"
		}
	}
	return ""
}

// plain: not empty, not padded, at most n runes, no control characters.
func plain(s string, n int) bool {
	if s == "" || strings.TrimSpace(s) != s || utf8.RuneCountInString(s) > n {
		return false
	}
	return !strings.ContainsFunc(s, unicode.IsControl)
}

func short(s string) string {
	r := []rune(s)
	if len(r) > 12 {
		return string(r[:12]) + "…"
	}
	return s
}

// WordLanguage reports whether a language is written in words with spaces between them (German, Russian,
// Portuguese...): its paragraphs are written in the language's own script (no digits), a gloss's reading may be
// empty and its texts' length counts words. The Han languages (zh, ja) are written without spaces: no ASCII letters
// or digits, a reading on every gloss, length in letters.
func WordLanguage(language string) bool { return lang.ProfileOf(language).Segmentation == "spaces" }

// Length is a text's length: for a word language the number of words of its paragraphs (runs of letters, joined by
// an apostrophe or a hyphen), else the number of letters (Han, kana; punctuation and spaces not counted).
func Length(language string, t Text) int {
	words := WordLanguage(language)
	n := 0
	for _, p := range t.AllParagraphs() {
		in := false
		rs := []rune(p)
		for i, r := range rs {
			letter := unicode.IsLetter(r) || unicode.Is(unicode.Mn, r)
			if !words {
				if unicode.IsLetter(r) {
					n++
				}
				continue
			}
			joiner := (r == '-' || r == '\'' || r == '’') && in && i+1 < len(rs) && unicode.IsLetter(rs[i+1])
			if letter && !in {
				n++
			}
			in = letter || joiner
		}
	}
	return n
}

//go:embed texts/*.json
var embedded embed.FS

var (
	loadOnce sync.Once
	files    []File
	loadErr  error
)

// Files returns the embedded text files, in language code order (de, en, es, fr, it, ja, ko, lt, ms, pt, ru, zh). A file that does not parse is a build bug;
// the tests parse every one.
func Files() ([]File, error) {
	loadOnce.Do(func() {
		names, err := fs.Glob(embedded, "texts/*.json")
		if err != nil {
			loadErr = err
			return
		}
		slices.Sort(names)
		for _, n := range names {
			raw, err := embedded.ReadFile(n)
			if err != nil {
				loadErr = err
				return
			}
			f, err := Parse(raw)
			if err != nil {
				loadErr = fmt.Errorf("%s: %w", n, err)
				return
			}
			files = append(files, f)
		}
	})
	return files, loadErr
}
