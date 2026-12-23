package main

import (
	"regexp"
	"slices"
	"strings"

	"qinqin/tools/internal/packkit"
)

// The tenses of a Portuguese conjugation table (docs/contracts/inflection/tables.json): six persons each, fewer for
// a defective or impersonal verb.
const (
	tensePresent              = "present"
	tensePreterite            = "preterite"
	tenseImperfect            = "imperfect"
	tensePluperfect           = "pluperfect"
	tenseFuture               = "future"
	tenseConditional          = "conditional"
	tensePresentSubjunctive   = "present-subjunctive"
	tenseImperfectSubjunctive = "imperfect-subjunctive"
	tenseFutureSubjunctive    = "future-subjunctive"
	tensePersonalInfinitive   = "personal-infinitive"
	slotImperative            = "imperative"
	slotNegativeImperative    = "negative-imperative"
)

var persons = []string{"1s", "2s", "3s", "1p", "2p", "3p"}

// imperativePersons are the persons an imperative has (no first person singular).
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

// tenseOf names the table slot of a verb form from its tags: a tense, the affirmative or negative imperative, the
// gerund or the past participle; "" for a form no table shows (the impersonal infinitive, compound tenses).
func tenseOf(tags []string, form string) string {
	has := func(ts ...string) bool {
		for _, t := range ts {
			if !slices.Contains(tags, t) {
				return false
			}
		}
		return true
	}
	switch {
	case has("imperative") && (has("negative") || strings.HasPrefix(form, "não ")):
		return slotNegativeImperative
	case has("imperative"):
		return slotImperative
	case has("gerund"):
		return "gerund"
	case has("participle"):
		return "participle"
	case has("infinitive") && has("personal"):
		return tensePersonalInfinitive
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
	case has("pluperfect"):
		return tensePluperfect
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

// skippedFormTags mark forms of a table that are no inflected form of the word: wiktextract's table markers, the
// headword itself, diminutives (a form index's, P3) and romanisations.
var skippedFormTags = []string{"table-tags", "inflection-template", "class", "canonical", "romanization", "diminutive",
	"augmentative", "multiword-construction", "auxiliary"}

// tableStats counts the tables written and what was left out.
type tableStats struct {
	conjugations, grammars, comparisons, partialTenses, brazilFormsDropped, spacedFormsDropped int
	formTags                                                                                   map[string]int
}

// formLabels are the head labels wiktextract reads as forms: desporto's "metaphonic" (its plural's open ó) stands in
// the plural list of about 570 nouns and adjectives (#860, the decks' review D29).
var formLabels = []string{"metaphonic"}

// formOK is a form's clean text, or "" when no table keeps it.
func formOK(f kForm) string {
	form := packkit.CleanText(f.Form)
	if form == "" || form == "-" || form == "—" || len(form) > maxWordBytes || slices.Contains(formLabels, form) {
		return ""
	}
	for _, t := range f.Tags {
		if slices.Contains(skippedFormTags, t) {
			return ""
		}
	}
	return form
}

// slotForms gathers forms by slot in the source's order, a Brazil-only form left out when the slot has another (the
// pt-conj table's "falamos (Brazil), falámos (Portugal)"), a Portugal form put first.
type slotForms struct {
	order []string
	forms map[string][]string
	pt    map[string][]string
	br    map[string][]string
}

func newSlotForms() *slotForms {
	return &slotForms{forms: map[string][]string{}, pt: map[string][]string{}, br: map[string][]string{}}
}

func (s *slotForms) add(slot, form string, v string) {
	if !slices.Contains(s.order, slot) {
		s.order = append(s.order, slot)
	}
	m := s.forms
	switch v {
	case varietyPT:
		m = s.pt
	case varietyBR:
		m = s.br
	}
	if !slices.Contains(m[slot], form) {
		m[slot] = append(m[slot], form)
	}
}

// get is a slot's forms: Portugal ones first, then common ones, Brazil-only ones only when there is no other.
func (s *slotForms) get(slot string, st *tableStats) []string {
	out := slices.Clone(s.pt[slot])
	for _, f := range s.forms[slot] {
		if !slices.Contains(out, f) {
			out = append(out, f)
		}
	}
	if len(out) == 0 {
		return slices.Clone(s.br[slot])
	}
	for _, f := range s.br[slot] {
		if !slices.Contains(out, f) {
			st.brazilFormsDropped++
		}
	}
	return out
}

// conjugation is a verb's conjugation attr: each tense with the persons the source gives, the imperatives, the gerund
// and the masculine singular past participle(s); "" with none of them.
func conjugation(forms []kForm, st *tableStats) string {
	sf := newSlotForms()
	for _, f := range forms {
		form := formOK(f)
		if form == "" {
			continue
		}
		slot := tenseOf(f.Tags, form)
		if slot == "" {
			continue
		}
		st.formTags["verb|"+strings.Join(f.Tags, ",")]++
		if strings.Contains(form, " ") && slot != slotNegativeImperative {
			st.spacedFormsDropped++
			continue
		}
		v := senseVariety(f.Tags, f.RawTags)
		switch slot {
		case "gerund":
			sf.add("gerund", form, v)
		case "participle":
			// The masculine singular: the participle's own form (the feminine and plural forms are regular).
			if (slices.Contains(f.Tags, "feminine") || slices.Contains(f.Tags, "plural")) && !slices.Contains(f.Tags, "masculine") {
				continue
			}
			if slices.Contains(f.Tags, "plural") {
				continue
			}
			sf.add("participle", form, v)
		default:
			p := personOf(f.Tags)
			if p == "" {
				continue
			}
			sf.add(slot+"|"+p, form, v)
		}
	}
	table := map[string]any{}
	for _, tense := range []string{tensePresent, tensePreterite, tenseImperfect, tensePluperfect, tenseFuture, tenseConditional,
		tensePresentSubjunctive, tenseImperfectSubjunctive, tenseFutureSubjunctive, tensePersonalInfinitive} {
		row := map[string][]string{}
		for _, p := range persons {
			if fs := sf.get(tense+"|"+p, st); len(fs) > 0 {
				row[p] = fs
			}
		}
		// A tense with fewer persons is kept with the ones the source gives (an impersonal verb's chove, choveu:
		// teacher review, P2.8); the missing cells stay empty.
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
			if fs := sf.get(imp+"|"+p, st); len(fs) > 0 {
				row[p] = fs
			}
		}
		if len(row) > 0 {
			table[imp] = row
		}
	}
	for _, list := range []string{"gerund", "participle"} {
		if fs := sf.get(list, st); len(fs) > 0 {
			table[list] = fs
		}
	}
	if len(table) == 0 {
		return ""
	}
	st.conjugations++
	return encodeTable(table)
}

// grammar is the entry attr grammar of a Portuguese word (docs/contracts/inflection/grammar.json): its part of
// speech, a noun's gender (m, f, or common: one form for both, o/a estudante), an adjective's uniform (one form for
// both genders, feliz), and the plural, feminine and feminine plural forms; a contraction's parts (do: de, o).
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

// genderTags is the genders a tag list names.
func genderTags(tags []string) (m, f bool) {
	return slices.Contains(tags, "masculine"), slices.Contains(tags, "feminine")
}

// entryGender reads a word's gender: from the entry's (head's) tags, else from its senses when they all agree. Both
// genders on the head is one form for both (common for a noun, uniform for an adjective); senses that differ (o/a
// capital) give none.
func entryGender(e kEntry) (gender string, both bool) {
	if m, f, ok := headGender(e.HeadTemplates); ok {
		return genderOf(m, f)
	}
	return tagGender(e)
}

// tagGender is the gender the entry's tags give, every gender its head names (mapa: common, its obsolete feminine
// included): the fill's gender check (D13) takes a table line of either (Landkarte: a mapa).
func tagGender(e kEntry) (gender string, both bool) {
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
				return "", false
			}
		}
	}
	return genderOf(m, f)
}

func genderOf(m, f bool) (gender string, both bool) {
	switch {
	case m && f:
		return "common", true
	case m:
		return "m", false
	case f:
		return "f", false
	}
	return "", false
}

// genderNames is the tags of a gender entryGender reads.
func genderNames(g string) []string {
	switch g {
	case "m":
		return []string{"masculine"}
	case "f":
		return []string{"feminine"}
	case "common":
		return []string{"masculine", "feminine"}
	}
	return nil
}

// headGenderRe is one gender of a pt-noun head ("m", "f", "mf", "m-p") and its inline modifiers ("<l:obsolete>",
// "<q:less common>").
var headGenderRe = regexp.MustCompile(`^(m|f|mf)(?:-p)?((?:<[^<>]*>)*)$`)

// headGender is the gender of Portugal a pt-noun head gives when it qualifies one of its genders (#750, the decks'
// review: "mapa m or (obsolete) f" is masculine, not common): the genders with no qualifier or one naming Portugal.
// ok is false for a head that qualifies none, or keeps none (flat: Brazil m, Mozambique f): the tags decide.
func headGender(heads []kHead) (m, f, ok bool) {
	for _, h := range heads {
		if h.Name != "pt-noun" {
			continue
		}
		spec, _ := h.Args["1"].(string)
		if !strings.Contains(spec, "<") {
			return false, false, false
		}
		for _, item := range splitOutside(spec) {
			mm := headGenderRe.FindStringSubmatch(strings.TrimSpace(item))
			if mm == nil {
				return false, false, false
			}
			if mm[2] != "" && !strings.Contains(mm[2], "Portugal") {
				continue
			}
			m = m || strings.Contains(mm[1], "m")
			f = f || strings.Contains(mm[1], "f")
		}
		return m, f, m || f
	}
	return false, false, false
}

// splitOutside splits a head's gender list at the commas outside its modifiers ("f<l:Portugal,Brazil>,m<l:Brazil>").
func splitOutside(s string) []string {
	var out []string
	depth, start := 0, 0
	for i, r := range s {
		switch r {
		case '<':
			depth++
		case '>':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, s[start:i])
				start = i + 1
			}
		}
	}
	return append(out, s[start:])
}

var contractionRe = regexp.MustCompile(`(?i)^contraction of (\S+?)[ ,(].*?\+ ?(\S+?)(?:[ ,(:;.]|$)`)

// nominalGrammar is the grammar of a noun, an adjective or another word: gender, number forms, a contraction's
// parts. "" for a word with nothing but its part of speech.
func nominalGrammar(pos string, e kEntry, senses []sense, st *tableStats) grammar {
	g := grammar{POS: grammarPos(pos)}
	gender, both := entryGender(e)
	switch pos {
	case "noun":
		g.Gender = gender
	case "adjective":
		g.Uniform = both
	}
	if pos == "noun" || pos == "adjective" {
		sf := newSlotForms()
		for _, f := range e.Forms {
			form := formOK(f)
			if form == "" || strings.Contains(form, " ") {
				continue
			}
			pl, fem := slices.Contains(f.Tags, "plural"), slices.Contains(f.Tags, "feminine")
			if slices.Contains(f.Tags, "comparative") || slices.Contains(f.Tags, "superlative") {
				continue
			}
			st.formTags[pos+"|"+strings.Join(f.Tags, ",")]++
			v := senseVariety(f.Tags, f.RawTags)
			switch {
			case pos == "noun" && gender == "f" && slices.Contains(f.Tags, "masculine") && !fem:
				// A feminine noun's masculine forms are its counterpart's (filha: filho, filhos), not its plurals.
				continue
			case pl && fem && (pos == "adjective" || gender == "m"):
				sf.add("femininePlural", form, v)
			case pl:
				sf.add("plural", form, v)
			case fem && (pos == "adjective" || gender == "m"):
				sf.add("feminine", form, v)
			}
		}
		g.Plural = sf.get("plural", st)
		g.Feminine = sf.get("feminine", st)
		g.FemininePlural = sf.get("femininePlural", st)
		if slices.Contains(e.Tags, "plural-only") || slices.Contains(e.Tags, "plural") && pos == "noun" && len(g.Plural) == 0 {
			g.Number = "plural-only"
		} else if slices.Contains(e.Tags, "uncountable") && len(g.Plural) == 0 && pos == "noun" {
			g.Number = "singular-only"
		}
	}
	if pos == "contraction" {
		for _, s := range senses {
			if m := contractionRe.FindStringSubmatch(s.gloss); m != nil {
				g.Parts = []string{m[1], strings.TrimRight(m[2], ",.;:")}
				break
			}
		}
	}
	return g
}

// comparison is an adjective's comparison attr from its comparative and superlative forms; "" with none.
func comparison(forms []kForm, st *tableStats) string {
	sf := newSlotForms()
	for _, f := range forms {
		form := formOK(f)
		if form == "" {
			continue
		}
		v := senseVariety(f.Tags, f.RawTags)
		switch {
		case slices.Contains(f.Tags, "comparative"):
			sf.add("comparative", form, v)
		case slices.Contains(f.Tags, "superlative"):
			sf.add("superlative", form, v)
		}
	}
	table := map[string][]string{}
	for _, k := range []string{"comparative", "superlative"} {
		if fs := sf.get(k, st); len(fs) > 0 {
			table[k] = fs
		}
	}
	if len(table) == 0 {
		return ""
	}
	st.comparisons++
	return encodeTable(table)
}

// encodeTable is a table as its attr value: JSON with sorted keys, no HTML escaping.
func encodeTable(v any) string {
	b, err := packkit.Marshal(v, "")
	if err != nil {
		return ""
	}
	return strings.TrimSuffix(string(b), "\n")
}

// encodeGrammar is the grammar attr.
func encodeGrammar(g grammar) string { return encodeTable(g) }
