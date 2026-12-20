package main

import (
	"slices"
	"strings"
	"testing"
)

func TestGlossOverrides(t *testing.T) {
	src := strings.Join([]string{
		"# comment",
		"openrussian-de\tиме́ть|verb\tremove\tficken\t-\tvulgar",
		"openrussian-de\tиме́ть|verb\tremove\tbumsen\t-\tvulgar",
		"openrussian-en\tговори́ть|verb\treplace\ttalk gapirish\ttalk\tUzbek",
		"openrussian-en\tсогла́сный|adjective\tfirst\tagree\t-\tthe core sense first",
		"openrussian-en\tчува́к|noun\tadd\t-\tdude ; guy\tno English meaning",
		"openrussian-en\tеё|other\tadd\t-\ther ; hers\tthe possessive",
		"openrussian-en\tнет|other\tremove\tno such gloss\t-\tfinds nothing",
		"openrussian-en\tмимо|other\tadd\t-\tpast\tnot a word of the packs",
		"openrussian-de\tговори́ть|verb\tremove\tsprechen\t-\tanother pack",
	}, "\n")
	g, err := readGlossOverrides(src)
	if err != nil {
		t.Fatal(err)
	}
	en := []glossLine{
		{Word: "говорить", Reading: "говори́ть", Key: "говори́ть|verb", Senses: [][]string{{"speak", "talk gapirish"}}},
		{Word: "согласный", Reading: "согла́сный", Key: "согла́сный|adjective", Senses: [][]string{{"consonantal"}, {"agree", "willing"}}},
		{Word: "её", Reading: "её", Key: "её|other", Senses: [][]string{{"genitive of she"}}},
	}
	de := []glossLine{{Word: "иметь", Reading: "име́ть", Key: "име́ть|verb", Senses: [][]string{{"haben"}, {"bumsen", "ficken"}}}}
	known := func(k string) bool { return k != "нет|other" && k != "мимо|other" }
	en = g.addMissing(idMeaningEN, g.apply(idMeaningEN, en), known)
	de = g.addMissing(idMeaningDE, g.apply(idMeaningDE, de), known)
	got := map[string][][]string{}
	for _, l := range append(en, de...) {
		got[l.Key] = l.Senses
	}
	want := map[string][][]string{
		"говори́ть|verb":       {{"speak", "talk"}},
		"согла́сный|adjective": {{"agree", "willing"}, {"consonantal"}},
		"её|other":             {{"genitive of she"}, {"her", "hers"}},
		"чува́к|noun":          {{"dude", "guy"}},
		"име́ть|verb":          {{"haben"}}, // the emptied sense goes
	}
	for k, w := range want {
		if !slices.EqualFunc(got[k], w, slices.Equal) {
			t.Errorf("%s = %v, want %v", k, got[k], w)
		}
	}
	for _, l := range en {
		if l.Key == "чува́к|noun" && (l.Word != "чувак" || l.Reading != "чува́к") {
			t.Errorf("an added line: %+v", l)
		}
	}
	if g.count(idMeaningEN) != 4 || g.count(idMeaningDE) != 2 {
		t.Errorf("counts en %d, de %d", g.count(idMeaningEN), g.count(idMeaningDE))
	}
	r := g.report()
	if !strings.Contains(r, "9 lines, 6 applied; finding nothing: 3") || !strings.Contains(r, "нет|other remove no such gloss") {
		t.Errorf("report %q", r)
	}
	if n := reviewedNotice("x; nothing was rewritten."); !strings.Contains(n, "nothing else was rewritten.") || !strings.Contains(n, "not yet by a person") {
		t.Errorf("notice %q", n)
	}
	for _, bad := range []string{
		"openrussian-fr\tа|other\tremove\tx\t-\tr",
		"openrussian-en\tа|other\tdrop\tx\t-\tr",
		"openrussian-en\tа|other\tremove\tx\ty\tr",
		"openrussian-en\tа|other\tadd\tx\ty\tr",
		"openrussian-en\tа|other\treplace\tx\t-\tr",
		"openrussian-en\tа|other\tremove\tx\t-",
		"openrussian-en\tа|other\tremove\tx\t-\tr\nopenrussian-en\tа|other\tremove\tx\t-\tagain",
	} {
		if _, err := readGlossOverrides(bad); err == nil {
			t.Errorf("read %q", bad)
		}
	}
	if _, err := readGlossOverrides(glossOverridesTSV); err != nil {
		t.Errorf("gloss-overrides.tsv: %v", err)
	}
}
