package main

import (
	"strings"
	"testing"
)

// The committed grammar-overrides.tsv reads, and the lines the Starter set's articles rest on are there (#748).
func TestReadGrammarOverrides(t *testing.T) {
	ov, err := readGrammarOverrides("grammar-overrides.tsv")
	if err != nil || len(ov) == 0 {
		t.Fatalf("grammar-overrides.tsv: %v (%d lines)", err, len(ov))
	}
	for _, want := range []grammarOverride{
		{word: "óculos", pos: "noun", gender: "-", number: "plural-only"},
		{word: "calças", pos: "noun", gender: "-", number: "plural-only"},
		{word: "bebé", pos: "noun", gender: "m", number: "-"},
	} {
		found := false
		for _, o := range ov {
			found = found || (o.word == want.word && o.pos == want.pos && o.gender == want.gender && o.number == want.number)
		}
		if !found {
			t.Errorf("no line %+v", want)
		}
	}
	if _, err := readGrammarOverrides(""); err != nil {
		t.Errorf("no file: %v", err)
	}
}

func TestParseGrammarOverridesRefuses(t *testing.T) {
	head := "word\tpos\tgender\tnumber\treason\n"
	for _, bad := range []string{
		"word\tpos\n",
		head + "óculos\tnoun\tx\tplural-only\twhy\n",
		head + "óculos\tnoun\t-\tmany\twhy\n",
		head + "óculos\tnoun\t-\t-\twhy\n",
		head + "óculos\tnoun\t-\tplural-only\n",
		head + "óculos\tnounish\t-\tplural-only\twhy\n",
		head + "\tnoun\t-\tplural-only\twhy\n",
		head + "óculos\tnoun\t-\tplural-only\t\n",
		head + "óculos\tnoun\t-\tplural-only\twhy\nóculos\tnoun\tm\t-\twhy\n",
	} {
		if _, err := parseGrammarOverrides(strings.NewReader(bad)); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

// apply sets only what a line names, and only on its word and part of speech.
func TestGrammarOverrideApply(t *testing.T) {
	o := grammarOverride{word: "óculos", pos: "noun", gender: "-", number: "plural-only"}
	g := grammar{POS: "noun", Gender: "m"}
	if o.apply("óculos", "verb", &g) || o.apply("oculos", "noun", &g) || g.Number != "" {
		t.Fatalf("applied to another word: %+v", g)
	}
	if !o.apply("óculos", "noun", &g) || g.Number != "plural-only" || g.Gender != "m" {
		t.Errorf("óculos = %+v, want plural-only, still masculine", g)
	}
}

func FuzzParseGrammarOverrides(f *testing.F) {
	f.Add("word\tpos\tgender\tnumber\treason\nóculos\tnoun\t-\tplural-only\twhy\n")
	f.Add("# c\nword\tpos\tgender\tnumber\treason\r\nbebé\tnoun\tm\t-\twhy\r\n")
	f.Fuzz(func(t *testing.T, s string) {
		ov, err := parseGrammarOverrides(strings.NewReader(s))
		if err != nil {
			return
		}
		for _, o := range ov {
			if o.word == "" || o.reason == "" || (o.gender == "-" && o.number == "-") {
				t.Fatalf("accepted %+v", o)
			}
		}
	})
}
