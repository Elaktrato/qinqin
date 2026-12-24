package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"qinqin/internal/lang"
	"qinqin/internal/lemmaforms"
	"qinqin/tools/internal/packkit"
)

// lt-forms: the form index of Lithuanian, in the lemma-forms format (docs/contracts/lemma/README.md, "Form index
// packs"): every form of lt-words' tables and every page of an inflected form, with its dictionary form, part of
// speech, grammemes and accented spelling, and the verb forms derived from the tables (derive.go).
const idForms = "lt-forms"

// formRow is one line of forms.tsv.
type formRow struct {
	form, lemma, pos string
	tags             []string
	stressed         string
}

func (r formRow) line() string {
	s := r.form + "\t" + r.lemma + "\t" + r.pos + "\t" + strings.Join(r.tags, ",")
	if r.stressed != "" {
		s += "\t" + r.stressed
	}
	return s
}

// formWordOK is the forms-tsv rule for a form or a lemma (lemmaforms.Scan): 1 to MaxFormRunes code points in NFC,
// letters and combining marks, a hyphen only between two of them, and no accent mark.
func formWordOK(s string) bool {
	if n := utf8.RuneCountInString(s); n == 0 || n > lemmaforms.MaxFormRunes || !norm.NFC.IsNormalString(s) {
		return false
	}
	rs := []rune(s)
	for i, c := range rs {
		switch {
		case unicode.IsLetter(c) || unicode.Is(unicode.Mn, c):
		case c == '-' && i > 0 && i < len(rs)-1 && unicode.IsLetter(rs[i-1]) && unicode.IsLetter(rs[i+1]):
		default:
			return false
		}
	}
	return lang.StripAccents(s) == s
}

// pageTags maps the tags of a form page's sense to the form index's grammemes; others are dropped.
var pageTags = map[string]string{
	"nominative": "nomn", "genitive": "gent", "dative": "datv", "accusative": "accs", "instrumental": "ablt",
	"locative": "loc2", "vocative": "voct", "singular": "sing", "plural": "plur", "masculine": "masc", "feminine": "femn",
	"neuter": "neut", "present": "pres", "past": "past", "imperfect": "past", "future": "futr", "conditional": "cond", "subjunctive": "cond",
	"imperative": "impr", "negative": "neg",
	"frequentative": "freq", "first-person": "1per", "second-person": "2per", "third-person": "3per",
	"comparative": "COMP", "superlative": "Supr", "participle": "PRTF", "infinitive": "INFN",
	"active": "actv", "passive": "pssv",
}

// gramOrder is the order the grammemes of a form page are written in (labelGroups' order).
var gramOrder = []string{"INFN", "PRTF", "GRND", "neg", "COMP", "Supr", "pres", "past", "freq", "futr", "cond", "impr", "actv", "pssv",
	"1per", "2per", "3per", "nomn", "gent", "datv", "accs", "ablt", "loc2", "voct", "masc", "femn", "neut", "sing", "plur"}

func pageGrams(tags []string) []string {
	var out []string
	for _, t := range tags {
		if g, ok := pageTags[t]; ok && !slices.Contains(out, g) {
			out = append(out, g)
		}
	}
	slices.SortFunc(out, func(a, b string) int { return slices.Index(gramOrder, a) - slices.Index(gramOrder, b) })
	// A finite form names no voice, and an imperative no tense (German Wiktionary: "Imperativ Präsens Aktiv").
	if !slices.Contains(out, "PRTF") {
		out = slices.DeleteFunc(out, func(g string) bool { return g == "actv" || g == "pssv" })
	}
	if slices.Contains(out, "impr") {
		out = slices.DeleteFunc(out, func(g string) bool { return g == "pres" })
	}
	// The past frequentative is its own tense (freq), not a kind of past: table cells write it alone.
	if slices.Contains(out, "freq") {
		out = slices.DeleteFunc(out, func(g string) bool { return g == "past" })
	}
	// A page of several forms at once (lies: 3rd person future, singular and plural) names no number.
	if slices.Contains(out, "sing") && slices.Contains(out, "plur") {
		out = slices.DeleteFunc(out, func(g string) bool { return g == "sing" || g == "plur" })
	}
	return out
}

// formsStats counts lt-forms.
type formsStats struct {
	rows, fromTables, fromPages, pageNoTarget, notWord, noGram int
	verbs                                                      deriveStats
}

// formsFile is forms.tsv: per entry in order, its tables' forms; then the form pages whose word is an entry; then the
// derived verb forms (derive.go). ap, nil without the AI packs, takes the derived forms of its verbs.
func formsFile(lx *lexicon, ap *aiPacks, st *formsStats) []byte {
	var b bytes.Buffer
	seen := map[string]bool{}
	rows := map[string][]string{} // form -> its rows' lemmas
	emit := func(r formRow) bool {
		if !formWordOK(r.form) || !formWordOK(r.lemma) {
			st.notWord++
			return false
		}
		if r.stressed != "" && (r.stressed == r.form || lang.StripReading("lt", r.stressed) != r.form || utf8.RuneCountInString(r.stressed) > lemmaforms.MaxStressedRunes) {
			r.stressed = ""
		}
		k := r.form + "\t" + r.lemma + "\t" + r.pos + "\t" + strings.Join(r.tags, ",")
		if seen[k] {
			return false
		}
		seen[k] = true
		if !slices.Contains(rows[r.form], r.lemma) {
			rows[r.form] = append(rows[r.form], r.lemma)
		}
		b.WriteString(r.line())
		b.WriteByte('\n')
		st.rows++
		return true
	}
	for _, l := range lx.lemmas {
		// A second homograph's forms are indexed too (antis "duck" declines unlike antis "bosom"); a row names only
		// the word and part of speech, so a form both share is one row.
		for _, c := range l.cells {
			if emit(formRow{form: plain(c.form), lemma: l.word, pos: l.pos, tags: c.tags, stressed: c.form}) {
				st.fromTables++
			}
		}
	}
	for _, p := range lx.formPages {
		t := lx.find(p.target, p.targetPos)
		if t == nil {
			if ls := lx.byWord[p.target]; len(ls) > 0 {
				t = ls[0]
			}
		}
		if t == nil {
			st.pageNoTarget++
			continue
		}
		grams := pageGrams(p.tags)
		if t.pos == "noun" {
			grams = slices.DeleteFunc(grams, func(g string) bool { return g == "masc" || g == "femn" || g == "neut" })
		}
		if len(grams) == 0 {
			// A page whose sense names no grammeme (antri, pirmasis: "inflection of pirmas" with the grammemes only in
			// the gloss's text) says no more than that it is some form of the word: no row. A word of its own (a
			// diminutive, a noun's feminine) with a meaning is an entry (isDerivedWord), not a row here.
			st.noGram++
			continue
		}
		if emit(formRow{form: p.form, lemma: t.word, pos: t.pos, tags: grams}) {
			st.fromPages++
		}
	}
	entries := map[string]bool{}
	for w := range lx.byWord {
		entries[w] = true
	}
	var aiVerbs []string
	var aiRows []formRow
	if ap != nil {
		for _, w := range ap.words {
			entries[w.word] = true
			if w.pos == "verb" {
				aiVerbs = append(aiVerbs, w.word)
			}
		}
		aiRows = ap.forms
	}
	aiForms := map[string][]string{}
	for _, r := range aiRows {
		aiForms[r.form] = append(aiForms[r.form], r.lemma)
	}
	wikt, ai := derivedForms(lx, aiVerbs, aiRows, entries, rows, aiForms, &st.verbs)
	for _, r := range wikt {
		emit(r)
	}
	if ap != nil {
		ap.addDerived(ai)
	}
	return b.Bytes()
}

func formsManifest(version string) packkit.Manifest {
	return packkit.Manifest{
		ID: idForms, Name: "Lithuanian word forms", Version: version, Type: lemmaforms.Type, Language: "lt",
		License: "CC BY-SA 4.0", Format: lemmaforms.Format, Attribution: enCredit + "; " + deCredit,
		Notice: "Lithuanian word forms with their dictionary form, part of speech, grammemes and accent marks: the index that " +
			"leads a case form or a conjugated verb to its word (vaiko: vaikas; ėjo: eiti). The forms come from the declension " +
			"and conjugation tables of [English Wiktionary](" + enWiktURL + ") and from English and German Wiktionary's pages of " +
			"inflected forms, via [kaikki.org](" + kaikkiURL + "), shared under [CC BY-SA 4.0](" + packkit.BySA4URI + "). qinqin " +
			"wrote the grammemes automatically, declined the participles and derived from the tables the forms they lack: the " +
			"verb forms with ne- (nežinau, nėra, nesijaučiu; a reflexive verb's participles get none), the finite forms and the " +
			"infinitive with nebe- too (nebegaliu), but no te- form and no form that is an entry or a row of another word, and the conjugation of the prefixed and reflexive verbs " +
			"that have no table (nuėjo: nueiti; tikiuosi: tikėtis); it holds no meanings.",
	}
}

// writeForms writes lt-forms into dir, checked with the server's reader first; it returns the report's lines.
func writeForms(dir, version string, lx *lexicon, ap *aiPacks, inputs []string) (string, error) {
	var st formsStats
	data := formsFile(lx, ap, &st)
	scanned, err := lemmaforms.Scan("lt", bytes.NewReader(data), func(lemmaforms.Row) error { return nil })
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
	if err := packkit.WritePack(dir, m, map[string][]byte{
		lemmaforms.FileGz: gz.Bytes(),
		"LICENSE": []byte(packkit.BySALicence("the Lithuanian word forms in this directory (forms.tsv.gz), from the tables and form " +
			"pages of English and German Wiktionary via kaikki.org.")),
		"ATTRIBUTION.md": []byte(attribution(m, append(inputs, fmt.Sprintf("%d forms of %d words", scanned.Rows, scanned.Lemmas))...)),
	}); err != nil {
		return "", err
	}
	return fmt.Sprintf("\n## %s\n\n- lines: %d (from tables %d, from form pages %d); words: %d; grammeme lists: %d\n"+
		"- left out: form pages whose word is no entry %d; naming no grammeme (antri, pirmasis: an inflection of pirmas, its grammemes only in the text) %d; not a single word (a space, an apostrophe, too long) %d\n",
		filepath.Base(dir), scanned.Rows, st.fromTables, st.fromPages, scanned.Lemmas, scanned.TagSets, st.pageNoTarget, st.noGram, st.notWord) + st.verbs.report(), nil
}
