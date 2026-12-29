package librivox_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"unicode/utf8"

	"qinqin/internal/library/sources"
	"qinqin/internal/library/sources/librivox"
)

// TestShippedBooks: every book parses and passes the format's checks (Books fails otherwise), its author died more
// than 70 years before this year's rights cut-off (the EU term), and every chapter's words cover its text.
func TestShippedBooks(t *testing.T) {
	books, err := librivox.Books()
	if err != nil {
		t.Fatal(err)
	}
	if len(books) == 0 {
		t.Fatal("the shelf is empty")
	}
	for _, b := range books {
		if b.AuthorDied > 1955 {
			t.Errorf("%s: %s died in %d, not yet public domain in the EU in 2026", b.ID, b.Author, b.AuthorDied)
		}
		for i, c := range b.Chapters {
			letters := 0
			for _, p := range c.Paragraphs {
				for _, r := range p {
					if r >= 'A' && r <= 'z' || r > 0x7f {
						letters++
					}
				}
			}
			covered := 0
			for _, w := range c.Words {
				covered += w[2] - w[1]
			}
			if covered*2 < letters {
				t.Errorf("%s chapter %d: words cover %d of about %d letters", b.ID, i+1, covered, letters)
			}
		}
	}
}

func book(t *testing.T) librivox.Book {
	t.Helper()
	books, err := librivox.Books()
	if err != nil || len(books) == 0 {
		t.Fatalf("Books: %v", err)
	}
	return books[0]
}

func TestSourceFetch(t *testing.T) {
	src := librivox.New(sources.NewHTTPClient(t.TempDir(), "ua"))
	if src.ID() != "librivox" {
		t.Fatalf("ID = %q", src.ID())
	}
	b := book(t)
	imp, err := src.Fetch(context.Background(), b.ID)
	if err != nil {
		t.Fatal(err)
	}
	m := imp.Meta
	if m.Source != "librivox" || m.SourceID != b.ID || m.Language != b.Language || m.Title != b.Title || m.SourceURL != b.LibriVox.URL {
		t.Fatalf("meta = %+v", m)
	}
	if !strings.Contains(m.Attribution, b.Readers()[0]) || !strings.Contains(m.Attribution, b.Gutenberg.URL) || !strings.Contains(m.LicenseNote, "Public domain") {
		t.Fatalf("attribution %q, licence %q", m.Attribution, m.LicenseNote)
	}
	if len(imp.Chapters) != len(b.Chapters) {
		t.Fatalf("%d chapters, want %d", len(imp.Chapters), len(b.Chapters))
	}
	for i, c := range imp.Chapters {
		if c.Title != b.Chapters[i].Title || len(c.Paragraphs) != len(b.Chapters[i].Paragraphs) || c.Paragraphs[0][0].Text != b.Chapters[i].Paragraphs[0] {
			t.Fatalf("chapter %d = %+v", i, c)
		}
	}
	if _, err := src.Fetch(context.Background(), "xx-none"); !errors.Is(err, sources.ErrNotFound) {
		t.Fatalf("unknown id: %v", err)
	}
	if r, err := src.Describe(context.Background(), b.ID); err != nil || r.SourceID != b.ID || r.Language != b.Language {
		t.Fatalf("Describe = %+v, %v", r, err)
	}
}

func TestSourceSearch(t *testing.T) {
	src := librivox.New(sources.NewHTTPClient(t.TempDir(), "ua"))
	b := book(t)
	got, err := src.Search(context.Background(), strings.ToUpper(b.Author), 10)
	if err != nil || len(got) == 0 || got[0].SourceID != b.ID {
		t.Fatalf("Search(author) = %+v, %v", got, err)
	}
	if got, _ := src.Search(context.Background(), "  ", 10); len(got) != 0 {
		t.Fatalf("empty query found %+v", got)
	}
}

func TestCatalogueAndTiming(t *testing.T) {
	b := book(t)
	all := librivox.Catalogue("")
	if len(all) == 0 || all[0].ID != b.ID || all[0].DurationMs != b.DurationMs() || len(all[0].Chapters) != len(b.Chapters) {
		t.Fatalf("Catalogue = %+v", all)
	}
	if got := librivox.Catalogue("zz"); got == nil || len(got) != 0 {
		t.Fatalf("Catalogue(zz) = %#v", got)
	}
	tm, ok := librivox.TimingOf(b.ID)
	if !ok || len(tm.Chapters) != len(b.Chapters) || len(tm.Chapters[0].Words) != len(b.Chapters[0].Words) {
		t.Fatalf("TimingOf = %+v, %v", tm, ok)
	}
	if _, ok := librivox.TimingOf("xx-none"); ok {
		t.Fatal("TimingOf(unknown) found a book")
	}
}

// TestWordsInText: a word's offsets name letters of its paragraph (the Reader's code-point offsets).
func TestWordsInText(t *testing.T) {
	for _, b := range []librivox.Book{book(t)} {
		for _, c := range b.Chapters {
			for _, w := range c.Words[:min(len(c.Words), 200)] {
				p := []rune(c.Paragraphs[w[0]])
				word := string(p[w[1]:w[2]])
				r, _ := utf8.DecodeRuneInString(word)
				if !(r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r > 0x7f || r >= '0' && r <= '9') {
					t.Fatalf("%s: word %q does not start with a letter", b.ID, word)
				}
			}
		}
	}
}

// TestAudio: a chapter's recording is fetched once, however many requests ask for it at the same time, and
// served from the cache after; an unknown book or chapter is ErrNotFound without a request.
func TestAudio(t *testing.T) {
	b := book(t)
	var hits atomic.Int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path != "/"+b.LibriVox.Archive+"/"+b.Chapters[0].File {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte("ID3 fake mp3"))
	}))
	defer ts.Close()
	c := sources.NewHTTPClient(t.TempDir(), "ua")
	c.AllowPrivate = true
	src := librivox.NewAt(c, ts.URL+"/")
	var wg sync.WaitGroup
	paths := make([]string, 4)
	errs := make([]error, 4)
	for i := range paths {
		wg.Add(1)
		go func() {
			defer wg.Done()
			paths[i], errs[i] = src.Audio(context.Background(), b.ID, 0)
		}()
	}
	wg.Wait()
	for i := range paths {
		if errs[i] != nil {
			t.Fatalf("Audio: %v", errs[i])
		}
		body, err := os.ReadFile(paths[i])
		if err != nil || string(body) != "ID3 fake mp3" {
			t.Fatalf("cached body %q, %v", body, err)
		}
	}
	if _, err := src.Audio(context.Background(), b.ID, 0); err != nil {
		t.Fatal(err)
	}
	if n := hits.Load(); n != 1 {
		t.Fatalf("%d requests, want 1", n)
	}
	for _, tc := range []struct {
		id string
		n  int
	}{{"xx-none", 0}, {b.ID, -1}, {b.ID, len(b.Chapters)}} {
		if _, err := src.Audio(context.Background(), tc.id, tc.n); !errors.Is(err, sources.ErrNotFound) {
			t.Fatalf("Audio(%s, %d) = %v", tc.id, tc.n, err)
		}
	}
	if n := hits.Load(); n != 1 {
		t.Fatalf("%d requests after the refusals, want 1", n)
	}
}

// TestNewRefusesOtherHosts: the shelf's client reaches archive.org only, over https.
func TestNewRefusesOtherHosts(t *testing.T) {
	for host, want := range map[string]bool{
		"https://archive.org/download/x/y.mp3":              true,
		"https://dn710806.ca.archive.org/0/items/x/y.mp3":   true,
		"http://archive.org/download/x/y.mp3":               false,
		"https://archive.org.evil.example/download/x/y.mp3": false,
		"https://example.com/download/x/y.mp3":              false,
		"https://notarchive.org/download/x/y.mp3":           false,
	} {
		if got := librivox.HostAllowed(host); got != want {
			t.Errorf("HostAllowed(%s) = %v, want %v", host, got, want)
		}
	}
}
