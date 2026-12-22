package main

import (
	"bytes"
	"strings"
	"testing"
)

// #799: a listed gloss gets HanDeDict's own label, the entry's other glosses
// stay; a line that finds no gloss is reported, not applied.
func TestHanDeDictLabels(t *testing.T) {
	labels, err := parseGlossLabels(handedictLabelsTSV)
	if err != nil {
		t.Fatal(err)
	}
	if len(labels) != 6 {
		t.Fatalf("%d labels", len(labels))
	}
	in := "# HanDeDict\n雞巴 鸡巴 [ji1 ba5] /Pimmel (S, Bio)/Schwanz (S)/\n屌 屌 [diao3] /Glied, Penis, Rüssel (S, Anat)/\n萃 萃 [cui4] /ansammeln (V)/dick (Adj)/\n"
	var out bytes.Buffer
	st, err := normaliseHanDeDict(strings.NewReader(in), &out, labels)
	if err != nil {
		t.Fatal(err)
	}
	want := "# HanDeDict\n雞巴 鸡巴 [ji1 ba5] /Pimmel (S, Bio) (vulg)/Schwanz (S) (vulg)/\n屌 屌 [diao3] /Glied, Penis, Rüssel (S, Anat) (vulg)/\n萃 萃 [cui4] /ansammeln (V)/dick (Adj)/\n"
	if out.String() != want {
		t.Errorf("out:\n%s\nwant:\n%s", out.String(), want)
	}
	if st.labelled != 3 || len(st.unlabelled) != 3 {
		t.Errorf("labelled %d, unlabelled %v", st.labelled, st.unlabelled)
	}
	if _, err := parseGlossLabels("a\tb\tc\td\n"); err == nil {
		t.Error("a line of four fields parses")
	}
}
