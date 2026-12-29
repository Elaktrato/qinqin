package dict_test

import (
	"reflect"
	"testing"

	"qinqin/internal/dbtest"
)

// The everyday reading a learner meets first leads, whatever CC-CEDICT's file order: by the glosses of its everyday
// lines (看 kàn "to see" before kān "to look after"), and a reading cedict-first.tsv lists before a count that
// misleads (告诉 gàosu "to tell" before gào sù "to press charges", both one gloss). The lines follow their reading.
func TestLexiconCedictEverydayReadingFirst(t *testing.T) {
	sqlDB := dbtest.Open(t)
	importLexiconPack(t, sqlDB, cedictLexPack(t, `看 看 [kan1] /to look after; to take care of/to watch; to guard/
看 看 [kan4] /to see; to look at/to read/to watch/to visit; to call on/to consider; to regard as/
告訴 告诉 [gao4 su4] /to press charges; to file a complaint/
告訴 告诉 [gao4 su5] /to tell; to inform; to let know/
便宜 便宜 [bian4 yi2] /convenient/
便宜 便宜 [pian2 yi5] /cheap; inexpensive/a petty advantage/to let sb off lightly/
`))
	kan := lexByKey(t, sqlDB, "zh", "character", "看")
	if got := readingList(kan); len(got) < 2 || got[0] != "pinyin|kàn|kan" || got[1] != "pinyin|kān|kan" {
		t.Errorf("看 readings = %v, want kàn first", got)
	}
	if got, want := senseGlosses(t, sqlDB, kan), []string{"cedict-lex: to see; to look at/to read/to watch/to visit; to call on/to consider; to regard as", "cedict-lex: to look after; to take care of/to watch; to guard"}; !reflect.DeepEqual(got, want) {
		t.Errorf("看 senses = %v, want %v", got, want)
	}
	gaosu := lexByKey(t, sqlDB, "zh", "word", "告诉")
	if got := readingList(gaosu); len(got) == 0 || got[0] != "pinyin|gào su|gaosu" {
		t.Errorf("告诉 readings = %v, want gào su (cedict-first.tsv) first", got)
	}
	if got := senseGlosses(t, sqlDB, gaosu); len(got) != 2 || got[0] != "cedict-lex: to tell; to inform; to let know" {
		t.Errorf("告诉 senses = %v, want to tell first", got)
	}
	pianyi := lexByKey(t, sqlDB, "zh", "word", "便宜")
	if got := readingList(pianyi); len(got) == 0 || got[0] != "pinyin|pián yi|pianyi" {
		t.Errorf("便宜 readings = %v, want pián yi first", got)
	}
}
