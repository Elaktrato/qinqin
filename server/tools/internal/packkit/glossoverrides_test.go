package packkit

import (
	"slices"
	"strings"
	"testing"
)

// The header and every field are required; a "+" line adds a gloss, never "-"; a line that changes nothing is refused.
func TestParseGlossOverrides(t *testing.T) {
	ovs, err := ParseGlossOverrides(strings.NewReader("# comment\nlang\tkey\tgloss\tnew\treason\n\nen\tk|noun\ta\tb\tr\nde\tk|noun\t+last\tc\tr\n"))
	if err != nil {
		t.Fatal(err)
	}
	if want := []GlossOverride{{Lang: "en", Key: "k|noun", Gloss: "a", Repl: "b", Reason: "r", Line: 4}, {Lang: "de", Key: "k|noun", Gloss: GlossAddLast, Repl: "c", Reason: "r", Line: 5}}; !slices.Equal(ovs, want) {
		t.Errorf("got %+v, want %+v", ovs, want)
	}
	for _, bad := range []string{
		"lang\tkey\tgloss\tnew\treason\nxx\tk\ta\tb\tr\n",
		"lang\tkey\tgloss\tnew\treason\nen\tk\ta\ta\tr\n",
		"lang\tkey\tgloss\tnew\n",
		"lang\tkey\tgloss\tnew\treason\nen\tk\t+\t-\tr\n",
		"lang\tkey\tgloss\tnew\treason\nen\tk\t+first\tb\tr\n",
		"lang\tkey\tgloss\tnew\treason\nen\tk\ta\t\tr\n",
		"lang\tkey\tgloss\tnew\treason\nen\tk\ta\t" + strings.Repeat("x", 301) + "\tr\n",
	} {
		if _, err := ParseGlossOverrides(strings.NewReader(bad)); err == nil {
			t.Errorf("%q parses", bad)
		}
	}
	if ovs, err := ReadGlossOverrides(""); err != nil || ovs != nil {
		t.Errorf("no file: %v, %v", ovs, err)
	}
}

// A word whose every gloss a "-" line removes keeps no meaning line in that language (Portuguese reis, fill review
// G1059): an empty line would read as a word with meanings.
func TestGlossOverridesRemoveLastGloss(t *testing.T) {
	lines := []GlossLine{{Word: "reis", Key: "reis|noun", Senses: [][]string{{"Rais"}}}, {Word: "rei", Key: "rei|noun", Senses: [][]string{{"König"}}}}
	ovs := []GlossOverride{{Lang: "de", Key: "reis|noun", Gloss: "Rais", Repl: GlossRemove, Line: 2}}
	got, applied, missed := ApplyGlossOverrides(lines, "de", ovs, nil)
	if applied != 1 || len(missed) != 0 {
		t.Fatalf("applied %d, missed %q", applied, missed)
	}
	if len(got) != 1 || got[0].Key != "rei|noun" {
		t.Errorf("lines: %+v, want only rei|noun", got)
	}
}

// #750: a new gloss "-" drops the gloss, and a sense left with no gloss is dropped, so a misleading first sense can
// give its place to the everyday one (Portuguese bica's "spout" before "espresso").
func TestGlossOverridesDrop(t *testing.T) {
	lines := []GlossLine{{Word: "bica", Key: "bica|noun", Senses: [][]string{{"spout", "water pipe"}, {"espresso"}}}}
	ovs := []GlossOverride{
		{Lang: "en", Key: "bica|noun", Gloss: "spout", Repl: "(Portugal) espresso"},
		{Lang: "en", Key: "bica|noun", Gloss: "water pipe", Repl: "-"},
		{Lang: "en", Key: "bica|noun", Gloss: "espresso", Repl: "spout; water pipe"},
	}
	lines, applied, missed := ApplyGlossOverrides(lines, "en", ovs, nil)
	if applied != 3 || len(missed) != 0 {
		t.Fatalf("applied %d, missed %v", applied, missed)
	}
	got := lines[0].Senses
	if len(got) != 2 || len(got[0]) != 1 || got[0][0] != "(Portugal) espresso" || got[1][0] != "spout; water pipe" {
		t.Fatalf("senses = %q", got)
	}
	lines = []GlossLine{{Word: "x", Key: "x|noun", Senses: [][]string{{"a"}, {"b"}}}}
	lines, _, _ = ApplyGlossOverrides(lines, "en", []GlossOverride{{Lang: "en", Key: "x|noun", Gloss: "a", Repl: "-"}}, nil)
	if len(lines[0].Senses) != 1 || lines[0].Senses[0][0] != "b" {
		t.Fatalf("senses = %q, want the empty sense dropped", lines[0].Senses)
	}
}

// Several "+" lines of one word become its first meanings in file order, a "+last" its last; a gloss the word has
// already moves; a "+" for a key with no line adds the line when the word pack has the key, else it misses, as does a
// line whose gloss the build did not write. The report lists the misses.
func TestGlossOverridesAddOrder(t *testing.T) {
	lines := []GlossLine{{Word: "w", Key: "w|noun", Senses: [][]string{{"old"}, {"b"}}}}
	ovs := []GlossOverride{
		{Lang: "en", Key: "w|noun", Gloss: GlossAddFirst, Repl: "a", Line: 2},
		{Lang: "en", Key: "w|noun", Gloss: GlossAddFirst, Repl: "b", Line: 3},
		{Lang: "en", Key: "w|noun", Gloss: GlossAddLast, Repl: "z", Line: 4},
		{Lang: "en", Key: "v|noun", Gloss: GlossAddFirst, Repl: "new", Line: 5},
		{Lang: "en", Key: "u|noun", Gloss: GlossAddFirst, Repl: "none", Line: 6},
		{Lang: "en", Key: "w|noun", Gloss: "absent", Repl: "x", Line: 7},
		{Lang: "de", Key: "w|noun", Gloss: "old", Repl: "x", Line: 8},
	}
	lines, applied, missed := ApplyGlossOverrides(lines, "en", ovs, map[string]string{"v|noun": "v"})
	if applied != 4 || len(missed) != 2 {
		t.Fatalf("applied %d, missed %q", applied, missed)
	}
	var got []string
	for _, s := range lines[0].Senses {
		got = append(got, s[0])
	}
	if want := []string{"a", "b", "old", "z"}; !slices.Equal(got, want) {
		t.Errorf("w: %q, want %q", got, want)
	}
	if len(lines) != 2 || lines[1].Word != "v" || lines[1].Senses[0][0] != "new" {
		t.Errorf("v: %+v", lines)
	}
	r := GlossOverridesReport("#207", map[string]int{"en": applied}, missed)
	if !strings.Contains(r, "## Gloss overrides (gloss-overrides.tsv, #207)") || !strings.Contains(r, "- applied: en 4, de 0; finding no gloss: 2") ||
		!strings.Contains(r, `line 6: en u|noun "+"`) || !strings.Contains(r, `line 7: en w|noun "absent"`) {
		t.Errorf("report:\n%s", r)
	}
	if r := GlossOverridesReport("English", map[string]int{"en": 1, "de": 2, "hr": 3}, nil); !strings.Contains(r, "- applied: en 1, de 2, hr 3; finding no gloss: 0") {
		t.Errorf("hr report:\n%s", r)
	}
}
