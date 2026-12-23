package lang

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// hangulFixture is docs/contracts/languages/hangul.json (#209, Korean plan K1).
type hangulFixture struct {
	Decompose []struct {
		Syllable, Initial, Medial, Final string
	} `json:"decompose"`
	ComposeRefused []struct {
		Initial, Medial, Final string
	} `json:"composeRefused"`
	Initials []struct {
		Text, Initials string
	} `json:"initials"`
	Batchim []struct {
		Word    string `json:"word"`
		Batchim bool   `json:"batchim"`
	} `json:"batchim"`
	Normalize []struct {
		Input, Output string
	} `json:"normalize"`
	Romanize    []struct{ Hangul, RR string } `json:"romanize"`
	Unsupported []struct{ Hangul, RR string } `json:"unsupported"`
	Extra       []struct{ Hangul, RR string } `json:"extra"`
	SearchKey   []struct{ Text, Key string }  `json:"searchKey"`
	QueryKey    []struct{ Query, Key string } `json:"queryKey"`
	Initial     []struct {
		Query   string   `json:"query"`
		Matches []string `json:"matches"`
		Misses  []string `json:"misses"`
		IsQuery *bool    `json:"isQuery"`
	} `json:"initialQuery"`
}

func loadHangulFixture(t *testing.T) hangulFixture {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "contracts", "languages", "hangul.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f hangulFixture
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

func runeOrZero(s string) rune {
	for _, r := range s {
		return r
	}
	return 0
}

func TestHangulFixture(t *testing.T) {
	f := loadHangulFixture(t)
	for _, c := range f.Decompose {
		l, v, tt, ok := DecomposeSyllable(runeOrZero(c.Syllable))
		if !ok || l != runeOrZero(c.Initial) || v != runeOrZero(c.Medial) || tt != runeOrZero(c.Final) {
			t.Errorf("decompose %s = %c %c %c %v", c.Syllable, l, v, tt, ok)
		}
		if r, ok := ComposeSyllable(l, v, tt); !ok || string(r) != c.Syllable {
			t.Errorf("compose %s = %c %v", c.Syllable, r, ok)
		}
	}
	for _, c := range f.ComposeRefused {
		if r, ok := ComposeSyllable(runeOrZero(c.Initial), runeOrZero(c.Medial), runeOrZero(c.Final)); ok {
			t.Errorf("compose %s %s %s = %c, want refused", c.Initial, c.Medial, c.Final, r)
		}
	}
	for _, c := range f.Initials {
		if got := HangulInitials(c.Text); got != c.Initials {
			t.Errorf("initials %q = %q, want %q", c.Text, got, c.Initials)
		}
	}
	for _, c := range f.Batchim {
		if got := HasBatchim(c.Word); got != c.Batchim {
			t.Errorf("batchim %q = %v", c.Word, got)
		}
	}
	for _, c := range f.Normalize {
		if got := NormalizeHangul(c.Input); got != c.Output {
			t.Errorf("normalize %q = %q", c.Input, got)
		}
	}
	for _, list := range [][]struct{ Hangul, RR string }{f.Romanize, f.Extra} {
		for _, c := range list {
			if got := RomanizeHangul(c.Hangul); got != c.RR {
				t.Errorf("romanize %s = %q, want %q", c.Hangul, got, c.RR)
			}
		}
	}
	for _, c := range f.Unsupported {
		if got := RomanizeHangul(c.Hangul); got == c.RR {
			t.Errorf("romanize %s = %q: listed as unsupported, move it to romanize", c.Hangul, got)
		}
	}
	for _, c := range f.SearchKey {
		if got := HangulSearchKey(c.Text); got != c.Key {
			t.Errorf("searchKey %q = %q, want %q", c.Text, got, c.Key)
		}
	}
	for _, c := range f.QueryKey {
		if got := HangulQueryKey(c.Query); got != c.Key {
			t.Errorf("queryKey %q = %q, want %q", c.Query, got, c.Key)
		}
	}
	for _, c := range f.Initial {
		q := HangulInitialQuery(c.Query)
		if c.IsQuery != nil && !*c.IsQuery {
			if q != nil {
				t.Errorf("initialQuery %q = %v, want none", c.Query, q)
			}
			continue
		}
		if q == nil {
			t.Errorf("initialQuery %q: none", c.Query)
			continue
		}
		for _, m := range c.Matches {
			if !MatchesInitialQuery(q, m) {
				t.Errorf("initialQuery %q misses %s", c.Query, m)
			}
		}
		for _, m := range c.Misses {
			if MatchesInitialQuery(q, m) {
				t.Errorf("initialQuery %q matches %s", c.Query, m)
			}
		}
	}
}

// Every syllable block decomposes and composes back.
func TestHangulRoundTrip(t *testing.T) {
	for r := rune(hangulBase); r <= hangulLast; r++ {
		l, v, tt, ok := DecomposeSyllable(r)
		back, ok2 := ComposeSyllable(l, v, tt)
		if !ok || !ok2 || back != r {
			t.Fatalf("%c: %c %c %c -> %c", r, l, v, tt, back)
		}
	}
}

func FuzzRomanizeHangul(f *testing.F) {
	f.Add("한국말 공부하다")
	f.Add("\u1112\u1161\u11ab값")
	f.Fuzz(func(t *testing.T, s string) {
		_ = RomanizeHangul(s)
		_ = HangulSearchKey(s)
		_ = HangulQueryKey(s)
		if q := HangulInitialQuery(s); q != nil {
			_ = MatchesInitialQuery(q, s)
		}
	})
}
