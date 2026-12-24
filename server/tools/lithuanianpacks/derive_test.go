package main

import (
	"path/filepath"
	"strings"
	"testing"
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
	tables := map[string][]vcell{
		"tikti":  {{form: "tinku", tags: []string{"pres", "1per", "sing"}}},
		"siekti": {{form: "siekiu", tags: []string{"pres", "1per", "sing"}}},
		"daryti": {{form: "darau", tags: []string{"pres", "1per", "sing"}}},
	}
	for word, want := range map[string]string{"susitikti": "susitinku", "pasiekti": "pasiekiu", "atidaryti": "atidarau", "padaryti": "padarau",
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
