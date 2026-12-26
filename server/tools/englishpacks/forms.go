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

const idForms = "en-forms"

// formRow is one line of en-forms: a form, its lemma and part of speech, and its grammemes.
type formRow struct {
	form, lemma, pos string
	tags             []string
}

func (r formRow) line() string {
	return r.form + "\t" + r.lemma + "\t" + r.pos + "\t" + strings.Join(r.tags, ",") + "\n"
}

// formTags are the grammemes en-forms keeps, in this order; a form's other tags are dropped.
var formTags = []string{"plural", "singular", "third-person", "present", "past", "participle", "comparative", "superlative"}

// skipFormTags mark a table form a learner should not be led by (or that is no form at all): another spelling, an old
// or jocular form, the table's own bookkeeping.
var skipFormTags = []string{"alternative", "obsolete", "archaic", "dated", "nonstandard", "dialectal", "humorous", "rare", "misspelling",
	"table-tags", "inflection-template", "class", "canonical", "romanization", "pronunciation-spelling", "eye-dialect", "positive", "adverb"}

func grammemes(tags []string) []string {
	var out []string
	for _, t := range formTags {
		if slices.Contains(tags, t) {
			out = append(out, t)
		}
	}
	return out
}

// tableForms are the forms of a page's head line (colors, coloured, better, best), without the skipped ones.
func tableForms(e kEntry) []formRow {
	var out []formRow
	for _, f := range e.Forms {
		form := packkit.CleanText(f.Form)
		if form == "" || form == e.Word || hasAny(f.Tags, skipFormTags) {
			continue
		}
		g := grammemes(f.Tags)
		if len(g) == 0 {
			continue
		}
		out = append(out, formRow{form: form, tags: g})
	}
	return out
}

// formPage is a page of inflected forms (went: simple past of go; children: plural of child): its word, part of
// speech and the headwords with grammemes it names.
type formPage struct {
	word, pos string
	of        []formOf
}

type formOf struct {
	lemma string
	tags  []string
}

// readFormPage reads the form senses of a page; a sense with a skipped tag (gotten's "dialectal", went's archaic
// "past of wend") leads nowhere.
func readFormPage(e kEntry, pos string) (formPage, bool) {
	p := formPage{word: e.Word, pos: pos}
	for _, s := range e.Senses {
		if len(s.FormOf) == 0 || hasAny(s.Tags, skipFormTags) {
			continue
		}
		g := grammemes(s.Tags)
		if len(g) == 0 {
			continue // no inflection: an agent noun, a diminutive, a euphemism (beach for bitch)
		}
		for _, f := range s.FormOf {
			if w := packkit.CleanText(f.Word); w != "" {
				p.of = append(p.of, formOf{lemma: w, tags: g})
			}
		}
	}
	return p, len(p.of) > 0
}

// formTargets are the headwords a form sense names: "good and well" (better) is two words; a headword of its own
// (bread and butter) stays one.
func (lx *lexicon) formTargets(w, pos string) []string {
	if lx.byKey[wpKey(w, pos)] != nil {
		return []string{w}
	}
	parts := strings.FieldsFunc(strings.NewReplacer(" and ", ",", " or ", ",").Replace(w), func(r rune) bool { return r == ',' })
	for i, p := range parts {
		parts[i] = strings.TrimSpace(p)
		if parts[i] == "" || strings.Contains(parts[i], " ") {
			parts = nil
			break
		}
	}
	if len(parts) == 0 {
		if w == "" {
			return nil
		}
		return []string{w}
	}
	return parts
}

// resolvePages adds each form page's lines to the lemma of the page's word and part of speech it names (better, the
// adjective, to the adjective good).
//
// A head-line form that has a page of its own naming other headwords is left out: the page says what the form is
// (is: third-person singular of be, not the plural of the numeral i; came: past of come, not of the slang cum).
func (lx *lexicon) resolvePages() {
	names := map[string][]string{}
	for i := range lx.pages {
		p := &lx.pages[i]
		var of []formOf
		for _, f := range p.of {
			for _, w := range lx.formTargets(f.lemma, p.pos) {
				of = append(of, formOf{lemma: w, tags: f.tags})
				names[wpKey(p.word, p.pos)] = append(names[wpKey(p.word, p.pos)], w)
			}
		}
		p.of = of
	}
	for _, l := range lx.lemmas {
		l.forms = slices.DeleteFunc(l.forms, func(r formRow) bool {
			ls, ok := names[wpKey(r.form, l.pos)]
			return ok && !slices.Contains(ls, l.word)
		})
	}
	for _, p := range lx.pages {
		for _, f := range p.of {
			l := lx.byKey[wpKey(f.lemma, p.pos)]
			if l == nil {
				continue
			}
			l.forms = append(l.forms, formRow{form: p.word, tags: f.tags})
		}
	}
	lx.pages = nil
	// An inflection whose other meanings are all labelled is no entry of its own: a learner who looks up "girls" or
	// "is" gets girl and be from the form index, not "(slang) A woman's breasts" first.
	lx.lemmas = slices.DeleteFunc(lx.lemmas, func(l *lemma) bool {
		// Only when the form index leads the form to a word that is an entry.
		if !slices.ContainsFunc(names[l.key], func(w string) bool { return w != l.word && lx.byKey[wpKey(w, l.pos)] != nil }) {
			return false
		}
		if slices.ContainsFunc(l.senses, func(s enSense) bool { return !marginal(s) }) {
			return false
		}
		delete(lx.byKey, l.key)
		lx.st.marginalForms++
		switch {
		case l.ipa != "":
			lx.st.ipaRP--
		case l.ipaUS != "":
			lx.st.ipaUSOnly--
		default:
			lx.st.ipaNone--
		}
		return true
	})
}

// marginalTags label a meaning as slang, colloquial, regional, old or rare. American meanings are no such label: a word
// used only in North America is an entry with variety US (zucchini, movies).
var marginalTags = slices.Concat(datedTags, slices.DeleteFunc(slices.Clone(offStandard), func(t string) bool { return slices.Contains(usTags, t) }), []string{"colloquial", "informal", "slang", "vulgar",
	"derogatory", "offensive", "humorous", "excessive", "euphemistic", "nonstandard"})

// formGlossRe is a meaning that only names another word's form without wiktextract's form_of ("simple subjunctive
// of be").
var formGlossRe = regexp.MustCompile(`(?i)^(?:\([^)]*\) )?(?:[a-z/-]+ )*(?:subjunctive|participle|plural|tense|form) of [a-z]+\.?$`)

// glossLabelRe is a label at the start of a meaning that names slang, a dialect, a region or an old use ("(Southern
// US or African-American Vernacular) remote past form of be").
var glossLabelRe = regexp.MustCompile(`(?i)^\([^)]*\b(?:slang|colloquial|informal|dialect(?:al)?|vernacular|Southern US|obsolete|archaic|rare|nonstandard)\b[^)]*\)`)

// marginal reports whether a meaning is labelled; one labelled British too is none (pictures: "(UK, Ireland) cinema").
func marginal(s enSense) bool {
	if hasAny(s.tags, ukTags) && !hasAny(s.tags, dialectTags) {
		return false
	}
	return hasAny(s.tags, marginalTags) || formGlossRe.MatchString(s.gloss) || glossLabelRe.MatchString(s.gloss)
}

// formWordOK is the forms-tsv rule for a form or a lemma (lemmaforms.Scan): 1 to MaxFormRunes code points in NFC,
// letters and combining marks, a hyphen only between two of them. Forms with a space or an apostrophe (more
// beautiful, o'clock) are no single word and are left out.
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

type formsStats struct {
	rows, lemmas, skipped int
	skippedExamples       []string
}

// formsLead reports whether a lemma's forms go into the index. A Roman numeral (i, plural is) or a word all of whose
// senses are slang or vulgar (cum, past came) would send everyday forms to the wrong word.
func formsLead(l *lemma) bool {
	if l.pos == "numeral" && utf8.RuneCountInString(l.word) == 1 {
		return false
	}
	return slices.ContainsFunc(l.senses, func(s enSense) bool { return !hasAny(s.tags, []string{"slang", "vulgar"}) })
}

// formsFile is en-forms' forms.tsv: every lemma's forms in entry order, each line once.
func formsFile(lx *lexicon, st *formsStats) []byte {
	var b strings.Builder
	seen := map[string]bool{}
	for _, l := range lx.lemmas {
		if !formWordOK(l.word) || !formsLead(l) {
			continue
		}
		n := 0
		for _, r := range l.forms {
			r.form = norm.NFC.String(strings.TrimSpace(r.form))
			r.lemma, r.pos = l.word, l.pos
			if !formWordOK(r.form) {
				st.skipped++
				if len(st.skippedExamples) < 10 {
					st.skippedExamples = append(st.skippedExamples, r.form)
				}
				continue
			}
			line := r.line()
			if seen[line] {
				continue
			}
			seen[line] = true
			b.WriteString(line)
			st.rows++
			n++
		}
		if n > 0 {
			st.lemmas++
		}
	}
	return []byte(b.String())
}

func formsManifest(version string) packkit.Manifest {
	return packkit.Manifest{
		ID: idForms, Name: "English word forms", Version: version, Type: lemmaforms.Type, Language: "en",
		License: "CC BY-SA 4.0", Format: lemmaforms.Format,
		Attribution: enCredit,
		Notice: "English word forms with their dictionary form, part of speech and grammemes: the index that leads an " +
			"irregular form to its word (went: go, children: child, better: good) and a plural, a past or a comparative to " +
			"its word. The forms come from the head lines and the pages of inflected forms of [English Wiktionary](" + enWiktURL +
			") via [kaikki.org](" + kaikkiURL + "), shared under [CC BY-SA 4.0](" + packkit.BySA4URI + "). Old, dialect and " +
			"jocular forms are left out. qinqin wrote the grammemes automatically; it holds no meanings.",
	}
}

// writeForms writes en-forms into dir, checked with the server's reader first; it returns the report's lines.
func writeForms(dir, version string, lx *lexicon, inputs []string) (string, error) {
	var st formsStats
	data := formsFile(lx, &st)
	scanned, err := lemmaforms.Scan("en", bytes.NewReader(data), func(lemmaforms.Row) error { return nil })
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
	counts := fmt.Sprintf("%d forms of %d lemmas (%d grammeme lists)", scanned.Rows, scanned.Lemmas, scanned.TagSets)
	if err := packkit.WritePack(dir, m, map[string][]byte{
		lemmaforms.FileGz: gz.Bytes(),
		"LICENSE": []byte(packkit.BySALicence("the English word forms in this directory (forms.tsv.gz), from English Wiktionary (" +
			enWiktURL + ") via kaikki.org.")),
		"ATTRIBUTION.md": []byte(attribution(m, append(slices.Clone(inputs), counts)...)),
	}); err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("\n## en-forms\n\n")
	fmt.Fprintf(&b, "- %s\n", counts)
	fmt.Fprintf(&b, "- forms that are no single word, left out: %d (%s)\n", st.skipped, strings.Join(st.skippedExamples, ", "))
	return b.String(), nil
}
