package textimport

import (
	"context"
	"testing"
)

// The text import's readers (#324): encodings, plain text, srt, vtt, ass,
// epub and HTML articles. Nothing panics; what is read has chapters.

var fuzzNames = []string{"", "a.txt", "a.srt", "a.vtt", "a.ass", "a.epub", "a.md"}

func FuzzImportFile(f *testing.F) {
	f.Add([]byte("第一章 朝\n今日は雨です。\n"), uint8(1))
	f.Add([]byte("1\n00:00:01,000 --> 00:00:02,000\n你好\n\n2\n00:00:03,000 --> 00:00:04,000\n<i>再见</i>\n"), uint8(2))
	f.Add([]byte("WEBVTT\n\n00:01.000 --> 00:02.000 align:start\n<v Bob>你好</v>\n"), uint8(3))
	f.Add([]byte("[Script Info]\nScriptType: v4.00+\n[Events]\nFormat: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text\nDialogue: 0,0:00:01.00,0:00:02.00,Default,,0,0,0,,{\\i1}你好\\N世界\n"), uint8(4))
	f.Add([]byte("\xff\xfe\x60\x4f\x7d\x59"), uint8(1))
	f.Add([]byte{0x82, 0xb1, 0x82, 0xf1, 0x82, 0xc9, 0x82, 0xbf, 0x82, 0xcd}, uint8(0))
	f.Fuzz(func(t *testing.T, data []byte, which uint8) {
		name := fuzzNames[int(which)%len(fuzzNames)]
		for _, lang := range []string{"zh", "ja"} {
			r, err := (Importer{}).Import(context.Background(), Input{Kind: KindFile, Filename: name, Data: data, WorkspaceLanguage: lang})
			if err == nil && len(r.Chapters) == 0 {
				t.Fatalf("read %q without chapters", name)
			}
			checkCues(t, r)
		}
	})
}

// checkCues: a subtitle import has one cue per paragraph, each within
// [0, cueMaxMs) and ending at or after its start; anything else has none.
func checkCues(t *testing.T, r Result) {
	t.Helper()
	for _, c := range r.Chapters {
		if !isSubtitles(r.Format) {
			if c.Cues != nil {
				t.Fatalf("%s chapter with cues", r.Format)
			}
			continue
		}
		if len(c.Cues) != len(c.Paragraphs) {
			t.Fatalf("%d cues for %d paragraphs", len(c.Cues), len(c.Paragraphs))
		}
		for _, q := range c.Cues {
			if q.Start < 0 || q.End < q.Start || q.End >= cueMaxMs {
				t.Fatalf("cue %+v", q)
			}
		}
	}
}

func FuzzArticle(f *testing.F) {
	f.Add([]byte(`<html><head><title>T</title></head><body><nav>x</nav><article><h1>标题</h1><p>你好。</p></article></body></html>`), "text/html; charset=utf-8")
	f.Add([]byte(`<meta charset="shift_jis"><p>`+"\x82\xb1\x82\xf1"+`</p>`), "text/html")
	f.Fuzz(func(t *testing.T, data []byte, ctype string) {
		article(data, ctype)
	})
}

func FuzzDecode(f *testing.F) {
	f.Add([]byte("你好"), "zh")
	f.Add([]byte{0xc4, 0xe3, 0xba, 0xc3}, "zh")
	f.Add([]byte{0xa7, 0x41, 0xa6, 0x6e}, "zh")
	f.Add([]byte{0xa4, 0xb3, 0xa4, 0xf3}, "ja")
	f.Fuzz(func(t *testing.T, data []byte, lang string) {
		decode(data, lang)
	})
}

// The subtitle readers alone (#470: the video player's lines and times come
// from them): nothing panics, and the cues keep their rule.
func FuzzSubtitles(f *testing.F) {
	f.Add("1\n00:00:01,000 --> 00:00:02,000\n你好\n", uint8(0))
	f.Add("WEBVTT\n\n00:01.000 --> 00:02.000 align:start\n<v Bob>你好</v>\n", uint8(1))
	f.Add("[Events]\nFormat: Start, End, Text\nDialogue: 0:00:01.00,0:00:02.00,{\\p1}m 0 0{\\p0}你好\n", uint8(2))
	formats := []Format{FormatSRT, FormatVTT, FormatASS}
	f.Fuzz(func(t *testing.T, text string, which uint8) {
		format := formats[int(which)%len(formats)]
		chs, err := subtitleChapters(text, format)
		if err != nil {
			return
		}
		checkCues(t, Result{Format: format, Chapters: chs})
	})
}

// A second subtitle (#554): any bytes under any name. Nothing panics; what is read has lines in time order, each
// within [0, cueMaxMs), ending at or after its start, with text.
func FuzzSubtitleLines(f *testing.F) {
	f.Add([]byte("1\n00:00:01,000 --> 00:00:02,000\nHello\n"), uint8(1))
	f.Add([]byte("WEBVTT\n\n00:01.000 --> 00:02.000\nGuten Tag\n"), uint8(0))
	f.Add([]byte("[Events]\nFormat: Start, End, Text\nDialogue: 0:00:01.00,0:00:02.00,{\\i1}Bonjour\n"), uint8(3))
	f.Fuzz(func(t *testing.T, data []byte, which uint8) {
		name := fuzzNames[int(which)%len(fuzzNames)]
		for _, lang := range []string{"zh", "ja"} {
			r, err := ReadSubtitleLines(name, data, lang)
			if err != nil {
				continue
			}
			if len(r.Lines) == 0 || !isSubtitles(r.Format) {
				t.Fatalf("read %q as %s with %d lines", name, r.Format, len(r.Lines))
			}
			for i, l := range r.Lines {
				if l.Start < 0 || l.End < l.Start || l.End >= cueMaxMs || l.Text == "" || (i > 0 && l.Start < r.Lines[i-1].Start) {
					t.Fatalf("line %d %+v", i, l)
				}
			}
		}
	})
}

// The pages a device sends for a PDF (#469): untrusted JSON. Nothing panics; what is read has chapters, each with
// a page in range, in order.
func FuzzPDFPayload(f *testing.F) {
	f.Add([]byte(`{"title":"中文","author":"","vertical":false,"pages":[{"page":1,"label":"1","text":"你好。\n我喝茶。"}]}`))
	f.Add([]byte(`{"vertical":true,"pages":[{"page":2,"label":"ii","text":"私は学校に行きます。"},{"page":9,"label":"","text":" "}]}`))
	f.Add([]byte(`{"pages":[{"page":1e3,"label":null,"text":"水"}]}`))
	f.Add([]byte(`[]`))
	f.Fuzz(func(t *testing.T, data []byte) {
		for _, lang := range []string{"zh", "ja"} {
			r, err := (Importer{}).Import(context.Background(), Input{Kind: KindPDF, Filename: "a.pdf", Data: data, WorkspaceLanguage: lang})
			if err != nil {
				continue
			}
			if len(r.Chapters) == 0 {
				t.Fatal("read without chapters")
			}
			last := 0
			for _, c := range r.Chapters {
				if c.Page < last || c.Page < 1 || c.Page > pdfMaxPages || len(c.Paragraphs) == 0 {
					t.Fatalf("chapter %q page %d after %d", c.Title, c.Page, last)
				}
				last = c.Page
			}
		}
	})
}
