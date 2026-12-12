package textimport

import (
	"context"
	"errors"
	"testing"
)

// #324: the content decides binary or text; the name only picks among the
// text formats. A name and a content that disagree are refused.
func TestImportRefusesContentTheNameDoesNotMatch(t *testing.T) {
	ctx := context.Background()
	zipData := miniEpub(t, "zh", "<p>你好</p>")
	png := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")
	cases := []struct {
		name string
		in   Input
	}{
		{"a text named .epub", Input{Kind: KindFile, Filename: "book.epub", Data: []byte("你好，世界")}},
		{"a zip named .txt", Input{Kind: KindFile, Filename: "book.txt", Data: zipData}},
		{"a zip named .srt", Input{Kind: KindFile, Filename: "subs.srt", Data: zipData}},
		{"a picture named .srt", Input{Kind: KindFile, Filename: "subs.srt", Data: png}},
		{"a picture without a name", Input{Kind: KindFile, Data: png}},
		{"a pdf named .txt", Input{Kind: KindFile, Filename: "a.txt", Data: []byte("%PDF-1.7\n你好")}},
		{"a zip pasted", Input{Kind: KindPaste, Data: zipData}},
	}
	for _, c := range cases {
		c.in.WorkspaceLanguage = "zh"
		if _, err := (Importer{}).Import(ctx, c.in); !errors.Is(err, ErrUnsupported) {
			t.Errorf("%s: %v, want ErrUnsupported", c.name, err)
		}
	}
	// An epub without a name is still read as one.
	if r, err := (Importer{}).Import(ctx, Input{Kind: KindFile, Data: zipData, WorkspaceLanguage: "zh"}); err != nil || r.Format != FormatEpub {
		t.Fatalf("nameless epub: %+v %v", r, err)
	}
}

// #324: a title never carries bidi overrides or isolates, whichever source
// it comes from (the confirmed title, the file's own metadata, the text).
func TestTitlesDropBidiControls(t *testing.T) {
	r, err := (Importer{}).Import(context.Background(), Input{Kind: KindPaste, Data: []byte("你好"),
		Title: "a\u202eb\u2066c\u2069\u200fd", WorkspaceLanguage: "zh"})
	if err != nil || r.Title != "abcd" {
		t.Fatalf("title %q (%v), want abcd", r.Title, err)
	}
	r, err = (Importer{}).Import(context.Background(), Input{Kind: KindPaste, Data: []byte("\u202e你好世界"), WorkspaceLanguage: "zh"})
	if err != nil || r.Title != "你好世界" {
		t.Fatalf("title %q (%v), want 你好世界", r.Title, err)
	}
}
