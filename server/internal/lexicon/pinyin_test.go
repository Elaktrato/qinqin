package lexicon_test

import (
	"context"
	"strings"
	"testing"

	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
)

// PinyinReadings keeps the tone marks, takes the best-ranked entry's first
// reading, answers only the forms an entry has, leaves out a local
// dictionary's headwords for NoLocal and a caller who may not see them,
// and names no form in an error.
func TestPinyinReadingsKeepTheTones(t *testing.T) {
	st := newStore(t)
	dict := addDictionary(t, st, "cedict")
	put := func(key string, pri int, readings []string, forms ...string) {
		e := &lexicon.Entry{Language: "zh", Kind: "word", Key: key, Pri: pri, Senses: []lexicon.Sense{{Glosses: []string{key}}}}
		for _, r := range readings {
			e.Readings = append(e.Readings, lexicon.Reading{Type: "pinyin", Value: r})
		}
		for _, f := range forms {
			e.Forms = append(e.Forms, lexicon.Form{Text: f})
		}
		mustPut(t, st, e, dict)
	}
	put("学校", 0, []string{"xué xiào"}, "学校", "學校")
	put("行a", 0, []string{"háng"}, "行")
	put("行b", 5, []string{"xíng", "héng"}, "行")
	local := addDictionary(t, st, "my-dict")
	put(lexicon.LocalKey("my-dict", "樂", "lè"), 9, []string{"lè"}, "樂")
	if _, err := st.Put(context.Background(), &lexicon.Entry{Language: "ja", Kind: "word", Key: "学",
		Forms: []lexicon.Form{{Text: "学"}}, Readings: []lexicon.Reading{{Type: "pinyin", Value: "manabu"}}}, local); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	got, err := st.PinyinReadings(ctx, []string{"学校", "學校", "行", "学", "樂", "无"})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"学校": "xué xiào", "學校": "xué xiào", "行": "xíng", "樂": "lè"}
	if len(got) != len(want) {
		t.Errorf("PinyinReadings = %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("PinyinReadings[%s] = %q, want %q", k, got[k], v)
		}
	}
	if got, err := (lexicon.Store{DB: st.DB, NoLocal: true}).PinyinReadings(ctx, []string{"樂"}); err != nil || len(got) != 0 {
		t.Errorf("NoLocal: %v %v, want nothing", got, err)
	}
	if got, err := st.PinyinReadings(pack.HideLocal(ctx), []string{"樂"}); err != nil || len(got) != 0 {
		t.Errorf("hidden local packs: %v %v, want nothing", got, err)
	}
	if got, err := st.PinyinReadings(ctx, nil); err != nil || len(got) != 0 {
		t.Errorf("no forms: %v %v", got, err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := st.PinyinReadings(cancelled, []string{"PRIVACY-MARKER-語"}); err == nil || strings.Contains(err.Error(), "PRIVACY-MARKER") {
		t.Errorf("error %v: want one that names no form", err)
	}
}

func TestPinyinLongestMatchThenCharacters(t *testing.T) {
	st := newStore(t)
	dict := addDictionary(t, st, "cedict")
	put := func(kind, key, reading string, pri int, forms ...string) {
		e := &lexicon.Entry{Language: "zh", Kind: kind, Key: key, Pri: pri,
			Readings: []lexicon.Reading{{Type: "pinyin", Value: reading}},
			Senses:   []lexicon.Sense{{Glosses: []string{key}}}}
		for _, f := range forms {
			e.Forms = append(e.Forms, lexicon.Form{Text: f})
		}
		mustPut(t, st, e, dict)
	}
	put("word", "红楼梦", "Hóng lóu mèng", 0, "红楼梦", "紅樓夢")
	put("word", "红楼", "hóng lóu", 0, "红楼")
	put("character", "红", "hóng", 0, "红", "紅")
	put("character", "楼", "lóu", 0, "楼", "樓")
	put("character", "梦", "mèng", 0, "梦", "夢")
	put("character", "曹", "Cáo", 0, "曹")
	put("character", "雪", "xuě", 0, "雪")
	put("character", "芹", "qín", 0, "芹")
	put("character", "女", "nǚ", 0, "女")
	// two entries share a form: the higher priority one decides
	put("character", "行", "háng", 0, "行")
	put("word", "行", "xíng", 5, "行")
	// a Japanese entry with the same form never answers
	if _, err := st.Put(context.Background(), &lexicon.Entry{Language: "ja", Kind: "word", Key: "梦x",
		Forms: []lexicon.Form{{Text: "梦"}}, Readings: []lexicon.Reading{{Type: "pinyin", Value: "yume"}}}, dict); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	for in, want := range map[string]string{
		"红楼梦":          "hong lou meng",
		"紅樓夢":          "hong lou meng",
		"《红楼梦》第1回":     "hong lou meng", // unknown characters and punctuation drop
		"梦红楼":          "meng hong lou",
		"曹, 雪芹":        "cao xue qin",
		"女":            "nv",
		"行":            "xing",
		"Dream of Red": "",
		"":             "",
	} {
		got, err := st.Pinyin(ctx, in)
		if err != nil || got != want {
			t.Errorf("Pinyin(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	// An error names a count, never the text (the natural voice's privacy
	// rule: no lexicon error carries what a learner typed).
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := st.Pinyin(cancelled, "隱私PRIVACY-MARKER語"); err == nil || strings.Contains(err.Error(), "PRIVACY-MARKER") || strings.Contains(err.Error(), "隱私") {
		t.Errorf("error %v: want one that quotes no text", err)
	}
}
