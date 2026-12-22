package main

import "testing"

func TestRegisterNote(t *testing.T) {
	cases := []struct {
		tags, raw []string
		want      string
	}{
		{nil, nil, ""},
		{[]string{"colloquial"}, nil, "razgovorno"},
		{[]string{"derogatory"}, []string{"Jugendsprache"}, "žargon, pogrdno"},
		{nil, []string{"umgangssprachlich, abwertend"}, "razgovorno, pogrdno"},
		{nil, []string{"oft abwertend"}, "često pogrdno"},
		{[]string{"vulgar", "colloquial"}, nil, "razgovorno, vulgarno"},
		{[]string{"jargon", "Austrian German"}, nil, ""},
	}
	for _, c := range cases {
		if got := registerNote(c.tags, c.raw); got != c.want {
			t.Errorf("registerNote(%v, %v) = %q, want %q", c.tags, c.raw, got, c.want)
		}
	}
	if got := dictionaryNote("razgovorno, pogrdno"); got != "pogrdno" {
		t.Errorf("dictionaryNote = %q, want pogrdno", got)
	}
	if got := dictionaryNote("često pogrdno"); got != "" {
		t.Errorf("dictionaryNote(često pogrdno) = %q, want none", got)
	}
	if got := withNote("bezveze", "žargon, pogrdno"); got != "bezveze (žargon, pogrdno)" {
		t.Errorf("withNote = %q", got)
	}
	if got := withNote("peder (pogrdno)", "pogrdno"); got != "peder (pogrdno)" {
		t.Errorf("withNote keeps a note = %q", got)
	}
}
