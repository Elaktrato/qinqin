package textimport

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// A ten-minute window longer than chapterMaxChars is cut into parts; each
// part keeps the cues of its own paragraphs (#470).
func TestSubtitleSplitKeepsCues(t *testing.T) {
	var b strings.Builder
	line := strings.Repeat("长", 900)
	for i := range 30 {
		fmt.Fprintf(&b, "%d\n00:00:%02d,000 --> 00:00:%02d,500\n%s%d\n\n", i+1, i, i, line, i)
	}
	chs, err := subtitleChapters(b.String(), FormatSRT)
	if err != nil {
		t.Fatal(err)
	}
	if len(chs) < 2 {
		t.Fatalf("want the window split, got %d chapters", len(chs))
	}
	next := int64(0)
	for _, c := range chs {
		if len(c.Cues) != len(c.Paragraphs) {
			t.Fatalf("chapter %q: %d cues for %d paragraphs", c.Title, len(c.Cues), len(c.Paragraphs))
		}
		for _, q := range c.Cues {
			if q.Start != next*1000 || q.End != next*1000+500 {
				t.Fatalf("cue %d: %+v", next, q)
			}
			next++
		}
	}
	if next != 30 {
		t.Fatalf("%d cues, want 30", next)
	}
}

// Plain text has no cues.
func TestTextHasNoCues(t *testing.T) {
	chs, err := textChapters("第一章\n你好。\n")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range chs {
		if c.Cues != nil {
			t.Fatalf("text chapter with cues: %+v", c.Cues)
		}
	}
}

// A second subtitle is read whatever its language (#554), never past the import's size, and only from subtitles.
func TestReadSubtitleLines(t *testing.T) {
	got, err := ReadSubtitleLines("a.srt", []byte("1\n00:00:01,000 --> 00:00:02,000\nHello\n"), "ja")
	if err != nil || got.Format != FormatSRT || len(got.Lines) != 1 || got.Lines[0] != (Line{Start: 1000, End: 2000, Text: "Hello"}) {
		t.Fatalf("%+v %v", got, err)
	}
	if _, err := ReadSubtitleLines("a.srt", make([]byte, MaxBytes+1), "zh"); !errors.Is(err, ErrTooLarge) {
		t.Errorf("over MaxBytes: %v", err)
	}
	if _, err := ReadSubtitleLines("a.epub", []byte("PK\x03\x04"), "zh"); !errors.Is(err, ErrUnsupported) {
		t.Errorf("an epub: %v", err)
	}
	if _, err := ReadSubtitleLines("a.srt", []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}, "zh"); !errors.Is(err, ErrUnsupported) {
		t.Errorf("a picture named .srt: %v", err)
	}
}
