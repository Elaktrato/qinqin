package hearing

import "testing"

func TestSpellNumbers(t *testing.T) {
	for _, c := range []struct{ lang, target, heard, want string }{
		{"zh", "一", "1", "一"},
		{"zh", "我二十五岁", "我25岁", "我二十五岁"},
		{"zh", "十", "10", "十"},
		{"zh", "一百零一", "101", "一百零一"},
		{"zh", "一百一十", "110", "一百一十"},
		{"zh", "一千零一十", "1010", "一千零一十"},
		{"zh", "零", "0", "零"},
		{"zh", "两千", "2000", "两千"},
		{"zh", "两个", "2个", "两个"},
		{"zh", "两百二十", "220", "两百二十"},
		{"zh", "二十二", "22", "二十二"},
		{"zh-TW", "兩個", "2個", "兩個"},
		{"zh", "二千", "2000", "二千"},
		{"ja", "百", "100", "百"},
		{"ja", "千百", "1100", "千百"},
		{"ja", "二十一", "21", "二十一"},
		{"ja", "百十", "110", "百十"},
		{"ja", "ゼロ", "0", "0"},
		{"zh", "電話", "12345", "12345"},
		{"zh", "零一", "01", "01"},
		{"zh", "3个", "3个", "3个"}, // the target has digits: as heard
		{"en", "one", "1", "1"},
	} {
		if got := SpellNumbers(c.lang, c.target, c.heard); got != c.want {
			t.Errorf("SpellNumbers(%q, %q, %q) = %q, want %q", c.lang, c.target, c.heard, got, c.want)
		}
	}
}

func TestSpelledNumbersCompare(t *testing.T) {
	heard := SpellNumbers("zh", "一", "1")
	if r := Compare("zh", Text{Written: "一", Reading: "yi1"}, Text{Written: heard, Reading: "yi1"}); r.Understood != UnderstoodAll {
		t.Errorf("一 heard as 1: %+v", r)
	}
}

func TestGlideInitialsGiveNoInitialHint(t *testing.T) {
	r := Compare("zh", Text{Written: "眼", Reading: "yan3"}, Text{Written: "年", Reading: "nian2"})
	for _, h := range r.Units[0].Hints {
		if h.Kind == "initial" {
			t.Errorf("y against n gave an initial hint: %+v", h)
		}
	}
}

func TestHasUnits(t *testing.T) {
	for s, want := range map[string]bool{"!!": false, "😀": false, "。": false, "你好": true, "a": true, "かな": true} {
		if HasUnits(s) != want {
			t.Errorf("HasUnits(%q) = %v", s, !want)
		}
	}
}

func TestReadingFits(t *testing.T) {
	for _, c := range []struct {
		lang, text, reading string
		want                bool
	}{
		{"zh", "你好", "nǐ hǎo", true},
		{"zh", "你好", "ni3hao3", true},
		{"zh", "你好", "nǐ hǎo ma", false},   // one syllable too many
		{"zh", "你好吗", "nǐ hǎo", false},     // cut short
		{"zh", "你好", "not pinyin!", false}, // does not parse
		{"zh", "OK", "ou1", false},         // not Han
		{"ja", "日本", "にほん", true},
		{"ja", "日本", "nihon", false},
		{"ko", "안녕", "annyeong", false},
	} {
		if got := ReadingFits(c.lang, c.text, c.reading); got != c.want {
			t.Errorf("ReadingFits(%q, %q, %q) = %v", c.lang, c.text, c.reading, got)
		}
	}
}

func TestVoicingPair(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"が", "か", true}, {"ぱ", "ば", true}, {"ぱ", "は", false}, {"ぷ", "ふ", false}, {"か", "か", false}, {"ぎゃ", "きゃ", true}} {
		if voicingPair(c.a, c.b) != c.want || voicingPair(c.b, c.a) != c.want {
			t.Errorf("voicingPair(%q, %q) want %v", c.a, c.b, c.want)
		}
	}
}
