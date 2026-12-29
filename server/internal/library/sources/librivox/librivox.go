// Package librivox holds the audiobooks shelf: LibriVox recordings of public-domain books with the text they were
// read from (Project Gutenberg, Aozora Bunko, Wikisource or Lib.ru), every word of the text timed on the recording (docs/contracts/audiobooks/README.md). The
// books are embedded project data (books/*.json, written by scripts/audiobooks/build.py); the recordings stay on
// archive.org and are fetched once per chapter into the server's cache when a learner first plays them. A book is
// added to a workspace's library like any library source's ("librivox"): one chapter per recorded section.
package librivox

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
	"unicode/utf8"
)

// SourceID is the library source id of the audiobooks (a book's source).
const SourceID = "librivox"

// Limits of the format.
const (
	maxChapters       = 40
	maxParagraphs     = 400
	maxParagraphRunes = 4000
	maxWords          = 20000
	// MaxChapterMs is the longest recorded chapter the shelf takes (two hours).
	MaxChapterMs = 2 * 60 * 60 * 1000
	// MinMatched is the smallest share of a chapter's letters the speech model must have heard as written: below it
	// the timings are guesses, and the chapter does not belong on the shelf.
	MinMatched = 0.85
)

// Book is one audiobook of the shelf.
type Book struct {
	ID         string    `json:"id"`
	Language   string    `json:"language"`
	Level      string    `json:"level"`
	Title      string    `json:"title"`
	Author     string    `json:"author"`
	AuthorDied int       `json:"authorDied"`
	Edition    string    `json:"edition"`
	LibriVox   LibriVox  `json:"librivox"`
	Text       Text      `json:"text"`
	Chapters   []Chapter `json:"chapters"`
}

// LibriVox names the recording: the LibriVox project, its page and its archive.org item.
type LibriVox struct {
	ID      int    `json:"id"`
	URL     string `json:"url"`
	Archive string `json:"archive"`
}

// Text names the library and the page the text is from.
type Text struct {
	Library string `json:"library"`
	URL     string `json:"url"`
}

// textURLs are the libraries a text may come from, each with the form of its page addresses.
var textURLs = map[string]*regexp.Regexp{
	"Project Gutenberg": regexp.MustCompile(`^https://www\.gutenberg\.org/ebooks/[1-9][0-9]{0,6}$`),
	"Aozora Bunko":      regexp.MustCompile(`^https://www\.aozora\.gr\.jp/cards/[0-9]{6}/files/[0-9]+_[0-9]+\.html$`),
	"Wikisource":        regexp.MustCompile(`^https://[a-z]{2}\.wikisource\.org/wiki/[^\s?#]+$`),
	"Lib.ru":            regexp.MustCompile(`^https://az\.lib\.ru/[a-z]/[a-z0-9_]+/text_[0-9a-z_-]+\.shtml$`),
}

func (t Text) valid() bool {
	re, ok := textURLs[t.Library]
	return ok && re.MatchString(t.URL)
}

// Word is one word's place and time: paragraph, start and end code-point offsets in it, start and end milliseconds
// on the chapter's recording.
type Word [5]int

// Chapter is one recorded section: its title, readers, the MP3 file of the archive.org item, its length, the share
// of letters the speech model heard as written, its paragraphs and the time of every word.
type Chapter struct {
	Title      string   `json:"title"`
	TextURL    string   `json:"textUrl"`
	Readers    []string `json:"readers"`
	File       string   `json:"file"`
	DurationMs int      `json:"durationMs"`
	Matched    float64  `json:"matched"`
	Paragraphs []string `json:"paragraphs"`
	Words      []Word   `json:"words"`
}

//go:embed books/*.json
var booksFS embed.FS

var (
	loadOnce sync.Once
	loaded   []Book
	loadErr  error
)

// Books returns the shelf in file order (by id); an error names the first file that breaks the format.
func Books() ([]Book, error) {
	loadOnce.Do(func() { loaded, loadErr = load(booksFS) })
	return loaded, loadErr
}

func load(fsys fs.FS) ([]Book, error) {
	names, err := fs.Glob(fsys, "books/*.json")
	if err != nil {
		return nil, err
	}
	slices.Sort(names)
	out := make([]Book, 0, len(names))
	for _, name := range names {
		raw, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, err
		}
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		var b Book
		if err := dec.Decode(&b); err != nil {
			return nil, fmt.Errorf("librivox: %s: %w", name, err)
		}
		if want := "books/" + b.ID + ".json"; name != want {
			return nil, fmt.Errorf("librivox: %s: id %q does not match the file name", name, b.ID)
		}
		if err := b.check(); err != nil {
			return nil, fmt.Errorf("librivox: %s: %w", name, err)
		}
		out = append(out, b)
	}
	return out, nil
}

var (
	idPattern      = regexp.MustCompile(`^[a-z]{2}-[a-z0-9-]{1,60}$`)
	archivePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,99}$`)
	filePattern    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,150}\.mp3$`)
	levels         = []string{"A1", "A2", "B1", "B2", "C1", "C2"}
	languages      = []string{"de", "en", "es", "fr", "it", "ja", "pt", "ru", "zh"}
)

func (b Book) check() error {
	switch {
	case !idPattern.MatchString(b.ID) || !strings.HasPrefix(b.ID, b.Language+"-"):
		return fmt.Errorf("bad id %q", b.ID)
	case !slices.Contains(languages, b.Language):
		return fmt.Errorf("language %q is not on the shelf", b.Language)
	case !slices.Contains(levels, b.Level):
		return fmt.Errorf("bad level %q", b.Level)
	case b.Title == "" || b.Author == "" || b.Edition == "":
		return errors.New("title, author and edition are required")
	case b.AuthorDied <= 0:
		return errors.New("authorDied is required")
	case b.LibriVox.ID <= 0 || !strings.HasPrefix(b.LibriVox.URL, "https://librivox.org/") || !archivePattern.MatchString(b.LibriVox.Archive):
		return errors.New("bad librivox reference")
	case !b.Text.valid():
		return errors.New("bad text reference")
	case len(b.Chapters) == 0 || len(b.Chapters) > maxChapters:
		return fmt.Errorf("%d chapters (1 to %d)", len(b.Chapters), maxChapters)
	}
	for i, c := range b.Chapters {
		if !(Text{Library: b.Text.Library, URL: c.TextURL}).valid() {
			return fmt.Errorf("chapter %d: textUrl %q is not a page of %s", i+1, c.TextURL, b.Text.Library)
		}
		if err := c.check(); err != nil {
			return fmt.Errorf("chapter %d: %w", i+1, err)
		}
	}
	return nil
}

func (c Chapter) check() error {
	switch {
	case c.Title == "" || len(c.Readers) == 0:
		return errors.New("title and readers are required")
	case !filePattern.MatchString(c.File):
		return fmt.Errorf("bad file %q", c.File)
	case c.DurationMs <= 0 || c.DurationMs > MaxChapterMs:
		return fmt.Errorf("bad duration %d", c.DurationMs)
	case c.Matched < MinMatched || c.Matched > 1:
		return fmt.Errorf("matched %.3f is under %.2f", c.Matched, MinMatched)
	case len(c.Paragraphs) == 0 || len(c.Paragraphs) > maxParagraphs:
		return fmt.Errorf("%d paragraphs", len(c.Paragraphs))
	case len(c.Words) == 0 || len(c.Words) > maxWords:
		return fmt.Errorf("%d words", len(c.Words))
	}
	runes := make([]int, len(c.Paragraphs))
	for i, p := range c.Paragraphs {
		runes[i] = utf8.RuneCountInString(p)
		if runes[i] == 0 || runes[i] > maxParagraphRunes || strings.TrimSpace(p) != p {
			return fmt.Errorf("paragraph %d: empty, too long or padded", i+1)
		}
	}
	prevP, prevEnd, prevMs := 0, 0, 0
	for i, w := range c.Words {
		p, s, e, a, z := w[0], w[1], w[2], w[3], w[4]
		switch {
		case p < 0 || p >= len(c.Paragraphs) || s < 0 || e <= s || e > runes[p]:
			return fmt.Errorf("word %d: place out of its paragraph", i+1)
		case p < prevP || (p == prevP && s < prevEnd):
			return fmt.Errorf("word %d: out of order", i+1)
		case a < prevMs || z < a || z > c.DurationMs:
			return fmt.Errorf("word %d: time out of order or past the end", i+1)
		}
		prevP, prevEnd, prevMs = p, e, a
	}
	return nil
}

// Find returns the book with id.
func Find(id string) (Book, bool) {
	books, err := Books()
	if err != nil {
		return Book{}, false
	}
	for _, b := range books {
		if b.ID == id {
			return b, true
		}
	}
	return Book{}, false
}

// Languages are the shelf's languages that have books, in the order of the first book of each.
func Languages() []string {
	books, _ := Books()
	out := []string{}
	for _, b := range books {
		if !slices.Contains(out, b.Language) {
			out = append(out, b.Language)
		}
	}
	return out
}

// Readers are the book's readers, each once, in chapter order.
func (b Book) Readers() []string {
	out := []string{}
	for _, c := range b.Chapters {
		for _, r := range c.Readers {
			if !slices.Contains(out, r) {
				out = append(out, r)
			}
		}
	}
	return out
}

// DurationMs is the length of all the book's recordings.
func (b Book) DurationMs() int {
	total := 0
	for _, c := range b.Chapters {
		total += c.DurationMs
	}
	return total
}
