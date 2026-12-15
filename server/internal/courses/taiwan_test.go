package courses

import (
	"testing"

	"qinqin/internal/lexicon"
)

// taiwanReading reads CC-CEDICT's "Taiwan pr." note of the word's own reading.
func TestTaiwanReading(t *testing.T) {
	sense := func(reading string, glosses ...string) lexicon.Sense {
		return lexicon.Sense{Glosses: glosses, Tags: []string{lexicon.TagReading + reading}}
	}
	cases := []struct {
		name    string
		senses  []lexicon.Sense
		reading string
		want    string
	}{
		{"a gloss of its own", []lexicon.Sense{sense("lā jī", "trash", "Taiwan pr. [le4 se4]")}, "lā jī", "lè sè"},
		{"inside a gloss", []lexicon.Sense{sense("hé", "(joining two nouns) and; with (Taiwan pr. [han4])", "sum")}, "hé", "hàn"},
		{"another reading's line does not count", []lexicon.Sense{sense("huó", "to knead", "Taiwan pr. [huo4]"), sense("hé", "and")}, "hé", ""},
		{"an untagged sense counts", []lexicon.Sense{{Glosses: []string{"danger", "Taiwan pr. [wei2]"}}}, "wēi", "wéi"},
		{"a surname line keeps its capital only for a capital reading", []lexicon.Sense{sense("wēi", "tiny", "Taiwan pr. [Wei2]")}, "wēi", "wéi"},
		{"the same as the reading", []lexicon.Sense{sense("qī", "Taiwan pr. [qi1]")}, "qī", ""},
		{"no note", []lexicon.Sense{sense("xīng qī", "week")}, "xīng qī", ""},
		{"a note that does not convert", []lexicon.Sense{sense("qī", "Taiwan pr. [xq9]")}, "qī", ""},
		{"syllables written together", []lexicon.Sense{sense("bù fen", "part", "Taiwan pr. [bu4fen4]")}, "bù fen", "bù fèn"},
		{"a capital reading keeps its capital", []lexicon.Sense{sense("Yà", "Asia", "Taiwan pr. [ya3]")}, "Yà", "Yǎ"},
		{"another number of syllables does not count", []lexicon.Sense{sense("lā jī", "Taiwan pr. [le4]")}, "lā jī", ""},
		{"an erhua reading", []lexicon.Sense{sense("yī huì r", "Taiwan pr. [yi1 hui3 r5]")}, "yī huì r", "yī huǐ r"},
	}
	for _, c := range cases {
		if got := taiwanReading(c.senses, c.reading); got != c.want {
			t.Errorf("%s: taiwanReading = %q, want %q", c.name, got, c.want)
		}
	}
}
