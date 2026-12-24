package main

import (
	"slices"
	"strings"
)

// A verb's participles and gerunds (#206): English Wiktionary's conjugation lists each participle's masculine
// nominative singular (žinantis, žinomas, žinojęs, žinotas, žinodavęs, žinosiantis, žinosimas, žinotinas), the
// special adverbial participle (žinodamas) and the gerunds (žinant, žinojus, žinodavus, žinosiant), tagged. The form
// index keeps them all, and declines each participle by its ending, which in Lithuanian settles the whole paradigm:
//
//   - -ęs (past and frequentative active): žinojęs, žinojusio, … ; feminine žinojusi, žinojusios, … The cases in -us-
//     take the participle's stem, except that an -yti verb whose past is in -ė takes its past 1st person singular's,
//     less -au: daryti (dãrė, dariau) daręs, dariusi; matyti (mãtė, mačiau) matęs, mačiusi. A primary verb keeps the
//     hard stem (nešti: nẽšė, nešiau, but nešęs, nešusi), and so does a past in -o (mokinti: mokino, mokinusi);
//   - -ntis (present and future active): žinantis, žinančio, … ; feminine žinanti, žinančios, …
//   - -as (the passive -tas, -mas, -simas, -tinas): as an adjective of the first declension (geras);
//   - -damas (the special adverbial participle): only the nominative, by gender and number (žinodama, žinodami, …);
//   - the short active forms (žinąs, žinosiąs): only the nominative given.
//
// The declined forms carry no accent marks (a participle's stress can move); the vocative (the nominative's form) and
// the definite forms (žinomasis) are left out. A reflexive verb's participles (besijaučiantis) are not declined.

// participleEndings are the case endings after a participle's stem, column by column (masculine singular, masculine
// plural, feminine singular, feminine plural), case by case from the nominative to the locative.
type participleEndings [4][6]string

var (
	// pastActive follows the stem before -ęs (žinoj-ęs).
	pastActive = participleEndings{
		{"ęs", "usio", "usiam", "usį", "usiu", "usiame"},
		{"ę", "usių", "usiems", "usius", "usiais", "usiuose"},
		{"usi", "usios", "usiai", "usią", "usia", "usioje"},
		{"usios", "usių", "usioms", "usias", "usiomis", "usiose"},
	}
	// presentActive follows the stem before -tis (žinan-tis).
	presentActive = participleEndings{
		{"tis", "čio", "čiam", "tį", "čiu", "čiame"},
		{"tys", "čių", "tiems", "čius", "čiais", "čiuose"},
		{"ti", "čios", "čiai", "čią", "čia", "čioje"},
		{"čios", "čių", "čioms", "čias", "čiomis", "čiose"},
	}
	// passive follows the stem before -as (žinom-as, žinot-as).
	passive = participleEndings{
		{"as", "o", "am", "ą", "u", "ame"},
		{"i", "ų", "iems", "us", "ais", "uose"},
		{"a", "os", "ai", "ą", "a", "oje"},
		{"os", "ų", "oms", "as", "omis", "ose"},
	}
)

// participleTags maps a conjugation form's tags to its grammemes: PRTF with tense and voice for a participle, GRND
// with its tense for a gerund (padalyvis) and without for the special adverbial participle (pusdalyvis, -damas); nil
// for another form (the adverb of manner, the be- forms).
func participleTags(tags []string) []string {
	var out []string
	switch {
	case hasTag(tags, "participle"):
		out = []string{"PRTF"}
	case hasTag(tags, "adverbial") && hasTag(tags, "half-participle"):
		out = []string{"GRND"}
	case hasTag(tags, "adverbial") && hasTag(tags, "special") && len(tags) == 2:
		return []string{"GRND"}
	default:
		return nil
	}
	switch {
	case hasTag(tags, "frequentative"):
		out = append(out, "freq")
	case hasTag(tags, "present"):
		out = append(out, "pres")
	case hasTag(tags, "past"):
		out = append(out, "past")
	case hasTag(tags, "future"):
		out = append(out, "futr")
	}
	if out[0] == "PRTF" {
		switch {
		case hasTag(tags, "active"):
			out = append(out, "actv")
		case hasTag(tags, "passive"):
			out = append(out, "pssv")
		}
	}
	return out
}

// participles is a verb's participle and gerund cells, from its conjugation forms; reflexive tells a reflexive verb
// (jaustis), whose participles are kept as given; conj are the verb's conjugation cells (conjugation), for the stem of
// the past active participle's cases (pastStem).
func participles(e kEntry, reflexive bool, conj []cell) []cell {
	var cells []cell
	pastStem := pastActiveStem(plain(e.Word), conj)
	for _, f := range e.Forms {
		if f.Source != "conjugation" {
			continue
		}
		tags := participleTags(f.Tags)
		form := accented(f.Form)
		if tags == nil || !isWord(form) {
			continue
		}
		for _, c := range declineParticiple(form, tags, reflexive, pastStem) {
			if !slices.ContainsFunc(cells, func(x cell) bool { return x.form == c.form && slices.Equal(x.tags, c.tags) }) {
				cells = append(cells, c)
			}
		}
	}
	return cells
}

// pastActiveStem is the stem of the past active participle's cases in -us- when it is not the -ęs form's: an -yti
// verb's whose past 3rd person singular ends in -ė, its past 1st person singular less -au (dariau: dari-; mačiau:
// mači-); "" otherwise.
func pastActiveStem(verb string, conj []cell) string {
	if !strings.HasSuffix(verb, "yti") {
		return ""
	}
	var first, third string
	for _, c := range conj {
		switch {
		case first == "" && slices.Equal(c.tags, []string{"past", "1per", "sing"}):
			first = plain(c.form)
		case third == "" && slices.Equal(c.tags, []string{"past", "3per", "sing"}):
			third = plain(c.form)
		}
	}
	if !strings.HasSuffix(third, "ė") || !strings.HasSuffix(first, "au") {
		return ""
	}
	return strings.TrimSuffix(first, "au")
}

var caseGrams = [6]string{"nomn", "gent", "datv", "accs", "ablt", "loc2"}

// declineParticiple is a participle's or gerund's cells: the given form (accented) with its grammemes, and the
// declined forms (plain) its ending gives. pastStem, "" for the participle's own, is the stem of the past active
// participle's cases in -us- (pastActiveStem: dari-, dariusi; the nominatives daręs, darę keep the participle's).
func declineParticiple(form string, tags []string, reflexive bool, pastStem string) []cell {
	given := func(extra ...string) []cell {
		return []cell{{form: form, tags: append(slices.Clone(tags), extra...)}}
	}
	if tags[0] == "GRND" {
		p := plain(form)
		if len(tags) > 1 || reflexive || !strings.HasSuffix(p, "damas") {
			return given() // a gerund does not decline
		}
		stem := strings.TrimSuffix(p, "as")
		return append(given("masc", "sing"),
			cell{form: stem + "i", tags: []string{"GRND", "masc", "plur"}},
			cell{form: stem + "a", tags: []string{"GRND", "femn", "sing"}},
			cell{form: stem + "os", tags: []string{"GRND", "femn", "plur"}})
	}
	p := plain(form)
	var stem, oblique string
	var ends *participleEndings
	switch {
	case reflexive:
	case strings.HasSuffix(p, "ęs"):
		stem, ends = strings.TrimSuffix(p, "ęs"), &pastActive
		if slices.Equal(tags, []string{"PRTF", "past", "actv"}) && pastStem != "" {
			oblique = pastStem
		}
	case strings.HasSuffix(p, "ntis"):
		stem, ends = strings.TrimSuffix(p, "tis"), &presentActive
	case strings.HasSuffix(p, "as") && !strings.HasSuffix(p, "ąs"):
		stem, ends = strings.TrimSuffix(p, "as"), &passive
	}
	if ends == nil || stem == "" {
		return given("nomn", "masc", "sing")
	}
	var out []cell
	for col, cg := range [4][2]string{{"masc", "sing"}, {"masc", "plur"}, {"femn", "sing"}, {"femn", "plur"}} {
		for ci, e := range ends[col] {
			f := stem + e
			if oblique != "" && strings.HasPrefix(e, "u") {
				f = oblique + e
			}
			if col == 0 && ci == 0 {
				f = form // the given nominative, with its accent marks
			}
			out = append(out, cell{form: f, tags: append(slices.Clone(tags), caseGrams[ci], cg[0], cg[1])})
		}
	}
	return out
}
