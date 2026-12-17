package pinyin

import "testing"

func TestReadQueryTones(t *testing.T) {
	for _, q := range []string{"wo3men5", "wo3men0", "wo3men", "wǒmen", "Wǒ men", "nv3", "nu:3", "nü3'er2", "ma3", "zhong1g", "sāngè"} {
		if _, ok := ReadQueryTones(q); !ok {
			t.Errorf("ReadQueryTones(%q) not ok", q)
		}
	}
	// No tone given, or not pinyin: nothing to rank by.
	for _, q := range []string{"women", "ma", "hello", "中国", "3ma", "ma33", "ma-3", "", "nǐ hǎo ẃ", "mý3"} {
		if _, ok := ReadQueryTones(q); ok {
			t.Errorf("ReadQueryTones(%q) ok, want not", q)
		}
	}
}

func TestMatchTones(t *testing.T) {
	for _, c := range []struct {
		query, reading string
		prefix, want   bool
	}{
		{"ma3", "mǎ", false, true},
		{"ma3", "mā", false, false},
		{"wo3men5", "wǒ men", false, true},
		{"wo3men0", "wǒ men", false, true},
		{"wo3men0", "wǒmen", false, false}, // written together: not read, ranks in the plain tiers
		{"ke3neng2", "kěnéng", false, false},
		{"ke3neng2", "kě néng", false, true},
		{"m1", "m̄", false, true},
		{"m4", "m̄", false, false},
		{"hao3", "ha\u030co", false, true}, // a decomposed reading
		{"upan2", "u pán", false, true},
		{"mjin1", "M jin1", false, false}, // an upper-case M is an abbreviation, no syllable
		{"Zhong1guo2", "Zhōng guó", false, true},
		{"wo3men5", "wo3 men5", false, true},
		{"wo3men", "wǒ men", false, true},
		{"women5", "wǒ men", false, true},
		{"wo4men", "wǒ men", false, false},
		{"wo3men1", "wǒ men", false, false},
		{"wǒmen", "wǒ men", false, true},
		{"ma3", "mǎ shàng", false, false},
		{"ma3", "mǎ shàng", true, true},
		{"ma3", "mǎi", true, false}, // a toned syllable is whole
		{"mǎ", "mǎi", true, false},
		{"zhong1g", "zhōng guó", true, true},
		{"zhong1g", "zhòng guó", true, false},
		{"zhong1guo2", "zhōng guó rén", true, true},
		{"xi1an", "xiān", false, false}, // a digit inside a syllable
		{"xi'an1", "xiān", false, false},
		{"xian1", "xiān", false, true},
		{"sāngè", "sān gè", false, true}, // no split of the query needed
		{"san1ge4", "sān gè", false, true},
		{"lv4", "lǜ", false, true},
		{"nu:3", "nǚ", false, true},
		{"nü3er2", "nǚ ér", false, true},
		{"ju2", "jú", false, true},
		{"dian3r", "diǎnr", false, true},
		{"Jie2ke4", "Jié kè · Lún dūn", true, true},
		{"bu4pa4", "bù pà guān , zhǐ pà guǎn", true, true},
		{"dian3r", "dian3r5", false, true},
		{"na3", "na3 r5", true, true}, // CC-CEDICT's erhua
		{"na3", "nǎr", true, true},
		{"na3r", "na3 r5", false, true},
		{"na3r1", "na3 r5", false, false},
	} {
		q, ok := ReadQueryTones(c.query)
		if !ok {
			t.Fatalf("ReadQueryTones(%q) not ok", c.query)
		}
		// A reading ReadingTones cannot read never matches.
		r, ok := ReadingTones(c.reading)
		if got := ok && MatchTones(q, r, c.prefix); got != c.want {
			t.Errorf("MatchTones(%q, %q, prefix %v) = %v, want %v", c.query, c.reading, c.prefix, got, c.want)
		}
	}
}

func TestReadingTonesRefusesToneZero(t *testing.T) {
	// 0 is a query's spelling of the neutral tone; the device refuses such a reading too.
	for _, r := range []string{"ma0", "wo3 men0"} {
		if got, ok := ReadingTones(r); ok {
			t.Errorf("ReadingTones(%q) = %v, want not ok", r, got)
		}
	}
	// A number between syllables (HanDeDict) is skipped, 0 included.
	if got, ok := ReadingTones("ma3 ñ"); !ok || len(got) != 1 || got[0] != (ReadingTone{2, 3}) {
		t.Errorf("ReadingTones(ma3 ñ) = %v, %v; want the ñ skipped", got, ok)
	}
	if got, ok := ReadingTones("3 yue4 1 0 ri4"); !ok || len(got) != 2 || got[0] != (ReadingTone{3, 4}) || got[1] != (ReadingTone{2, 4}) {
		t.Errorf("ReadingTones(3 yue4 1 0 ri4) = %v, %v", got, ok)
	}
}
