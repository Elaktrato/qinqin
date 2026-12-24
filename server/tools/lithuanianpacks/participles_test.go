package main

import (
	"compress/gzip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/lemmaforms"
)

// formRows reads a built form index pack: form -> its rows as "lemma pos tags stressed".
func formRows(t *testing.T, dir string) map[string][]string {
	t.Helper()
	f, err := os.Open(filepath.Join(dir, lemmaforms.FileGz))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	rows := map[string][]string{}
	if _, err := lemmaforms.Scan("lt", zr, func(r lemmaforms.Row) error {
		rows[r.Form] = append(rows[r.Form], strings.TrimSpace(r.Lemma+" "+r.POS+" "+strings.Join(r.Tags, ",")+" "+r.Stressed))
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return rows
}

func wantRow(t *testing.T, rows map[string][]string, form, row string) {
	t.Helper()
	if !slices.Contains(rows[form], row) {
		t.Errorf("%s: no row %q; rows %q", form, row, rows[form])
	}
}

// eiti's participles and gerunds are indexed, each participle declined.
func TestParticipleForms(t *testing.T) {
	rows := formRows(t, filepath.Join(buildFixture(t), idForms))
	wantRow(t, rows, "ėjęs", "eiti verb PRTF,past,actv,nomn,masc,sing ė̃jęs")
	wantRow(t, rows, "ėjusio", "eiti verb PRTF,past,actv,gent,masc,sing")
	wantRow(t, rows, "ėjusios", "eiti verb PRTF,past,actv,nomn,femn,plur")
	wantRow(t, rows, "einančiam", "eiti verb PRTF,pres,actv,datv,masc,sing")
	wantRow(t, rows, "einantys", "eiti verb PRTF,pres,actv,nomn,masc,plur")
	wantRow(t, rows, "einąs", "eiti verb PRTF,pres,actv,nomn,masc,sing eĩnąs")
	wantRow(t, rows, "eitos", "eiti verb PRTF,past,pssv,gent,femn,sing")
	wantRow(t, rows, "eitinų", "eiti verb PRTF,pssv,gent,masc,plur")
	wantRow(t, rows, "eisiančiose", "eiti verb PRTF,futr,actv,loc2,femn,plur")
	wantRow(t, rows, "eidavusiems", "eiti verb PRTF,freq,actv,datv,masc,plur")
	wantRow(t, rows, "eidama", "eiti verb GRND,femn,sing")
	wantRow(t, rows, "einant", "eiti verb GRND,pres eĩnant")
	wantRow(t, rows, "ėjus", "eiti verb GRND,past ė̃jus")
	if len(rows["eite"]) > 0 {
		t.Errorf("the adverb of manner indexed: %v", rows["eite"])
	}
}

func TestDeclineParticiple(t *testing.T) {
	got := map[string]string{}
	for _, c := range declineParticiple("pasãkęs", []string{"PRTF", "past", "actv"}, false) {
		got[strings.Join(c.tags[3:], ",")] = c.form
	}
	for tags, want := range map[string]string{"nomn,masc,sing": "pasãkęs", "accs,masc,sing": "pasakusį", "nomn,masc,plur": "pasakę",
		"loc2,masc,plur": "pasakusiuose", "nomn,femn,sing": "pasakusi", "ablt,femn,plur": "pasakusiomis"} {
		if got[tags] != want {
			t.Errorf("pasakęs %s = %q, want %q", tags, got[tags], want)
		}
	}
	if cs := declineParticiple("jaũtęsis", []string{"PRTF", "past", "actv"}, true); len(cs) != 1 {
		t.Errorf("a reflexive participle declined: %v", cs)
	}
	if tags := participleTags([]string{"adverbial", "adverbial-manner"}); tags != nil {
		t.Errorf("the adverb of manner tagged %v", tags)
	}
}
