package librivox

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"qinqin/internal/library"
	"qinqin/internal/library/sources"
)

const (
	// maxAudioBytes caps one chapter's recording (a 64 kbit/s MP3 of two hours is about 58 MB).
	maxAudioBytes = 64 << 20
	// audioTTL is how long a fetched recording is kept before it is fetched again: LibriVox recordings do not change.
	audioTTL = 365 * 24 * time.Hour
)

// Source serves the shelf as a library source (Search, Describe, Fetch by book id) and the books' recordings
// (Audio), fetched from archive.org through the shared sources client and kept in its cache.
type Source struct {
	c *sources.HTTPClient
	// base is where the archive.org items are (archiveBase; a test server in tests).
	base string
	// One fetch per recording at a time: a player asks for the same file several times at once (ranges).
	mu       sync.Mutex
	inFlight map[string]*fetch
}

type fetch struct {
	done chan struct{}
	path string
	err  error
}

var (
	_ sources.Source    = (*Source)(nil)
	_ sources.Describer = (*Source)(nil)
)

// New returns the shelf's source; c fetches the recordings and may reach only archive.org and its servers.
func New(c *sources.HTTPClient) *Source {
	return &Source{c: c.For(func(u *url.URL) error {
		if !hostAllowed(u) {
			return errors.New("librivox: not an archive.org address")
		}
		return nil
	}), base: archiveBase, inFlight: map[string]*fetch{}}
}

// hostAllowed: an https address of archive.org or one of its servers (a download redirects to the one holding it).
func hostAllowed(u *url.URL) bool {
	h := strings.ToLower(u.Hostname())
	return u.Scheme == "https" && (h == "archive.org" || strings.HasSuffix(h, ".archive.org"))
}

// archiveBase is the address archive.org serves an item's files under (it redirects to the server holding them).
const archiveBase = "https://archive.org/download/"

// ID is "librivox".
func (*Source) ID() string { return SourceID }

func result(b Book) sources.Result {
	return sources.Result{SourceID: b.ID, Title: b.Title, Author: b.Author, Language: b.Language, Note: b.Level + " · LibriVox"}
}

// Search returns the books whose title or author contains q (case folded; at most limit); an empty query finds
// nothing.
func (*Source) Search(_ context.Context, q string, limit int) ([]sources.Result, error) {
	q = strings.ToLower(strings.TrimSpace(q))
	out := []sources.Result{}
	if q == "" {
		return out, nil
	}
	books, err := Books()
	if err != nil {
		return nil, err
	}
	for _, b := range books {
		if len(out) >= limit {
			break
		}
		if strings.Contains(strings.ToLower(b.Title), q) || strings.Contains(strings.ToLower(b.Author), q) {
			out = append(out, result(b))
		}
	}
	return out, nil
}

// Describe returns a book's catalogue line; an unknown id is sources.ErrNotFound.
func (*Source) Describe(_ context.Context, id string) (sources.Result, error) {
	b, ok := Find(id)
	if !ok {
		return sources.Result{}, sources.ErrNotFound
	}
	return result(b), nil
}

// Fetch returns a book for the library: one chapter per recorded section, its paragraphs as plain text. The
// timings stay on the shelf (AudiobookTiming): the library keeps the text only. An unknown id is sources.ErrNotFound.
func (*Source) Fetch(_ context.Context, id string) (sources.Imported, error) {
	b, ok := Find(id)
	if !ok {
		return sources.Imported{}, sources.ErrNotFound
	}
	chapters := make([]library.Chapter, len(b.Chapters))
	for i, c := range b.Chapters {
		paragraphs := make([]library.Paragraph, len(c.Paragraphs))
		for j, p := range c.Paragraphs {
			paragraphs[j] = library.Paragraph{{Text: p}}
		}
		chapters[i] = library.Chapter{Title: c.Title, Paragraphs: paragraphs}
	}
	return sources.Imported{
		Meta: library.Book{
			Language: b.Language, Title: b.Title, Author: b.Author, Source: SourceID, SourceID: b.ID,
			SourceURL: b.LibriVox.URL,
			Attribution: fmt.Sprintf("LibriVox recording read by %s (%s). Text: %s, %s %s.",
				strings.Join(b.Readers(), ", "), b.LibriVox.URL, b.Edition, b.Text.Library, b.Text.URL),
			LicenseNote: fmt.Sprintf("Public domain: the LibriVox recording is dedicated to the public domain; %s died in %d.",
				b.Author, b.AuthorDied),
		},
		Chapters: chapters,
	}, nil
}

// Audio returns the path of a chapter's recording in the cache, fetching it from archive.org first if it is not
// there. An unknown book or chapter is sources.ErrNotFound.
func (s *Source) Audio(ctx context.Context, id string, chapter int) (string, error) {
	b, ok := Find(id)
	if !ok || chapter < 0 || chapter >= len(b.Chapters) {
		return "", sources.ErrNotFound
	}
	raw := s.base + b.LibriVox.Archive + "/" + b.Chapters[chapter].File
	s.mu.Lock()
	f, busy := s.inFlight[raw]
	if !busy {
		f = &fetch{done: make(chan struct{})}
		s.inFlight[raw] = f
	}
	s.mu.Unlock()
	if !busy {
		// The fetch outlives the request that started it (the others wait on it), so it has its own deadline.
		go func() {
			fctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Minute)
			defer cancel()
			f.path, f.err = s.c.GetFile(fctx, raw, maxAudioBytes, audioTTL)
			s.mu.Lock()
			delete(s.inFlight, raw)
			s.mu.Unlock()
			close(f.done)
		}()
	}
	select {
	case <-f.done:
		return f.path, f.err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// Audiobook is one book of the shelf (GET /api/library/audiobooks): everything but the text and the timings.
type Audiobook struct {
	ID          string             `json:"id"`
	Language    string             `json:"language"`
	Level       string             `json:"level"`
	Title       string             `json:"title"`
	Author      string             `json:"author"`
	Readers     []string           `json:"readers"`
	DurationMs  int                `json:"durationMs"`
	Chapters    []AudiobookChapter `json:"chapters"`
	LibriVoxURL string             `json:"librivoxUrl"`
	TextLibrary string             `json:"textLibrary"`
	TextURL     string             `json:"textUrl"`
}

// AudiobookChapter is one chapter of an Audiobook.
type AudiobookChapter struct {
	Title      string   `json:"title"`
	Readers    []string `json:"readers"`
	DurationMs int      `json:"durationMs"`
}

// Catalogue lists the books of language ("" for every language) in shelf order; never nil.
func Catalogue(language string) []Audiobook {
	out := []Audiobook{}
	books, err := Books()
	if err != nil {
		return out
	}
	for _, b := range books {
		if language != "" && b.Language != language {
			continue
		}
		chapters := make([]AudiobookChapter, len(b.Chapters))
		for i, c := range b.Chapters {
			chapters[i] = AudiobookChapter{Title: c.Title, Readers: c.Readers, DurationMs: c.DurationMs}
		}
		out = append(out, Audiobook{
			ID: b.ID, Language: b.Language, Level: b.Level, Title: b.Title, Author: b.Author, Readers: b.Readers(),
			DurationMs: b.DurationMs(), Chapters: chapters, LibriVoxURL: b.LibriVox.URL,
			TextLibrary: b.Text.Library, TextURL: b.Text.URL,
		})
	}
	return out
}

// AudiobookTiming is the time of every word of a book (GET /api/library/audiobooks/{id}/timing), a list per chapter.
type AudiobookTiming struct {
	ID       string                   `json:"id"`
	Chapters []AudiobookChapterTiming `json:"chapters"`
}

// AudiobookChapterTiming is one chapter's recording length and words: [paragraph, start, end, startMs, endMs] each.
type AudiobookChapterTiming struct {
	DurationMs int    `json:"durationMs"`
	Words      []Word `json:"words"`
}

// TimingOf returns a book's timings.
func TimingOf(id string) (AudiobookTiming, bool) {
	b, ok := Find(id)
	if !ok {
		return AudiobookTiming{}, false
	}
	t := AudiobookTiming{ID: b.ID, Chapters: make([]AudiobookChapterTiming, len(b.Chapters))}
	for i, c := range b.Chapters {
		t.Chapters[i] = AudiobookChapterTiming{DurationMs: c.DurationMs, Words: c.Words}
	}
	return t, true
}
