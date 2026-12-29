package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"qinqin/internal/lemmaforms"
	"qinqin/tools/internal/packkit"
)

// The forms command: de-forms, the German form index (docs/contracts/lemma/README.md, "Form index packs"), from the
// same kaikki.org extract of English Wiktionary's German entries as enwiktionary-de-en. It leads an inflected form
// to its dictionary form, so the Reader counts war, bin, muss, geholfen, dem and Pläne as sein, müssen, helfen, der
// and Plan (an intermediate learner's text was full of "new" words that were forms of words they knew). Its rows
// are the forms of each word's inflection table (conjugation, declension, comparison) and the pages of inflected
// forms (war: first/third-person singular preterite of sein). Forms of several words (ein phrase, an old or
// dialect form, the table's bookkeeping rows) are left out. The grammemes are the shared ones of
// lemmaforms.FormLabel (pret, 1per, sing, datv...), so a lookup names "preterite 1st person singular".

const (
	idForms       = "de-forms"
	maxFormsLines = 4_000_000
)

// formRow is one line of forms.tsv: the form, its lemma, the lemma's part of speech and the form's grammemes.
type formRow struct {
	form, lemma, pos string
	tags             []string
}

func (r formRow) line() string {
	return r.form + "\t" + r.lemma + "\t" + r.pos + "\t" + strings.Join(r.tags, ",") + "\n"
}

// formTagMap maps English Wiktionary's tags to the grammemes de-forms writes. The kind of form comes first, then
// tense, mood, person, case, gender and number (lemmaforms.FormLabel's order). strong, weak and mixed (an
// adjective's declension) and indicative name nothing a learner needs to see.
var formTagMap = [][2]string{
	{"infinitive", "INFN"}, {"comparative", "COMP"}, {"superlative", "Supr"},
	{"present", "pres"}, {"preterite", "pret"}, {"subjunctive", "subj"}, {"imperative", "impr"},
	{"first-person", "1per"}, {"second-person", "2per"}, {"third-person", "3per"},
	{"nominative", "nomn"}, {"genitive", "gent"}, {"dative", "datv"}, {"accusative", "accs"},
	{"masculine", "masc"}, {"feminine", "femn"}, {"neuter", "neut"},
	{"singular", "sing"}, {"plural", "plur"},
}

// skipFormTags mark a row that is no single inflected form a learner should be led by: another spelling, an old or
// dialect form, a phrase with an article or an auxiliary, the table's own bookkeeping.
var skipFormTags = []string{"alternative", "obsolete", "archaic", "dated", "nonstandard", "dialectal", "rare", "misspelling",
	"table-tags", "inflection-template", "class", "canonical", "romanization", "multiword-construction", "includes-article",
	"auxiliary", "error-unrecognized-form", "colloquial", "Early-New-High-German", "Middle-High-German", "Old-High-German"}

// formsSkipPos are the parts of speech whose forms lead nowhere a learner looks: names, letters, symbols, affixes,
// phrases.
var formsSkipPos = []string{"name", "character", "symbol", "suffix", "prefix", "infix", "interfix", "affix", "phrase",
	"proverb", "abbrev", "contraction", "punct", "romanization"}

// grammemes are a row's grammemes; a past participle is a participle in the past (PCP), a present one a participle
// (PRTF), a zu-infinitive an infinitive, Konjunktiv II the preterite subjunctive. ok is false when the tags name no
// inflection at all (a diminutive, an agent noun, the word itself).
func grammemes(tags []string) ([]string, bool) {
	has := func(t string) bool { return slices.Contains(tags, t) }
	var out []string
	switch {
	case has("participle") && has("past"), has("participle") && has("perfect"):
		out = append(out, "PCP")
	case has("participle"):
		out = append(out, "PRTF")
	case has("zu-infinitive"):
		out = append(out, "INFN")
	}
	for _, m := range formTagMap {
		if !has(m[0]) || slices.Contains(out, m[1]) {
			continue
		}
		if m[0] == "present" && has("participle") {
			continue
		}
		out = append(out, m[1])
	}
	if has("subjunctive-ii") && !slices.Contains(out, "pret") {
		// Konjunktiv II is a preterite subjunctive (wäre): after the kind of form, before the mood.
		at := 0
		if len(out) > 0 && (out[0] == "PCP" || out[0] == "PRTF" || out[0] == "INFN" || out[0] == "COMP" || out[0] == "Supr") {
			at = 1
		}
		out = slices.Insert(out, at, "pret")
	}
	if has("past") && !has("participle") && !slices.Contains(out, "pret") {
		out = slices.Insert(out, 0, "pret") // the head line's "past" (war) is the preterite
	}
	if has("predicative") {
		// A predicative adjective (besser in "es ist besser") has no gender or number.
		out = slices.DeleteFunc(out, func(g string) bool { return slices.Contains([]string{"masc", "femn", "neut", "sing", "plur"}, g) })
	}
	// A gender alone (Essen, the gerund of essen, is neuter) names no inflection.
	inflected := slices.ContainsFunc(out, func(g string) bool { return g != "masc" && g != "femn" && g != "neut" })
	return out, inflected
}

// formWordOK is the forms-tsv rule for a form or a lemma (lemmaforms.Scan): 1 to MaxFormRunes code points in NFC,
// letters and combining marks, a hyphen only between two of them. A form with a space (fängt an, am besten) is no
// single word and is left out.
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

// ownMeaning reports whether a sense is a meaning of the word itself: not a form or another spelling of another word,
// not old, dialect or nonstandard.
func ownMeaning(s enSense) bool {
	return len(s.FormOf) == 0 && len(s.AltOf) == 0 && !hasAny(s.Tags, skipFormTags) && !slices.Contains(s.Tags, "form-of")
}

type formsStats struct {
	entries, lemmas, pages, rows, skipped int
}

// readForms reads the extract into forms.tsv's rows, in extract order, each line once.
func readForms(r io.Reader) ([]formRow, formsStats, error) {
	var st formsStats
	var rows []formRow
	seen := map[string]bool{}
	add := func(row formRow) {
		row.form = norm.NFC.String(strings.TrimSpace(row.form))
		if row.form == row.lemma {
			return
		}
		if !formWordOK(row.form) {
			st.skipped++
			return
		}
		if line := row.line(); !seen[line] {
			seen[line] = true
			rows = append(rows, row)
		}
	}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 1<<20), 64<<20)
	for sc.Scan() {
		var e enEntry
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			continue
		}
		word := norm.NFC.String(cleanText(e.Word))
		if e.LangCode != "de" || !formWordOK(word) || slices.Contains(formsSkipPos, e.Pos) || !posOK(e.Pos) {
			continue
		}
		st.entries++
		// The pages of inflected forms: war, first/third-person singular preterite of sein.
		page := false
		for _, s := range e.Senses {
			if len(s.FormOf) == 0 || hasAny(s.Tags, skipFormTags) {
				continue
			}
			g, ok := grammemes(s.Tags)
			if !ok {
				continue // no inflection: an agent noun (Lehrer), a female equivalent, a diminutive
			}
			for _, f := range s.FormOf {
				lemma := norm.NFC.String(cleanText(f.Word))
				if !formWordOK(lemma) {
					continue
				}
				page = true
				for _, t := range splitTags(g) {
					add(formRow{form: word, lemma: lemma, pos: e.Pos, tags: t})
				}
			}
		}
		if page {
			st.pages++
		}
		// A word's own table: only of an entry with a meaning of its own. A personal pronoun's table is the whole
		// paradigm (er lists ich, du, wir): its forms come from their pages (mir: dative of ich).
		if e.Pos == "pron" || !slices.ContainsFunc(e.Senses, ownMeaning) {
			continue
		}
		n := len(rows)
		for _, f := range e.Forms {
			if hasAny(f.Tags, skipFormTags) {
				continue
			}
			g, ok := grammemes(f.Tags)
			if !ok {
				continue
			}
			for _, t := range splitTags(g) {
				add(formRow{form: cleanText(f.Form), lemma: word, pos: e.Pos, tags: t})
			}
		}
		if len(rows) > n {
			st.lemmas++
		}
		if len(rows) > maxFormsLines {
			return nil, st, fmt.Errorf("%s: more than %d forms: is this the German extract?", idForms, maxFormsLines)
		}
	}
	rows = dropSubsets(rows)
	st.rows = len(rows)
	return rows, st, sc.Err()
}

// splitGroups are the grammemes of which a row names one: a form of two persons (muss: 1st and 3rd person singular)
// or three cases (Pläne: nominative, genitive, accusative plural) is a row for each, so a lookup names "present 1st
// person singular / present 3rd person singular".
var splitGroups = [][]string{{"1per", "2per", "3per"}, {"nomn", "gent", "datv", "accs"}, {"masc", "femn", "neut"}}

// splitTags are the rows' grammemes of one row's: one for each choice of one grammeme of every split group.
func splitTags(tags []string) [][]string {
	out := [][]string{tags}
	for _, group := range splitGroups {
		var next [][]string
		for _, t := range out {
			var in []string
			for _, g := range t {
				if slices.Contains(group, g) {
					in = append(in, g)
				}
			}
			if len(in) < 2 {
				next = append(next, t)
				continue
			}
			for _, pick := range in {
				next = append(next, slices.DeleteFunc(slices.Clone(t), func(g string) bool { return g != pick && slices.Contains(group, g) }))
			}
		}
		out = next
	}
	return out
}

// dropSubsets leaves out a row whose grammemes are all in another row of the same form, lemma and part of speech: the
// head line's war (pret) beside the table's war (pret, 1per, sing).
func dropSubsets(rows []formRow) []formRow {
	type key struct{ form, lemma, pos string }
	by := map[key][][]string{}
	for _, r := range rows {
		k := key{r.form, r.lemma, r.pos}
		by[k] = append(by[k], r.tags)
	}
	return slices.DeleteFunc(rows, func(r formRow) bool {
		return slices.ContainsFunc(by[key{r.form, r.lemma, r.pos}], func(t []string) bool {
			return len(t) > len(r.tags) && !slices.ContainsFunc(r.tags, func(g string) bool { return !slices.Contains(t, g) })
		})
	})
}

// posOK is the forms-tsv rule for a part of speech: 1 to 32 of a-z, 0-9 and -.
func posOK(pos string) bool {
	if pos == "" || len(pos) > 32 {
		return false
	}
	return !strings.ContainsFunc(pos, func(r rune) bool { return (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' })
}

func formsManifest(version string) packkit.Manifest {
	return packkit.Manifest{
		ID: idForms, Name: "German word forms", Version: version, Type: lemmaforms.Type, Language: "de",
		License: "CC BY-SA 4.0", Format: lemmaforms.Format,
		Attribution: "English Wiktionary contributors (" + enWiktURL + "), extracted by wiktextract via kaikki.org (" + enKaikkiURL + ")",
		Notice: "German word forms with their dictionary form, part of speech and grammemes: the index that leads an " +
			"inflected form to its word (war: sein, Pläne: Plan, besser: gut), so the Reader counts it as the word. The forms come " +
			"from the inflection tables and the pages of inflected forms of [English Wiktionary](" + enWiktURL + ") via [kaikki.org](" +
			enKaikkiURL + "), extract of " + version + ", shared under [CC BY-SA 4.0](" + packkit.BySA4URI + "). Old, dialect and " +
			"multi-word forms are left out. qinqin wrote the grammemes automatically; it holds no meanings.",
	}
}

// buildForms writes de-forms into dir, checked with the server's reader first.
func buildForms(extract, version, dir string, out io.Writer) error {
	f, err := openMaybeGzip(extract)
	if err != nil {
		return err
	}
	defer f.Close()
	rows, st, err := readForms(f)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return fmt.Errorf("%s: no German form: is this kaikki.org's extract of English Wiktionary's German entries?", extract)
	}
	var b strings.Builder
	for _, r := range rows {
		b.WriteString(r.line())
	}
	data := []byte(b.String())
	scanned, err := lemmaforms.Scan("de", bytes.NewReader(data), func(lemmaforms.Row) error { return nil })
	if err != nil {
		return fmt.Errorf("%s: the written forms.tsv is refused: %w", idForms, err)
	}
	var gz bytes.Buffer
	zw, err := gzip.NewWriterLevel(&gz, gzip.BestCompression)
	if err != nil {
		return err
	}
	if _, err := zw.Write(data); err != nil {
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}
	m := formsManifest(version)
	report := fmt.Sprintf("%d German entries, %d forms of %d lemmas (%d grammeme lists) from %d tables and %d form pages, %d forms that are no single word left out\n",
		st.entries, scanned.Rows, scanned.Lemmas, scanned.TagSets, st.lemmas, st.pages, st.skipped)
	fmt.Fprint(out, report)
	return packkit.WritePack(dir, m, map[string][]byte{
		lemmaforms.FileGz: gz.Bytes(),
		"LICENSE": []byte(packkit.BySALicence("the German word forms in this directory (forms.tsv.gz), from English Wiktionary (" +
			enWiktURL + ") via kaikki.org.")),
		"ATTRIBUTION.md": []byte(attribution(m, strings.TrimSpace(report))),
	})
}
