package lookup_test

import (
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/pack"
)

// A verb read with the reflexive pronoun se joined to it (chama-se, #752)
// shows its reflexive or pronominal senses first; read alone or with another
// pronoun, its senses keep their order.
func TestPortugueseReflexiveSensesFirst(t *testing.T) {
	ptRules(t)
	sqlDB := dbtest.Open(t)
	importPack(t, sqlDB, pack.Manifest{ID: "xp-words", Name: "words", Version: "1", Type: "dictionary", Language: "pt",
		License: "CC0-1.0", Attribution: "test", Format: "json"}, "dictionary.json",
		`{"entries":[{"written":"chamar","key":"chamar|verb","kind":"word","pos":["verb"]},{"written":"se","key":"se|pronoun","kind":"word","pos":["pronoun"],"glosses":["oneself"]},{"written":"me","key":"me|pronoun","kind":"word","pos":["pronoun"],"glosses":["me"]}]}`)
	importPack(t, sqlDB, pack.Manifest{ID: "xp-en", Name: "meanings", Version: "1", Type: "dictionary", Language: "pt",
		License: "CC BY-SA 4.0", Attribution: "test", Format: "glosses-json"}, "glosses.json",
		`{"entries":[{"word":"chamar","key":"chamar|verb","senses":[["(transitive) to call; to summon"],["(transitive) to call, to name"],["(pronominal, transitive) to be called"]]}]}`)
	installForms(t, sqlDB, "xp-forms", "pt", "chama\tchamar\tverb\tVERB,pres,3per,sing\n")
	s := service(sqlDB)
	first := func(text string, offset int) string {
		t.Helper()
		for _, r := range run(t, s, "pt", text, offset) {
			if r.Term == "chamar" {
				for _, sn := range r.Senses {
					if len(sn.Glosses) > 0 {
						return sn.Glosses[0]
					}
				}
			}
		}
		return ""
	}
	if got := first("Ele chama-se Rui.", 4); got != "(pronominal, transitive) to be called" {
		t.Errorf("chama-se: first sense %q", got)
	}
	if got := first("Ele chama o Rui.", 4); got != "(transitive) to call; to summon" {
		t.Errorf("chama: first sense %q", got)
	}
	if got := first("Ele chama-me.", 4); got != "(transitive) to call; to summon" {
		t.Errorf("chama-me: first sense %q", got)
	}
}
