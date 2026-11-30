package sentences_test

import (
	"testing"

	"qinqin/internal/lexicon"
	"qinqin/internal/sentences"
)

// A sentence pack never attaches to a headword a local dictionary made
// (#299): a word only the local file has is skipped.
func TestSentencePackSkipsLocalHeadwords(t *testing.T) {
	e := newExamplesEnv(t)
	tx, err := e.db.BeginTx(e.ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	local := &lexicon.Entry{Language: "zh", Kind: "word", Key: lexicon.LocalKey("yomitan-local", "电脑", "diàn nǎo"),
		Forms: []lexicon.Form{{Text: "电脑"}}, Readings: []lexicon.Reading{{Type: "pinyin", Value: "diàn nǎo", Plain: "dian nao"}}}
	if _, err := (lexicon.Store{DB: e.db}).PutTx(e.ctx, tx, local, 0); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	res, err := sentences.ImportPack(e.ctx, e.db, buildPack(t, "zh-local", `{"entries":[{"word":"电脑","sentences":[
		{"hanzi":"我的电脑。","pinyin":"","translation":"My computer."}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if res.Sentences != 0 || len(res.Skipped) != 1 {
		t.Fatalf("result = %+v, want 电脑 skipped", res)
	}
}
