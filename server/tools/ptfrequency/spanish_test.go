package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// useSpanish switches the build to Spanish (--language es) for one test.
func useSpanish(t *testing.T) {
	t.Helper()
	prev := lg
	lg = spanish
	t.Cleanup(func() { lg = prev })
}

// spanishConfig builds from the spanishpacks golden packs (the hand-written sample of #207) and a made-up list.
func spanishConfig(t *testing.T) config {
	t.Helper()
	g := "../spanishpacks/testdata/golden/"
	return config{
		words: g + "es-words", forms: g + "es-forms", glosses: g + "enwiktionary-es-en", list: "testdata/es/list.txt",
		listPin: "testdata/es/pin.json", stoplist: "es/stoplist.tsv", brazilian: "es/latam.tsv", version: "test", out: t.TempDir(),
		language: "es",
	}
}

// TestSpanishFrequency: es-frequency counts forms for their words (fui for ser and ir, casas for casa), an old
// spelling's count for today's word (zebra for cebra), and Latin American words keep a rank out of the Top decks.
func TestSpanishFrequency(t *testing.T) {
	useSpanish(t)
	c := spanishConfig(t)
	var out bytes.Buffer
	if err := build(c, &out); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(c.out, "es-frequency/freq.csv"))
	if err != nil {
		t.Fatal(err)
	}
	rank := map[string]int{}
	for i, l := range strings.Split(strings.TrimSpace(string(b)), "\n")[1:] {
		rank[strings.Split(l, ",")[0]] = i + 1
	}
	if rank["ser"] != 1 || rank["hablar"] == 0 || rank["casa"] == 0 || rank["cebra"] == 0 {
		t.Errorf("ranks: ser %d, hablar %d, casa %d, cebra %d; want ser first and the rest ranked", rank["ser"], rank["hablar"], rank["casa"], rank["cebra"])
	}
	if _, ok := rank["zebra"]; ok {
		t.Error("zebra has a row: an old spelling counts for cebra")
	}
	m, err := os.ReadFile(filepath.Join(c.out, "es-frequency/manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"id": "es-frequency"`, `"language": "es"`, "Spanish word frequency (subtitles)"} {
		if !bytes.Contains(m, []byte(want)) {
			t.Errorf("manifest lacks %s:\n%s", want, m)
		}
	}
	r, err := os.ReadFile(filepath.Join(c.out, "REPORT-frequency.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"zebra → cebra", "Latin American words with a count (variety LatAm", "computadora 90"} {
		if !bytes.Contains(r, []byte(want)) {
			t.Errorf("REPORT-frequency.md lacks %q:\n%s", want, r)
		}
	}
}

// TestSpanishApocopes: a Spanish short form before the noun (muy, gran, primer) keeps its count; Portuguese treats
// an apocopic form as a form of its word.
func TestSpanishApocopes(t *testing.T) {
	sense := "(before adjectives and adverbs) apocopic form of mucho; very"
	if !formSense(sense) {
		t.Error("Portuguese: an apocopic form is a form sense")
	}
	useSpanish(t)
	if formSense(sense) {
		t.Error("Spanish: muy is a word of its own")
	}
	if !formSense("plural of casa") {
		t.Error("Spanish: a plural is still a form sense")
	}
}

// TestSpanishCommittedFilesRead: the Spanish files of es/ read, and the pin names FrequencyWords' es_full.txt.
func TestSpanishCommittedFilesRead(t *testing.T) {
	stop, err := readStoplist("es/stoplist.tsv")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := stop.words["son|noun"]; !ok {
		t.Error("es/stoplist.tsv lacks son|noun")
	}
	if _, err := readBrazilian("es/latam.tsv"); err != nil {
		t.Fatal(err)
	}
	if _, err := checkListPin("es/pin.json", "testdata/es/list.txt"); err == nil || !strings.Contains(err.Error(), "14547688 bytes") {
		t.Errorf("es/pin.json should pin the 14,547,688-byte list: %v", err)
	}
	pl, err := readPlacements("es/levels-placements.tsv")
	if err != nil {
		t.Fatal(err)
	}
	if len(pl) < 1000 {
		t.Errorf("es/levels-placements.tsv has %d lines", len(pl))
	}
}
