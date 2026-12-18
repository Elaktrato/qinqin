package segment_test

import (
	"context"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/lemma"
	"qinqin/internal/pack"
)

// TestSegmentGermanWords: an alphabetic text is read word by word — a whole
// word, its lower-case or deinflected form, a compound's parts — and a word
// the dictionary does not cover stays unmatched instead of matching a prefix.
func TestSegmentGermanWords(t *testing.T) {
	tb, err := lemma.Parse([]byte(`{"format": 2, "language": "xg", "version": "t", "maxDepth": 2,
	 "classes": {"w": {"any": true}},
	 "rules": [{"from": "e", "to": "", "reason": "ending -e", "in": ["w"], "out": "w"},
	           {"from": "ern", "to": "", "reason": "plural -ern", "in": ["w"], "out": "w"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	lemma.Register(tb)
	sqlDB := dbtest.Open(t)
	importPack(t, sqlDB, pack.Manifest{
		ID: "xg-test", Name: "xg", Version: "1", Type: "dictionary", Language: "xg",
		License: "CC0-1.0", Attribution: "test", Format: "json",
	}, "dictionary.json", `{"entries": [
	 {"written": "die", "kind": "word", "glosses": ["the"]},
	 {"written": "Kind", "kind": "word", "glosses": ["child"]},
	 {"written": "Hund", "kind": "word", "glosses": ["dog"]},
	 {"written": "Hütte", "kind": "word", "glosses": ["hut"]},
	 {"written": "Bein", "kind": "word", "glosses": ["leg"]}]}`)
	svc := service(sqlDB)
	got, err := svc.Segment(context.Background(), "xg", "Die Kindern beinahe in der Hundehütte.")
	if err != nil {
		t.Fatal(err)
	}
	type tok struct {
		surface, lemma string
		start, end     int
	}
	want := []tok{{"Die", "die", 0, 3}, {"Kindern", "Kind", 4, 11}, {"Hunde", "Hund", 27, 32}, {"hütte", "Hütte", 32, 37}}
	if len(got) != len(want) {
		t.Fatalf("Segment = %+v, want %v", got, want)
	}
	for i, m := range got {
		if w := want[i]; m.Surface != w.surface || m.Lemma != w.lemma || m.Start != w.start || m.End != w.end {
			t.Errorf("token %d = %+v, want %+v", i, m, w)
		}
	}
	m, err := svc.MatchAt(context.Background(), "xg", "Die Hundehütte", 10)
	if err != nil || m == nil || m.Lemma != "Hütte" || m.Start != 9 {
		t.Errorf("MatchAt(hütte) = %+v, %v", m, err)
	}
}
