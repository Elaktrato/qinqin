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
	"qinqin/tools/internal/packkit"
)

// The forms command (#716) writes ru-forms, the Russian form index: every
// inflected form of the words packs' words with its lemma, part of speech and
// grammemes (docs/contracts/lemma/README.md, "Form index packs"), read from
// the tables a build wrote (ru-words, and ru-words-wiktionary when given:
// the words ru-words lacks, #717); with --opencorpora, OpenCorpora's
// dictionary adds its forms (opencorpora.go), when its licence statement
// reads CC BY-SA (the R0.2 ruling in docs/sources.md). --opencorpora also
// takes pymorphy3-dicts-ru's source archive (a .tar.gz, pymorphy.go), the
// same dictionary as pymorphy compiled it, whose README states the licence.

const idForms = "ru-forms"

// formsConfig is the forms command's flags.
type formsConfig struct {
	words                                       stringList
	openCorpora, statement, bySA3, version, out string
}

// stringList is a flag that may be given several times.
type stringList []string

func (l *stringList) String() string     { return strings.Join(*l, ",") }
func (l *stringList) Set(s string) error { *l = append(*l, s); return nil }

const formsUsage = `  go run ./tools/russianpacks forms --words <ru-words dir> [--words <ru-words-wiktionary dir>] --version <version> --out <dir>
      [--opencorpora <dict.opcorpora.xml[.zip|.bz2]> --opencorpora-statement <page> --by-sa-3 <legal code>]
      [--opencorpora <pymorphy3-dicts-ru-<version>.tar.gz> --by-sa-3 <legal code>]`

func runForms(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("forms", flag.ContinueOnError)
	fs.SetOutput(out)
	var c formsConfig
	fs.Var(&c.words, "words", "a words pack a build wrote: ru-words, then ru-words-wiktionary if built (repeat the flag)")
	fs.StringVar(&c.openCorpora, "opencorpora", "", "OpenCorpora's dictionary export (optional)")
	fs.StringVar(&c.statement, "opencorpora-statement", "", "OpenCorpora's downloads page as read at pin time (its licence statement)")
	fs.StringVar(&c.bySA3, "by-sa-3", "", "the CC BY-SA 3.0 legal code, for the pack's LICENSE when OpenCorpora is in it")
	fs.StringVar(&c.version, "version", "", "the pack's version (the OpenCorpora revision is appended)")
	fs.StringVar(&c.out, "out", "", "the directory to write ru-forms into")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 || len(c.words) == 0 || c.version == "" || c.out == "" {
		return fmt.Errorf("forms needs --words, --version and --out\n%s", formsUsage)
	}
	if c.openCorpora != "" && (c.bySA3 == "" || (c.statement == "") != isPymorphy(c.openCorpora)) {
		return fmt.Errorf("--opencorpora needs --by-sa-3, and --opencorpora-statement unless it is pymorphy3-dicts-ru's .tar.gz\n%s", formsUsage)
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
	ocCaseTags   = map[string]string{"nominative": "nomn", "genitive": "gent", "dative": "datv", "accusative": "accs", "instrumental": "ablt", "prepositional": "loct"}
	ocGenderTags = map[string]string{"masculine": "masc", "feminine": "femn", "neuter": "neut"}
	ocPersonTags = map[string][2]string{"1s": {"1per", "sing"}, "2s": {"2per", "sing"}, "3s": {"3per", "sing"}, "1p": {"1per", "plur"}, "2p": {"2per", "plur"}, "3p": {"3per", "plur"}}
	ocPOSTags    = map[string]string{posNoun: "NOUN", posVerb: "INFN", posAdjective: "ADJF"}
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
					cells(d[num.name], c.name, "NOUN", ocCaseTags[c.name], num.tag)
				}
			}
		default:
			for _, g := range genderColumns {
				col := d[g.name]
				gender, number := []string{ocGenderTags[g.name], "sing"}, []string{"plur"}
				if g.name == "plural" {
					gender = nil
				} else {
					number = nil
				}
				for _, c := range cases {
					cells(col, c.name, append(append([]string{"ADJF", ocCaseTags[c.name]}, gender...), number...)...)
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
				cells(c[tense.name], p.name, "VERB", tense.tag, ocPersonTags[p.name][0], ocPersonTags[p.name][1])
			}
		}
		for _, g := range genderColumns {
			if g.name == "plural" {
				cells(c["past"], g.name, "VERB", "past", "plur")
			} else {
				cells(c["past"], g.name, "VERB", "past", ocGenderTags[g.name], "sing")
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
		if t := ocPOSTags[pos]; t != "" {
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

// wordsPack is one words pack the forms are read from: ru-words, or
// ru-words-wiktionary (#717), whose words ru-words lacks.
type wordsPack struct {
	m     packkit.Manifest
	lines []dictLine
	st    formStats
}

// readWordsPack reads a words pack's manifest and dictionary.json.
func readWordsPack(dir string) (wordsPack, error) {
	var p wordsPack
	b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return p, err
	}
	if err := json.Unmarshal(b, &p.m); err != nil || p.m.ID != idWords && p.m.ID != idWordsWikt {
		return p, fmt.Errorf("%s: not the %s or %s pack (%v)", dir, idWords, idWordsWikt, err)
	}
	b, err = os.ReadFile(filepath.Join(dir, "dictionary.json"))
	if err != nil {
		return p, err
	}
	var f struct{ Entries []dictLine }
	if err := json.Unmarshal(b, &f); err != nil {
		return p, fmt.Errorf("%s/dictionary.json: %w", dir, err)
	}
	p.lines = f.Entries
	p.st = formStats{skipped: map[string]int{}, skippedExamples: map[string][]string{}}
	return p, nil
}

// buildForms writes ru-forms into c.out and its report.
func buildForms(c formsConfig, out io.Writer) error {
	var packs []*wordsPack
	for _, dir := range c.words {
		p, err := readWordsPack(dir)
		if err != nil {
			return err
		}
		packs = append(packs, &p)
	}
	var buf bytes.Buffer
	seen := map[string]bool{} // form, lemma, part of speech of the words packs' rows
	for _, p := range packs {
		for _, l := range p.lines {
			p.st.words++
			for _, r := range wordForms(l, &p.st) {
				if line := r.line(); seen[line] {
					continue // the same line twice (two packs' words of one lemma and part of speech)
				} else {
					seen[line] = true
				}
				seen[r.form+"\t"+r.lemma+"\t"+r.pos] = true
				buf.WriteString(r.line())
				p.st.rows++
			}
		}
	}

	oc := ocResult{}
	version := c.version
	if c.openCorpora != "" {
		var (
			pm        *pmPackage
			statement string
			ok        bool
			err       error
		)
		if isPymorphy(c.openCorpora) {
			if pm, err = readPymorphyPackage(c.openCorpora); err != nil {
				return err
			}
			statement, ok = readPymorphyStatement(pm)
			oc.via = filepath.Base(c.openCorpora)
		} else if statement, ok, err = readStatement(c.statement); err != nil {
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
			add := func(r formRow) {
				if seen[r.form+"\t"+r.lemma+"\t"+r.pos] {
					oc.known++
					return
				}
				buf.WriteString(r.line())
				oc.rows++
			}
			if pm != nil {
				err = readPymorphy(pm, &oc, add)
			} else {
				err = readOpenCorpora(c.openCorpora, &oc, add)
			}
			if err != nil {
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

	report := formsReport(version, packs, oc, scanned)
	fmt.Fprint(out, report)
	m := formsManifest(version, packs, oc)
	var from []string
	for _, p := range packs {
		from = append(from, "the "+p.m.ID+" pack's tables ("+p.m.Attribution+")")
	}
	if oc.used {
		from = append(from, "OpenCorpora's dictionary ("+openCorporaURL+")")
	}
	licence := bySALicence("the Russian word forms in this directory (forms.tsv.gz), from " + strings.Join(from, " and from ") + ".")
	if oc.used {
		licence += "\n\n---\n\nOpenCorpora's dictionary is shared under Creative Commons Attribution-ShareAlike 3.0; this pack adapts it " +
			"under CC BY-SA 4.0 as that licence's section 4(b) allows. Its legal code, verbatim:\n\n" + oc.legalCode
	}
	extra := []string{fmt.Sprintf("%d forms of %d lemmas (%d grammeme lists)", scanned.Rows, scanned.Lemmas, scanned.TagSets)}
	for _, p := range packs {
		extra = append(extra, "Input: the "+p.m.ID+" pack "+p.m.Version+" (its tables; "+p.m.Attribution+")")
	}
	if oc.used {
		from := openCorporaDownloads
		if oc.via != "" {
			from = "as compiled by pymorphy3-dicts-ru, " + pymorphyPyPI
		}
		extra = append(extra, "Input: OpenCorpora's dictionary, version "+oc.version+", revision "+oc.revision+" ("+from+
			fmt.Sprintf("; %s, %d bytes, sha256 %s", filepath.Base(c.openCorpora), oc.size, oc.sha256)+
			"), its licence statement as read at pin time: \""+oc.statement+"\"")
	}
	if err := packkit.WritePack(filepath.Join(c.out, idForms), m, map[string][]byte{
		lemmaforms.FileGz: gz.Bytes(),
		"LICENSE":         []byte(licence),
		"ATTRIBUTION.md":  []byte(attribution(m, extra...)),
	}); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(c.out, "REPORT-forms.md"), []byte(report), 0o644)
}

// formsManifest is ru-forms' manifest.
func formsManifest(version string, packs []*wordsPack, oc ocResult) packkit.Manifest {
	var credits []string
	tables := "the declension and conjugation tables of [OpenRussian](" + openRussianURL + ")'s published export ([" + exportURL +
		"](" + exportURL + ")), shared under [CC BY-SA 4.0](" + bySA4URI + ")"
	for _, p := range packs {
		credits = append(credits, p.m.Attribution)
		if p.m.ID == idWordsWikt {
			tables += ", the tables of Russian words it lacks from " + wiktLink("en") + " and " + wiktLink("de") +
				" (via [kaikki.org](https://kaikki.org)), shared under [CC BY-SA 4.0](" + bySA4URI + ")"
		}
	}
	notice := "Russian word forms with their lemma, part of speech and grammemes, the index that leads an inflected word to its " +
		"dictionary form. The forms come from " + tables
	if oc.used {
		credits = append(credits, "OpenCorpora ("+openCorporaURL+"), dictionary revision "+oc.revision+", CC BY-SA 3.0 ("+bySA3URI+")")
		notice += ", and from the dictionary of [OpenCorpora](" + openCorporaURL + ") (revision " + oc.revision + "), shared under " +
			"[CC BY-SA 3.0](" + bySA3URI + ") and adapted here under CC BY-SA 4.0"
	}
	notice += ". qinqin wrote the grammemes of the tables' forms in OpenCorpora's names and joined the sources automatically; " +
		"it holds no meanings."
	return packkit.Manifest{ID: idForms, Name: "Russian word forms", Version: version, Type: lemmaforms.Type, Language: "ru",
		License: "CC BY-SA 4.0", Attribution: strings.Join(credits, "; "), Notice: notice, Format: lemmaforms.Format}
}

// formsReport is REPORT-forms.md.
func formsReport(version string, packs []*wordsPack, oc ocResult, scanned lemmaforms.Stats) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Russian form index %s\n\n", version)
	for _, p := range packs {
		st := p.st
		fmt.Fprintf(&b, "## From %s %s\n\n", p.m.ID, p.m.Version)
		fmt.Fprintf(&b, "- words: %d; form rows: %d (of them the word itself, where no table cell gives it: %d)\n", st.words, st.rows, st.lemmaRows)
		for _, reason := range slices.Sorted(maps.Keys(st.skipped)) {
			fmt.Fprintf(&b, "- left out, %s: %d (%s)\n", reason, st.skipped[reason], strings.Join(st.skippedExamples[reason], ", "))
		}
		b.WriteString("\n")
	}
	b.WriteString("## OpenCorpora\n\n")
	switch {
	case oc.statement == "":
		b.WriteString("- not read (no --opencorpora): the pack holds the words packs' forms alone\n")
	case !oc.used:
		fmt.Fprintf(&b, "- **left out**: the licence statement does not read CC BY-SA 3.0 (ruling R0.2: the pack holds the words packs' forms alone); it reads: \"%s\"\n", oc.statement)
	default:
		fmt.Fprintf(&b, "- dictionary version %s, revision %s (%d bytes, sha256 %s); licence statement: \"%s\"\n", oc.version, oc.revision, oc.size, oc.sha256, oc.statement)
		if oc.via != "" {
			fmt.Fprintf(&b, "- read from %s (%s), the dictionary as pymorphy compiled it: its joined lemmas split again where a form's lemma grammemes change\n", oc.via, pymorphyPyPI)
		}
		fmt.Fprintf(&b, "- lemmas read: %d; linked to another lemma (forms filed under it): %d; links read: %d\n", oc.lemmas, oc.linked, oc.links)
		fmt.Fprintf(&b, "- form rows added: %d; rows the words packs give already (form, lemma and part of speech): %d\n", oc.rows, oc.known)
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
