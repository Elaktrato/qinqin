package dict_test

import (
	"bytes"
	"os"
	"testing"

	"qinqin/internal/dict"
)

func seed(f *testing.F, path string) {
	f.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(b)
}

// The dictionary source parsers (#324): no input panics or hangs.

func FuzzParseCedict(f *testing.F) {
	seed(f, "testdata/cedict-sample.txt")
	f.Add([]byte("中國 中国 [Zhong1 guo2] /China/\n# comment\n"))
	f.Add([]byte("x x [] //\n"))
	f.Fuzz(func(t *testing.T, data []byte) {
		dict.ParseCedict(bytes.NewReader(data))
	})
}

func FuzzParseJMdict(f *testing.F) {
	seed(f, "testdata/jmdict-sample.xml")
	f.Add([]byte(`<!DOCTYPE JMdict [<!ENTITY n "noun">]><JMdict><entry><ent_seq>1</ent_seq><k_ele><keb>日</keb></k_ele><sense><pos>&n;</pos><gloss>day</gloss></sense></entry></JMdict>`))
	f.Fuzz(func(t *testing.T, data []byte) {
		dict.ParseJMdict(bytes.NewReader(data))
	})
}

func FuzzParseKanjidic2(f *testing.F) {
	seed(f, "testdata/kanjidic2-sample.xml")
	f.Fuzz(func(t *testing.T, data []byte) {
		dict.ParseKanjidic2(bytes.NewReader(data))
	})
}

func FuzzParseUnihan(f *testing.F) {
	seed(f, "testdata/unihan-sample.txt")
	f.Add([]byte("U+4E00\tkDefinition\tone\n"))
	f.Fuzz(func(t *testing.T, data []byte) {
		dict.ParseUnihan(bytes.NewReader(data))
	})
}

// The glosses-json reader (#373, #710): no input panics or hangs.
func FuzzParseGlosses(f *testing.F) {
	f.Add([]byte(`{"entries":[{"word":"成る","reading":"なる","glosses":["to become"]}]}`))
	f.Add([]byte(`{"entries":[{"word":"замок","reading":"замо́к","key":"замо́к|noun","senses":[["lock"],["padlock"]]}]}`))
	f.Add([]byte(`{"entries":[{"word":"x","glosses":["a"],"senses":[[]]}]}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		dict.ParseGlosses(data)
	})
}
