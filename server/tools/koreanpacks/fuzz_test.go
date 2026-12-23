package main

import (
	"bytes"
	"os"
	"testing"
)

// FuzzReadEntries: the export reader never panics, and every entry it
// returns makes lines the packs can hold.
func FuzzReadEntries(f *testing.F) {
	sample, err := os.ReadFile("testdata/krdict/001.xml")
	if err != nil {
		f.Fatal(err)
	}
	f.Add(sample[:4096])
	f.Add([]byte(`<LexicalResource><Lexicon><LexicalEntry att="id" val="1"><feat att="lexicalUnit" val="단어"/><Lemma><feat att="writtenForm" val="가` + "\x08" + `"/></Lemma></LexicalEntry></Lexicon></LexicalResource>`))
	f.Add([]byte(`<LexicalEntry att="id" val="x"><Sense><Equivalent><feat att="language" val="영어"/><feat att="lemma" val="(,;)"/></Equivalent></Sense></LexicalEntry>`))
	f.Fuzz(func(t *testing.T, data []byte) {
		entries, _, err := readEntries(bytes.NewReader(data))
		if err != nil {
			return
		}
		st := newWordStats()
		lines := dictionary(entries, &st)
		for _, b := range lines {
			if b.line.Written == "" || b.line.Key == "" || len(b.line.POS) != 1 {
				t.Fatalf("bad line %+v", b.line)
			}
		}
		var ms meaningStats
		for _, g := range meanings(lines, "영어", &ms) {
			if len(g.Senses) == 0 || len(g.Senses) > maxSenses {
				t.Fatalf("bad senses %+v", g)
			}
		}
	})
}
