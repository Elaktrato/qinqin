package main

import (
	"bufio"
	_ "embed"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"qinqin/tools/internal/packkit"
)

const handedictURL = "https://handedict.zydeo.net/"

// handedictLabelsTSV labels the glosses that leave a vulgar word unmarked
// (#799): traditional, simplified, pinyin, gloss, label.
//
//go:embed handedict-labels.tsv
var handedictLabelsTSV string

// glossLabel is one line of handedict-labels.tsv.
type glossLabel struct {
	entry, gloss, label string // entry: "trad simp [pinyin]"
}

// parseGlossLabels reads handedict-labels.tsv.
func parseGlossLabels(tsv string) ([]glossLabel, error) {
	var out []glossLabel
	for i, line := range strings.Split(tsv, "\n") {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 5 || slices.Contains(f, "") {
			return nil, fmt.Errorf("handedict-labels.tsv line %d: want traditional, simplified, pinyin, gloss and label", i+1)
		}
		out = append(out, glossLabel{entry: f[0] + " " + f[1] + " [" + f[2] + "]", gloss: f[3], label: f[4]})
	}
	return out, nil
}

// applyLabels appends each label of labels whose entry line is m's (a
// cedictLine match) to its gloss, and marks it used.
func applyLabels(m []string, labels []glossLabel, used []bool) string {
	entry := m[1] + " " + m[2] + " [" + m[3] + "]"
	glosses := strings.Split(m[4], "/")
	for i, l := range labels {
		if l.entry != entry {
			continue
		}
		for j, g := range glosses {
			if g == l.gloss {
				glosses[j] = g + " (" + l.label + ")"
				used[i] = true
			}
		}
	}
	return entry + " /" + strings.Join(glosses, "/") + "/"
}

// cedictLine is the entry line the cedict importer accepts
// (server/internal/dict/cedict.go): traditional simplified [pinyin]
// /gloss/gloss/…/, exactly. A test checks the output against its parser.
var cedictLine = regexp.MustCompile(`^(\S+) (\S+) \[([^\]]+)\] /(.*)/$`)

// looseLine is an entry line with other white space between its parts,
// rewritten to cedictLine's shape.
var looseLine = regexp.MustCompile(`^(\S+)\s+(\S+)\s+\[([^\]]+)\]\s*/(.*)/$`)

// ccLicenceURL and ccLicenceText find a Creative Commons licence in a
// header line: by its URL (creativecommons.org/licenses/by-sa/2.0/de/) or
// by its name (Creative Commons Attribution-ShareAlike 2.0 Germany).
// ccLicenceURL finds any licence-shaped path; ccHost then checks that its host
// is Creative Commons' own.
var (
	ccLicenceURL  = regexp.MustCompile(`(?i)(?:https?://)?([a-z0-9.-]+)/licenses/([a-z-]+)/([0-9]\.[0-9])(?:/([a-z]{2})\b)?`)
	ccLicenceText = regexp.MustCompile(`(?i)creative\s+commons\s+(?:licen[cs]e\s+)?(attribution(?:[-\s]+(?:non-?commercial|share[-\s]?alike|no[-\s]?deriv(?:ative)?s))*)\s+([0-9]\.[0-9])(?:\s+(germany|deutschland|unported|generic|international))?`)
	headerDate    = regexp.MustCompile(`(?i)\bdate\s*[=:]\s*([0-9]{4}-[0-9]{2}-[0-9]{2})`)
)

// ccHost reports whether host is creativecommons.org (with or without www).
func ccHost(host string) bool {
	h := strings.ToLower(host)
	return h == "creativecommons.org" || h == "www.creativecommons.org"
}

// ccLicence is a Creative Commons licence as the file header names it.
type ccLicence struct {
	code, version, jurisdiction string // by-sa, 2.0, de
}

// id is the licence's name as the other dictionary manifests write it, e.g.
// CC BY-SA 2.0 DE.
func (l ccLicence) id() string {
	s := "CC " + strings.ToUpper(l.code) + " " + l.version
	if l.jurisdiction != "" {
		s += " " + strings.ToUpper(l.jurisdiction)
	}
	return s
}

func (l ccLicence) url() string {
	u := "https://creativecommons.org/licenses/" + l.code + "/" + l.version + "/"
	if l.jurisdiction != "" {
		u += l.jurisdiction + "/"
	}
	return u
}

// licenceOf reads the Creative Commons licence the header lines name. It
// fails when they name none, name several, or name one that is not BY-SA.
func licenceOf(header []string) (ccLicence, string, error) {
	var (
		found []ccLicence
		lines []string
	)
	for _, line := range header {
		var ls []ccLicence
		for _, m := range ccLicenceURL.FindAllStringSubmatch(line, -1) {
			if ccHost(m[1]) {
				ls = append(ls, ccLicence{strings.ToLower(m[2]), m[3], strings.ToLower(m[4])})
			}
		}
		if len(ls) == 0 {
			for _, m := range ccLicenceText.FindAllStringSubmatch(line, -1) {
				ls = append(ls, textLicence(m[1], m[2], m[3]))
			}
		}
		if len(ls) > 0 {
			lines = append(lines, line)
			found = append(found, ls...)
		}
	}
	if len(found) == 0 {
		return ccLicence{}, "", fmt.Errorf("the file header names no Creative Commons licence (header: %q)", header)
	}
	l := found[0]
	for _, o := range found[1:] {
		if o != l {
			return ccLicence{}, "", fmt.Errorf("the file header names two licences, %s and %s", l.id(), o.id())
		}
	}
	if l.code != "by-sa" {
		return ccLicence{}, "", fmt.Errorf("the file header names %s, not a Creative Commons BY-SA licence", l.id())
	}
	return l, strings.Join(lines, "\n"), nil
}

// textLicence maps a licence name to its code: "Attribution-ShareAlike"
// is by-sa, "Germany" de.
func textLicence(name, version, juris string) ccLicence {
	n := strings.ToLower(name)
	code := "by"
	if strings.Contains(n, "commercial") {
		code += "-nc"
	}
	if strings.Contains(n, "deriv") {
		code += "-nd"
	}
	if strings.Contains(n, "share") {
		code += "-sa"
	}
	j := ""
	switch strings.ToLower(juris) {
	case "germany", "deutschland":
		j = "de"
	}
	return ccLicence{code, version, j}
}

// handedictStats counts what normaliseHanDeDict kept and dropped.
type handedictStats struct {
	lines, kept, rewritten     int
	labelled                   int      // handedict-labels.tsv lines applied
	unlabelled                 []string // its lines that found no gloss, for the report
	notEntry, noGloss, notUTF8 int
	dropped                    []string // the first dropped lines, for the report
	header                     []string // the comment lines before the first entry
}

const maxReported = 20

// normaliseHanDeDict copies the CC-CEDICT lines of r to w in the shape the
// cedict importer reads: a byte-order mark, carriage returns and trailing
// white space removed, other white space between the parts of an entry
// made single spaces; blank lines are left out, comment lines kept. A line
// the importer would reject (not an entry line, no gloss) or that is not
// UTF-8 is dropped and counted.
func normaliseHanDeDict(r io.Reader, w io.Writer, labels []glossLabel) (handedictStats, error) {
	var st handedictStats
	used := make([]bool, len(labels))
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 1<<16), 1<<20)
	inHeader := true
	drop := func(line string, n *int) {
		*n++
		if len(st.dropped) < maxReported {
			st.dropped = append(st.dropped, fmt.Sprintf("line %d: %q", st.lines, line))
		}
	}
	for sc.Scan() {
		st.lines++
		line := sc.Text()
		if st.lines == 1 {
			line = strings.TrimPrefix(line, "\ufeff")
		}
		line = strings.TrimRight(line, " \t\r")
		trimmed := strings.TrimSpace(line)
		if !utf8.ValidString(line) {
			drop(line, &st.notUTF8)
			continue
		}
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "#") {
			if inHeader {
				st.header = append(st.header, trimmed)
			}
			if _, err := fmt.Fprintln(w, line); err != nil {
				return st, err
			}
			continue
		}
		inHeader = false
		out := line
		if !cedictLine.MatchString(out) {
			m := looseLine.FindStringSubmatch(trimmed)
			if m == nil {
				drop(line, &st.notEntry)
				continue
			}
			out = m[1] + " " + m[2] + " [" + strings.Join(strings.Fields(m[3]), " ") + "] /" + m[4] + "/"
			if !cedictLine.MatchString(out) {
				drop(line, &st.notEntry)
				continue
			}
			st.rewritten++
		}
		if !hasGloss(cedictLine.FindStringSubmatch(out)[4]) {
			drop(line, &st.noGloss)
			continue
		}
		if len(labels) > 0 {
			out = applyLabels(cedictLine.FindStringSubmatch(out), labels, used)
		}
		if _, err := fmt.Fprintln(w, out); err != nil {
			return st, err
		}
		st.kept++
	}
	if err := sc.Err(); err != nil {
		return st, err
	}
	if st.kept == 0 {
		return st, fmt.Errorf("no entry line in %d lines", st.lines)
	}
	for i, u := range used {
		if !u {
			st.unlabelled = append(st.unlabelled, fmt.Sprintf("%s: %q", labels[i].entry, labels[i].gloss))
			continue
		}
		st.labelled++
	}
	return st, nil
}

// hasGloss is the importer's rule: at least one non-empty gloss between
// the slashes.
func hasGloss(glosses string) bool {
	for g := range strings.SplitSeq(glosses, "/") {
		if g != "" {
			return true
		}
	}
	return false
}

// buildHanDeDict writes the handedict pack of the HanDeDict file src into
// dir. version is the download date, used when the header states no date.
func buildHanDeDict(src, version, dir string, out io.Writer) error {
	in, err := openSource(src, true)
	if err != nil {
		return err
	}
	defer in.Close()
	labels, err := parseGlossLabels(handedictLabelsTSV)
	if err != nil {
		return err
	}
	gz := newGzipWriter()
	st, err := normaliseHanDeDict(in, gz, labels)
	if err != nil {
		return fmt.Errorf("handedict: %s: %w", src, err)
	}
	data, err := gz.bytes()
	if err != nil {
		return err
	}
	lic, statement, err := licenceOf(st.header)
	if err != nil {
		return fmt.Errorf("handedict: %s: %w", src, err)
	}
	dated := ""
	for _, h := range st.header {
		if m := headerDate.FindStringSubmatch(h); m != nil {
			dated = m[1]
			break
		}
	}
	switch {
	case dated != "":
		version = dated
	case version == "":
		return fmt.Errorf("handedict: %s: the header states no date; give the download date with --version", src)
	}
	if _, err := time.Parse(time.DateOnly, version); err != nil {
		return fmt.Errorf("handedict: version %q is not YYYY-MM-DD", version)
	}
	report := handedictReport(st, lic, version, dated != "")
	m := packkit.Manifest{
		ID:            "handedict",
		Name:          "HanDeDict",
		Version:       version,
		Type:          "dictionary",
		Language:      "zh",
		GlossLanguage: "de",
		License:       lic.id(),
		Attribution:   "HanDeDict, " + handedictURL,
		Format:        "cedict",
	}
	licence := fmt.Sprintf("HanDeDict is licensed under the Creative Commons licence %s:\n%s\n\nThe licence text: %slegalcode\n\nAs the file header states it:\n\n%s\n",
		lic.id(), lic.url(), lic.url(), statement)
	attribution := fmt.Sprintf(`# HanDeDict

Chinese–German dictionary, © the HanDeDict contributors, licensed under %[1]s (%[2]s).

Upstream: %[3]s (version %[4]s)

Changed: normalised to the CC-CEDICT line format the cedict importer reads (white space, line ends, byte-order
mark); %[5]d lines it would reject (not an entry line, no meaning, not UTF-8) are left out; %[6]d glosses that leave a
vulgar word unmarked get HanDeDict's own label "(vulg)" (handedict-labels.tsv). The entries are otherwise unchanged. Built by server/tools/glosspacks.

See LICENSE in this directory for the licence.
`, lic.id(), lic.url(), handedictURL, version, st.notEntry+st.noGloss+st.notUTF8, st.labelled)
	if err := writePack(dir, packFiles{
		manifest: m, license: licence, attribution: attribution, report: report,
		dataName: "dictionary.txt.gz", data: data,
	}); err != nil {
		return err
	}
	_, err = io.WriteString(out, report)
	return err
}

func handedictReport(st handedictStats, lic ccLicence, version string, dated bool) string {
	from := "the --version flag (the header states no date)"
	if dated {
		from = "the file header"
	}
	var b strings.Builder
	fmt.Fprintf(&b, `# HanDeDict: build report

- Licence (read from the file header): %s, %s
- Version: %s, from %s
- Lines: %d read, %d entries kept (%d rewritten to single spaces)
- Dropped: %d not entry lines, %d without a meaning, %d not UTF-8
- Labelled: %d glosses (handedict-labels.tsv)
`, lic.id(), lic.url(), version, from, st.lines, st.kept, st.rewritten, st.notEntry, st.noGloss, st.notUTF8, st.labelled)
	if len(st.unlabelled) > 0 {
		fmt.Fprintf(&b, "\nhandedict-labels.tsv lines that found no gloss (upstream changed them: read and update the file):\n\n")
		for _, d := range st.unlabelled {
			fmt.Fprintf(&b, "- %s\n", d)
		}
	}
	if len(st.dropped) > 0 {
		fmt.Fprintf(&b, "\nThe first dropped lines:\n\n")
		for _, d := range st.dropped {
			fmt.Fprintf(&b, "- %s\n", d)
		}
	}
	return b.String()
}
