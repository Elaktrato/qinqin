package main

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// tablesFixture is docs/contracts/inflection/tables.json: its cases name a
// word and the attrs; the tool's own cases come first.
type tablesFixture struct {
	Cases []struct {
		Name  string            `json:"name"`
		Word  string            `json:"word"`
		Attrs map[string]string `json:"attrs"`
	} `json:"cases"`
}

// TestTablesMatchTheContract builds the sample and checks the attrs of each
// fixture word the sample has (the dictionary's words, and machen from
// gaps.tsv) against the fixture: the fixture's attrs are what this tool
// writes.
func TestTablesMatchTheContract(t *testing.T) {
	b, err := os.ReadFile("../../../docs/contracts/inflection/tables.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx tablesFixture
	if err := json.Unmarshal(b, &fx); err != nil {
		t.Fatal(err)
	}
	out := buildSample(t)
	got := map[string]map[string]string{}
	for _, l := range readEntries[dictLine](t, filepath.Join(out, idDictionary, "dictionary.json")) {
		if l.Attrs != nil {
			if got[l.Written] != nil {
				t.Errorf("%s: attrs on more than one line", l.Written)
			}
			got[l.Written] = l.Attrs
		}
	}
	f, err := os.Open(filepath.Join(out, "gaps.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	gaps, err := readGaps(f)
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range gaps {
		if g.tables != nil {
			got[g.word] = g.tables
		}
	}
	checked := 0
	for _, c := range fx.Cases {
		have, ok := got[c.Word]
		if !ok {
			continue
		}
		checked++
		if !maps.Equal(have, c.Attrs) {
			t.Errorf("%s (%s):\n got %v\nwant %v", c.Word, c.Name, have, c.Attrs)
		}
	}
	// Haus, gehen and gut from the dictionary, machen from gaps.tsv.
	if checked != 4 {
		t.Errorf("checked %d fixture words, want 4 (got attrs of %v)", checked, slices.Collect(maps.Keys(got)))
	}
}

func TestTenseOf(t *testing.T) {
	for _, c := range []struct {
		tags []string
		want string
	}{
		{[]string{"first-person", "singular", "present", "active", "indicative"}, "present"},
		{[]string{"first-person", "singular", "past", "active", "indicative"}, "past"},
		{[]string{"third-person", "singular", "perfect", "active", "indicative"}, "perfect"},
		{[]string{"third-person", "singular", "pluperfect", "active", "indicative"}, ""},
		{[]string{"first-person", "singular", "past", "active", "subjunctive-ii"}, "subjunctive-ii"},
		{[]string{"second-person", "plural", "pluperfect", "active", "subjunctive-ii"}, ""},
		{[]string{"second-person", "singular", "perfect", "active", "subjunctive-i"}, ""},
		{[]string{"first-person", "singular", "present", "processual-passive", "indicative"}, ""},
		{[]string{"third-person", "singular", "future-ii", "active", "indicative"}, ""},
		{[]string{"first-person", "singular", "present", "active", "indicative", "subordinate-clause"}, ""},
		{[]string{"present"}, "present"},
	} {
		if got := tenseOf(c.tags); got != c.want {
			t.Errorf("tenseOf(%v) = %q, want %q", c.tags, got, c.want)
		}
	}
}

func TestOverviewPresentKeepsSharedForms(t *testing.T) {
	jsonl := `{"word":"lesen","lang_code":"de","pos":"verb","senses":[{"glosses":["Text erfassen"],"sense_index":"1"}],"forms":[{"form":"lese","tags":["present"]},{"form":"liest","tags":["present"]},{"form":"liest","tags":["present"]}]}
{"word":"können","lang_code":"de","pos":"verb","senses":[{"glosses":["vermögen"],"sense_index":"1"}],"forms":[{"form":"kann","tags":["present"]},{"form":"kannst","tags":["present"]},{"form":"kann","tags":["present"]}]}
{"word":"heißen","lang_code":"de","pos":"verb","senses":[{"glosses":["genannt werden"],"sense_index":"1"}],"forms":[{"form":"heiße","tags":["present"]},{"form":"heißt","tags":["present"]},{"form":"heißest","tags":["present"]},{"form":"heißt","tags":["present"]}]}
`
	lx, err := readExtract(strings.NewReader(jsonl), "hr")
	if err != nil {
		t.Fatal(err)
	}
	for word, want := range map[string]string{
		"lesen":  `{"present":{"1s":["lese"],"2s":["liest"],"3s":["liest"]}}`,
		"können": `{"present":{"1s":["kann"],"2s":["kannst"],"3s":["kann"]}}`,
		// Four forms (a du variant): not placed by position.
		"heißen": "",
	} {
		if got := lx.lemmas[word].tableAttrs()[attrConjugation]; got != want {
			t.Errorf("%s: %s, want %s", word, got, want)
		}
	}
}

func TestImperativeAndParticipleCells(t *testing.T) {
	var in inflection
	for _, f := range []struct {
		form string
		tags []string
	}{
		{"geh!", []string{"imperative", "second-person", "singular", "present", "active"}},
		{"geht!", []string{"imperative", "plural"}},
		{"gehen wir!", []string{"imperative", "first-person", "plural"}},
		{"gehen Sie!", []string{"imperative", "third-person", "plural"}},
		{"werde gewaschen!", []string{"imperative", "second-person", "singular", "processual-passive"}},
		{"seid gewaschen!", []string{"imperative", "plural", "statal-passive"}},
		{"gegangen", []string{"participle-2", "perfect"}},
		{"gewaschen worden", []string{"participle-2", "perfect", "processual-passive"}},
	} {
		in.addForm("verb", f.form, "", f.tags)
	}
	want := `{"imperative":{"2p":["geht!"],"2s":["geh!"]},"participle":["gegangen"]}`
	if got := in.conjugationTable(); got != want {
		t.Errorf("got %s\nwant %s", got, want)
	}
}

func TestHomographsAndAdjectivalNouns(t *testing.T) {
	cell := func(form, art string, tags ...string) string {
		return `{"form":"` + form + `","article":"` + art + `","tags":["` + strings.Join(tags, `","`) + `"]}`
	}
	full := func(sg, pl string) string {
		var fs []string
		for _, c := range tableCases {
			fs = append(fs, cell(sg, "der", c, "singular"), cell(pl, "die", c, "plural"))
		}
		return strings.Join(fs, ",")
	}
	jsonl := `{"word":"Kiefer","lang_code":"de","pos":"noun","tags":["masculine"],"senses":[{"glosses":["Knochen"]}],"forms":[` + full("Kiefer", "Kiefer") + `]}
{"word":"Kiefer","lang_code":"de","pos":"noun","tags":["feminine"],"senses":[{"glosses":["Baum"]}],"forms":[` + full("Kiefer", "Kiefern") + `]}
{"word":"Angestellte","lang_code":"de","pos":"noun","tags":["masculine"],"senses":[{"glosses":["Arbeitnehmer"]}],"forms":[` +
		cell("Angestellter", "", "nominative", "singular", "strong") + `,` + cell("Angestellte", "der", "nominative", "singular", "weak") + `]}
`
	lx, err := readExtract(strings.NewReader(jsonl), "hr")
	if err != nil {
		t.Fatal(err)
	}
	// The first entry's table, never a mix of both (die Kiefern of the tree is not in the bone's plural).
	if got := lx.lemmas["Kiefer"].tableAttrs()[attrDeclension]; strings.Contains(got, "Kiefern") || got == "" {
		t.Errorf("Kiefer: %s", got)
	}
	if got := lx.lemmas["Angestellte"].tableAttrs(); got != nil {
		t.Errorf("Angestellte: %v, want no table", got)
	}
}

func TestPersonTaggedOverviewPresent(t *testing.T) {
	var in inflection
	for _, f := range []struct{ form, person string }{{"laufe", "first-person"}, {"läufst", "second-person"}, {"läuft", "third-person"}} {
		in.addForm("verb", f.form, "", []string{"present", f.person, "singular"})
	}
	if got, want := in.conjugationTable(), `{"present":{"1s":["laufe"],"2s":["läufst"],"3s":["läuft"]}}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

// The shapes of the real extract (the CI build report): pronouns before the full table's forms, perfect
// imperatives, predicative comparison rows.
func TestRealExtractShapes(t *testing.T) {
	var in inflection
	add := func(form string, tags ...string) { in.addForm("verb", form, "", tags) }
	for _, p := range []struct{ form, person, number string }{
		{"ich gehe", "first-person", "singular"}, {"du gehst", "second-person", "singular"}, {"er/sie/es geht", "third-person", "singular"},
		{"wir gehen", "first-person", "plural"}, {"ihr geht", "second-person", "plural"}, {"sie gehen", "third-person", "plural"},
	} {
		add(p.form, p.person, p.number, "present", "active", "indicative")
	}
	add("ich bin gegangen", "first-person", "singular", "perfect", "active", "indicative")
	add("geh!", "imperative", "singular")
	add("sei gegangen!", "imperative", "singular", "perfect")
	got := in.conjugationTable()
	want := `{"imperative":{"2s":["geh!"]},"present":{"1p":["gehen"],"1s":["gehe"],"2p":["geht"],"2s":["gehst"],"3p":["gehen"],"3s":["geht"]}}`
	if got != want {
		t.Errorf("got %s\nwant %s", got, want)
	}
	var adj inflection
	for _, f := range []string{"besser", "er ist besser", "sie sind besser"} {
		adj.addForm("adj", f, "", []string{"comparative"})
	}
	for _, f := range []string{"am besten", "es ist am besten"} {
		adj.addForm("adj", f, "", []string{"superlative"})
	}
	if got, want := adj.comparisonTable(), `{"comparative":["besser"],"superlative":["am besten"]}`; got != want {
		t.Errorf("comparison %s, want %s", got, want)
	}
}
