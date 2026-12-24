package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/lemmaforms"
)

// The derived verb forms of the fixture: negated forms of verbs with a table, the conjugation of a prefixed verb
// (nueiti: nu + eiti), of a prefixed reflexive (susieiti: su + si + eiti) and of a reflexive (eitis: eiti).
func TestDerivedVerbForms(t *testing.T) {
	rows := formRows(t, filepath.Join(buildFixture(t), idForms))
	wantRow(t, rows, "neinu", "eiti verb neg,pres,1per,sing")
	wantRow(t, rows, "nebeinu", "eiti verb neg,pres,1per,sing")
	wantRow(t, rows, "nėjo", "eiti verb neg,past,3per,sing")
	wantRow(t, rows, "neiti", "eiti verb INFN,neg")
	wantRow(t, rows, "neik", "eiti verb neg,impr,2per,sing")
	wantRow(t, rows, "neinantis", "eiti verb PRTF,neg,pres,actv,nomn,masc,sing")
	wantRow(t, rows, "neidamas", "eiti verb GRND,neg,masc,sing")
	wantRow(t, rows, "nėra", "būti verb neg,pres,3per,sing")
	wantRow(t, rows, "nebėra", "būti verb neg,pres,3per,plur")
	wantRow(t, rows, "nesu", "būti verb neg,pres,1per,sing")
	wantRow(t, rows, "nebuvo", "būti verb neg,past,3per,sing")
	wantRow(t, rows, "nebėjau", "eiti verb neg,past,1per,sing")
	wantRow(t, rows, "nesame", "būti verb neg,pres,1per,plur")
	wantRow(t, rows, "nuėjo", "nueiti verb past,3per,sing")
	wantRow(t, rows, "nuėjęs", "nueiti verb PRTF,past,actv,nomn,masc,sing")
	wantRow(t, rows, "nenuėjau", "nueiti verb neg,past,1per,sing")
	wantRow(t, rows, "susiėjome", "susieiti verb past,1per,plur")
	wantRow(t, rows, "nesusiėjome", "susieiti verb neg,past,1per,plur")
	wantRow(t, rows, "einuosi", "eitis verb pres,1per,sing")
	wantRow(t, rows, "einasi", "eitis verb pres,3per,sing")
	wantRow(t, rows, "ėjosi", "eitis verb past,3per,sing")
	wantRow(t, rows, "eisis", "eitis verb futr,3per,sing")
	wantRow(t, rows, "eikis", "eitis verb impr,2per,sing")
	wantRow(t, rows, "nesieina", "eitis verb neg,pres,3per,sing")
	wantRow(t, rows, "nesiėjo", "eitis verb neg,past,3per,sing")
	wantRow(t, rows, "nesieiti", "eitis verb INFN,neg")
	for _, bad := range []string{"neteeina", "neeinu", "nueitas eiti", "neeinasi", "nesieina eiti"} {
		if f := strings.Fields(bad); len(rows[f[0]]) > 0 && (len(f) == 1 || strings.HasPrefix(rows[f[0]][0], f[1]+" ")) {
			t.Errorf("%s: rows %q", bad, rows[f[0]])
		}
	}
	for _, r := range rows["nuėjo"] {
		if len(strings.Fields(r)) > 3 {
			t.Errorf("a derived row has an accented spelling: %q", r)
		}
	}
}

func TestReflexiveEndings(t *testing.T) {
	for _, c := range []struct{ form, tags, refl string }{
		{"jaučiu", "pres,1per,sing", "jaučiuosi"}, {"jauti", "pres,2per,sing", "jautiesi"}, {"jaučia", "pres,3per,sing", "jaučiasi"},
		{"jaučiame", "pres,1per,plur", "jaučiamės"}, {"jaučiate", "pres,2per,plur", "jaučiatės"}, {"jaučiau", "past,1per,sing", "jaučiausi"},
		{"jautei", "past,2per,sing", "jauteisi"}, {"jautė", "past,3per,sing", "jautėsi"}, {"jausdavo", "freq,3per,sing", "jausdavosi"},
		{"jausiu", "futr,1per,sing", "jausiuosi"}, {"jausi", "futr,2per,sing", "jausiesi"}, {"jaus", "futr,3per,sing", "jausis"},
		{"jaustum", "cond,2per,sing", "jaustumeisi"}, {"jaustų", "cond,3per,sing", "jaustųsi"}, {"jaustumėme", "cond,1per,plur", "jaustumėmės"},
		{"jausk", "impr,2per,sing", "jauskis"}, {"jauskime", "impr,1per,plur", "jauskimės"},
		{"jaučiam", "pres,1per,plur", ""}, {"jaustume", "cond,1per,plur", ""}, {"tejaučia", "impr,3per,sing", ""},
	} {
		tags := strings.Split(c.tags, ",")
		if got := reflexiveForm(c.form, tags); got != c.refl {
			t.Errorf("reflexiveForm(%s %s) = %q, want %q", c.form, c.tags, got, c.refl)
		}
		if c.refl == "" {
			continue
		}
		want := c.form
		if got := unreflexive(c.refl); got != want {
			t.Errorf("unreflexive(%s) = %q, want %q", c.refl, got, want)
		}
	}
	if got := unreflexive("jaučiuos"); got != "" {
		t.Errorf("unreflexive(jaučiuos) = %q", got)
	}
}

func TestDeriveSource(t *testing.T) {
	tables := map[string][][]vcell{
		"tikti":  {{{form: "tinku", tags: []string{"pres", "1per", "sing"}}}},
		"siekti": {{{form: "siekiu", tags: []string{"pres", "1per", "sing"}}}},
		"daryti": {{{form: "darau", tags: []string{"pres", "1per", "sing"}}}},
		"žinoti": {{{form: "žinau", tags: []string{"pres", "1per", "sing"}}}},
	}
	// pažinoti is no pa + žinoti (its present is pažįstu, pažinti's): left underived (notDerived).
	for word, want := range map[string]string{"pažinoti": "", "sužinoti": "sužinau", "susitikti": "susitinku", "pasiekti": "pasiekiu", "atidaryti": "atidarau", "padaryti": "padarau",
		"daryti": "", "sutikti": "sutinku", "pratikti": "pratinku", "užtikti": "užtinku"} {
		src := deriveSource(word, tables)
		got := ""
		if src != nil && len(src.cells) > 0 {
			got = src.cells[0].form
		}
		if got != want {
			t.Errorf("deriveSource(%s) = %q, want %q", word, got, want)
		}
	}
}

func vc(form, tags string) vcell { return vcell{form: form, tags: strings.Split(tags, ",")} }

func cellForms(cells []vcell) map[string]bool {
	out := map[string]bool{}
	for _, c := range cells {
		out[c.form] = true
	}
	return out
}

// A prefixed būti builds its present on būn- (pabūna, nepabūna), never on es- and y- (paesu, payra, paesantis,
// nepayra): with no būn- variant in būti's table its present is left out.
func TestPrefixedButi(t *testing.T) {
	buti := []vcell{vc("esu", "pres,1per,sing"), vc("yra", "pres,3per,sing"), vc("esame", "pres,1per,plur"), vc("buvo", "past,3per,sing"),
		vc("esantis", "PRTF,pres,actv,nomn,masc,sing"), vc("esant", "GRND,pres"), vc("buvęs", "PRTF,past,actv,nomn,masc,sing")}
	for _, c := range []struct {
		word    string
		table   []vcell
		want    []string
		notWant []string
	}{
		{"pabūti", buti, []string{"pabuvo", "pabuvęs", "nepabuvo", "nebepabuvo"},
			[]string{"paesu", "payra", "paesame", "paesantis", "paesant", "nepayra", "nepaesu", "nepaesantis"}},
		{"užsibūti", buti, []string{"užsibuvo", "neužsibuvo"}, []string{"užsiesu", "užsiyra", "neužsiyra"}},
		{"pabūti", append(slices.Clone(buti), vc("būna", "pres,3per,sing"), vc("būnu", "pres,1per,sing"), vc("būnantis", "PRTF,pres,actv,nomn,masc,sing")),
			[]string{"pabūna", "pabūnu", "pabūnantis", "nepabūna", "nebepabūna", "nepabūnantis"}, []string{"payra", "paesu", "paesantis", "nepayra"}},
	} {
		src := deriveSource(c.word, map[string][][]vcell{"būti": {c.table}})
		if src == nil {
			t.Fatalf("%s: no source", c.word)
		}
		got := cellForms(append(slices.Clone(src.cells), negated(src)...))
		for _, w := range c.want {
			if !got[w] {
				t.Errorf("%s: no %s", c.word, w)
			}
		}
		for _, w := range c.notWant {
			if got[w] {
				t.Errorf("%s: %s", c.word, w)
			}
		}
	}
}

// A verb derived from a verb with two homographs' tables takes the table of the homograph whose meaning it has
// (prisiminti: minti "to remember", mena, minė; susekti: the forms both tables of sekti "to follow" share), else only
// the forms all the tables share (užminti: mins, mink).
func TestHomographBase(t *testing.T) {
	tables := map[string][][]vcell{"minti": {
		{vc("mina", "pres,3per,sing"), vc("mynė", "past,3per,sing"), vc("mins", "futr,3per,sing"), vc("mink", "impr,2per,sing")},
		{vc("mena", "pres,3per,sing"), vc("minė", "past,3per,sing"), vc("mins", "futr,3per,sing"), vc("mink", "impr,2per,sing")},
	}, "sekti": {
		{vc("seka", "pres,3per,sing"), vc("sekė", "past,3per,sing"), vc("seks", "futr,3per,sing")},
		{vc("senka", "pres,3per,sing"), vc("seko", "past,3per,sing"), vc("seks", "futr,3per,sing")},
		{vc("seka", "pres,3per,sing"), vc("sekė", "past,3per,sing"), vc("seks", "futr,3per,sing"), vc("sekdavo", "freq,3per,sing")},
	}}
	for word, want := range map[string]string{
		"prisiminti": "prisimena prisiminė prisimins prisimink", "atsiminti": "atsimena atsiminė atsimins atsimink",
		"užminti": "užmins užmink", "minti": "", "susekti": "suseka susekė suseks", "nusekti": "nuseks",
	} {
		src := deriveSource(word, tables)
		var got []string
		if src != nil {
			for _, c := range src.cells {
				got = append(got, c.form)
			}
		}
		if strings.Join(got, " ") != want {
			t.Errorf("deriveSource(%s) = %q, want %q", word, got, want)
		}
	}
}

// ne- goes before no form that has it already: not before the AI's nepyk (nenepyk), nor before a verb in nebe-
// (nebenorėti: nenebenoriu; nebeprisikiškiakopūsteliauti); a verb in ne- of its own (neigti) does take it (neneigia).
func TestNoDoubleNegation(t *testing.T) {
	lx := newLexicon()
	lx.push(&lemma{word: "norėti", pos: "verb", key: "norėti|verb", cells: []cell{{form: "noriu", tags: []string{"pres", "1per", "sing"}}}})
	lx.push(&lemma{word: "nebenorėti", pos: "verb", key: "nebenorėti|verb", cells: []cell{{form: "nebenoriu", tags: []string{"pres", "1per", "sing"}}}})
	lx.push(&lemma{word: "nebeprisikiškiakopūsteliauti", pos: "verb", key: "nebeprisikiškiakopūsteliauti|verb",
		cells: []cell{{form: "nebeprisikiškiakopūsteliauja", tags: []string{"pres", "3per", "sing"}}}})
	aiRows := []formRow{
		{form: "nepyk", lemma: "pykti", pos: "verb"}, {form: "pyksta", lemma: "pykti", pos: "verb"},
		{form: "neigia", lemma: "neigti", pos: "verb"}, {form: "neneigiu", lemma: "neigti", pos: "verb"},
	}
	aiForms := map[string][]string{}
	for _, r := range aiRows {
		aiForms[r.form] = append(aiForms[r.form], r.lemma)
	}
	rows := map[string][]string{"noriu": {"norėti"}, "nebenoriu": {"nebenorėti"}}
	var st deriveStats
	wikt, ai := derivedForms(lx, []string{"pykti", "neigti"}, aiRows, map[string]bool{}, rows, aiForms, &st)
	got := map[string]bool{}
	for _, r := range append(wikt, ai...) {
		got[r.form] = true
	}
	for _, w := range []string{"nepyksta", "nepykti", "neneigia", "neneigti", "nenoriu"} {
		if !got[w] {
			t.Errorf("no %s (%v)", w, got)
		}
	}
	for _, w := range []string{"nenepyk", "neneneigiu", "nenebenoriu", "nebenebenoriu", "nenebenorėti", "nenebeprisikiškiakopūsteliauja", "nenebeprisikiškiakopūsteliauti"} {
		if got[w] {
			t.Errorf("%s", w)
		}
	}
}

// Each homographChoice form is in a table of the verb its word is built on; one that is in none is reported
// (baseCells would quietly fall back to the forms the tables share).
func TestHomographMisses(t *testing.T) {
	tables := map[string][][]vcell{
		"minti":  {{vc("mina", "pres,3per,sing")}, {vc("mena", "pres,3per,sing")}},
		"ginti":  {{vc("gina", "pres,3per,sing")}, {vc("gena", "pres,3per,sing")}},
		"lipti":  {{vc("lipa", "pres,3per,sing")}, {vc("limpa", "pres,3per,sing")}},
		"gesti":  {{vc("genda", "pres,3per,sing")}, {vc("gęsta", "pres,3per,sing")}},
		"sekti":  {{vc("seka", "pres,3per,sing")}, {vc("senka", "pres,3per,sing")}},
		"sektis": {{vc("sekasi", "pres,3per,sing")}},
	}
	if got := homographMisses(tables); len(got) != 0 {
		t.Errorf("misses %q", got)
	}
	tables["minti"] = tables["minti"][:1] // mena is gone
	got := homographMisses(tables)
	if want := []string{"atminti: mena", "atsiminti: mena", "nusiminti: mena", "prisiminti: mena"}; !slices.Equal(got, want) {
		t.Errorf("misses %q, want %q", got, want)
	}
}

// In the pinned lt-forms, each homographChoice form is a row of the verb its word is built on.
func TestHomographChoicePinnedForms(t *testing.T) {
	dir := "../../../plugins/data/" + idForms
	if _, err := os.Stat(filepath.Join(dir, lemmaforms.FileGz)); err != nil {
		t.Skip("no pinned pack (make data)")
	}
	rows := formRows(t, dir)
	tables := map[string][][]vcell{}
	for _, f := range homographChoice {
		for _, r := range rows[f] {
			if lemma, pos, _ := strings.Cut(r, " "); strings.HasPrefix(pos, "verb") {
				tables[lemma] = append(tables[lemma], []vcell{{form: f}})
			}
		}
	}
	if got := homographMisses(tables); len(got) != 0 {
		t.Errorf("homograph choices in no table of their verb: %q", got)
	}
}

// A negated form the AI wrote already for the same verb gets no second row tagged neg (nepykstu of pykti).
func TestAINegatedFormOnce(t *testing.T) {
	aiRows := []formRow{{form: "pykstu", lemma: "pykti", pos: "verb"}, {form: "nepykstu", lemma: "pykti", pos: "verb"}}
	aiForms := map[string][]string{"pykstu": {"pykti"}, "nepykstu": {"pykti"}}
	var st deriveStats
	_, ai := derivedForms(newLexicon(), []string{"pykti"}, aiRows, map[string]bool{}, map[string][]string{}, aiForms, &st)
	for _, r := range ai {
		if r.form == "nepykstu" {
			t.Errorf("a second nepykstu row: %v", r)
		}
	}
	if !slices.ContainsFunc(ai, func(r formRow) bool { return r.form == "nepykti" }) {
		t.Errorf("no nepykti: %v", ai)
	}
}

// A verb whose page lists only participles has no table to derive from (rišti).
func TestParticiplesOnlyIsNoTable(t *testing.T) {
	lx := newLexicon()
	lx.push(&lemma{word: "rišti", pos: "verb", key: "rišti|verb", cells: []cell{{form: "rišantis", tags: []string{"PRTF", "pres", "actv"}}}})
	if got := verbTables(lx); len(got["rišti"]) != 0 {
		t.Errorf("rišti has a table: %v", got["rišti"])
	}
}
