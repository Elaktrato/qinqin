package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// pos-overrides.tsv beside the stress overrides moves a word to the decided
// part of speech, with the grammar the review gave and no table (#842).
func TestPosOverrides(t *testing.T) {
	out, report := buildSample(t, "testdata/posfix/stress-overrides.tsv")
	got := map[string]dictLine{}
	for _, l := range readEntries[dictLine](t, filepath.Join(out, idWords, "dictionary.json")) {
		got[l.Key] = l
	}
	noun, ok := got["перебо́рот|noun"]
	if !ok || noun.Attrs["grammar"] != `{"pos":"noun","gender":"m","animate":false}` || noun.Attrs["declension"] != "" {
		t.Errorf("перебо́рот|noun = %+v (%v)", noun, ok)
	}
	if _, ok := got["перебо́рот|other"]; ok {
		t.Error("перебо́рот is still filed as other")
	}
	if l, ok := got["сыскной|other"]; !ok || l.Attrs["declension"] != "" || l.Attrs["comparison"] != "" {
		t.Errorf("сыскной|other = %+v (%v)", l, ok)
	}
	if !strings.Contains(report, "part-of-speech corrections from the teacher review: 2") {
		t.Errorf("report lacks the count:\n%s", report)
	}
}

// Without the file beside the stress overrides, nothing moves.
func TestPosOverridesPath(t *testing.T) {
	if p, err := posOverridesPath("testdata/stress-overrides.tsv"); p != "" || err != nil {
		t.Errorf("posOverridesPath = %q, %v", p, err)
	}
	if p, err := posOverridesPath("testdata/posfix/stress-overrides.tsv"); p != filepath.Join("testdata", "posfix", posFileName) || err != nil {
		t.Errorf("posOverridesPath = %q, %v", p, err)
	}
}

// Malformed lines are refused with their line number.
func TestReadPosOverridesRefuses(t *testing.T) {
	for _, line := range []string{
		"other\tx\tnoun\tgender=m\tno animacy",
		"other\tx\tnoun\tgender=x,animate=1\tbad gender",
		"other\tx\tverb\taspect=perfective\tbad aspect",
		"other\tx\tadjective\tgender=m,animate=1\tadjective with grammar",
		"other\tx\tother\t-\tsame part of speech",
		"other\tx\tthing\t-\tunknown part of speech",
		"other\tx\tnoun\tgender=m,animate=1",
	} {
		p := filepath.Join(t.TempDir(), posFileName)
		if err := os.WriteFile(p, []byte(line+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := readPosOverrides(p); err == nil || !strings.Contains(err.Error(), ":1:") {
			t.Errorf("%q: err = %v", line, err)
		}
	}
	p := filepath.Join(t.TempDir(), posFileName)
	ok := "other\tx\tverb\taspect=both\tok\nother\ty\tnoun\tgender=-,animate=0\tplural-only\n"
	if err := os.WriteFile(p, []byte(ok), 0o644); err != nil {
		t.Fatal(err)
	}
	fixes, err := readPosOverrides(p)
	if err != nil || fixes["other\tx"].cols["aspect"] != "both" || fixes["other\ty"].cols["pl_only"] != "1" {
		t.Errorf("readPosOverrides = %+v, %v", fixes, err)
	}
}
