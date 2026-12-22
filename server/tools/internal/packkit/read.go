// Package packkit holds what the data-pack tools share (Portuguese plan §4, "Shared tooling, not copies"): reading a
// kaikki.org extract (wiktextract JSONL, plain or gzip) line by line, cleaning its text, and writing a pack (manifest,
// one-entry-per-line data files, the CC BY-SA 4.0 legal code). germanpacks reads its extract through it;
// portuguesepacks reads both Wiktionaries' extracts and writes its packs with it.
package packkit

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// MaxLine is the longest extract line read (a few Wiktionary entries run to megabytes); a longer line stops the run.
const MaxLine = 64 << 20

// Open opens a plain or gzip file (told apart by its magic bytes).
func Open(path string) (io.ReadCloser, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	br := bufio.NewReaderSize(f, 1<<16)
	if magic, _ := br.Peek(2); bytes.Equal(magic, []byte{0x1f, 0x8b}) {
		zr, err := gzip.NewReader(br)
		if err != nil {
			f.Close()
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		return readCloser{zr, f}, nil
	}
	return readCloser{br, f}, nil
}

// readCloser reads from Reader and closes the underlying file.
type readCloser struct {
	io.Reader
	f *os.File
}

func (r readCloser) Close() error { return r.f.Close() }

// EachLine calls fn with every non-blank line of a JSONL extract (the bytes are only valid during the call) and its
// line number. It stops at the first error fn returns, and at a line longer than MaxLine.
func EachLine(r io.Reader, fn func(line []byte, n int) error) (lines int, err error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 1<<20), MaxLine)
	for sc.Scan() {
		lines++
		b := sc.Bytes()
		if len(bytes.TrimSpace(b)) == 0 {
			continue
		}
		if err := fn(b, lines); err != nil {
			return lines, err
		}
	}
	if err := sc.Err(); err != nil {
		if errors.Is(err, bufio.ErrTooLong) {
			return lines, fmt.Errorf("line %d is longer than %d bytes", lines+1, MaxLine)
		}
		return lines, err
	}
	return lines, nil
}

var spaceRun = regexp.MustCompile(`\s+`)

// CleanText drops invalid UTF-8, control and bidi characters and zero-width spaces, and collapses white space.
func CleanText(s string) string {
	if !utf8.ValidString(s) {
		s = strings.ToValidUTF8(s, "")
	}
	s = strings.Map(func(r rune) rune {
		if (r >= 0x202A && r <= 0x202E) || (r >= 0x2066 && r <= 0x2069) || r == 0x200B {
			return -1
		}
		if unicode.IsControl(r) && !unicode.IsSpace(r) {
			return -1
		}
		return r
	}, s)
	return strings.TrimSpace(spaceRun.ReplaceAllString(s, " "))
}

// FileSHA256 is the size and the SHA-256 (hex) of a file, for a pack's ATTRIBUTION.md and the build report.
func FileSHA256(path string) (int64, string, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, "", err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return 0, "", err
	}
	return n, hex.EncodeToString(h.Sum(nil)), nil
}
