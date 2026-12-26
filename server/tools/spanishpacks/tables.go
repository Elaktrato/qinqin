package main

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"

	"qinqin/tools/internal/packkit"
)

// The slots of a Spanish conjugation table (docs/contracts/inflection/README.md, the Spanish writer): the tenses with
// six persons each (fewer for a defective or impersonal verb), the imperatives, the gerund and the past participle.
// The imperfect subjunctive holds both series in a cell, the -ra form first (hablara, hablase).
const (
	tensePresent              = "present"
	tensePreterite            = "preterite"
	tenseImperfect            = "imperfect"
	tenseFuture               = "future"
	tenseConditional          = "conditional"
	tensePresentSubjunctive   = "present-subjunctive"
	tenseImperfectSubjunctive = "imperfect-subjunctive"
	tenseFutureSubjunctive    = "future-subjunctive"
	slotImperative            = "imperative"
	slotNegativeImperative    = "negative-imperative"
	slotGerund                = "gerund"
	slotParticiple            = "participle"
)

// tableTenses is the order the tenses are written and read in.
var tableTenses = []string{tensePresent, tensePreterite, tenseImperfect, tenseFuture, tenseConditional,
	tensePresentSubjunctive, tenseImperfectSubjunctive, tenseFutureSubjunctive}

var persons = []string{"1s", "2s", "3s", "1p", "2p", "3p"}

// imperativePersons are the persons an imperative has (no first person singular): tú, usted, nosotros, vosotros,
// ustedes.
var imperativePersons = []string{"2s", "3s", "1p", "2p", "3p"}

// personOf is a form's person and number ("1s" … "3p"), "" without both.
func personOf(tags []string) string {
	p := ""
	switch {
	case slices.Contains(tags, "first-person"):
		p = "1"
	case slices.Contains(tags, "second-person"):
		p = "2"
	case slices.Contains(tags, "third-person"):
		p = "3"
	default:
		return ""
	}
	switch {
	case slices.Contains(tags, "singular"):
		return p + "s"
	case slices.Contains(tags, "plural"):
		return p + "p"
	}
	return ""
}

// tenseOf names the table slot of a verb form from its tags; "" for a form no table shows (the infinitive, compound
// tenses, a form with a pronoun joined to it).
func tenseOf(tags []string) string {
	has := func(ts ...string) bool {
		for _, t := range ts {
			if !slices.Contains(tags, t) {
				return false
			}
		}
		return true
	}
	switch {
	case has("combined-form"):
		return ""
	case has("imperative", "negative"):
		return slotNegativeImperative
	case has("imperative"):
		return slotImperative
	case has("gerund"):
		return slotGerund
	case has("participle"):
		return slotParticiple
	case has("infinitive"):
		return ""
	case has("subjunctive", "present"):
		return tensePresentSubjunctive
	case has("subjunctive", "imperfect"):
		return tenseImperfectSubjunctive
	case has("subjunctive", "future"):
		return tenseFutureSubjunctive
	case has("subjunctive"):
		return ""
	case has("conditional"):
		return tenseConditional
	case has("preterite"):
		return tensePreterite
	case has("imperfect"):
		return tenseImperfect
	case has("future"):
		return tenseFuture
	case has("present"):
		return tensePresent
	}
	return ""
}

// vosForm reports whether a form is voseo's (hablás, hablá): the Spanish of Spain taught has no vos, so tables leave
// it out (the form index keeps it, labelled).
func vosForm(tags []string) bool {
	return slices.Contains(tags, "vos-form") || slices.Contains(tags, "with-vos")
}

// skippedFormTags mark forms of a table that are no inflected form of the word: wiktextract's table markers, the
// headword itself, other spellings and romanisations.
var skippedFormTags = []string{"table-tags", "inflection-template", "class", "canonical", "romanization", "diminutive",
	"augmentative", "multiword-construction", "auxiliary", "alternative", "obsolete", "dialectal", "archaic"}

// tableStats counts the tables written and what was left out.
type tableStats struct {
	conjugations, grammars, partialTenses, vosDropped, americasDropped, spacedFormsDropped, laterTables, combinedForms int
	formTags                                                                                                           map[string]int
}

// formOK is a form's clean text, or "" when no table keeps it.
func formOK(f kForm) string {
	form := packkit.CleanText(f.Form)
	if form == "" || form == "-" || form == "—" || len(form) > maxWordBytes {
		return ""
	}
	for _, t := range f.Tags {
		if slices.Contains(skippedFormTags, t) {
			return ""
		}
	}
	return form
}

// firstTable is the forms of an entry's first conjugation table: English Wiktionary's es-conj gives a verb's table,
// then its forms with pronouns joined (hablarle, háblame),
// then the table of its pronominal use (hablarse: me hablo, háblate), which the form index reads but the word's table
// does not show.
func firstTable(forms []kForm, st *tableStats) (first, rest []kForm) {
	templates := 0
	for i, f := range forms {
		if slices.Contains(f.Tags, "inflection-template") {
			templates++
			if templates == 2 {
				st.laterTables++
				return forms[:i], forms[i:]
			}
		}
	}
	return forms, nil
}

// slotForms gathers forms by slot in the source's order.
type slotForms struct {
	forms map[string][]string
}

func newSlotForms() *slotForms { return &slotForms{forms: map[string][]string{}} }

func (s *slotForms) add(slot, form string) {
	if !slices.Contains(s.forms[slot], form) {
		s.forms[slot] = append(s.forms[slot], form)
	}
}

// conjugation is a verb's conjugation attr: each tense with the persons the source gives, the imperatives, the gerund
// and the masculine singular past participle(s), without voseo's forms and forms of the Americas only; "" with none
// of them.
func conjugation(forms []kForm, st *tableStats) string {
	forms, _ = firstTable(forms, st)
	sf := newSlotForms()
	// The -se imperfect subjunctive comes after the -ra one whatever the source's order.
	var se []kForm
	for _, f := range forms {
		if slices.Contains(f.Tags, "imperfect-se") {
			se = append(se, f)
		}
	}
	ordered := slices.DeleteFunc(slices.Clone(forms), func(f kForm) bool { return slices.Contains(f.Tags, "imperfect-se") })
	for _, f := range append(ordered, se...) {
		form := formOK(f)
		if form == "" {
			continue
		}
		slot := tenseOf(f.Tags)
		if slot == "" {
			continue
		}
		st.formTags["verb|"+strings.Join(f.Tags, ",")]++
		if vosForm(f.Tags) {
			st.vosDropped++
			continue
		}
		if tagVariety(f.Tags, nil) == varietyLatAm {
			// A form of the Americas only (escripto: Argentina, Uruguay; pago: Uruguay): the table shows Spain's
			// forms, the form index keeps it.
			st.americasDropped++
			continue
		}
		if strings.Contains(form, " ") {
			st.spacedFormsDropped++
			continue
		}
		switch slot {
		case slotGerund:
			sf.add(slot, form)
		case slotParticiple:
			// The masculine singular: the participle's own form (the feminine and plural forms are regular).
			if slices.Contains(f.Tags, "feminine") || slices.Contains(f.Tags, "plural") {
				continue
			}
			sf.add(slot, form)
		default:
			if p := personOf(f.Tags); p != "" {
				sf.add(slot+"|"+p, form)
			}
		}
	}
	table := map[string]any{}
	for _, tense := range tableTenses {
		row := map[string][]string{}
		for _, p := range persons {
			if fs := sf.forms[tense+"|"+p]; len(fs) > 0 {
				row[p] = fs
			}
		}
		if len(row) > 0 {
			table[tense] = row
			if len(row) < len(persons) {
				st.partialTenses++
			}
		}
	}
	for _, imp := range []string{slotImperative, slotNegativeImperative} {
		row := map[string][]string{}
		for _, p := range imperativePersons {
			if fs := sf.forms[imp+"|"+p]; len(fs) > 0 {
				row[p] = fs
			}
		}
		if len(row) > 0 {
			table[imp] = row
		}
	}
	for _, list := range []string{slotGerund, slotParticiple} {
		if fs := sf.forms[list]; len(fs) > 0 {
			table[list] = fs
		}
	}
	if len(table) == 0 {
		return ""
	}
	st.conjugations++
	return encodeTable(table)
}

// grammar is the entry attr grammar of a Spanish word (docs/contracts/inflection/grammar.json, the Portuguese shape):
// its part of speech, a noun's gender (m, f, or common: one form for both, el/la estudiante), an adjective's uniform
// (one form for both genders, feliz), and the plural, feminine and feminine plural forms; a contraction's parts (del:
// de, el).
type grammar struct {
	POS            string   `json:"pos"`
	Gender         string   `json:"gender,omitempty"`
	Uniform        bool     `json:"uniform,omitempty"`
	Number         string   `json:"number,omitempty"`
	Plural         []string `json:"plural,omitempty"`
	Feminine       []string `json:"feminine,omitempty"`
	FemininePlural []string `json:"femininePlural,omitempty"`
	Parts          []string `json:"parts,omitempty"`
}

// grammarPos is the grammar's part of speech: noun, verb, adjective or other (the contract's values).
func grammarPos(pos string) string {
	switch pos {
	case "noun", "verb", "adjective":
		return pos
	}
	return "other"
}

// headGenderRe is a gender of an es-noun head ("m", "f", "mf", "mfbysense", "mfequiv", "gneut", "m-p"); of a head
// with two ("m,f<l:uncommon>"), the first, the main one.
var headGenderRe = regexp.MustCompile(`^(m|f|mf|mfbysense|mfequiv|gneut)(-p)?(?:$|[,<])`)

// entryGender reads a noun's gender: the es-noun head's first argument when it is a gender, else the entry's tags,
// else its senses' when they all agree. "mf" and "mfequiv" (either gender, el/la mar), "mfbysense" (the gender of the
// person meant, el/la estudiante) and "gneut" are common: both reads true. Senses that differ give none (el/la capital are two entries
// in English Wiktionary, each with its gender). plural reports a head of a plural-only noun (gafas: f-p).
func entryGender(e kEntry) (gender string, both bool) {
	g, both, _ := headGender(e)
	return g, both
}

func headGender(e kEntry) (gender string, both, plural bool) {
	for _, h := range e.HeadTemplates {
		if h.Name != "es-noun" {
			continue
		}
		spec, _ := h.Args["1"].(string)
		if m := headGenderRe.FindStringSubmatch(strings.TrimSpace(spec)); m != nil {
			plural = m[2] != ""
			switch m[1] {
			case "m":
				return "m", false, plural
			case "f":
				return "f", false, plural
			default:
				return "common", true, plural
			}
		}
	}
	m, f := genderTags(e.Tags)
	if !m && !f {
		first := true
		for _, s := range e.Senses {
			sm, sf := genderTags(s.Tags)
			if !sm && !sf {
				continue
			}
			if first {
				m, f, first = sm, sf, false
			} else if sm != m || sf != f {
				return "", false, false
			}
		}
	}
	switch {
	case m && f:
		return "common", true, false
	case m:
		return "m", false, false
	case f:
		return "f", false, false
	}
	return "", false, false
}

// genderTags is the genders a tag list names.
func genderTags(tags []string) (m, f bool) {
	return slices.Contains(tags, "masculine"), slices.Contains(tags, "feminine")
}

// contractionParts are the parts of the contractions whose gloss names none (del: "of the, from the").
var contractionParts = map[string][]string{"del": {"de", "el"}, "al": {"a", "el"}}

var contractionRe = regexp.MustCompile(`(?i)^contraction of (\S+?)[ ,(].*?\+ ?(\S+?)(?:[ ,(:;.]|$)`)

// nominalGrammar is the grammar of a noun, an adjective or another word: gender, number forms, a contraction's
// parts.
func nominalGrammar(pos string, e kEntry, senses []sense) grammar {
	g := grammar{POS: grammarPos(pos)}
	gender, both, pluralOnly := headGender(e)
	switch pos {
	case "noun":
		g.Gender = gender
	case "adjective":
		g.Uniform = both || adjectiveUniform(e)
	}
	if pos == "noun" || pos == "adjective" {
		sf := newSlotForms()
		for _, f := range e.Forms {
			form := formOK(f)
			if form == "" || strings.Contains(form, " ") {
				continue
			}
			pl, fem := slices.Contains(f.Tags, "plural"), slices.Contains(f.Tags, "feminine")
			if fem && slices.Contains(f.Tags, "masculine") {
				fem = false // one form for both genders (felices)
			}
			if slices.Contains(f.Tags, "comparative") || slices.Contains(f.Tags, "superlative") {
				continue
			}
			switch {
			case pos == "noun" && gender == "f" && slices.Contains(f.Tags, "masculine") && !fem:
				// A feminine noun's masculine forms are its counterpart's (hija: hijo, hijos), not its plurals.
				continue
			case pl && fem && (pos == "adjective" || gender == "m"):
				sf.add("femininePlural", form)
			case pl:
				sf.add("plural", form)
			case fem && (pos == "adjective" || gender == "m"):
				sf.add("feminine", form)
			}
		}
		g.Plural, g.Feminine, g.FemininePlural = sf.forms["plural"], sf.forms["feminine"], sf.forms["femininePlural"]
		if pos == "adjective" && g.Uniform {
			g.Feminine, g.FemininePlural = nil, nil
		}
		if pluralOnly || slices.Contains(e.Tags, "plural-only") || slices.Contains(e.Tags, "plural") && pos == "noun" && len(g.Plural) == 0 {
			g.Number = "plural-only"
		} else if slices.Contains(e.Tags, "uncountable") && len(g.Plural) == 0 && pos == "noun" {
			g.Number = "singular-only"
		}
	}
	if pos == "contraction" {
		g.Parts = contractionParts[e.Word]
		for _, s := range senses {
			if g.Parts != nil {
				break
			}
			if m := contractionRe.FindStringSubmatch(s.gloss); m != nil {
				g.Parts = []string{m[1], strings.TrimRight(m[2], ",.;:")}
				break
			}
		}
	}
	return g
}

// adjectiveUniform reports whether an adjective's forms name no feminine (feliz, felices): one form for both genders.
func adjectiveUniform(e kEntry) bool {
	plural := false
	for _, f := range e.Forms {
		if formOK(f) == "" {
			continue
		}
		if slices.Contains(f.Tags, "feminine") && !slices.Contains(f.Tags, "masculine") {
			return false
		}
		plural = plural || slices.Contains(f.Tags, "plural")
	}
	return plural
}

// decodeGrammar reads a grammar attr.
func decodeGrammar(attr string, g *grammar) error { return json.Unmarshal([]byte(attr), g) }

// encodeTable is a table as its attr value: JSON with sorted keys, no HTML escaping.
func encodeTable(v any) string {
	b, err := packkit.Marshal(v, "")
	if err != nil {
		return ""
	}
	return strings.TrimSuffix(string(b), "\n")
}
