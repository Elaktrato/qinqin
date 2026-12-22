package textimport

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

// A text file of millions of one-character paragraphs is refused as soon
// as it passes the paragraph cap, before all of them are built.
func TestTextManyParagraphsMemoryIsBounded(t *testing.T) {
	var b bytes.Buffer
	for b.Len() < MaxBytes-8 {
		b.WriteString("你\n\n")
	}
	data := b.Bytes()
	var err error
	peak := peakHeap(func() {
		_, err = Importer{}.Import(context.Background(), Input{Kind: KindFile, Filename: "a.txt", Data: data, WorkspaceLanguage: "zh"})
	})
	t.Logf("a %d KiB text: err=%v, peak heap %d MiB", len(data)>>10, err, peak>>20)
	if !errors.Is(err, ErrTooLarge) {
		t.Errorf("err = %v, want ErrTooLarge", err)
	}
	if budget := uint64(16 * len(data)); peak > budget {
		t.Errorf("a %d KiB text needed %d MiB of heap, more than %d MiB (16x)", len(data)>>10, peak>>20, budget>>20)
	}
}

// The chapter and paragraph caps of a text hold while it is built: at the
// cap it reads, one past it is ErrTooLarge.
func TestTextChaptersCaps(t *testing.T) {
	if chs, err := textChapters(strings.Repeat("x\n", maxParagraphs)); err != nil || len(chs) == 0 {
		t.Errorf("paragraphs at the cap: %d chapters, err %v", len(chs), err)
	}
	if _, err := textChapters(strings.Repeat("x\n", maxParagraphs+1)); !errors.Is(err, ErrTooLarge) {
		t.Errorf("paragraphs over the cap: err = %v, want ErrTooLarge", err)
	}
	if chs, err := textChapters(strings.Repeat("第1章\nx\n", maxChapters)); err != nil || len(chs) != maxChapters {
		t.Errorf("chapters at the cap: %d chapters, err %v", len(chs), err)
	}
	if _, err := textChapters(strings.Repeat("第1章\nx\n", maxChapters+1)); !errors.Is(err, ErrTooLarge) {
		t.Errorf("chapters over the cap: err = %v, want ErrTooLarge", err)
	}
	// Line ends of every kind still split lines; blank lines are dropped.
	chs, err := textChapters("a\r\nb\rc\n\n\r\n d \n")
	if err != nil || len(chs) != 1 || len(chs[0].Paragraphs) != 4 || chs[0].Paragraphs[3][0].Text != "d" {
		t.Errorf("line ends: %+v, err %v", chs, err)
	}
}

// A subtitle file is refused as soon as it has more cues with text than
// maxCues; cues without text do not count, and repeated lines, which are
// merged into one paragraph, do not make a file too large on their own.
func TestSubtitleCueCap(t *testing.T) {
	srt := strings.Repeat("0:1-->\nx\n\n", maxCues+1)
	if _, err := subtitleChapters(srt, FormatSRT); !errors.Is(err, ErrTooLarge) {
		t.Errorf("srt: err = %v, want ErrTooLarge", err)
	}
	ass := "[Events]\nFormat: Start, End, Text\n" + strings.Repeat("Dialogue: 0:0:1.00,0:0:2.00,x\n", maxCues+1)
	if _, err := subtitleChapters(ass, FormatASS); !errors.Is(err, ErrTooLarge) {
		t.Errorf("ass: err = %v, want ErrTooLarge", err)
	}
	repeated := strings.Repeat("0:1-->\nx\n\n", maxParagraphs+1)
	if chs, err := subtitleChapters(repeated, FormatSRT); err != nil || len(chs) == 0 {
		t.Errorf("repeated cues: %d chapters, err %v", len(chs), err)
	}
	empty := strings.Repeat("0:1-->\n\n", maxParagraphs+1) + "0:2-->\n你好\n"
	if chs, err := subtitleChapters(empty, FormatSRT); err != nil || len(chs) != 1 || len(chs[0].Paragraphs) != 1 {
		t.Errorf("empty cues: %d chapters, err %v", len(chs), err)
	}
}
