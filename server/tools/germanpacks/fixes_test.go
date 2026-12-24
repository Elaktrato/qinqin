package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestReadFixesRejectsBadLines(t *testing.T) {
	for _, row := range []string{
		"dewiktionary-hr\tFuß\tadd\t-\tstopalo\t-",           // six fields
		"other-pack\tFuß\tadd\t-\tstopalo\t-\twhy",           // unknown pack
		"dewiktionary-hr\tFuß\tmove\tnoga\t-\t-\twhy",        // unknown action
		"dewiktionary-hr\tFuß\tfirst\t-\t-\t-\twhy",          // first without a line
		"dewiktionary-hr\tFuß\tfirst\tnoga\tstopalo\t-\twhy", // first with a text
		"dewiktionary-hr\tFuß\tadd\tnoga\tstopalo\t-\twhy",   // add with a line
		"dewiktionary-hr\tFuß\treplace\tnoga\t-\t-\twhy",     // replace without a text
		"dewiktionary-hr\tFuß\treplace\tnoga\tnoga\t-\twhy",  // replace with the same text
		"dewiktionary-hr\t\tadd\t-\tstopalo\t-\twhy",         // no word
	} {
		if _, err := readFixes(row); err == nil {
			t.Errorf("readFixes(%q) took a bad line", row)
		}
	}
}

func TestCommittedFixesParse(t *testing.T) {
	fixes, err := readFixes(croatianFixes)
	if err != nil {
		t.Fatal(err)
	}
	if len(fixes[idDictionary]) == 0 || len(fixes[idAI]) == 0 {
		t.Fatalf("croatian-fixes.tsv has no lines for one of the packs: %d words, %d words", len(fixes[idDictionary]), len(fixes[idAI]))
	}
	// The examples the build's doc comments name.
	for _, word := range []string{"Fuß", "Glas"} {
		if len(fixes[idDictionary][word]) == 0 {
			t.Errorf("croatian-fixes.tsv has no line for %s", word)
		}
	}
}

func TestFixesApply(t *testing.T) {
	const src = "# a comment\n" +
		"dewiktionary-hr\tFuß\tadd\t-\tstopalo\t-\teveryday meaning\n" +
		"dewiktionary-hr\tGlas\tfirst\tčaša\t-\t-\tdrinking glass first\n" +
		"dewiktionary-hr\tJunge\treplace\tdјečak\tdječak\t-\tLatin letters\n" +
		"dewiktionary-hr\tBand\tadd\t-\tglazbeni sastav ; bend\tdie Band, die Bands\tthe music group\n" +
		"dewiktionary-hr\tTor\treplace\tvrata; gol\tvrata; gol (u sportu)\t-\twhole line\n" +
		"dewiktionary-hr\tnichts\tfirst\tnema\t-\t-\tmatches nothing\n"
	fixes, err := readFixes(src)
	if err != nil {
		t.Fatal(err)
	}
	fs := fixes[idDictionary]
	ipa := dictReading{readingIPA, "fuːs"}
	attrs := map[string]string{"declension": "x"}

	fuss := fs.apply("Fuß", []dictLine{
		{Written: "Fuß", Kind: "noun", Readings: []dictReading{{readingArticle, "der Fuß, die Füße"}, ipa}, Glosses: []string{"noga"}, Attrs: attrs},
	})
	want := []dictLine{
		{Written: "Fuß", Kind: "noun", Readings: []dictReading{{readingArticle, "der Fuß, die Füße"}, ipa}, Glosses: []string{"stopalo"}, Attrs: attrs},
		{Written: "Fuß", Kind: "noun", Readings: []dictReading{{readingArticle, "der Fuß, die Füße"}, ipa}, Glosses: []string{"noga"}},
	}
	if !reflect.DeepEqual(fuss, want) {
		t.Errorf("add: got %+v, want %+v", fuss, want)
	}

	glas := fs.apply("Glas", []dictLine{
		{Written: "Glas", Kind: "noun", Glosses: []string{"staklo"}, Attrs: attrs},
		{Written: "Glas", Kind: "noun", Glosses: []string{"čaša"}},
	})
	if got := [][]string{glas[0].Glosses, glas[1].Glosses}; !reflect.DeepEqual(got, [][]string{{"čaša"}, {"staklo"}}) {
		t.Errorf("first: got %v", got)
	}
	if glas[0].Attrs == nil || glas[1].Attrs != nil {
		t.Errorf("first: the attrs should stay on the first line: %+v", glas)
	}

	junge := fs.apply("Junge", []dictLine{
		{Written: "Junge", Kind: "noun", Glosses: []string{"dјečak", "momak"}},
		{Written: "Junge", Kind: "noun", Glosses: []string{"dječak", "dјečak"}},
	})
	if got := [][]string{junge[0].Glosses, junge[1].Glosses}; !reflect.DeepEqual(got, [][]string{{"dječak", "momak"}, {"dječak"}}) {
		t.Errorf("replace a gloss: got %v", got)
	}

	band := fs.apply("Band", []dictLine{
		{Written: "Band", Kind: "noun", Readings: []dictReading{{readingArticle, "das Band, die Bänder"}, {readingIPA, "bant"}}, Glosses: []string{"vrpca"}},
	})
	if want := []dictReading{{readingArticle, "die Band, die Bands"}, {readingIPA, "bant"}}; !reflect.DeepEqual(band[0].Readings, want) {
		t.Errorf("add with an article line: readings %+v, want %+v", band[0].Readings, want)
	}
	if !reflect.DeepEqual(band[0].Glosses, []string{"glazbeni sastav", "bend"}) {
		t.Errorf("add with an article line: glosses %v", band[0].Glosses)
	}

	tor := fs.apply("Tor", []dictLine{{Written: "Tor", Kind: "noun", Glosses: []string{"vrata", "gol"}}})
	if !reflect.DeepEqual(tor[0].Glosses, []string{"vrata", "gol (u sportu)"}) {
		t.Errorf("replace a line: got %v", tor[0].Glosses)
	}

	if got := fs.apply("Haus", []dictLine{{Written: "Haus", Glosses: []string{"kuća"}}}); len(got) != 1 || got[0].Glosses[0] != "kuća" {
		t.Errorf("a word without fixes changed: %+v", got)
	}
	fs.apply("nichts", []dictLine{{Written: "nichts", Glosses: []string{"ništa"}}})
	if got := strings.Join(fs.unused(), ", "); got != "line 7 (nichts)" {
		t.Errorf("unused: got %q", got)
	}
}
