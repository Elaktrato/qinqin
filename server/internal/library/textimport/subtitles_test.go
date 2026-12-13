package textimport

import (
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
