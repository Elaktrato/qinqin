package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"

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

// loEndings: the last vowel (or nasal) a verb form keeps before -lo, and the endings it may have lost. An infinitive
// loses its r and an a, e, o gains an accent (amar: amá-lo, vender: vendê-lo, pôr: pô-lo, partir: parti-lo, possuir:
// possuí-lo); a form in -s or -z loses the consonant, and a, e gain an accent only where the form had one or the
// form is a monosyllable (fazes: faze-lo, faz: fá-lo, dás: dá-lo, fez: fê-lo, fiz: fi-lo, pus: pu-lo, produz:
// produ-lo, amamos: amamo-lo, és: é-lo); -ns and -ões lose their s (tens: tem-lo, manténs: mantém-lo, pões: põe-lo;
// teacher review).
var loEndings = []struct {
	vowel string
	lost  []string
}{
	{"á", []string{"ar", "az", "ás"}},
	{"a", []string{"as", "az"}},
	{"ê", []string{"er", "ez", "ês"}},
	{"é", []string{"és"}},
	{"e", []string{"es", "ez"}},
	{"i", []string{"ir", "iz", "is"}},
	{"í", []string{"ir"}},
	{"ô", []string{"ôr", "or", "ôs"}},
	{"o", []string{"os"}},
	{"u", []string{"uz", "us"}},
	{"m", []string{"ns"}},
	{"õe", []string{"ões"}},
}

// nasalEndings are the endings of a verb form after which o, a, os, as are written no, na, nos, nas.
var nasalEndings = []string{"m", "ão", "õe"}

// futureEndings are the endings of the future and the conditional, the infinitive before them (dar-ei, dar-ia).
var futureEndings = []string{"ei", "ás", "á", "emos", "eis", "ão", "ia", "ias", "íamos", "íeis", "iam"}

// loInfinitives: the last vowel of an infinitive before a mesoclitic -lo and the ending it lost (amá-lo-ei:
// amarei, fá-lo-ia: faria, di-lo-ei: direi, pô-lo-ei: porei, possuí-lo-ei: possuirei).
var loInfinitives = [][2]string{{"á", "ar"}, {"ê", "er"}, {"i", "ir"}, {"í", "ir"}, {"ô", "or"}}

// innerMesoclitics are the pronouns that may stand first of two inside a future or conditional (dir-se-lhe-ia,
// dar-no-lo-á, dar-vo-lo-ei; teacher review).
var innerMesoclitics = []string{"me", "te", "nos", "vos", "lhe", "lhes"}

// haverDe are the forms of haver that were written with a hyphen before de until 1990 (hei-de, hás-de, há-de,
// heis-de, hão-de; AO1990 Base XVII; havemos de was never hyphenated), by the ending the rule reads.
var haverDe = []string{"ei", "eis", "ás", "á", "ão"}

// contracted names the two pronouns of a contracted pair (mo: me + o; lho: lhe or lhes + o).
var contracted = map[string]string{
	"mo": "me + o", "ma": "me + a", "mos": "me + os", "mas": "me + as",
	"to": "te + o", "ta": "te + a", "tos": "te + os", "tas": "te + as",
	"lho": "lhe/lhes + o", "lha": "lhe/lhes + a", "lhos": "lhe/lhes + os", "lhas": "lhe/lhes + as",
}

// The table's classes: v, a verb form (pt-words' part of speech verb); vn, the same reached by o, a, os, as written
// after a nasal (a class of its own, so dão-nos is read both with nos, "us", and with os, "them": the engine keeps one
// candidate per form and class); m, the future or conditional with one of two inner pronouns taken off (dir-se-ia of
// dir-se-lhe-ia), which only the mesoclisis rules read.
const (
	cliticClass = "v"
	nasalClass  = "vn"
	mesoClass   = "m"
)

// pronounReason is a rule's reason: the pronoun first (the lookup shows its entry: lemma/README.md "Portuguese
// clitics"), then how it is written and where (teacher review: "pronoun o (written lo)", "pronoun lhe (inside the
// verb)", "pronoun lho (lhe/lhes + o, inside the verb)").
func pronounReason(pronoun, written string, inside bool) string {
	var notes []string
	if parts, ok := contracted[pronoun]; ok {
		notes = append(notes, parts)
	}
	if written != "" && written != pronoun {
		notes = append(notes, "written "+written)
	}
	if inside {
		notes = append(notes, "inside the verb")
	}
	if len(notes) == 0 {
		return "pronoun " + pronoun
	}
	return "pronoun " + pronoun + " (" + strings.Join(notes, ", ") + ")"
}

// cliticTable builds the table: plain enclitics, then the -lo and -no forms, then the dropped s before nos, then
// mesoclisis, then haver de; maxDepth 2 lets two pronouns stack (deu-se-lhe, dá-no-lo, dir-se-lhe-ia, dar-no-lo-á).
func cliticTable() lemmarules.Table {
	var rules []lemmarules.Rule
	verbs := []string{cliticClass, nasalClass}
	enc := func(from, to, reason, out string) {
		rules = append(rules, lemmarules.Rule{From: from, To: to, Reason: reason, In: verbs, Out: out})
	}
	for _, p := range enclitics {
		enc("-"+p, "", pronounReason(p, "", false), cliticClass)
	}
	for _, e := range loEndings {
		for _, l := range loForms {
			for _, lost := range e.lost {
				enc(e.vowel+"-"+l[0], lost, pronounReason(l[1], l[0], false), cliticClass)
				if e.vowel == "é" {
					// és is the whole verb form: é-lo has nothing before é.
					rules[len(rules)-1].Match = lemmarules.MatchSuffixOrWhole
				}
			}
		}
	}
	for _, n := range nasalEndings {
		for _, l := range noForms {
			enc(n+"-"+l[0], n, pronounReason(l[1], l[0], false), nasalClass)
		}
	}
	// The first person plural drops its s before nos (amamos: amamo-nos, sentemos: sentemo-nos).
	enc("mo-nos", "mos", pronounReason("nos", "", false), cliticClass)
	meso := []string{mesoClass}
	for _, p := range mesoclitics {
		for _, end := range futureEndings {
			rules = append(rules, lemmarules.Rule{From: "-" + p + "-" + end, To: end, Reason: pronounReason(p, "", true), In: meso, Out: cliticClass})
		}
	}
	for _, inf := range loInfinitives {
		for _, l := range loForms {
			for _, end := range futureEndings {
				rules = append(rules, lemmarules.Rule{From: inf[0] + "-" + l[0] + "-" + end, To: inf[1] + end,
					Reason: pronounReason(l[1], l[0], true), In: meso, Out: cliticClass})
			}
		}
	}
	// Two pronouns inside the verb: the second comes off first, leaving a mesoclisis of one (dir-se-lhe-ia:
	// dir-se-ia; dar-no-lo-á: dar-nos-á, nos written no before lo).
	for _, p := range innerMesoclitics {
		for _, end := range futureEndings {
			rules = append(rules, lemmarules.Rule{From: "-" + p + "-" + end, To: "-" + end, Reason: pronounReason(p, "", true), Out: mesoClass})
		}
	}
	for _, l := range loForms {
		for _, end := range futureEndings {
			rules = append(rules, lemmarules.Rule{From: "o-" + l[0] + "-" + end, To: "os-" + end, Reason: pronounReason(l[1], l[0], true), Out: mesoClass})
		}
	}
	for _, end := range haverDe {
		rules = append(rules, lemmarules.Rule{From: end + "-de", To: end, Reason: "haver de (older spelling)", Out: cliticClass})
	}
	return lemmarules.Table{
		Format: lemmarules.Format, Language: "pt", Version: cliticVersion, MaxDepth: 2,
		Classes: map[string]lemmarules.Class{cliticClass: {Tags: []string{"verb"}}, nasalClass: {Tags: []string{"verb"}}, mesoClass: {}},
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
