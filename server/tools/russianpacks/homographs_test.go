package main

import (
	"slices"
	"strings"
	"testing"
)

// A listed word moves before the other words of its written form; every
// other line keeps its place.
func TestOrderHomographs(t *testing.T) {
	keys := func(ls []dictLine) []string {
		var out []string
		for _, l := range ls {
			out = append(out, l.Key)
		}
		return out
	}
	line := func(written, key string) dictLine { return dictLine{Written: written, Key: key} }
	lines := []dictLine{
		line("стать", "стать|noun"), line("тут", "тут|noun"), line("год", "год|noun"),
		line("помочь", "по́мочь|noun"), line("стать", "стать|verb"), line("помочь", "помо́чь|verb"),
		line("тут", "тут|other"), line("год", "год|other"),
	}
	var st homographStats
	got := orderHomographs(lines, []string{"стать|verb", "помо́чь|verb", "тут|other", "год|noun", "нет|other", "Тут|other"}, &st)
	want := []string{"стать|verb", "стать|noun", "тут|other", "тут|noun", "год|noun", "помо́чь|verb", "по́мочь|noun", "год|other"}
	if !slices.Equal(keys(got), want) {
		t.Errorf("order\n got %v\nwant %v", keys(got), want)
	}
	if st.moved != 3 || st.inOrder != 1 || st.unknownCount != 2 {
		t.Errorf("stats %+v", st)
	}
	if _, err := readHomographOrder("стать|verb\treason\nстать|verb\tagain\n"); err == nil || !strings.Contains(err.Error(), "twice") {
		t.Errorf("a key twice: %v", err)
	}
	if _, err := readHomographOrder("стать\treason\n"); err == nil {
		t.Error("a line without a key was read")
	}
	if _, err := readHomographOrder(homographOrderTSV); err != nil {
		t.Errorf("homograph-order.tsv: %v", err)
	}
}
