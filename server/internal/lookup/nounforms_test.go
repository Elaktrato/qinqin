package lookup_test

import (
	"slices"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/pack"
)

// A noun's own headword comes before the noun the form index makes it a
// form of (#207, new-learner test): hermana is "sister" first, then hermano's
// feminine, although hermano is more frequent. A noun that is also a verb's
// form keeps frequency order (pelo, hair, before pelar either way here).
func TestNounHeadwordBeforeNounForm(t *testing.T) {
	sqlDB := dbtest.Open(t)
	importPack(t, sqlDB, pack.Manifest{ID: "xe-words", Name: "words", Version: "1", Type: "dictionary", Language: "es",
		License: "CC0-1.0", Attribution: "test", Format: "json"}, "dictionary.json", `{"entries":[`+
		`{"written":"hermano","key":"hermano|noun","kind":"word","pos":["noun"],"glosses":["brother"]},`+
		`{"written":"hermana","key":"hermana|noun","kind":"word","pos":["noun"],"glosses":["sister"]},`+
		`{"written":"hermanar","key":"hermanar|verb","kind":"word","pos":["verb"],"glosses":["to twin"]},`+
		`{"written":"pelar","key":"pelar|verb","kind":"word","pos":["verb"],"glosses":["to peel"]},`+
		`{"written":"pelo","key":"pelo|noun","kind":"word","pos":["noun"],"glosses":["hair"]}`+
		`]}`)
	importFreqCSV(t, sqlDB, "xe-freq", "es", "hermano,,100\nhermana,,500\nhermanar,,9000\npelar,,50\npelo,,800\n")
	installForms(t, sqlDB, "xe-forms", "es", "hermana\thermano\tnoun\tNOUN,femn,sing\n"+
		"hermana\thermanar\tverb\tVERB,pres,3per,sing\n"+
		"pelo\tpelar\tverb\tVERB,pres,1per,sing\n")
	s := service(sqlDB)
	got := describe(run(t, s, "es", "hermana", 0))
	if len(got) < 2 || got[0] != "hermana (sister) []" {
		t.Errorf("hermana = %q, want hermana (sister) first", got)
	}
	if i := slices.Index(got, "hermano (brother) [feminine singular]"); i < 1 {
		t.Errorf("hermana = %q, want hermano's feminine after the headword", got)
	}
	if got := describe(run(t, s, "es", "pelo", 0)); len(got) == 0 || got[0] != "pelar (to peel) [present 1st person singular]" {
		t.Errorf("pelo = %q, want frequency order (pelar first)", got)
	}
}
