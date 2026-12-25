package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"qinqin/internal/lemmaforms"
	"qinqin/tools/internal/packkit"
)

// The forms pack (fr-forms): the form index of the language, in the lemma-forms format
// (docs/contracts/lemma/README.md, "Form index packs"), made from the words pack's own tables: every conjugated form of
// a verb (the simple tenses, the imperative, the present and past participles with the past participle's feminine and
// plural), a noun's and an adjective's plural and feminine forms, and the parts of a contraction (du: de + le, marked
// CNTR); then English Wiktionary's pages of an inflected form, which make no entry of the words pack (belle: feminine
// singular of beau). A form two words share lists both (suis: être and suivre). The grammemes are the project's, as
// Portuguese's (README "Portuguese grammemes").

// The grammemes the forms pack writes.
const (
	gVerb, gNoun, gAdj            = "VERB", "NOUN", "ADJ"
	gInfinitive                   = "INFN"
	gGerund, gParticiple          = "GER", "PCP"
	gContraction                  = "CNTR"
	gDiminutive, gAugmentative    = "dimin", "augm"
	gComparative, gSuperlative    = "COMP", "Supr"
	gImperative, gNegative, gSubj = "impr", "neg", "subj"
	gMasc, gFem, gSing, gPlur     = "masc", "femn", "sing", "plur"
)

// tenseTags are the grammemes of a table's tenses.
var tenseTags = map[string][]string{
	tensePresent:              {"pres"},
	tensePreterite:            {"pret"},
	tenseImperfect:            {"imperf"},
	tenseFuture:               {"futr"},
	tenseConditional:          {"cond"},
	tensePresentSubjunctive:   {"pres", gSubj},
	tenseImperfectSubjunctive: {"imperf", gSubj},
	tenseFutureSubjunctive:    {"futr", gSubj},
}

// personTags are the grammemes of a person cell.
var personTags = map[string][]string{
	"1s": {"1per", gSing}, "2s": {"2per", gSing}, "3s": {"3per", gSing},
	"1p": {"1per", gPlur}, "2p": {"2per", gPlur}, "3p": {"3per", gPlur},
}

// contractionPartPOS are the parts of speech a contraction's part may be read as (de: a preposition; le: an article).
var contractionPartPOS = []string{"preposition", "article", "pronoun", "determiner", "adverb"}

// formRow is one line of forms.tsv: the form, its lemma, the lemma's part of speech and the form's grammemes.
type formRow struct {
	form, lemma, pos string
	tags             []string
}

func (r formRow) line() string {
	return r.form + "\t" + r.lemma + "\t" + r.pos + "\t" + strings.Join(r.tags, ",") + "\n"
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

// slotTags are the grammemes of a verb form from its kaikki tags: its table slot's, or for a form with pronouns
// joined the infinitive's, the gerund's or the imperative's; nil for a form no slot names.
func (lg *language) slotTags(tags []string) []string {
	plain := slices.DeleteFunc(slices.Clone(tags), func(t string) bool { return t == "combined-form" })
	var out []string
	switch slot := lg.tenseOf(plain); slot {
	case "":
		if !slices.Contains(plain, "infinitive") {
			return nil
		}
		return []string{gInfinitive}
	case slotGerund:
		return []string{gGerund}
	case slotParticiple:
		if ng := numberGender(plain); len(ng) > 0 {
			return append([]string{gParticiple}, ng...)
		}
		return []string{gParticiple, gMasc, gSing} // the headword line's participle: the masculine singular
	case slotImperative:
		out = []string{gVerb, gImperative}
	case slotNegativeImperative:
		out = []string{gVerb, gNegative, gImperative}
	default:
		out = slices.Concat([]string{gVerb}, tenseTags[slot])
	}
	if p := personOf(plain); p != "" {
		out = append(out, personTags[p]...)
	}
	return out
}

// verbForms are a verb's rows from its page's forms: the main table's slots (the other regions' too) and, from every
// later table, the one-word forms with pronouns joined (combined-form) and the pronominal table's one-word forms. The
// lemma is filled in by the caller.
func (lg *language) verbForms(forms []kForm, st *tableStats) []formRow {
	var main, rest []kForm
	main, rest = firstTable(forms, &tableStats{formTags: map[string]int{}})
	var out []formRow
	add := func(f kForm, pronominal bool) {
		form := lg.verbForm(f)
		if form == "" || strings.Contains(form, " ") {
			return
		}
		combined := slices.Contains(f.Tags, "combined-form")
		tags := lg.slotTags(f.Tags)
		if tags == nil || pronominal && !combined && tags[0] != gVerb && tags[0] != gInfinitive && tags[0] != gGerund {
			return
		}
		if combined {
			st.combinedForms++
		}
		out = append(out, formRow{form: form, tags: tags})
	}
	for _, f := range main {
		add(f, false)
	}
	for _, f := range rest {
		add(f, true)
	}
	return out
}

// nominalForms are a noun's or an adjective's rows from its grammar: plural, feminine, feminine plural.
func nominalForms(pos string, g grammar) []formRow {
	head := gNoun
	switch pos {
	case "noun":
	case "adjective":
		head = gAdj
	default:
		return nil
	}
	var out []formRow
	for _, f := range g.Plural {
		out = append(out, formRow{form: f, tags: []string{head, gPlur}})
	}
	for _, f := range g.Feminine {
		out = append(out, formRow{form: f, tags: []string{head, gFem, gSing}})
	}
	for _, f := range g.FemininePlural {
		out = append(out, formRow{form: f, tags: []string{head, gFem, gPlur}})
	}
	return out
}

// beforeVowelForms are an adjective's masculine forms before a vowel (French bel, nouvel, vieil), which its grammar
// has no slot for: ADJ masc sing rows.
func (lg *language) beforeVowelForms(pos string, e kEntry) []formRow {
	if pos != "adjective" {
		return nil
	}
	var out []formRow
	for _, f := range e.Forms {
		if form := lg.formOK(f); form != "" && slices.Contains(f.Tags, "before-vowel") && !slices.Contains(f.Tags, "plural") {
			out = append(out, formRow{form: form, tags: []string{gAdj, gMasc, gSing}})
		}
	}
	return out
}

// formPage is an English Wiktionary page of an inflected form: the form, its part of speech, and per sense the word
// it is a form of with the sense's tags and gloss.
type formPage struct {
	word, pos string
	of        []formOf
}

type formOf struct {
	word, gloss string
	tags        []string
}

func newFormPage(e kEntry) formPage {
	p := formPage{word: packkit.CleanText(e.Word), pos: packkit.PosName(e.Pos)}
	for _, s := range e.Senses {
		if len(s.FormOf) > 0 {
			// A form with pronouns may name its verb with the rest of its gloss ("decir combined with indirect object me").
			// bel names its word with the rest of its gloss too ("beau used before a masculine noun …").
			word, _, _ := strings.Cut(packkit.CleanText(s.FormOf[0].Word), " combined with")
			word, _, _ = strings.Cut(word, " used before")
			p.of = append(p.of, formOf{word: word, gloss: strings.Join(s.Glosses, " "), tags: s.Tags})
		}
	}
	return p
}

// combinedGlossRe reads a form-with-pronouns page's gloss ("second-person singular imperative combined with indirect
// object me and direct object lo"): the verb form it is built on.
var combinedGlossRe = regexp.MustCompile(`(?i)\b(infinitive|gerund|imperative)\b.*\bcombined with\b`)

// pageTags are the grammemes of a form page's sense: a verb's as its table slot's (or the gloss's, for a form with
// pronouns joined, whose tags name nothing), else gender, number, diminutive, augmentative, comparison.
func (lg *language) pageTags(pos string, of formOf) []string {
	if pos == "verb" {
		tags := of.tags
		if m := combinedGlossRe.FindStringSubmatch(of.gloss); m != nil && !slices.ContainsFunc(tags, func(t string) bool {
			return t == "infinitive" || t == "gerund" || t == "imperative"
		}) {
			tags = slices.Clone(tags)
			tags = append(tags, strings.ToLower(m[1]))
			g := strings.ToLower(of.gloss)
			for _, w := range [][2]string{{"first-person", "first-person"}, {"second-person", "second-person"},
				{"third-person", "third-person"}, {"singular", "singular"}, {"plural", "plural"}} {
				if strings.Contains(g[:strings.Index(g, "combined with")], w[0]) {
					tags = append(tags, w[1])
				}
			}
		}
		if out := lg.slotTags(tags); out != nil {
			return out
		}
		return []string{gVerb}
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
		if slices.Contains(of.tags, t[0]) {
			out = append(out, t[1])
		}
	}
	return append(out, numberGender(of.tags)...)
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

// formsStats counts what the form index holds and leaves out.
type formsStats struct {
	rows, verbs, nominals, contractions int
	skipped                             int
	skippedExamples                     []string
	unknownParts                        int
	pageRows, pagesUnmatched            int
	participleRows                      int
}

func (st *formsStats) skip(form string) {
	st.skipped++
	if len(st.skippedExamples) < 8 {
		st.skippedExamples = append(st.skippedExamples, form)
	}
}

// formsFile is forms.tsv of the lexicon's entries and the form pages: per entry in order, its forms in the table's
// order, a contraction's parts, then the form pages' forms, each line once. Another spelling's entry has no forms.
func formsFile(lx *lexicon, st *formsStats) []byte {
	partPOS := map[string][]string{}
	for _, l := range lx.lemmas {
		if l.spelling == "" && slices.Contains(contractionPartPOS, l.pos) && !slices.Contains(partPOS[l.word], l.pos) {
			partPOS[l.word] = append(partPOS[l.word], l.pos)
		}
	}
	var rows []formRow
	seen := map[string]bool{}
	hasForm := map[string]bool{} // form, lemma and part of speech of the entries' own rows (tables, contractions)
	write := func(r formRow) {
		r.form = norm.NFC.String(strings.TrimSpace(r.form))
		if !formWordOK(r.form) {
			st.skip(r.form)
			return
		}
		line := r.line()
		if seen[line] {
			return
		}
		seen[line] = true
		rows = append(rows, r)
		st.rows++
	}
	for _, l := range lx.lemmas {
		if l.spelling != "" && (l.variety != "" || len(l.forms) == 0) || !formWordOK(l.word) {
			continue
		}
		if len(l.forms) > 0 {
			switch l.pos {
			case "verb":
				st.verbs++
			default:
				st.nominals++
			}
		}
		for _, r := range l.forms {
			r.lemma, r.pos = l.word, l.pos
			write(r)
		}
		if l.pos != "contraction" {
			continue
		}
		var g grammar
		if err := decodeGrammar(l.attrs["grammar"], &g); err != nil || len(g.Parts) == 0 {
			continue
		}
		st.contractions++
		for i, part := range g.Parts {
			ps := partPOS[part]
			switch {
			case i == 0 && slices.Contains(ps, "preposition"):
				ps = []string{"preposition"}
			case i > 0 && slices.Contains(ps, "article"):
				ps = []string{"article"}
			case i > 0 && slices.Contains(ps, "determiner"):
				ps = []string{"determiner"} // des: de + les, never the pronoun les
			}
			if len(ps) == 0 || !formWordOK(part) {
				st.unknownParts++
				continue
			}
			for _, p := range ps {
				write(formRow{form: l.word, lemma: part, pos: p, tags: []string{gContraction}})
			}
		}
	}
	// The form pages: a form of a word of the words pack of the same part of speech, unless the word's own rows give
	// that form already (a verb's conjugation; a noun's plural); every sense of a page that names the word is written.
	for _, r := range rows {
		hasForm[r.form+"\t"+r.lemma+"\t"+r.pos] = true
	}
	words := map[string]bool{}
	for _, l := range lx.lemmas {
		if l.spelling == "" {
			words[l.word+"|"+l.pos] = true
		}
	}
	// participleOf leads a past participle of a verb's table to its verbs: a page of an agreeing participle (French
	// rentrée, livrés: "feminine singular of rentré"; an adjective page, dessinée) names the participle, which is no
	// word of its own.
	participleOf := map[string][]string{}
	for _, r := range rows {
		if r.pos == "verb" && len(r.tags) > 0 && r.tags[0] == gParticiple && !slices.Contains(participleOf[r.form], r.lemma) {
			participleOf[r.form] = append(participleOf[r.form], r.lemma)
		}
	}
	for _, p := range lx.formPages {
		for _, of := range p.of {
			k := of.word + "|" + p.pos
			if verbs := participleOf[of.word]; !words[k] && (p.pos == "verb" || p.pos == "adjective") && len(verbs) > 0 {
				if ng := numberGender(of.tags); len(ng) > 0 {
					for _, v := range verbs {
						before := st.rows
						write(formRow{form: p.word, lemma: v, pos: "verb", tags: append([]string{gParticiple}, ng...)})
						st.participleRows += st.rows - before
					}
					continue
				}
			}
			if !words[k] || !formWordOK(of.word) {
				st.pagesUnmatched++
				continue
			}
			tags := lx.lang.pageTags(p.pos, of)
			if hasForm[p.word+"\t"+of.word+"\t"+p.pos] {
				continue // the word's own rows gave the form already
			}
			before := st.rows
			write(formRow{form: p.word, lemma: of.word, pos: p.pos, tags: tags})
			st.pageRows += st.rows - before
		}
	}
	var buf bytes.Buffer
	for _, r := range rows {
		buf.WriteString(r.line())
	}
	return buf.Bytes()
}

// formsManifest is the forms pack's manifest.
func (lg *language) formsManifest(version string) packkit.Manifest {
	return packkit.Manifest{
		ID: lg.idForms(), Name: lg.Name + " word forms", Version: version, Type: lemmaforms.Type, Language: lg.Code,
		License: "CC BY-SA 4.0", Format: lemmaforms.Format,
		Attribution: enCredit + "; " + deCredit,
		Notice: lg.Name + " word forms with their dictionary form, part of speech and grammemes: the index that leads a conjugated " +
			"verb, a plural or a feminine to its word and a contraction to its parts. The forms come from the conjugation tables of " +
			"[English Wiktionary](" + enWiktURL + ") via [kaikki.org](" + kaikkiURL + "), as the " + lg.idWords() + " pack holds them, " +
			"and from English Wiktionary's pages of inflected forms, shared under [CC BY-SA 4.0](" + packkit.BySA4URI + "). qinqin " +
			"wrote the grammemes and the parts of each contraction automatically; it holds no meanings.",
	}
}

// writeForms writes the forms pack into dir, checked with the server's reader first; it returns the report's lines.
func writeForms(dir, version string, lx *lexicon, inputs []string) (string, error) {
	lg := lx.lang
	var st formsStats
	data := formsFile(lx, &st)
	scanned, err := lemmaforms.Scan(lg.Code, bytes.NewReader(data), func(lemmaforms.Row) error { return nil })
	if err != nil {
		return "", fmt.Errorf("%s: the written forms.tsv is refused: %w", lg.idForms(), err)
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
	m := lg.formsManifest(version)
	counts := fmt.Sprintf("%d forms of %d lemmas (%d grammeme lists): %d verbs, %d nouns and adjectives, %d contractions",
		scanned.Rows, scanned.Lemmas, scanned.TagSets, st.verbs, st.nominals, st.contractions)
	if err := packkit.WritePack(dir, m, map[string][]byte{
		lemmaforms.FileGz: gz.Bytes(),
		"LICENSE": []byte(packkit.BySALicence("the " + lg.Name + " word forms in this directory (forms.tsv.gz), from the tables of English " +
			"Wiktionary (" + enWiktURL + ") via kaikki.org.")),
		"ATTRIBUTION.md": []byte(attribution(m, append(slices.Clone(inputs), counts)...)),
	}); err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("\n## " + lg.idForms() + "\n\n")
	fmt.Fprintf(&b, "- %s\n", counts)
	fmt.Fprintf(&b, "- from English Wiktionary's form pages: %d forms, and %d agreeing past participles led to their verb; links to no word of the page's part of speech: %d\n",
		st.pageRows, st.participleRows, st.pagesUnmatched)
	fmt.Fprintf(&b, "- forms that are no single word, left out: %d (%s); contraction parts with no entry: %d\n",
		st.skipped, strings.Join(st.skippedExamples, ", "), st.unknownParts)
	return b.String(), nil
}
