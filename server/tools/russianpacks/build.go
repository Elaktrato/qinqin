package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"qinqin/tools/internal/packkit"
)

type buildConfig struct {
	openRussian, version, out, pin, overrides string
	enWiktionary, deWiktionary                string // the Wiktionary extracts (#717), optional
}

// pinFile is pin.json: the export's repository, commit, date and file hashes.
type pinFile struct {
	Repository string            `json:"repository"`
	Commit     string            `json:"commit"`
	ExportDate string            `json:"exportDate"`
	Licence    string            `json:"licence"`
	Files      map[string]string `json:"files"`
}

// checkPin reads the pin and checks every file it names in dir against its SHA-256.
func checkPin(path, dir string) (pinFile, error) {
	var p pinFile
	b, err := os.ReadFile(path)
	if err != nil {
		return p, err
	}
	if err := json.Unmarshal(b, &p); err != nil {
		return p, fmt.Errorf("%s: %w", path, err)
	}
	if p.Commit == "" || p.ExportDate == "" || p.Licence != "CC BY-SA 4.0" || len(p.Files) == 0 {
		return p, fmt.Errorf("%s: needs the commit, the export date, the licence CC BY-SA 4.0 and the file hashes", path)
	}
	for _, name := range slices.Sorted(maps.Keys(p.Files)) {
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			return p, err
		}
		h := sha256.New()
		_, err = io.Copy(h, f)
		f.Close()
		if err != nil {
			return p, err
		}
		if got := hex.EncodeToString(h.Sum(nil)); got != p.Files[name] {
			return p, fmt.Errorf("%s: sha256 %s, the pin says %s: clone %s at %s", name, got, p.Files[name], p.Repository, p.Commit)
		}
	}
	return p, nil
}

func build(c buildConfig, out io.Writer) error {
	pin, err := checkPin(c.pin, c.openRussian)
	if err != nil {
		return err
	}
	rows, rs, err := readExport(c.openRussian)
	if err != nil {
		return err
	}
	ov, err := readOverrides(c.overrides)
	if err != nil {
		return err
	}
	st := buildStats{skipped: map[string]int{}, skippedExamples: map[string][]string{}}
	words := readWords(rows, ov, &st)
	wk, err := newWikt(c, ov)
	if err != nil {
		return err
	}
	if wk != nil {
		wk.fillStress(words, ov)
	}
	lines := dictionary(words, &st)
	aspectFix, err := readAspectOverrides(aspectOverridesTSV)
	if err != nil {
		return err
	}
	st.aspects = aspectFix.apply(lines)
	first, err := readHomographOrder(homographOrderTSV)
	if err != nil {
		return err
	}
	var hs homographStats
	lines = orderHomographs(lines, first, &hs)
	var en, de meaningStats
	enLines := meanings(words, "translations_en", &en)
	deLines := meanings(words, "translations_de", &de)
	src := source{commit: pin.Commit, exportDate: pin.ExportDate}

	gov, err := readGlossOverrides(glossOverridesTSV)
	if err != nil {
		return err
	}
	enLines = gov.apply(idMeaningEN, enLines)
	deLines = gov.apply(idMeaningDE, deLines)
	report := strings.Replace(buildReport(c, pin, rs, st, en, de), "\n## "+idMeaningEN, homographReport(hs)+"\n## "+idMeaningEN, 1)
	if wk != nil {
		if err := wk.prepare(words, map[string][]glossLine{"en": enLines, "de": deLines}); err != nil {
			return err
		}
		report += wk.report()
		wk.reviewed = map[string]bool{}
		for _, p := range pairs {
			wk.lines[p.gloss] = gov.apply(p.wikt, wk.lines[p.gloss])
			wk.reviewed[p.wikt] = gov.count(p.wikt) > 0
		}
	}
	// The review's meanings for words with none: only where no Wiktionary pack gives one.
	keys := map[string]bool{}
	for _, l := range lines {
		keys[l.Key] = true
	}
	for _, p := range pairs {
		fromWikt := map[string]bool{}
		if wk != nil {
			for _, l := range wk.lines[p.gloss] {
				fromWikt[l.Key] = true
			}
		}
		known := func(k string) bool { return keys[k] && !fromWikt[k] }
		if p.gloss == "en" {
			enLines = gov.addMissing(idMeaningEN, enLines, known)
		} else {
			deLines = gov.addMissing(idMeaningDE, deLines, known)
		}
	}
	if err := gov.check(); err != nil {
		return err
	}
	report += "\n## Meaning corrections\n\n" + gov.report()
	fmt.Fprint(out, report)
	if err := os.MkdirAll(c.out, 0o755); err != nil {
		return err
	}
	inputs := "Input: " + pin.Repository + " at commit " + pin.Commit + " (export of " + pin.ExportDate + "), every file checked against its SHA-256 in server/tools/russianpacks/pin.json"
	wm := wordsManifest(c.version, src, st.overrides > 0)
	wordsNotes := []string{inputs, fmt.Sprintf("%d words; stress corrections from the teacher review: %d (server/tools/russianpacks/stress-overrides.tsv)", st.words, st.overrides)}
	if wk != nil {
		wm = wk.withStressCredit(wm)
		wordsNotes = append(wordsNotes, wk.inputs()...)
	}
	data, err := packkit.EntriesFile(lines)
	if err != nil {
		return err
	}
	if err := packkit.WritePack(filepath.Join(c.out, idWords), wm, map[string][]byte{
		"dictionary.json": data,
		"LICENSE":         []byte(bySALicence("the Russian words, stress marks, grammar and inflection tables in this directory (dictionary.json), from OpenRussian's export (" + exportURL + ").")),
		"ATTRIBUTION.md":  []byte(attribution(wm, wordsNotes...)),
	}); err != nil {
		return err
	}
	for _, p := range []struct {
		id, gloss, language string
		lines               []glossLine
		st                  meaningStats
	}{
		{idMeaningEN, "en", "English", enLines, en},
		{idMeaningDE, "de", "German", deLines, de},
	} {
		m := meaningManifest(p.id, p.gloss, p.language, c.version, src)
		if gov.count(p.id) > 0 {
			m.Notice = reviewedNotice(m.Notice)
		}
		data, err := packkit.EntriesFile(p.lines)
		if err != nil {
			return err
		}
		if err := packkit.WritePack(filepath.Join(c.out, p.id), m, map[string][]byte{
			"glosses.json":   data,
			"LICENSE":        []byte(bySALicence("the " + p.language + " meanings of Russian words in this directory (glosses.json), from OpenRussian's export (" + exportURL + ").")),
			"ATTRIBUTION.md": []byte(attribution(m, inputs, fmt.Sprintf("%d words with %d senses", p.st.words, p.st.senses))),
		}); err != nil {
			return err
		}
	}
	if wk != nil {
		if err := wk.write(c); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(c.out, "REPORT.md"), []byte(report), 0o644)
}

// buildReport is REPORT.md: what was read, written and left out.
func buildReport(c buildConfig, pin pinFile, rs readStats, st buildStats, en, de meaningStats) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Russian packs %s\n\n", c.version)
	fmt.Fprintf(&b, "OpenRussian export %s at %s (%s).\n\n", pin.Repository, short(pin.Commit), pin.ExportDate)
	b.WriteString("## Read\n\n")
	for _, f := range sourceFiles {
		fmt.Fprintf(&b, "- %s: %d lines\n", f.name, rs.lines[f.pos])
	}
	fmt.Fprintf(&b, "- lines with more fields than the header (joined into the last): %d; with fewer: %d\n", rs.extraTabs, rs.shortLines)
	b.WriteString("\n## ru-words\n\n")
	fmt.Fprintf(&b, "- words: %d (a second line with a key already taken: %d, its meanings kept)\n", st.words, st.duplicates)
	for _, reason := range slices.Sorted(maps.Keys(st.skipped)) {
		fmt.Fprintf(&b, "- left out, %s: %d (%s)\n", reason, st.skipped[reason], strings.Join(st.skippedExamples[reason], ", "))
	}
	s := st.stress
	fmt.Fprintf(&b, "- stress marks written: %d; words with two or more marks: %d; words of several vowels with no mark and no ё: %d\n", s.marks, s.twoMarks, s.unmarked)
	fmt.Fprintf(&b, "- marks dropped: on ё %d, on a one-vowel word %d, after no vowel %d\n", s.yoDropped, s.oneVowel, s.stray)
	fmt.Fprintf(&b, "- ё put back from the bare form: %d; bare and accented forms disagreeing (left unmarked): %d; letter case taken from the accented form: %d\n", s.yoRestored, s.conflicts, s.caseFromAcc)
	fmt.Fprintf(&b, "- stress corrections from the teacher review: %d\n", st.overrides)
	fmt.Fprintf(&b, "- part-of-speech corrections from the teacher review: %d (pos-overrides.tsv)\n", st.posOverrides)
	b.WriteString(st.aspects.report())
	t := st.tables
	fmt.Fprintf(&b, "- tables: %d declensions, %d conjugations, %d comparisons\n", t.declensions, t.conjugations, t.comparisons)
	fmt.Fprintf(&b, "- forms left out: rare (*) %d, not Russian letters %d (%s); columns or tenses left out for an empty cell: %d\n",
		t.rareForms, t.badForms, strings.Join(t.badExamples, ", "), t.partialColumns)
	for _, m := range []struct {
		id string
		st meaningStats
	}{{idMeaningEN, en}, {idMeaningDE, de}} {
		fmt.Fprintf(&b, "\n## %s\n\n", m.id)
		fmt.Fprintf(&b, "- words with meanings: %d (%d senses, %d glosses); words without: %d\n", m.st.words, m.st.senses, m.st.glosses, m.st.none)
		fmt.Fprintf(&b, "- glosses left out: over 20 in a sense or senses over 32: %d; over 300 characters or with a control character: %d\n", m.st.cut, m.st.long)
	}
	return b.String()
}
