package courses

import (
	"fmt"
	"strings"
	"testing"
)

// TestGrammarLanguagesLimit pins the limit of grammarLanguages: a course names up to 16 packs, each with up to 16
// explanation languages (one per interface language, docs/contracts/courses/README.md), and one more is refused.
func TestGrammarLanguagesLimit(t *testing.T) {
	langs := func(n int) map[string]string {
		by := map[string]string{}
		for i := range n {
			code := fmt.Sprintf("x%c", 'a'+i)
			by[code] = "ko-grammar-" + code
		}
		return by
	}
	packs := func(n, per int) map[string]map[string]string {
		m := map[string]map[string]string{}
		for i := range n {
			m[fmt.Sprintf("p%c-grammar", 'a'+i)] = langs(per)
		}
		return m
	}
	for _, tc := range []struct {
		name    string
		packs   map[string]map[string]string
		wantErr string
	}{
		{"16 packs of 16 languages", packs(16, 16), ""},
		{"17 packs", packs(17, 1), "17 packs, at most 16"},
		{"17 languages", packs(1, 17), "with 1 to 16 languages"},
	} {
		c := &Course{GrammarLanguages: tc.packs}
		err := c.checkGrammarLanguages()
		switch {
		case tc.wantErr == "" && err != nil:
			t.Errorf("%s: %v", tc.name, err)
		case tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)):
			t.Errorf("%s: got %v, want an error with %q", tc.name, err, tc.wantErr)
		}
	}
}
