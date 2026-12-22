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
		"openrussian-de\tнога́|noun\tfirst\tBein\t-\tthe core gloss first in its sense (#799)",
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
	de := []glossLine{
		{Word: "иметь", Reading: "име́ть", Key: "име́ть|verb", Senses: [][]string{{"haben"}, {"bumsen", "ficken"}}},
		{Word: "нога", Reading: "нога́", Key: "нога́|noun", Senses: [][]string{{"Fuß", "Bein"}}},
	}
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
		"име́ть|verb":          {{"haben"}},       // the emptied sense goes
		"нога́|noun":           {{"Bein", "Fuß"}}, // first puts the gloss first in its sense too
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
	if g.count(idMeaningEN) != 4 || g.count(idMeaningDE) != 3 {
		t.Errorf("counts en %d, de %d", g.count(idMeaningEN), g.count(idMeaningDE))
	}
	r := g.report()
	if !strings.Contains(r, "10 lines, 7 applied; finding nothing: 3") || !strings.Contains(r, "нет|other remove no such gloss") {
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

// A vulgar, slang or derogatory meaning stays, labelled in front and after
// the neutral senses; it is never first (owner, 2026-12-21).
func TestGlossOverrideLabels(t *testing.T) {
	src := strings.Join([]string{
		"openrussian-de\tиме́ть|verb\tlabel\tbumsen\tvulgär\ta vulgar meaning of the word",
		"openrussian-de\tиме́ть|verb\tlabel\tficken\tvulgär\ta vulgar meaning of the word",
		"openrussian-de\tгей|noun\tlabel\tHomo\tabwertend\tderogatory translation, the neutral one is there",
		"openrussian-de\tиспо́ртить|verb\treplace\tverderben / versauen\tverderben\tsplit the register",
		"openrussian-de\tиспо́ртить|verb\tadd\t-\tversauen\tsplit the register",
		"openrussian-de\tиспо́ртить|verb\tlabel\tversauen\tsalopp\tsplit the register",
		"openrussian-en\tкруто́й|adjective\tlabel\tbadass\tslang\ta slang meaning",
		// #799: hand notes for glosses that are themselves offensive; a slur label moves like the others.
		"openrussian-de\tнегр|noun\tadd\t-\tSchwarzer\ta neutral translation",
		"openrussian-de\tнегр|noun\tfirst\tSchwarzer\t-\tthe neutral translation first",
		"openrussian-de\tнегр|noun\tlabel\tNeger\tdiskriminierend\tthe German gloss is a slur",
		"openrussian-en\tнегритёнок|noun\tlabel\tpickaninny\tslur\tthe English gloss is a slur",
		"openrussian-de\tнегритя́нка|noun\tlabel\tFarbige\tbeleidigend\toffensive in German",
	}, "\n")
	g, err := readGlossOverrides(src)
	if err != nil {
		t.Fatal(err)
	}
	de := []glossLine{
		{Key: "име́ть|verb", Senses: [][]string{{"bumsen", "haben"}, {"besitzen"}, {"ficken"}}},
		{Key: "гей|noun", Senses: [][]string{{"Gay", "Schwuler", "Homo"}, {"hey"}}},
		{Key: "испо́ртить|verb", Senses: [][]string{{"verderben / versauen"}, {"ruinieren"}}},
		{Key: "негр|noun", Senses: [][]string{{"Neger"}}},
		{Key: "негритя́нка|noun", Senses: [][]string{{"Schwarze", "Farbige"}}},
	}
	en := []glossLine{
		{Key: "круто́й|adjective", Senses: [][]string{{"steep"}, {"tough", "badass"}, {"cool"}}},
		{Key: "негритёнок|noun", Senses: [][]string{{"Black child", "pickaninny"}}},
	}
	de = g.apply(idMeaningDE, de)
	en = g.apply(idMeaningEN, en)
	got := map[string][][]string{}
	for _, l := range append(de, en...) {
		got[l.Key] = l.Senses
	}
	want := map[string][][]string{
		"име́ть|verb":       {{"haben"}, {"besitzen"}, {"(vulgär) bumsen", "(vulgär) ficken"}},
		"гей|noun":          {{"Gay", "Schwuler"}, {"hey"}, {"(abwertend) Homo"}},
		"испо́ртить|verb":   {{"verderben"}, {"ruinieren"}, {"(salopp) versauen"}},
		"круто́й|adjective": {{"steep"}, {"tough", "(slang) badass"}, {"cool"}}, // slang keeps its place
		"негр|noun":         {{"Schwarzer"}, {"(diskriminierend) Neger"}},
		"негритёнок|noun":   {{"Black child"}, {"(slur) pickaninny"}},
		"негритя́нка|noun":  {{"Schwarze"}, {"(beleidigend) Farbige"}},
	}
	for k, w := range want {
		if !slices.EqualFunc(got[k], w, slices.Equal) {
			t.Errorf("%s = %v, want %v", k, got[k], w)
		}
	}
	if err := g.check(); err != nil {
		t.Errorf("check: %v", err)
	}

	// Common slang is a normal meaning (owner, 2026-12-21): labelled where it stands, even first.
	g, _ = readGlossOverrides("openrussian-en\tчува́к|noun\tlabel\tdude\tslang\tr")
	got1 := g.apply(idMeaningEN, []glossLine{{Key: "чува́к|noun", Senses: [][]string{{"dude", "guy"}}}})
	if !slices.EqualFunc(got1[0].Senses, [][]string{{"(slang) dude", "guy"}}, slices.Equal) || g.check() != nil {
		t.Errorf("slang first: %v, %v", got1[0].Senses, g.check())
	}

	// A labelled meaning with nothing neutral before it fails the build.
	g, _ = readGlossOverrides("openrussian-de\tиме́ть|verb\tlabel\tficken\tvulgär\tr")
	g.apply(idMeaningDE, []glossLine{{Key: "име́ть|verb", Senses: [][]string{{"ficken"}}}})
	if err := g.check(); err == nil || !strings.Contains(err.Error(), "име́ть|verb") {
		t.Errorf("a labelled meaning first: %v", err)
	}

	for _, bad := range []string{
		"openrussian-de\tа|other\tlabel\tx\t-\tr",         // no label
		"openrussian-de\tа|other\tlabel\tx\tvulgar\tr",    // an English label in a German pack
		"openrussian-en\tа|other\tlabel\tx\tvulgär\tr",    // a German label in an English pack
		"openrussian-en\tа|other\tlabel\t-\tvulgar\tr",    // no gloss
		"openrussian-en\tа|other\tlabel\tx\tsehr böse\tr", // not a label
	} {
		if _, err := readGlossOverrides(bad); err == nil {
			t.Errorf("read %q", bad)
		}
	}
}

// The committed file never removes or replaces a meaning because it is
// vulgar, a slur or derogatory: such a meaning is labelled (owner, 2026-12-21).
func TestGlossOverridesKeepVulgarMeanings(t *testing.T) {
	for i, line := range strings.Split(glossOverridesTSV, "\n") {
		c := strings.Split(line, "\t")
		if strings.HasPrefix(line, "#") || len(c) != 6 || (c[2] != glossRemove && c[2] != glossReplace) {
			continue
		}
		reason := strings.ToLower(c[5])
		for _, w := range []string{"vulg", "obscen", "slur", "derog", "offens", "pejor"} {
			if strings.Contains(reason, w) {
				t.Errorf("gloss-overrides.tsv:%d %s %q because it is %q: label it instead", i+1, c[2], c[3], c[5])
			}
		}
	}
}
