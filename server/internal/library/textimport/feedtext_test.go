package textimport

import (
	"errors"
	"testing"
)

func TestFromHTMLReadsAFeedItemsText(t *testing.T) {
	res, err := FromHTML(`<p>今日は雨です。</p><script>x()</script><p>明日は晴れでしょう。</p>`, "天気", "ja")
	if err != nil {
		t.Fatal(err)
	}
	if res.Title != "天気" || res.Language != "ja" || res.Format != FormatHTML || len(res.Chapters) != 1 {
		t.Fatalf("%+v", res)
	}
	if got := len(res.Chapters[0].Paragraphs); got != 2 {
		t.Fatalf("paragraphs %d", got)
	}
}

func TestFromHTMLRefusesTextWithoutHanOrKana(t *testing.T) {
	if _, err := FromHTML(`<p>Only English here.</p>`, "x", "zh"); !errors.Is(err, ErrEmpty) {
		t.Fatalf("err %v", err)
	}
}

func TestFromHTMLTitlesByTheFirstLineWithoutATitle(t *testing.T) {
	res, err := FromHTML(`<p>他们今天去北京。</p>`, "", "zh")
	if err != nil || res.Title == "" || res.Language != "zh" {
		t.Fatalf("%+v %v", res, err)
	}
}
