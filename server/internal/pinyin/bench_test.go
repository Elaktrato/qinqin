package pinyin

import "testing"

// benchText mixes tone marks, tone numbers, ü spelled as ü, u: and v, and
// a neutral tone, as CC-CEDICT and course readings do.
var benchText = []string{"nǐ hǎo", "zhong1 wen2", "lu:4 se4", "nv3 er2", "Xi1'an1", "lǜ shī", "ma5", "xióng māo"}

func BenchmarkConvert(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		for _, s := range benchText {
			if _, err := ToMarked(s); err != nil {
				b.Fatal(err)
			}
			if _, err := ToNumbered(s); err != nil {
				b.Fatal(err)
			}
			_ = Plain(s)
		}
	}
}
