package pinyin

import (
	"reflect"
	"testing"
)

func TestQuerySyllables(t *testing.T) {
	for _, c := range []struct {
		query string
		want  []Syllable
	}{
		{"wo3men5", []Syllable{{"wo", 3}, {"men", 5}}},
		{"wo3men0", []Syllable{{"wo", 3}, {"men", 5}}},
		{"wo3men", []Syllable{{"wo", 3}, {"men", 0}}},
		{"wǒmen", []Syllable{{"wo", 3}, {"men", 0}}},
		{"Wǒ men", []Syllable{{"wo", 3}, {"men", 0}}},
		{"nv3", []Syllable{{"nv", 3}}},
		{"nü3'er2", []Syllable{{"nv", 3}, {"er", 2}}},
		{"xue2", []Syllable{{"xue", 2}}},
		{"ma3", []Syllable{{"ma", 3}}},
	} {
		got, ok := QuerySyllables(c.query)
		if !ok || !reflect.DeepEqual(got, c.want) {
			t.Errorf("QuerySyllables(%q) = %v, %v; want %v", c.query, got, ok, c.want)
		}
	}
	// No tone given, or not pinyin: nothing to rank by.
	for _, q := range []string{"women", "ma", "hello", "中国", "zhong1g", ""} {
		if got, ok := QuerySyllables(q); ok {
			t.Errorf("QuerySyllables(%q) = %v, want not ok", q, got)
		}
	}
}

func TestTonesMatch(t *testing.T) {
	read := func(s string) []Syllable {
		r, ok := ReadingSyllables(s)
		if !ok {
			t.Fatalf("ReadingSyllables(%q) failed", s)
		}
		return r
	}
	for _, c := range []struct {
		query, reading string
		prefix, want   bool
	}{
		{"ma3", "mǎ", false, true},
		{"ma3", "mā", false, false},
		{"wo3men5", "wǒ men", false, true},
		{"wo3men0", "wǒmen", false, true},
		{"wo3men", "wǒ men", false, true},
		{"wo4men", "wǒ men", false, false},
		{"wo3men1", "wǒ men", false, false},
		{"ma3", "mǎ shàng", false, false},
		{"ma3", "mǎ shàng", true, true},
		{"ma3", "mǎi", true, false}, // a toned syllable is whole
		{"zhong1gu", "zhōng guó", true, true},
		{"zhong1gu", "zhòng guó", true, false},
		{"zhong1gu2", "zhōng guó", true, false},
		{"xi1an", "xiān", false, false},
		{"lv4", "lǜ", false, true},
		{"ju2", "jú", false, true},
		{"dian3r", "diǎnr", false, true},
	} {
		q, ok := QuerySyllables(c.query)
		if !ok {
			t.Fatalf("QuerySyllables(%q) not ok", c.query)
		}
		if got := TonesMatch(q, read(c.reading), c.prefix); got != c.want {
			t.Errorf("TonesMatch(%q, %q, prefix %v) = %v, want %v", c.query, c.reading, c.prefix, got, c.want)
		}
	}
}
