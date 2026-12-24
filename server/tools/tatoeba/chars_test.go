package main

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestBuildCharsFilesOwnWordsOnly: the chars pack files a golden sentence
// under a character only where the segmenter reads the character as a word
// of its own (我 in 我喜欢学习汉语, never the 我 of 我们), leaves the
// traditional sentence out, ranks by HSK level, and copies the credits.
func TestBuildCharsFilesOwnWordsOnly(t *testing.T) {
	root := t.TempDir()
	copyDir(t, filepath.Join("testdata", "dict", "cedict"), filepath.Join(root, "plugins", "data", "cedict"))
	writeFile(t, filepath.Join(root, "plugins", "data", "hsk-chars", "levels.json"),
		`{"unit":"character","levels":[{"name":"HSK 1","entries":["我","他","去","了","很"]},{"name":"HSK 2","entries":["长","银"]}]}`)
	source := filepath.Join(root, "plugins", "data", charsSourceID)
	copyDir(t, filepath.Join(goldenDir, charsSourceID), source)
	out := filepath.Join(root, "plugins", "data", charsPackID)
	if err := buildChars(context.Background(), root, source, out, 5, io.Discard); err != nil {
		t.Fatal(err)
	}
	var p struct {
		Entries []charsGroup `json:"entries"`
	}
	raw, err := os.ReadFile(filepath.Join(out, "sentences.json"))
	if err != nil || json.Unmarshal(raw, &p) != nil {
		t.Fatalf("sentences.json: %v\n%s", err, raw)
	}
	got := map[string][]int64{}
	for _, g := range p.Entries {
		if g.Kind != "character" {
			t.Errorf("group %s has kind %q", g.Word, g.Kind)
		}
		for _, s := range g.Sentences {
			got[g.Word] = append(got[g.Word], s.ID)
			if s.ID == 1019 {
				t.Errorf("the traditional sentence 1019 is filed under %s", g.Word)
			}
		}
	}
	if !slices.Equal(got["我"], []int64{1001}) {
		t.Errorf("我 = %v, want [1001] (我们 is a word of its own)", got["我"])
	}
	if !slices.Equal(got["他"], []int64{1003}) {
		t.Errorf("他 = %v, want [1003]", got["他"])
	}
	if _, ok := got["们"]; ok {
		t.Errorf("们 = %v, want none: it is only ever inside 我们", got["们"])
	}
	credits, err := os.ReadFile(filepath.Join(out, "credits.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(credits)), "\n")
	if !strings.HasPrefix(lines[0], "sentence\t") || !slices.ContainsFunc(lines, func(l string) bool { return strings.HasPrefix(l, "1001\t") }) ||
		slices.ContainsFunc(lines, func(l string) bool { return strings.HasPrefix(l, "1018\t") }) {
		t.Errorf("credits.tsv lists the header and the filed sentences only:\n%s", credits)
	}
	for _, f := range []string{"manifest.json", "ATTRIBUTION.md", "LICENSE"} {
		if _, err := os.Stat(filepath.Join(out, f)); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
}

func copyDir(t *testing.T, from, to string) {
	t.Helper()
	entries, err := os.ReadDir(from)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		b, err := os.ReadFile(filepath.Join(from, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(to, e.Name()), string(b))
	}
}
