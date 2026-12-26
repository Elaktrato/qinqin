package main

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"

	"qinqin/tools/internal/packkit"
)

// The slots of a conjugation table (docs/contracts/inflection/README.md, the French writer): the tenses with six
// persons each (fewer for a defective or impersonal verb), the imperatives, the gerund (French: the present participle,
// parlant), the past participle and the auxiliary of the compound tenses (avoir, être). French's passé simple is the
// preterite.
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
	slotAuxiliary             = "auxiliary"
)

// tableTenses is the order the tenses are written and read in.
var tableTenses = []string{tensePresent, tensePreterite, tenseImperfect, tenseFuture, tenseConditional,
	tensePresentSubjunctive, tenseImperfectSubjunctive, tenseFutureSubjunctive}

var persons = []string{"1s", "2s", "3s", "1p", "2p", "3p"}

// imperativePersons are the persons an imperative may have (no first person singular; French has 2s, 1p and 2p).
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
// tenses, a form with a pronoun joined to it). With HistoricPast the past tagged historic (passé simple) is the
// preterite; a compound tense (multiword-construction: "avoir + past participle") is no slot.
func (lg *language) tenseOf(tags []string) string {
	has := func(ts ...string) bool {
		for _, t := range ts {
			if !slices.Contains(tags, t) {
				return false
			}
		}
		return true
	}
	switch {
	case has("combined-form"), has("multiword-construction"):
		return ""
	case has("imperative", "negative"):
		return slotNegativeImperative
	case has("imperative"):
		return slotImperative
	case has("gerund"):
		return slotGerund
	case has("participle", "present"):
		return "" // a present participle that is no gerund (Italian parlante) has no slot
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
	case has("preterite"), lg.HistoricPast && has("historic", "past"):
		return tensePreterite
	case has("past") && !has("participle"):
		return "" // another past (French: past anterior) has no slot
	case has("imperfect"):
		return tenseImperfect
	case has("future"):
		return tenseFuture
	case has("present"):
		return tensePresent
	}
	return ""
}

// skippedFormTags mark forms of a table that are no inflected form of the word: wiktextract's table markers, the
// headword itself, other spellings and romanisations.
var skippedFormTags = []string{"table-tags", "inflection-template", "class", "canonical", "romanization", "diminutive",
	"augmentative", "multiword-construction", "auxiliary", "alternative", "obsolete", "dialectal", "archaic"}

// tableStats counts the tables written and what was left out.
type tableStats struct {
	conjugations, grammars, partialTenses, otherDropped, spacedFormsDropped, laterTables, combinedForms, auxiliaries int
	formTags                                                                                                         map[string]int
}

// formOK is a form's clean text as the language writes it (FormSpelling), or "" when no table keeps it: also a
// transcription the source put among the forms (parler's 1s "paʁl", asseoir's "/a.swa.je/"), by its IPA letters or its
// slash or bracket.
func (lg *language) formOK(f kForm) string {
	form := lg.spelling(packkit.CleanText(f.Form))
	if form == "" || form == "-" || form == "—" || len(form) > maxWordBytes || strings.ContainsFunc(form, isIPALetter) ||
		strings.HasPrefix(form, "/") || strings.HasPrefix(form, "[") {
		return ""
	}
	for _, t := range f.Tags {
		if slices.Contains(skippedFormTags, t) {
			return ""
		}
	}
	return form
}

// spelling is form as the language writes it (FormSpelling).
func (lg *language) spelling(form string) string {
	if lg.FormSpelling == nil {
		return form
	}
	return lg.FormSpelling(form)
}

// firstTable is the forms of an entry's first conjugation table: a second inflection template (a verb's pronominal
// use's table) is read by the form index but not shown in the word's table.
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

// isIPALetter reports an IPA letter (IPA Extensions, U+0250–U+02AF) or a length or stress mark.
func isIPALetter(r rune) bool { return r >= 0x250 && r <= 0x2AF || r == 'ː' || r == 'ˈ' || r == 'ˌ' }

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

// auxiliaryRe reads the auxiliary of a compound infinitive ("avoir + past participle", "être + past participle", a
// pronominal verb's "s'être + past participle").
var auxiliaryRe = regexp.MustCompile(`(\S+) \+ past participle$`) // the last word before the +: "s'en être", "y être"

// verbForm is a verb form as a table cell: its clean text without the object pronouns a pronominal verb's table puts
// before it (French s'absenter: "m'absente", "nous absentons", "s'absentant"; s'en aller: "m'en vais"; y aller: "y
// vais"), "" when no table keeps it. Without its pronoun the form is spelled again: Italian si fà is fa, a word of one
// vowel losing the mark the whole cell kept on its last letter.
func (lg *language) verbForm(f kForm) string {
	form := lg.formOK(f)
	trimmed := false
	for cut := true; cut; {
		cut = false
		for _, p := range lg.PronounPrefixes {
			if rest, ok := strings.CutPrefix(form, p); ok && rest != "" {
				form, cut, trimmed = rest, true, true // s'en vais: s', then en
				break
			}
		}
	}
	if trimmed {
		return lg.spelling(form)
	}
	return form
}

// auxiliary is the auxiliary a compound infinitive row names (or the bare first auxiliary of a verb taking both),
// without a pronominal verb's pronoun, or a form the table tags auxiliary itself (Italian: avére, èssere); "" for
// another form.
func (lg *language) auxiliary(f kForm) string {
	if slices.Contains(f.Tags, "auxiliary") && !slices.Contains(f.Tags, "multiword-construction") {
		form := lg.spelling(packkit.CleanText(f.Form))
		if form == "" || form == "-" || form == "—" || strings.ContainsAny(form, " +") {
			return ""
		}
		return form
	}
	if !slices.Contains(f.Tags, "infinitive") || !slices.Contains(f.Tags, "multiword-construction") {
		return ""
	}
	text := packkit.CleanText(f.Form)
	if m := auxiliaryRe.FindStringSubmatch(text); m != nil {
		return lg.verbForm(kForm{Form: m[1]})
	}
	// A verb taking either auxiliary splits the row: "avoir", then "être + past participle" (passer).
	if aux := lg.verbForm(kForm{Form: text}); aux != "" && !strings.ContainsAny(aux, " +") {
		return aux
	}
	return ""
}

// conjugation is a verb's conjugation attr: each tense with the persons the source gives, the imperatives, the gerund,
// the masculine singular past participle(s) and the auxiliaries of the compound infinitive, without the other regions'
// forms; "" with none of them.
func (lg *language) conjugation(forms []kForm, st *tableStats) string {
	forms, _ = firstTable(forms, st)
	sf := newSlotForms()
	for _, f := range forms {
		if aux := lg.auxiliary(f); aux != "" {
			sf.add(slotAuxiliary, aux)
			continue
		}
		form := lg.verbForm(f)
		if form == "" {
			continue
		}
		slot := lg.tenseOf(f.Tags)
		if slot == "" {
			continue
		}
		st.formTags["verb|"+strings.Join(f.Tags, ",")]++
		if lg.tagVariety(f.Tags, nil) == lg.Other {
			// A form of the other regions only: the table shows the taught variety's forms, the form index keeps it.
			st.otherDropped++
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
	if fs := sf.forms[slotAuxiliary]; len(fs) > 0 {
		table[slotAuxiliary] = fs
		st.auxiliaries++
	}
	st.conjugations++
	return encodeTable(table)
}

// grammar is the entry attr grammar of a word (docs/contracts/inflection/grammar.json, the Portuguese shape): its part
// of speech, a noun's gender (m, f, or common: one form for both, le/la élève), an adjective's uniform (one form for
// both genders, facile), and the plural, feminine and feminine plural forms; a contraction's parts (du: de, le).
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

// headGenderRe is a gender of a noun head ("m", "f", "mf", "mfbysense", "mfequiv", "gneut", "m-p"); of a head with
// two ("m,f<l:uncommon>"), the first, the main one.
var headGenderRe = regexp.MustCompile(`^(m|f|mf|mfbysense|mfequiv|gneut)(-p)?(?:$|[,<])`)

// entryGender reads a noun's gender: the noun head's first argument when it is a gender, else the entry's tags, else
// its senses' when they all agree. "mf" and "mfequiv" (either gender), "mfbysense" (the gender of the person meant,
// le/la élève) and "gneut" are common: both reads true. Senses that differ give none (le/la livre are two entries in
// English Wiktionary, each with its gender). plural reports a head of a plural-only noun (gens, ciseaux: m-p).
func (lg *language) entryGender(e kEntry) (gender string, both bool) {
	g, both, _ := lg.headGender(e)
	return g, both
}

func (lg *language) headGender(e kEntry) (gender string, both, plural bool) {
	for _, h := range e.HeadTemplates {
		if h.Name != lg.NounHead {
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

// contractionRe reads a contraction's parts from its gloss ("contraction of de + le").
var contractionRe = regexp.MustCompile(`(?i)^contraction of (\S+?)[ ,(].*?\+ ?(\S+?)(?:[ ,(:;.]|$)`)

// nominalGrammar is the grammar of a noun, an adjective or another word: gender, number forms, a contraction's
// parts.
func (lg *language) nominalGrammar(pos string, e kEntry, senses []sense) grammar {
	g := grammar{POS: grammarPos(pos)}
	gender, both, pluralOnly := lg.headGender(e)
	switch pos {
	case "noun":
		g.Gender = gender
	case "adjective":
		g.Uniform = both || lg.adjectiveUniform(e)
	}
	if pos == "noun" || pos == "adjective" {
		sf := newSlotForms()
		// A masculine noun whose forms name a feminine plural but no feminine singular has that plural as its own
		// (Italian uovo: uova, braccio: braccia); one with a feminine counterpart (French acteur: actrice, actrices) has
		// the counterpart's plural.
		femSingular := slices.ContainsFunc(e.Forms, func(f kForm) bool {
			return slices.Contains(f.Tags, "feminine") && !slices.Contains(f.Tags, "plural") && !slices.Contains(f.Tags, "masculine") && lg.formOK(f) != ""
		})
		for _, f := range e.Forms {
			form := lg.formOK(f)
			if form == "" || strings.Contains(form, " ") {
				continue
			}
			pl, fem := slices.Contains(f.Tags, "plural"), slices.Contains(f.Tags, "feminine")
			if fem && slices.Contains(f.Tags, "masculine") {
				fem = false // one form for both genders
			}
			if slices.Contains(f.Tags, "comparative") || slices.Contains(f.Tags, "superlative") {
				continue
			}
			switch {
			case pos == "noun" && gender == "f" && slices.Contains(f.Tags, "masculine") && !fem:
				// A feminine noun's masculine forms are its counterpart's (actrice: acteur), not its plurals.
				continue
			case pl && fem && (pos == "adjective" || gender == "m" && femSingular):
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
		g.Parts = lg.ContractionParts[e.Word]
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

// adjectiveUniform reports whether an adjective's forms name no feminine (facile, faciles): one form for both genders.
func (lg *language) adjectiveUniform(e kEntry) bool {
	plural := false
	for _, f := range e.Forms {
		if lg.formOK(f) == "" {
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
