package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"qinqin/internal/lang"
	"qinqin/internal/lemmaforms"
)

// The forms command (#716) writes ru-forms, the Russian form index: every
// inflected form of the ru-words words with its lemma, part of speech and
// grammemes (docs/contracts/lemma/README.md, "Form index packs"), read from
// the tables a ru-words build wrote; with --opencorpora, OpenCorpora's
// dictionary adds its forms (opencorpora.go), when its licence statement
// reads CC BY-SA (the R0.2 ruling in docs/sources.md).

const idForms = "ru-forms"

// formsConfig is the forms command's flags.
type formsConfig struct {
	words, openCorpora, statement, bySA3, version, out string
}

const formsUsage = `  go run ./tools/russianpacks forms --words <ru-words dir> --version <version> --out <dir>
      [--opencorpora <dict.opcorpora.xml[.zip|.bz2]> --opencorpora-statement <page> --by-sa-3 <legal code>]`

func runForms(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("forms", flag.ContinueOnError)
	fs.SetOutput(out)
	var c formsConfig
	fs.StringVar(&c.words, "words", "", "the ru-words pack a build wrote")
	fs.StringVar(&c.openCorpora, "opencorpora", "", "OpenCorpora's dictionary export (optional)")
	fs.StringVar(&c.statement, "opencorpora-statement", "", "OpenCorpora's downloads page as read at pin time (its licence statement)")
	fs.StringVar(&c.bySA3, "by-sa-3", "", "the CC BY-SA 3.0 legal code, for the pack's LICENSE when OpenCorpora is in it")
	fs.StringVar(&c.version, "version", "", "the pack's version (the OpenCorpora revision is appended)")
	fs.StringVar(&c.out, "out", "", "the directory to write ru-forms into")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 || c.words == "" || c.version == "" || c.out == "" {
		return fmt.Errorf("forms needs --words, --version and --out\n%s", formsUsage)
	}
	if c.openCorpora != "" && (c.statement == "" || c.bySA3 == "") {
		return fmt.Errorf("--opencorpora needs --opencorpora-statement and --by-sa-3\n%s", formsUsage)
	}
	return buildForms(c, out)
}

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
	return s + "\n"
}

// formStats counts a forms build.
type formStats struct {
	words, rows, lemmaRows int
	skipped                map[string]int // forms left out, by reason
	skippedExamples        map[string][]string
}

func (s *formStats) skip(reason, example string) {
	s.skipped[reason]++
	if len(s.skippedExamples[reason]) < 10 {
		s.skippedExamples[reason] = append(s.skippedExamples[reason], example)
	}
}

// The grammemes (OpenCorpora's names) of the ru-words table cells.
var (
	caseTags   = map[string]string{"nominative": "nomn", "genitive": "gent", "dative": "datv", "accusative": "accs", "instrumental": "ablt", "prepositional": "loct"}
	genderTags = map[string]string{"masculine": "masc", "feminine": "femn", "neuter": "neut"}
	personTags = map[string][2]string{"1s": {"1per", "sing"}, "2s": {"2per", "sing"}, "3s": {"3per", "sing"}, "1p": {"1per", "plur"}, "2p": {"2per", "plur"}, "3p": {"3per", "plur"}}
	posTags    = map[string]string{posNoun: "NOUN", posVerb: "INFN", posAdjective: "ADJF"}
)

// wordForms lists the rows of one ru-words word: its table cells, and the
// word itself (its lemma row) unless a cell already gives it.
func wordForms(l dictLine, st *formStats) []formRow {
	pos := ""
	if len(l.POS) > 0 {
		pos = l.POS[0]
	}
	var rows []formRow
	add := func(cell string, tags ...string) {
		form := lang.StripStress(cell)
		if err := checkFormWord(form); err != nil {
			st.skip("not one word of letters", cell)
			return
		}
		r := formRow{form: form, lemma: l.Written, pos: pos, tags: tags}
		if cell != form {
			r.stressed = cell
		}
		rows = append(rows, r)
	}
	table := func(name string) map[string]map[string][]string {
		var t map[string]map[string][]string
		if raw := l.Attrs[name]; raw != "" {
			if err := json.Unmarshal([]byte(raw), &t); err != nil {
				st.skip("unreadable table", l.Key)
				return nil
			}
		}
		return t
	}
	cells := func(col map[string][]string, key string, tags ...string) {
		for _, f := range col[key] {
			add(f, tags...)
		}
	}
	if d := table("declension"); d != nil {
		switch pos {
		case posNoun:
			for _, num := range []struct{ name, tag string }{{"singular", "sing"}, {"plural", "plur"}} {
				for _, c := range cases {
					cells(d[num.name], c.name, "NOUN", caseTags[c.name], num.tag)
				}
			}
		default:
			for _, g := range genderColumns {
				col := d[g.name]
				gender, number := []string{genderTags[g.name], "sing"}, []string{"plur"}
				if g.name == "plural" {
					gender = nil
				} else {
					number = nil
				}
				for _, c := range cases {
					cells(col, c.name, append(append([]string{"ADJF", caseTags[c.name]}, gender...), number...)...)
				}
				cells(col, "short", append(append([]string{"ADJS"}, gender...), number...)...)
			}
		}
	}
	if raw := l.Attrs["comparison"]; raw != "" {
		var c map[string][]string
		if err := json.Unmarshal([]byte(raw), &c); err == nil {
			cells(c, "comparative", "COMP")
			cells(c, "superlative", "ADJF", "Supr")
		}
	}
	if c := table("conjugation"); c != nil {
		for _, tense := range []struct{ name, tag string }{{"present", "pres"}, {"future", "futr"}} {
			for _, p := range persons {
				cells(c[tense.name], p.name, "VERB", tense.tag, personTags[p.name][0], personTags[p.name][1])
			}
		}
		for _, g := range genderColumns {
			if g.name == "plural" {
				cells(c["past"], g.name, "VERB", "past", "plur")
			} else {
				cells(c["past"], g.name, "VERB", "past", genderTags[g.name], "sing")
			}
		}
		cells(c["imperative"], "2s", "VERB", "impr", "sing")
		cells(c["imperative"], "2p", "VERB", "impr", "plur")
	}
	if !slices.ContainsFunc(rows, func(r formRow) bool { return r.form == l.Written }) {
		stressed := ""
		for _, r := range l.Readings {
			if r.Type == readingStress && r.Value != l.Written {
				stressed = r.Value
			}
		}
		var tags []string
		if t := posTags[pos]; t != "" {
			tags = []string{t}
		}
		if checkFormWord(l.Written) == nil {
			rows = append([]formRow{{form: l.Written, lemma: l.Written, pos: pos, tags: tags, stressed: stressed}}, rows...)
			st.lemmaRows++
		}
	}
	return rows
}

// checkFormWord is the forms-tsv rule for a form: letters and combining
// marks, a hyphen between two of them, at most MaxFormRunes code points (a
// line of one such form is what lemmaforms.Scan accepts).
func checkFormWord(s string) error {
	_, err := lemmaforms.Scan("ru", strings.NewReader(s+"\t"+s+"\tother\t\n"), func(lemmaforms.Row) error { return nil })
	return err
}

// readWordsPack reads a ru-words pack's dictionary.json.
func readWordsPack(dir string) ([]dictLine, error) {
	var m manifest
	b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, &m); err != nil || m.ID != idWords {
		return nil, fmt.Errorf("%s: not the %s pack (%v)", dir, idWords, err)
	}
	b, err = os.ReadFile(filepath.Join(dir, "dictionary.json"))
	if err != nil {
		return nil, err
	}
	var f struct{ Entries []dictLine }
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s/dictionary.json: %w", dir, err)
	}
	return f.Entries, nil
}

// buildForms writes ru-forms into c.out and its report.
func buildForms(c formsConfig, out io.Writer) error {
	lines, err := readWordsPack(c.words)
	if err != nil {
		return err
	}
	var wm manifest
	if b, err := os.ReadFile(filepath.Join(c.words, "manifest.json")); err == nil {
		_ = json.Unmarshal(b, &wm)
	}
	st := formStats{skipped: map[string]int{}, skippedExamples: map[string][]string{}}
	var buf bytes.Buffer
	seen := map[string]bool{} // form, lemma, part of speech of the OpenRussian rows
	for _, l := range lines {
		st.words++
		for _, r := range wordForms(l, &st) {
			buf.WriteString(r.line())
			st.rows++
			seen[r.form+"\t"+r.lemma+"\t"+r.pos] = true
		}
	}

	oc := ocResult{}
	version := c.version
	if c.openCorpora != "" {
		statement, ok, err := readStatement(c.statement)
		if err != nil {
			return err
		}
		oc.statement = statement
		if ok {
			legal, err := os.ReadFile(c.bySA3)
			if err != nil {
				return err
			}
			if !strings.Contains(string(legal), "Attribution-ShareAlike 3.0") {
				return fmt.Errorf("%s is not the CC BY-SA 3.0 legal code", c.bySA3)
			}
			oc.legalCode = string(legal)
			if oc.size, oc.sha256, err = fileHash(c.openCorpora); err != nil {
				return err
			}
			if err := readOpenCorpora(c.openCorpora, &oc, func(r formRow) {
				if seen[r.form+"\t"+r.lemma+"\t"+r.pos] {
					oc.known++
					return
				}
				buf.WriteString(r.line())
				oc.rows++
			}); err != nil {
				return err
			}
			oc.used = true
			version += "+opencorpora@" + oc.revision
		}
	}

	// The written file must be one the server accepts: Scan it as Import does.
	scanned, err := lemmaforms.Scan("ru", bytes.NewReader(buf.Bytes()), func(lemmaforms.Row) error { return nil })
	if err != nil {
		return fmt.Errorf("%s: the written forms.tsv is refused: %w", idForms, err)
	}
	var gz bytes.Buffer
	zw, err := gzip.NewWriterLevel(&gz, gzip.BestCompression)
	if err != nil {
		return err
	}
	if _, err := zw.Write(buf.Bytes()); err != nil {
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}

	report := formsReport(version, wm, st, oc, scanned)
	fmt.Fprint(out, report)
	m := formsManifest(version, wm, oc)
	licence := bySALicence("the Russian word forms in this directory (forms.tsv.gz), from the ru-words pack's tables (OpenRussian's export, " + exportURL + ")" +
		map[bool]string{true: " and from OpenCorpora's dictionary (" + openCorporaURL + ").", false: "."}[oc.used])
	if oc.used {
		licence += "\n\n---\n\nOpenCorpora's dictionary is shared under Creative Commons Attribution-ShareAlike 3.0; this pack adapts it " +
			"under CC BY-SA 4.0 as that licence's section 4(b) allows. Its legal code, verbatim:\n\n" + oc.legalCode
	}
	extra := []string{fmt.Sprintf("%d forms of %d lemmas (%d grammeme lists)", scanned.Rows, scanned.Lemmas, scanned.TagSets),
		"Input: the ru-words pack " + wm.Version + " (its tables; " + wm.Attribution + ")"}
	if oc.used {
		extra = append(extra, "Input: OpenCorpora's dictionary, version "+oc.version+", revision "+oc.revision+" ("+openCorporaDownloads+
			fmt.Sprintf("; %s, %d bytes, sha256 %s", filepath.Base(c.openCorpora), oc.size, oc.sha256)+
			"), its licence statement as read at pin time: \""+oc.statement+"\"")
	}
	if err := writePack(filepath.Join(c.out, idForms), m, map[string][]byte{
		lemmaforms.FileGz: gz.Bytes(),
		"LICENSE":         []byte(licence),
		"ATTRIBUTION.md":  []byte(attribution(m, extra...)),
	}); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(c.out, "REPORT-forms.md"), []byte(report), 0o644)
}

// formsManifest is ru-forms' manifest.
func formsManifest(version string, words manifest, oc ocResult) manifest {
	name, credit := "Russian word forms (OpenRussian)", words.Attribution
	notice := "Russian word forms with their lemma, part of speech and grammemes, the index that leads an inflected word to its " +
		"dictionary form. The forms come from the declension and conjugation tables of [OpenRussian](" + openRussianURL + ")'s " +
		"published export ([" + exportURL + "](" + exportURL + ")), shared under [CC BY-SA 4.0](" + bySA4URI + ")"
	if oc.used {
		name = "Russian word forms (OpenRussian, OpenCorpora)"
		credit += "; OpenCorpora (" + openCorporaURL + "), dictionary revision " + oc.revision + ", CC BY-SA 3.0 (" + bySA3URI + ")"
		notice += ", and from the dictionary of [OpenCorpora](" + openCorporaURL + ") (revision " + oc.revision + "), shared under " +
			"[CC BY-SA 3.0](" + bySA3URI + ") and adapted here under CC BY-SA 4.0"
	}
	notice += ". qinqin wrote the grammemes of the OpenRussian forms in OpenCorpora's names and joined the sources automatically; " +
		"it holds no meanings."
	return manifest{ID: idForms, Name: name, Version: version, Type: lemmaforms.Type, Language: "ru",
		License: "CC BY-SA 4.0", Attribution: credit, Notice: notice, Format: lemmaforms.Format}
}

// formsReport is REPORT-forms.md.
func formsReport(version string, words manifest, st formStats, oc ocResult, scanned lemmaforms.Stats) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Russian form index %s\n\n", version)
	fmt.Fprintf(&b, "## From ru-words %s\n\n", words.Version)
	fmt.Fprintf(&b, "- words: %d; form rows: %d (of them the word itself, where no table cell gives it: %d)\n", st.words, st.rows, st.lemmaRows)
	for _, reason := range slices.Sorted(maps.Keys(st.skipped)) {
		fmt.Fprintf(&b, "- left out, %s: %d (%s)\n", reason, st.skipped[reason], strings.Join(st.skippedExamples[reason], ", "))
	}
	b.WriteString("\n## OpenCorpora\n\n")
	switch {
	case oc.statement == "":
		b.WriteString("- not read (no --opencorpora): the pack holds OpenRussian's forms alone\n")
	case !oc.used:
		fmt.Fprintf(&b, "- **left out**: the licence statement does not read CC BY-SA 3.0 (ruling R0.2: the pack holds OpenRussian's forms alone); it reads: \"%s\"\n", oc.statement)
	default:
		fmt.Fprintf(&b, "- dictionary version %s, revision %s (%d bytes, sha256 %s); licence statement: \"%s\"\n", oc.version, oc.revision, oc.size, oc.sha256, oc.statement)
		fmt.Fprintf(&b, "- lemmas read: %d; linked to another lemma (forms filed under it): %d; links read: %d\n", oc.lemmas, oc.linked, oc.links)
		fmt.Fprintf(&b, "- form rows added: %d; rows OpenRussian gives already (form, lemma and part of speech): %d\n", oc.rows, oc.known)
		for _, reason := range slices.Sorted(maps.Keys(oc.skipped)) {
			fmt.Fprintf(&b, "- left out, %s: %d (%s)\n", reason, oc.skipped[reason], strings.Join(oc.skippedExamples[reason], ", "))
		}
	}
	fmt.Fprintf(&b, "\n## ru-forms\n\n- %d lines, %d lemmas, %d grammeme lists\n", scanned.Rows, scanned.Lemmas, scanned.TagSets)
	return b.String()
}

// fileHash is the size and hex SHA-256 of the file at path.
func fileHash(path string) (int64, string, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, "", err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	return n, hex.EncodeToString(h.Sum(nil)), err
}
