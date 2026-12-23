package lookup_test

import (
	"slices"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/lookup"
	"qinqin/internal/pack"
)

// esFormsRows are rows as es-forms writes them: the verb forms, the clitic
// forms English Wiktionary's tables list (dámelo, levantarse), a noun's
// plural and a pronoun's form.
const esFormsRows = "dar\tdar\tverb\tINFN\n" +
	"da\tdar\tverb\tVERB,pres,3per,sing\nda\tdar\tverb\tVERB,impr,2per,sing\n" +
	"dámelo\tdar\tverb\tVERB,impr,2per,sing\n" +
	"des\tdar\tverb\tVERB,neg,impr,2per,sing\n" +
	"levantar\tlevantar\tverb\tINFN\nlevantarse\tlevantar\tverb\tINFN\n" +
	"decir\tdecir\tverb\tINFN\ndiciendo\tdecir\tverb\tGER\n" +
	"di\tdar\tverb\tVERB,pret,1per,sing\ndi\tdecir\tverb\tVERB,impr,2per,sing\n" +
	"dime\tdecir\tverb\tVERB,impr,2per,sing\n" +
	"haz\thacer\tverb\tVERB,impr,2per,sing\n" +
	"comer\tcomer\tverb\tINFN\n" +
	"sentad\tsentar\tverb\tVERB,impr,2per,plur\n" +
	"pelo\tpelar\tverb\tVERB,pres,1per,sing\n" +
	"vela\tvelar\tverb\tVERB,pres,3per,sing\n" +
	"ve\tver\tverb\tVERB,impr,2per,sing\n" +
	"hablase\thablar\tverb\tVERB,impf,subj,1per,sing\nhabla\thablar\tverb\tVERB,impr,2per,sing\n" +
	"dimes\tdime\tnoun\tNOUN,plur\n" +
	"os\tvosotros\tpronoun\t\n"

// esService is a Spanish workspace with es-words-like entries, meanings and
// the form index.
func esService(t *testing.T) lookup.Service {
	t.Helper()
	sqlDB := dbtest.Open(t)
	importPack(t, sqlDB, pack.Manifest{ID: "xe-words", Name: "words", Version: "1", Type: "dictionary", Language: "es",
		License: "CC0-1.0", Attribution: "test", Format: "json"}, "dictionary.json", `{"entries":[`+
		`{"written":"dar","key":"dar|verb","kind":"word","pos":["verb"],"glosses":["to give"]},`+
		`{"written":"levantar","key":"levantar|verb","kind":"word","pos":["verb"]},`+
		`{"written":"decir","key":"decir|verb","kind":"word","pos":["verb"],"glosses":["to say"]},`+
		`{"written":"hacer","key":"hacer|verb","kind":"word","pos":["verb"],"glosses":["to do"]},`+
		`{"written":"comer","key":"comer|verb","kind":"word","pos":["verb"],"glosses":["to eat"]},`+
		`{"written":"sentar","key":"sentar|verb","kind":"word","pos":["verb"],"glosses":["to seat"]},`+
		`{"written":"pelar","key":"pelar|verb","kind":"word","pos":["verb"],"glosses":["to peel"]},`+
		`{"written":"pelo","key":"pelo|noun","kind":"word","pos":["noun"],"glosses":["hair"]},`+
		`{"written":"velar","key":"velar|verb","kind":"word","pos":["verb"],"glosses":["to keep watch"]},`+
		`{"written":"vela","key":"vela|noun","kind":"word","pos":["noun"],"glosses":["candle"]},`+
		`{"written":"ver","key":"ver|verb","kind":"word","pos":["verb"],"glosses":["to see"]},`+
		`{"written":"hablar","key":"hablar|verb","kind":"word","pos":["verb"],"glosses":["to speak"]},`+
		`{"written":"hola","key":"hola|interjection","kind":"word","pos":["interjection"],"glosses":["hello"]},`+
		`{"written":"dime","key":"dime|noun","kind":"word","pos":["noun"],"glosses":["(in the plural) dimes y diretes: gossip"]},`+
		`{"written":"me","key":"me|pronoun","kind":"word","pos":["pronoun"],"glosses":["me"]},`+
		`{"written":"se","key":"se|pronoun","kind":"word","pos":["pronoun"],"glosses":["oneself"]},`+
		`{"written":"le","key":"le|pronoun","kind":"word","pos":["pronoun"],"glosses":["to him"]},`+
		`{"written":"la","key":"la|article","kind":"word","pos":["article"],"glosses":["the"]},`+
		`{"written":"la","key":"la|pronoun","kind":"word","pos":["pronoun"],"glosses":["her, it"]},`+
		`{"written":"lo","key":"lo|article","kind":"word","pos":["article"],"glosses":["the (neuter)"]},`+
		`{"written":"lo","key":"lo|pronoun","kind":"word","pos":["pronoun"],"glosses":["him, it"]},`+
		`{"written":"os","key":"os|interjection","kind":"word","pos":["interjection"],"glosses":["shoo"]},`+
		`{"written":"vosotros","key":"vosotros|pronoun","kind":"word","pos":["pronoun"],"glosses":["you (plural)"]}`+
		`]}`)
	importPack(t, sqlDB, pack.Manifest{ID: "xe-en", Name: "meanings", Version: "1", Type: "dictionary", Language: "es",
		License: "CC BY-SA 4.0", Attribution: "test", Format: "glosses-json"}, "glosses.json",
		`{"entries":[{"word":"levantar","key":"levantar|verb","senses":[["(transitive) to lift"],["(reflexive) to get up"]]}]}`)
	installForms(t, sqlDB, "xe-forms", "es", esFormsRows)
	return service(sqlDB)
}

// A Spanish verb with its object pronouns joined (#207, Spanish plan S8)
// leads to the verb, with the pronouns in its reasons, then to each pronoun
// as an attached pronoun: whether the form index lists the clitic form
// (dámelo, levantarse) or only the verb form under it (diciéndole, hazlo,
// comérselo, sentaos). A word that only looks so stays itself: pelo and
// vela are their own words and forms of other verbs, hola and dimes end in
// no pronoun after a verb form, hablase is a subjunctive (habla + se is
// written háblase), and a negative imperative takes no pronoun after it.
func TestSpanishEncliticPronouns(t *testing.T) {
	s := esService(t)
	for word, want := range map[string][]string{
		"dámelo":     {"dar (to give) [pronoun me; pronoun lo; imperative 2nd person singular]", "me (me) [attached pronoun]", "lo (him, it) [attached pronoun]"},
		"levantarse": {"levantar () [pronoun se; infinitive]", "se (oneself) [attached pronoun]"},
		"diciéndole": {"decir (to say) [pronoun le; gerund]", "le (to him) [attached pronoun]"},
		"dime":       {"decir (to say) [pronoun me; imperative 2nd person singular]", "dime ((in the plural) dimes y diretes: gossip) []", "me (me) [attached pronoun]"},
		"hazlo":      {"hacer (to do) [pronoun lo; imperative 2nd person singular]", "lo (him, it) [attached pronoun]"},
		"comérselo":  {"comer (to eat) [pronoun se; pronoun lo]", "se (oneself) [attached pronoun]", "lo (him, it) [attached pronoun]"},
		"sentaos":    {"sentar (to seat) [pronoun os; imperative 2nd person plural]", "vosotros (you (plural)) [attached pronoun]"},
		"pelo":       {"pelo (hair) []", "pelar (to peel) [present 1st person singular]"},
		"vela":       {"vela (candle) []", "velar (to keep watch) [present 3rd person singular]"},
		"hola":       {"hola (hello) []"},
		"hablase":    {"hablar (to speak) [subjunctive 1st person singular]"},
		"desme":      nil,
	} {
		got := describe(run(t, s, "es", word, 0))
		if !sameSet(got, want) {
			t.Errorf("%s: %q, want %q", word, got, want)
		}
	}
	// The verb comes first, then the pronouns in the word's order.
	got := describe(run(t, s, "es", "Dámelo ya.", 0))
	if len(got) != 3 || !strings.HasPrefix(got[0], "dar ") || !strings.HasPrefix(got[1], "me ") || !strings.HasPrefix(got[2], "lo ") {
		t.Errorf("Dámelo: %q", got)
	}
	// levantarse shows its reflexive sense first, levantar its senses in order.
	first := func(word string) string {
		for _, r := range run(t, s, "es", word, 0) {
			for _, sn := range r.Senses {
				if r.Term == "levantar" && len(sn.Glosses) > 0 {
					return sn.Glosses[0]
				}
			}
		}
		return ""
	}
	if got := first("levantarse"); got != "(reflexive) to get up" {
		t.Errorf("levantarse: first sense %q", got)
	}
	if got := first("levantar"); got != "(transitive) to lift" {
		t.Errorf("levantar: first sense %q", got)
	}
}

// sameSet reports whether a and b hold the same strings, in any order.
func sameSet(a, b []string) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}
