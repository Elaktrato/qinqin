package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"qinqin/internal/lemmaforms"
	"qinqin/tools/internal/packkit"
)

// pt-forms (#741, Portuguese plan P3): the form index of European Portuguese, in the lemma-forms format
// (docs/contracts/lemma/README.md, "Form index packs"), made from pt-words' own tables: every conjugated form of a
// verb (the ten tenses with vós, the personal infinitive, both imperatives, the gerund and the past participle with
// its feminine and plural), a noun's and an adjective's plural and feminine forms, an adjective's comparative and
// superlative, and the parts of a contraction (do: de + o, marked CNTR); then English Wiktionary's pages of an
// inflected form, which make no entry of pt-words (minha: feminine singular of meu; casinha: diminutive of casa). A
// form two words share lists both (fui: ser and ir; como: comer). The grammemes are the project's names, of the form
// only (README "Portuguese grammemes").

const idForms = "pt-forms"

// The grammemes pt-forms writes: the form's part of speech, then tense, mood, person and number (a verb), gender and
// number (a noun, an adjective, a participle).
const (
	gVerb, gNoun, gAdj                 = "VERB", "NOUN", "ADJ"
	gPersonalInf, gGerund, gParticiple = "PINF", "GER", "PCP"
	gComparative, gSuperlative         = "COMP", "Supr"
	gContraction                       = "CNTR"
	gDiminutive, gAugmentative         = "dimin", "augm"
	gImperative, gNegative, gSubj      = "impr", "neg", "subj"
	gMasc, gFem, gSing, gPlur          = "masc", "femn", "sing", "plur"
)

// tenseTags are the grammemes of a table's tenses.
var tenseTags = map[string][]string{
	tensePresent:              {"pres"},
	tensePreterite:            {"pret"},
	tenseImperfect:            {"imperf"},
	tensePluperfect:           {"plupf"},
	tenseFuture:               {"futr"},
	tenseConditional:          {"cond"},
	tensePresentSubjunctive:   {"pres", gSubj},
	tenseImperfectSubjunctive: {"imperf", gSubj},
	tenseFutureSubjunctive:    {"futr", gSubj},
}

// tableTenses is the order the rows of a verb are written in: the table's.
var tableTenses = []string{tensePresent, tensePreterite, tenseImperfect, tensePluperfect, tenseFuture, tenseConditional,
	tensePresentSubjunctive, tenseImperfectSubjunctive, tenseFutureSubjunctive, tensePersonalInfinitive}

// personTags are the grammemes of a table's person cell.
var personTags = map[string][]string{
	"1s": {"1per", gSing}, "2s": {"2per", gSing}, "3s": {"3per", gSing},
	"1p": {"1per", gPlur}, "2p": {"2per", gPlur}, "3p": {"3per", gPlur},
}

// contractionPartPOS are the parts of speech a contraction's part may be read as (de: a preposition; o: an article;
// aquele: a determiner or a pronoun).
var contractionPartPOS = []string{"preposition", "article", "pronoun", "determiner", "adverb"}

// contractionPartSpelling are the parts Wiktionary's contraction line may name in a form the dictionary does not list
// (pelo: per + lo, the old preposition and the article's form after it): the word the part is (teacher review).
var contractionPartSpelling = map[string]string{"per": "por", "lo": "o", "la": "a", "los": "os", "las": "as"}

// formRow is one line of forms.tsv.
type formRow struct {
	form, lemma, pos string
	tags             []string
}

func (r formRow) line() string {
	return r.form + "\t" + r.lemma + "\t" + r.pos + "\t" + strings.Join(r.tags, ",") + "\n"
}

// formsStats counts what the form index holds and leaves out.
type formsStats struct {
	rows, lemmas, verbs, nominals, contractions int
	skipped                                     int           // forms that are no single word (a space, a sign)
	skippedExamples                             []string      // the first few, for the report
	unknownParts                                int           // contraction parts with no entry of a part of speech above
	pageRows, pagesUnmatched                    int           // rows from form pages; form-of links to no word of that part of speech
	obsoleteFormRows                            int           // forms of entries that are an obsolete form of another word, left out (rarelemmas.go)
	rareVerbRows                                []rareVerbRow // verb forms left out as another word's (rarelemmas.go)
}

func (st *formsStats) skip(form string) {
	st.skipped++
	if len(st.skippedExamples) < 8 {
		st.skippedExamples = append(st.skippedExamples, form)
	}
}

// formWordOK is the forms-tsv rule for a form or a lemma (lemmaforms.Scan): 1 to MaxFormRunes code points in NFC,
// letters and combining marks, a hyphen only between two of them.
func formWordOK(s string) bool {
	if n := utf8.RuneCountInString(s); n == 0 || n > lemmaforms.MaxFormRunes || !norm.NFC.IsNormalString(s) {
		return false
	}
	rs := []rune(s)
	letter := func(c rune) bool { return unicode.IsLetter(c) || unicode.Is(unicode.Mn, c) }
	for i, c := range rs {
		if letter(c) {
			continue
		}
		if c == '-' && i > 0 && i < len(rs)-1 && letter(rs[i-1]) && letter(rs[i+1]) {
			continue
		}
		return false
	}
	return true
}

// conjugationTable is a verb's conjugation attr as pt-words writes it: tenses and imperatives by person, the
// gerund and the participle as lists.
type conjugationTable map[string]json.RawMessage

// participleForms are the past participle's four forms from its masculine singular: -o gives -a, -os, -as (falado,
// falada, falados, faladas); a participle in -e (aceite, entregue) has one form for both genders and a plural in -s.
func participleForms(masc string) []taggedForm {
	out := []taggedForm{{masc, []string{gParticiple, gMasc, gSing}}}
	switch {
	case strings.HasSuffix(masc, "o"):
		stem := strings.TrimSuffix(masc, "o")
		out = append(out, taggedForm{stem + "a", []string{gParticiple, gFem, gSing}},
			taggedForm{stem + "os", []string{gParticiple, gMasc, gPlur}}, taggedForm{stem + "as", []string{gParticiple, gFem, gPlur}})
	case strings.HasSuffix(masc, "e"):
		out = append(out, taggedForm{masc + "s", []string{gParticiple, gPlur}})
	}
	return out
}

// taggedForm is a form with its grammemes.
type taggedForm struct {
	form string
	tags []string
}

// verbRows are the rows of a verb's conjugation attr; a value that does not read is left out whole.
func verbRows(attr string, add func(form string, tags []string)) {
	var t conjugationTable
	if json.Unmarshal([]byte(attr), &t) != nil {
		return
	}
	persons := func(key string, tags []string, strip string) {
		var cells map[string][]string
		if json.Unmarshal(t[key], &cells) != nil {
			return
		}
		for _, p := range []string{"1s", "2s", "3s", "1p", "2p", "3p"} {
			for _, f := range cells[p] {
				f = strings.TrimPrefix(f, strip)
				add(f, slices.Concat(tags, personTags[p]))
			}
		}
	}
	for _, tense := range tableTenses {
		if _, ok := t[tense]; !ok {
			continue
		}
		if tense == tensePersonalInfinitive {
			persons(tense, []string{gPersonalInf}, "")
			continue
		}
		persons(tense, slices.Concat([]string{gVerb}, tenseTags[tense]), "")
	}
	persons(slotImperative, []string{gVerb, gImperative}, "")
	// The negative imperative is written with não (não fales): the form is the word after it.
	persons(slotNegativeImperative, []string{gVerb, gNegative, gImperative}, "não ")
	var list []string
	if json.Unmarshal(t["gerund"], &list) == nil {
		for _, f := range list {
			add(f, []string{gGerund})
		}
	}
	list = nil
	if json.Unmarshal(t["participle"], &list) == nil {
		for _, f := range list {
			for _, pf := range participleForms(f) {
				add(pf.form, pf.tags)
			}
		}
	}
}

// nominalRows are the rows of a noun's or an adjective's grammar and comparison attrs.
func nominalRows(pos, grammarAttr, comparisonAttr string, add func(form string, tags []string)) {
	head := gNoun
	if pos == "adjective" {
		head = gAdj
	}
	var g grammar
	if grammarAttr != "" && json.Unmarshal([]byte(grammarAttr), &g) == nil {
		for _, f := range g.Plural {
			add(f, []string{head, gPlur})
		}
		for _, f := range g.Feminine {
			add(f, []string{head, gFem, gSing})
		}
		for _, f := range g.FemininePlural {
			add(f, []string{head, gFem, gPlur})
		}
	}
	var c map[string][]string
	if comparisonAttr != "" && json.Unmarshal([]byte(comparisonAttr), &c) == nil {
		for _, f := range c["comparative"] {
			add(f, []string{head, gComparative})
		}
		for _, f := range c["superlative"] {
			add(f, []string{head, gSuperlative})
		}
	}
}

// formPage is an English Wiktionary page of an inflected form: the form, its part of speech, and per sense the word
// it is a form of with the sense's tags.
type formPage struct {
	word, pos string
	of        []formOf
}

type formOf struct {
	word string
	tags []string
}

func newFormPage(e kEntry) formPage {
	p := formPage{word: packkit.CleanText(e.Word), pos: packkit.PosName(e.Pos)}
	for _, s := range e.Senses {
		if len(s.FormOf) > 0 {
			p.of = append(p.of, formOf{word: packkit.CleanText(s.FormOf[0].Word), tags: s.Tags})
		}
	}
	return p
}

// pageTags are the grammemes of a form page's sense: a verb's as its table cell's (tenseOf, personOf), else gender,
// number, diminutive, augmentative, comparison.
func pageTags(pos, form string, tags []string) []string {
	if pos == "verb" {
		var out []string
		switch slot := tenseOf(tags, form); slot {
		case "":
		case "gerund":
			return []string{gGerund}
		case "participle":
			out = []string{gParticiple}
		case tensePersonalInfinitive:
			out = []string{gPersonalInf}
		case slotImperative:
			out = []string{gVerb, gImperative}
		case slotNegativeImperative:
			out = []string{gVerb, gNegative, gImperative}
		default:
			out = slices.Concat([]string{gVerb}, tenseTags[slot])
		}
		if p := personOf(tags); p != "" {
			return append(out, personTags[p]...)
		}
		return append(out, numberGender(tags)...)
	}
	var out []string
	switch pos {
	case "noun":
		out = []string{gNoun}
	case "adjective":
		out = []string{gAdj}
	}
	for _, t := range [][2]string{{"diminutive", gDiminutive}, {"augmentative", gAugmentative}, {"comparative", gComparative},
		{"superlative", gSuperlative}} {
		if slices.Contains(tags, t[0]) {
			out = append(out, t[1])
		}
	}
	return append(out, numberGender(tags)...)
}

// numberGender are the gender and number grammemes of kaikki tags.
func numberGender(tags []string) []string {
	var out []string
	for _, t := range [][2]string{{"masculine", gMasc}, {"feminine", gFem}, {"singular", gSing}, {"plural", gPlur}} {
		if slices.Contains(tags, t[0]) {
			out = append(out, t[1])
		}
	}
	return out
}

// formsFile is forms.tsv of pt-words' lines and the form pages: per entry in order, its forms in the table's order,
// then the form pages' forms, each line once.
func formsFile(lines []dictLine, pages []formPage, st *formsStats) []byte {
	return prunedFormsFile(lines, pages, st, formsPrune{})
}

// prunedFormsFile is formsFile without the rows prune leaves out (rarelemmas.go).
func prunedFormsFile(lines []dictLine, pages []formPage, st *formsStats, prune formsPrune) []byte {
	// The parts of speech of each written word, for a contraction's parts.
	partPOS := map[string][]string{}
	for _, l := range lines {
		if l.Attrs["spelling"] != "" || len(l.POS) == 0 || !slices.Contains(contractionPartPOS, l.POS[0]) {
			continue
		}
		if !slices.Contains(partPOS[l.Written], l.POS[0]) {
			partPOS[l.Written] = append(partPOS[l.Written], l.POS[0])
		}
	}
	var rows []formRow
	seen := map[string]bool{}
	write := func(r formRow) {
		line := r.line()
		if seen[line] {
			return
		}
		seen[line] = true
		rows = append(rows, r)
		st.rows++
	}
	for _, l := range lines {
		// Another spelling's entry has no tables (it names its headword); nor has an obsolete form of another word.
		if l.Attrs["spelling"] != "" || len(l.POS) == 0 || !formWordOK(l.Written) {
			continue
		}
		lemma, pos := l.Written, l.POS[0]
		if prune.noTables[l.Key] && pos != "contraction" {
			count := func(string, []string) { st.obsoleteFormRows++ }
			if pos == "verb" {
				verbRows(l.Attrs["conjugation"], count)
			} else if pos == "noun" || pos == "adjective" {
				nominalRows(pos, l.Attrs["grammar"], l.Attrs["comparison"], count)
			}
			continue
		}
		add := func(form string, tags []string) {
			form = norm.NFC.String(strings.TrimSpace(form))
			if !formWordOK(form) {
				st.skip(form)
				return
			}
			write(formRow{form: form, lemma: lemma, pos: pos, tags: tags})
		}
		switch {
		case pos == "verb" && l.Attrs["conjugation"] != "":
			st.verbs++
			verbRows(l.Attrs["conjugation"], add)
		case pos == "noun" || pos == "adjective":
			before := st.rows
			nominalRows(pos, l.Attrs["grammar"], l.Attrs["comparison"], add)
			if st.rows > before {
				st.nominals++
			}
		case pos == "contraction":
			var g grammar
			if json.Unmarshal([]byte(l.Attrs["grammar"]), &g) != nil || len(g.Parts) == 0 {
				continue
			}
			st.contractions++
			parts := slices.Clone(g.Parts)
			for k, part := range parts {
				if to, ok := contractionPartSpelling[part]; ok {
					parts[k] = to
				}
			}
			// The parts as the teacher review reads them: a part is the preposition only if it is one; when the first
			// part is a pronoun (mo: me + o; lho: lhe + o) every part is its pronoun; a later part is the article (o of
			// do, um of num) only after a preposition, else its pronoun or determiner (ele of dele, aquele of daquele).
			first := partPOS[parts[0]]
			afterPrep := slices.Contains(first, "preposition")
			pronouns := !afterPrep && slices.Contains(first, "pronoun")
			for i, part := range parts {
				ps := partPOS[part]
				switch {
				case pronouns && slices.Contains(ps, "pronoun"):
					ps = []string{"pronoun"}
				case i == 0 && afterPrep:
					ps = []string{"preposition"}
				case i > 0 && afterPrep && slices.Contains(ps, "article"):
					ps = []string{"article"}
				case i > 0:
					ps = slices.DeleteFunc(slices.Clone(ps), func(p string) bool { return p == "preposition" || p == "adverb" || p == "article" })
				}
				if len(ps) == 0 || !formWordOK(part) {
					st.unknownParts++
					continue
				}
				for _, p := range ps {
					write(formRow{form: lemma, lemma: part, pos: p, tags: []string{gContraction}})
				}
			}
		}
	}
	// The form pages: a form of a word of pt-words of the same part of speech, unless a table already gives the word's
	// forms (a verb's conjugation).
	byWord := map[string][]dictLine{}
	for _, l := range lines {
		if l.Attrs["spelling"] == "" && len(l.POS) > 0 {
			byWord[l.Written] = append(byWord[l.Written], l)
		}
	}
	for _, p := range pages {
		form := norm.NFC.String(p.word)
		for _, of := range p.of {
			found := false
			for _, l := range byWord[of.word] {
				if l.POS[0] != p.pos || !formWordOK(l.Written) {
					continue
				}
				found = true
				if l.POS[0] == "verb" && l.Attrs["conjugation"] != "" {
					continue
				}
				if !formWordOK(form) {
					st.skip(form)
					continue
				}
				write(formRow{form: form, lemma: l.Written, pos: l.POS[0], tags: pageTags(p.pos, form, of.tags)})
				st.pageRows++
			}
			if !found {
				st.pagesUnmatched++
			}
		}
	}
	if prune.counts != nil {
		rows = dropRareVerbForms(rows, lines, prune.counts, st)
	}
	var buf bytes.Buffer
	lemmas := map[string]bool{}
	for _, r := range rows {
		lemmas[r.lemma+"\t"+r.pos] = true
		buf.WriteString(r.line())
	}
	st.lemmas = len(lemmas)
	return buf.Bytes()
}

// formsManifest is pt-forms' manifest.
func formsManifest(version string) packkit.Manifest {
	return packkit.Manifest{
		ID: idForms, Name: "Portuguese word forms", Version: version, Type: lemmaforms.Type, Language: "pt",
		License: "CC BY-SA 4.0", Format: lemmaforms.Format,
		Attribution: enCredit + "; " + deCredit,
		Notice: "European Portuguese word forms with their dictionary form, part of speech and grammemes: the index that leads a " +
			"conjugated verb, a plural or a feminine to its word (fui: ser and ir) and a contraction to its parts (do: de + o). The " +
			"forms come from the conjugation and declension tables of [English Wiktionary](" + enWiktURL + ") (and, for words it " +
			"lacks, [German Wiktionary](" + deWiktURL + ")) via [kaikki.org](" + kaikkiURL + "), as the pt-words pack holds them, " +
			"and from English Wiktionary's pages of inflected forms and diminutives, shared under [CC BY-SA 4.0](" + packkit.BySA4URI + "). qinqin wrote the grammemes, added the feminine and plural of " +
			"each past participle and the parts of each contraction automatically; it holds no meanings.",
	}
}

// writeForms writes pt-forms into dir from pt-words' lines, checked with the server's reader first; it returns the
// report's lines.
func writeForms(dir, version string, lines []dictLine, pages []formPage, inputs []string, prune formsPrune) (string, error) {
	var st formsStats
	data := prunedFormsFile(lines, pages, &st, prune)
	scanned, err := lemmaforms.Scan("pt", bytes.NewReader(data), func(lemmaforms.Row) error { return nil })
	if err != nil {
		return "", fmt.Errorf("%s: the written forms.tsv is refused: %w", idForms, err)
	}
	var gz bytes.Buffer
	zw, err := gzip.NewWriterLevel(&gz, gzip.BestCompression)
	if err != nil {
		return "", err
	}
	if _, err := zw.Write(data); err != nil {
		return "", err
	}
	if err := zw.Close(); err != nil {
		return "", err
	}
	m := formsManifest(version)
	counts := fmt.Sprintf("%d forms of %d lemmas (%d grammeme lists): %d verbs, %d nouns and adjectives, %d contractions",
		scanned.Rows, scanned.Lemmas, scanned.TagSets, st.verbs, st.nominals, st.contractions)
	if err := packkit.WritePack(dir, m, map[string][]byte{
		lemmaforms.FileGz: gz.Bytes(),
		"LICENSE": []byte(packkit.BySALicence("the Portuguese word forms in this directory (forms.tsv.gz), from the tables of English " +
			"Wiktionary (" + enWiktURL + ") and German Wiktionary (" + deWiktURL + ") via kaikki.org.")),
		"ATTRIBUTION.md": []byte(attribution(m, append(slices.Clone(inputs), counts)...)),
	}); err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("\n## pt-forms\n\n")
	fmt.Fprintf(&b, "- %s\n", counts)
	fmt.Fprintf(&b, "- from English Wiktionary's form pages: %d forms; links to no word of the page's part of speech: %d\n",
		st.pageRows, st.pagesUnmatched)
	fmt.Fprintf(&b, "- forms that are no single word, left out: %d (%s); contraction parts with no preposition, article, pronoun, "+
		"determiner or adverb entry: %d\n", st.skipped, strings.Join(st.skippedExamples, ", "), st.unknownParts)
	b.WriteString(prune.report(st))
	return b.String(), nil
}
