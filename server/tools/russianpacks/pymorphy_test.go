package main

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// The pymorphy fixtures are compiled from hand-made OpenCorpora XML by
// pymorphy3's own compiler (testdata/README.md).
const (
	samplePymorphy = "testdata/pymorphy/sample.tar.gz"
	joinedPymorphy = "testdata/pymorphy/joined.tar.gz"
	otherPymorphy  = "testdata/pymorphy/other.tar.gz"
	joinedOC       = "testdata/pymorphy/joined.opcorpora.xml"
)

// sortedRows is forms.tsv's lines in byte order.
func sortedRows(tsv string) []string {
	lines := strings.Split(strings.TrimSuffix(tsv, "\n"), "\n")
	slices.Sort(lines)
	return lines
}

// The compiled dictionary gives the rows OpenCorpora's XML gives, for the
// sample and for lemmas pymorphy joins by more link types than ocLinkTypes
// (surnames, aspect partners, a substantive's genders): they are split again.
func TestPymorphyRowsMatchXML(t *testing.T) {
	for xml, pm := range map[string]string{sampleOC: samplePymorphy, joinedOC: joinedPymorphy} {
		fromXML, _ := buildFormsSample(t, "--opencorpora", xml, "--opencorpora-statement", sampleStatement, "--by-sa-3", sampleBySA3)
		fromPM, report := buildFormsSample(t, "--opencorpora", pm, "--by-sa-3", sampleBySA3)
		want, got := sortedRows(formsTSV(t, fromXML)), sortedRows(formsTSV(t, fromPM))
		if !slices.Equal(got, want) {
			t.Errorf("%s: rows differ from %s's\n got: %q\nwant: %q", pm, xml, got, want)
		}
		for _, s := range []string{"revision 417150", "pymorphy3-dicts-ru", "License for Python code in this package is MIT. The data is licensed under `Creative Commons Attribution-Share Alike <http://creativecommons.org/licenses/by-sa/3.0/>`_."} {
			if !strings.Contains(report, s) {
				t.Errorf("%s: report lacks %q:\n%s", pm, s, report)
			}
		}
	}
}

// The joined fixture's split: each verb form under the infinitive of its
// aspect, the feminine surname and substantive under themselves.
func TestPymorphySplit(t *testing.T) {
	out, _ := buildFormsSample(t, "--opencorpora", joinedPymorphy, "--by-sa-3", sampleBySA3)
	tsv := formsTSV(t, out)
	for _, want := range []string{
		"делал\tделать\tverb\tVERB,masc,sing,past,indc",
		"сделал\tсделать\tverb\tVERB,masc,sing,past,indc",
		"сделан\tсделать\tverb\tPRTS,masc,sing",
		"Ивановой\tИванова\tnoun\tNOUN,sing,gent",
		"подсудимая\tподсудимая\tnoun\tNOUN,sing,nomn",
		"красивейший\tкрасивый\tadjective\tADJF,masc,sing,nomn",
		"красив\tкрасивый\tadjective\tADJS,masc,sing",
	} {
		if !strings.Contains(tsv, want+"\n") {
			t.Errorf("no line %q in\n%s", want, tsv)
		}
	}
	for _, unwanted := range []string{"\tделал\tделать\tverb", "сделал\tделать", "Ивановой\tИванов\t", "подсудимая\tподсудимый"} {
		if strings.Contains("\n"+tsv, unwanted) {
			t.Errorf("a line with %q", unwanted)
		}
	}
}

// A README that does not state CC BY-SA 3.0 for the data leaves OpenCorpora
// out (R0.2), and the report quotes what it read.
func TestPymorphyWithoutBySAStatement(t *testing.T) {
	out, report := buildFormsSample(t, "--opencorpora", otherPymorphy, "--by-sa-3", sampleBySA3)
	if !strings.Contains(report, "**left out**") || strings.Contains(formsTSV(t, out), "\tёж\t") {
		t.Errorf("OpenCorpora was not left out:\n%s", report)
	}
}

// The flags: the archive needs no statement page; the XML still does.
func TestPymorphyFlags(t *testing.T) {
	for _, args := range [][]string{
		{"--opencorpora", samplePymorphy, "--opencorpora-statement", sampleStatement, "--by-sa-3", sampleBySA3},
		{"--opencorpora", sampleOC, "--by-sa-3", sampleBySA3},
		{"--opencorpora", samplePymorphy},
	} {
		var log strings.Builder
		err := run(append([]string{"forms", "--words", "x", "--version", "v", "--out", t.TempDir()}, args...), &log)
		if err == nil || !strings.Contains(err.Error(), "--opencorpora needs") {
			t.Errorf("%v: err = %v", args, err)
		}
	}
}

// A file that is not the package's archive is refused, not read as empty.
func TestPymorphyNotAPackage(t *testing.T) {
	if _, err := readPymorphyPackage(sampleBySA3); err == nil {
		t.Error("a text file was read as the package")
	}
	if _, err := os.Stat(samplePymorphy); err != nil {
		t.Fatal(err)
	}
}
