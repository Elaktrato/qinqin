package search_test

import (
	"context"
	"slices"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/freq"
	"qinqin/internal/lexicon"
	"qinqin/internal/lookup"
	"qinqin/internal/realdict"
	"qinqin/internal/search"
)

func TestExpandJapanese(t *testing.T) {
	sqlDB := dbtest.Open(t)
	realdict.Import(t, sqlDB, "ja", "食べる", "書く", "高い", "勉強")
	svc := lookup.Service{Lexicon: lexicon.Store{DB: sqlDB}, Freq: freq.Store{DB: sqlDB}, DB: sqlDB}
	ctx := context.Background()
	cases := []struct {
		query    string
		written  string   // an expanded entry
		terms    []string // among the searched terms
		notTerms []string
	}{
		// A kana query finds the kanji spelling and its forms.
		{"たべる", "食べる", []string{"食べ", "たべ"}, []string{"食"}},
		// Romaji is read as kana.
		{"taberu", "食べる", []string{"食べ"}, nil},
		// An inflected query adds its lemma's forms.
		{"食べた", "食べる", []string{"食べ"}, nil},
		// A godan verb: the continuative stem and the other forms.
		{"かく", "書く", []string{"書く", "書き", "書かない", "書いた", "書いて", "書こう", "書ける"}, []string{"書"}},
		// An い-adjective: the stem with く.
		{"高い", "高い", []string{"高い", "高く", "高かった"}, []string{"高"}},
	}
	for _, c := range cases {
		exp, terms, err := search.Expand(ctx, svc, "ja", c.query)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.ContainsFunc(exp, func(e search.Expansion) bool { return e.Written == c.written }) {
			t.Errorf("%s: expanded %+v, want %s among them", c.query, exp, c.written)
		}
		if len(exp) > search.MaxExpanded || len(terms) > search.MaxTerms {
			t.Errorf("%s: %d entries, %d terms: over the caps", c.query, len(exp), len(terms))
		}
		for _, w := range c.terms {
			if !slices.Contains(terms, w) {
				t.Errorf("%s: terms %v lack %s", c.query, terms, w)
			}
		}
		for _, w := range c.notTerms {
			if slices.Contains(terms, w) {
				t.Errorf("%s: terms %v hold %s (too short to search alone)", c.query, terms, w)
			}
		}
		if !slices.Equal(terms, search.Terms(terms)) {
			t.Errorf("%s: terms %v do not follow the term rule", c.query, terms)
		}
	}
}

func TestExpandChinese(t *testing.T) {
	sqlDB := dbtest.Open(t)
	realdict.Import(t, sqlDB, "zh", "学习", "中文")
	svc := lookup.Service{Lexicon: lexicon.Store{DB: sqlDB}, Freq: freq.Store{DB: sqlDB}, DB: sqlDB}
	ctx := context.Background()
	for _, c := range []struct {
		query string
		terms []string
	}{
		{"xuexi", []string{"xuexi", "学习", "學習"}},
		{"xué xí", []string{"学习", "學習"}},
		{"xue2xi2", []string{"学习"}},
		{"学习", []string{"学习", "學習"}},
		{"中", []string{"中"}}, // a one-character query that is a prefix of words adds nothing it does not contain
	} {
		exp, terms, err := search.Expand(ctx, svc, "zh", c.query)
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range c.terms {
			if !slices.Contains(terms, w) {
				t.Errorf("%s: terms %v (expanded %+v) lack %s", c.query, terms, exp, w)
			}
		}
	}
	// A query with no dictionary meaning is searched as typed.
	exp, terms, err := search.Expand(ctx, svc, "zh", "猫猫狗狗")
	if err != nil || len(exp) != 0 || !slices.Equal(terms, []string{"猫猫狗狗"}) {
		t.Errorf("unknown query: %+v %v %v", exp, terms, err)
	}
}
