package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"

	lemmarules "qinqin/internal/lemma"
)

// The clitic rules of European Portuguese (#741, Portuguese plan P3): the rule table of the pt-lemma pack
// (plugins/data/pt-lemma/rules.json, docs/contracts/lemma/README.md "Portuguese clitics"), which leads a verb with
// its object pronouns joined by hyphens back to the verb form: enclisis (chama-se, diz-me, comprei-o), the -lo/-la
// forms after a dropped r, s or z (amá-lo, fê-lo, vê-lo), the -no/-na forms after a nasal (dão-no, fazem-na), the
// dropped s before nos (amamo-nos) and mesoclisis (dar-lhe-ei, amá-lo-ia). The verb form the rules give is a
// dictionary form or a form of the form index (pt-forms): chama-se → chama → chamar. Every rule's from holds a
// hyphen, so a word without one is never touched, and a whole entry (guarda-chuva) matches before any rule.
// clitic-rules writes the table; TestCliticRulesCommitted keeps the committed file equal to it.

// cliticVersion is the table's version: change it with the rules.
const cliticVersion = "2026-12-21"

// enclitics are the object pronouns that follow a verb form unchanged (chama-se, dá-me, compra-a), the
// contractions of two of them (dá-mo, dá-lho) included.
var enclitics = []string{"me", "te", "se", "nos", "vos", "lhe", "lhes", "o", "a", "os", "as",
	"mo", "ma", "mos", "mas", "to", "ta", "tos", "tas", "lho", "lha", "lhos", "lhas"}

// mesoclitics are the pronouns that stand between a future or conditional's infinitive and its ending
// (dar-lhe-ei, dir-se-ia, dar-mo-ás); o, a, os, as take the -lo form there.
var mesoclitics = []string{"me", "te", "se", "nos", "vos", "lhe", "lhes",
	"mo", "ma", "mos", "mas", "to", "ta", "tos", "tas", "lho", "lha", "lhos", "lhas"}

// loForms are o, a, os, as after a verb form whose final r, s or z falls (amá-lo, fê-la, pu-los); noForms the same
// pronouns after a nasal (dão-no, fazem-na, põe-nos).
var (
	loForms = [][2]string{{"lo", "o"}, {"la", "a"}, {"los", "os"}, {"las", "as"}}
	noForms = [][2]string{{"no", "o"}, {"na", "a"}, {"nos", "os"}, {"nas", "as"}}
)

// loEndings: the last vowel a verb form keeps before -lo, and the endings it may have lost. An infinitive loses
// its r and an a, e, o gains an accent (amar: amá-lo, vender: vendê-lo, pôr: pô-lo, partir: parti-lo, possuir:
// possuí-lo); a form in -s or -z loses the consonant, and a, e gain an accent only where the form had one or the
// form is a monosyllable (fazes: faze-lo, faz: fá-lo, dás: dá-lo, fez: fê-lo, fiz: fi-lo, pus: pu-lo, produz:
// produ-lo, amamos: amamo-lo, pões: põe-lo).
var loEndings = []struct {
	vowel string
	lost  []string
}{
	{"á", []string{"ar", "az", "ás"}},
	{"a", []string{"as", "az"}},
	{"ê", []string{"er", "ez", "ês"}},
	{"e", []string{"es", "ez"}},
	{"i", []string{"ir", "iz", "is"}},
	{"í", []string{"ir"}},
	{"ô", []string{"ôr", "or", "ôs"}},
	{"o", []string{"os"}},
	{"u", []string{"uz", "us"}},
}

// nasalEndings are the endings of a verb form after which o, a, os, as are written no, na, nos, nas.
var nasalEndings = []string{"m", "ão", "õe"}

// futureEndings are the endings of the future and the conditional, the infinitive before them (dar-ei, dar-ia).
var futureEndings = []string{"ei", "ás", "á", "emos", "eis", "ão", "ia", "ias", "íamos", "íeis", "iam"}

// loInfinitives: the last vowel of an infinitive before a mesoclitic -lo and the ending it lost (amá-lo-ei:
// amarei, fá-lo-ia: faria, di-lo-ei: direi, pô-lo-ei: porei, possuí-lo-ei: possuirei).
var loInfinitives = [][2]string{{"á", "ar"}, {"ê", "er"}, {"i", "ir"}, {"í", "ir"}, {"ô", "or"}}

// cliticClass is the table's one class: the verb a clitic leans on (pt-words' part of speech verb).
const cliticClass = "v"

// cliticTable builds the table: plain enclitics, then the -lo and -no forms, then the dropped s before nos, then
// mesoclisis; maxDepth 2 lets two enclitics stack (deu-se-lhe, dá-no-lo).
func cliticTable() lemmarules.Table {
	var rules []lemmarules.Rule
	enc := func(from, to, reason string) {
		rules = append(rules, lemmarules.Rule{From: from, To: to, Reason: reason, In: []string{cliticClass}, Out: cliticClass})
	}
	for _, p := range enclitics {
		enc("-"+p, "", "pronoun "+p)
	}
	for _, e := range loEndings {
		for _, l := range loForms {
			for _, lost := range e.lost {
				enc(e.vowel+"-"+l[0], lost, fmt.Sprintf("pronoun %s (%s)", l[1], l[0]))
			}
		}
	}
	for _, n := range nasalEndings {
		for _, l := range noForms {
			enc(n+"-"+l[0], n, fmt.Sprintf("pronoun %s (%s)", l[1], l[0]))
		}
	}
	// The first person plural drops its s before nos (amamos: amamo-nos, sentemos: sentemo-nos).
	enc("mo-nos", "mos", "pronoun nos")
	for _, p := range mesoclitics {
		for _, end := range futureEndings {
			rules = append(rules, lemmarules.Rule{From: "-" + p + "-" + end, To: end, Reason: "pronoun " + p + ", mesoclisis", Out: cliticClass})
		}
	}
	for _, inf := range loInfinitives {
		for _, l := range loForms {
			for _, end := range futureEndings {
				rules = append(rules, lemmarules.Rule{From: inf[0] + "-" + l[0] + "-" + end, To: inf[1] + end,
					Reason: fmt.Sprintf("pronoun %s (%s), mesoclisis", l[1], l[0]), Out: cliticClass})
			}
		}
	}
	return lemmarules.Table{
		Format: lemmarules.Format, Language: "pt", Version: cliticVersion, MaxDepth: 2,
		Classes: map[string]lemmarules.Class{cliticClass: {Tags: []string{"verb"}}},
		Rules:   rules,
	}
}

// cliticRulesJSON is the table as rules.json: indented, keys in the struct's order, no HTML escaping; it parses
// with the engine's strict reader.
func cliticRulesJSON() ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	if err := enc.Encode(cliticTable()); err != nil {
		return nil, err
	}
	if _, err := lemmarules.Parse(b.Bytes()); err != nil {
		return nil, fmt.Errorf("the clitic table does not parse: %w", err)
	}
	return b.Bytes(), nil
}

// writeCliticRules writes the table to path.
func writeCliticRules(path string) error {
	b, err := cliticRulesJSON()
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}
