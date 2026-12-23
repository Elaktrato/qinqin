package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/tools/internal/packkit"
)

// The form index leaves out the false lemmas the Portuguese course found (rarelemmas.go): a rare verb's form that is
// another part of speech's word (aquela of aquelar, humana of humanar) and the invented table of an obsolete form (far),
// and keeps the forms of verbs in use (nada of nadar, bomba of bombar) and a rare verb's forms that are no other word.
func TestRareVerbForms(t *testing.T) {
	verb := func(word, s3, s1, participle string) dictLine {
		return dictLine{Written: word, Key: word + "|verb", POS: []string{"verb"}, Attrs: map[string]string{
			"conjugation": `{"present":{"1s":["` + s1 + `"],"3s":["` + s3 + `"]},"participle":["` + participle + `"]}`}}
	}
	lines := []dictLine{
		verb("aquelar", "aquela", "aquelo", "aquelado"),
		{Written: "aquele", Key: "aquele|determiner", POS: []string{"determiner"}},
		verb("humanar", "humana", "humano", "humanado"),
		{Written: "humano", Key: "humano|adjective", POS: []string{"adjective"}, Attrs: map[string]string{"grammar": `{"pos":"adjective","feminine":["humana"]}`}},
		verb("nadar", "nada", "nado", "nadado"),
		{Written: "nada", Key: "nada|pronoun", POS: []string{"pronoun"}},
		verb("bombar", "bomba", "bombo", "bombado"),
		{Written: "bomba", Key: "bomba|noun", POS: []string{"noun"}},
		verb("far", "fa", "fo", "fado"),
		{Written: "fado", Key: "fado|noun", POS: []string{"noun"}},
		verb("comer", "come", "como", "comido"),
		{Written: "como", Key: "como|adverb", POS: []string{"adverb"}},
	}
	// The pages' determiner form gives aquela its other word.
	pages := []formPage{{word: "aquela", pos: "determiner", of: []formOf{{word: "aquele", tags: []string{"feminine", "singular"}}}}}
	counts := map[string]int64{
		"aquela": 69918, "aquelo": 9, "humana": 10450, "humano": 17110, "humanado": 11,
		"nada": 438483, "nado": 7554, "bomba": 17374, "bombo": 200, "bombado": 240,
		"fado": 138, "fa": 50, "como": 1152943, "come": 30000, "comido": 9000,
	}
	var st formsStats
	got := string(prunedFormsFile(lines, pages, &st, formsPrune{noTables: map[string]bool{"far|verb": true}, counts: counts}))
	for _, want := range []string{
		"aquelo\taquelar\tverb\t", "aquelado\taquelar\tverb\t", "nada\tnadar\tverb\t", "bomba\tbombar\tverb\t",
		"como\tcomer\tverb\t", "aquela\taquele\tdeterminer\t", "humana\thumano\tadjective\t",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("forms.tsv lacks %q:\n%s", want, got)
		}
	}
	for _, gone := range []string{"aquela\taquelar\t", "humana\thumanar\t", "humano\thumanar\t", "\tfar\t"} {
		if strings.Contains(got, gone) {
			t.Errorf("forms.tsv has %q:\n%s", gone, got)
		}
	}
	if len(st.rareVerbRows) != 3 || st.rareVerbRows[0] != (rareVerbRow{form: "aquela", verb: "aquelar", count: 69918, own: 9}) {
		t.Errorf("rare verb rows %v", st.rareVerbRows)
	}
	if st.obsoleteFormRows != 6 { // fa, fo, and fado's four participle forms
		t.Errorf("obsolete form rows %d", st.obsoleteFormRows)
	}
	// Without the list every verb keeps its forms; the obsolete form's table goes either way.
	var plain formsStats
	if got := string(prunedFormsFile(lines, pages, &plain, formsPrune{})); !strings.Contains(got, "aquela\taquelar\tverb\t") ||
		!strings.Contains(got, "\tfar\t") {
		t.Errorf("without a prune:\n%s", got)
	}
}

// The list is read only when it is the pinned one, its counts summed by lower-case form.
func TestReadFrequencyList(t *testing.T) {
	dir := t.TempDir()
	list := filepath.Join(dir, "pt_full.txt")
	if err := os.WriteFile(list, []byte("que 100\nQue 5\naquela 7\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	pin := filepath.Join(dir, "pin.json")
	write := func(s string) {
		if err := os.WriteFile(pin, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"bytes": 23, "sha256": "0000"}`)
	if _, err := readFrequencyList(list, pin); err == nil {
		t.Error("a list that is not the pinned one was read")
	}
	_, sum, err := packkit.FileSHA256(list)
	if err != nil {
		t.Fatal(err)
	}
	write(`{"bytes": 23, "sha256": "` + sum + `"}`)
	counts, err := readFrequencyList(list, pin)
	if err != nil {
		t.Fatal(err)
	}
	if counts["que"] != 105 || counts["aquela"] != 7 || len(counts) != 2 {
		t.Errorf("counts %v", counts)
	}
}
