package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"bufio"
	"bytes"
	"compress/gzip"

	"qinqin/internal/lemma"
)

type buildConfig struct {
	wiktionary, freq, tatoebaDE, tatoebaHR, tatoebaLinks, tatoebaVersion string
	rules, out, version                                                  string
	gapLimit, perWord                                                    int
}

// openMaybeGzip opens a plain or gzip file (by its magic bytes).
func openMaybeGzip(path string) (io.ReadCloser, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	br := bufio.NewReaderSize(f, 1<<16)
	if magic, _ := br.Peek(2); bytes.Equal(magic, []byte{0x1f, 0x8b}) {
		zr, err := gzip.NewReader(br)
		if err != nil {
			f.Close()
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		return readCloser{zr, f}, nil
	}
	return readCloser{br, f}, nil
}

// readCloser reads from Reader and closes the underlying file.
type readCloser struct {
	io.Reader
	f *os.File
}

func (r readCloser) Close() error { return r.f.Close() }

func build(c buildConfig, out io.Writer) error {
	rules, err := loadRules(c.rules)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(c.out, 0o755); err != nil {
		return err
	}
	r, err := openMaybeGzip(c.wiktionary)
	if err != nil {
		return err
	}
	lx, err := readExtract(r, "hr")
	_ = r.Close()
	if err != nil {
		return fmt.Errorf("%s: %w", c.wiktionary, err)
	}
	var rep strings.Builder
	fmt.Fprintf(&rep, "# germanpacks build %s\n\n## Wiktionary extract\n\n", c.version)
	st := lx.stats
	fmt.Fprintf(&rep, "- %d lines (%d unreadable), %d of other languages, %d skipped by part of speech, %d form pages\n", st.lines, st.bad, st.otherLang, st.skippedPos, st.formEntries)
	fmt.Fprintf(&rep, "- %d German lemmas, %d with a Croatian translation; forms indexed: %d\n", len(lx.lemmas), st.translated, len(lx.formOf))
	fmt.Fprintf(&rep, "- translations into neighbouring codes, not used: %v\n", st.otherCodes)
	if len(lx.lemmas) == 0 || st.translated == 0 {
		return fmt.Errorf("%s: no German lemma with a Croatian translation: is this the German edition's German extract?", c.wiktionary)
	}

	lines, ds := lx.dictionaryLines(rules)
	data, err := entriesFile(lines)
	if err != nil {
		return err
	}
	fmt.Fprintf(&rep, "\n## %s\n\n- %d words, %d senses, %d Croatian glosses, %d form lines, %d words with an inflection table\n", idDictionary, ds.entries, ds.senses, ds.glosses, ds.formLines, ds.tables)
	rep.WriteString(tableReport(lx, []string{"Haus", "Frau", "Kind", "gehen", "machen", "sein", "haben", "gut", "schön"}))
	rep.WriteString("\n" + sample(lines, 40))
	rep.WriteString("\nGlosses that may hold other text (brackets, digits, capitals inside), the first 60:\n\n")
	rep.WriteString(oddGlosses(lines, 60))
	m := dictionaryManifest(c.version)
	if err := writePack(filepath.Join(c.out, idDictionary), m, map[string][]byte{
		"dictionary.json": data,
		"LICENSE":         []byte(bySALicence("the dictionary in this directory (dictionary.json), extracted from German Wiktionary (" + wiktURL + ") by wiktextract via kaikki.org.")),
		"ATTRIBUTION.md":  []byte(attribution(m)),
	}); err != nil {
		return err
	}

	idx := lx.formIndex()
	if c.freq != "" {
		fr, err := openMaybeGzip(c.freq)
		if err != nil {
			return err
		}
		ranks, fs := lx.readFrequency(fr, idx, rules)
		_ = fr.Close()
		if len(ranks) == 0 {
			return fmt.Errorf("%s: no word matched a lemma", c.freq)
		}
		csvData, err := freqCSV(ranks)
		if err != nil {
			return err
		}
		fm := frequencyManifest(c.version)
		if err := writePack(filepath.Join(c.out, idFrequency), fm, map[string][]byte{
			"freq.csv":       csvData,
			"LICENSE":        []byte(bySALicence("the frequency list in this directory (freq.csv), from Hermit Dave's FrequencyWords (" + freqURL + "), grouped by German Wiktionary's inflection tables.")),
			"ATTRIBUTION.md": []byte(attribution(fm)),
		}); err != nil {
			return err
		}
		fmt.Fprintf(&rep, "\n## %s\n\n- %d list lines (%d malformed), %d matched a lemma, %d did not; %d lemmas ranked\n", idFrequency, fs.lines, fs.bad, fs.mapped, fs.unmapped, len(ranks))
		top := make([]string, 0, 50)
		for _, r := range ranks[:min(50, len(ranks))] {
			top = append(top, r.word)
		}
		fmt.Fprintf(&rep, "- top 50: %s\n", strings.Join(top, ", "))
		gaps, n := lx.gapsTSV(ranks, c.gapLimit, rules)
		if err := os.WriteFile(filepath.Join(c.out, "gaps.tsv"), gaps, 0o644); err != nil {
			return err
		}
		fmt.Fprintf(&rep, "\n## gaps.tsv\n\n- %d of the %d most frequent lemmas have no Croatian translation\n", n, c.gapLimit)
	}

	if c.tatoebaDE != "" {
		groups, ss, err := lx.tatoeba(c, idx, rules)
		if err != nil {
			return err
		}
		fmt.Fprintf(&rep, "\n## %s\n\n- %d German and %d Croatian sentences, %d German sentences with a translation, filed %d times under %d words\n",
			idSentences, ss.german, ss.translations, ss.pairs, ss.filed, ss.words)
		if len(groups) > 0 {
			data, err := entriesFile(groups)
			if err != nil {
				return err
			}
			sm := sentencesManifest(c.tatoebaVersion)
			if err := writePack(filepath.Join(c.out, idSentences), sm, map[string][]byte{
				"sentences.json": data,
				"LICENSE":        []byte(sentencesLicence()),
				"ATTRIBUTION.md": []byte(attribution(sm)),
			}); err != nil {
				return err
			}
		}
	}

	rep.WriteString("\n## Form tags read (part of speech|tags: count, the 25 most common of each)\n\n")
	for _, pos := range []string{"verb", "noun", "adj"} {
		sub := map[string]int{}
		for k, n := range lx.stats.formTags {
			if strings.HasPrefix(k, pos+"|") {
				sub[k] = n
			}
		}
		rep.WriteString(topTags(sub, 25))
	}
	fmt.Fprint(out, rep.String())
	return os.WriteFile(filepath.Join(c.out, "REPORT.md"), []byte(rep.String()), 0o644)
}

func (lx *lexicon) tatoeba(c buildConfig, idx map[string][]string, rules *lemma.Table) ([]outGroup, sentenceStats, error) {
	read := func(path, lang string) (map[int64]tSentence, error) {
		r, err := openMaybeGzip(path)
		if err != nil {
			return nil, err
		}
		defer r.Close()
		m, _ := readSentences(r, lang)
		return m, nil
	}
	de, err := read(c.tatoebaDE, "deu")
	if err != nil {
		return nil, sentenceStats{}, err
	}
	hr, err := read(c.tatoebaHR, "hrv")
	if err != nil {
		return nil, sentenceStats{}, err
	}
	lr, err := openMaybeGzip(c.tatoebaLinks)
	if err != nil {
		return nil, sentenceStats{}, err
	}
	links := readLinks(lr, de, hr)
	_ = lr.Close()
	groups, st := lx.fileSentences(de, hr, links, c.perWord, idx, rules)
	return groups, st, nil
}

// sample is the first n dictionary lines, for the report.
func sample(lines []dictLine, n int) string {
	var b strings.Builder
	b.WriteString("```\n")
	for _, l := range lines[:min(n, len(lines))] {
		j, _ := marshal(l, "")
		b.Write(j)
	}
	b.WriteString("```\n")
	return b.String()
}

var oddGloss = regexp.MustCompile(`[\[\]()0-9=]|\S\p{Lu}| \p{Lu}`)

// oddGlosses lists up to n glosses of translated words that oddGloss
// matches, with their word.
func oddGlosses(lines []dictLine, n int) string {
	var b strings.Builder
	k := 0
	for _, l := range lines {
		for _, g := range l.Glosses {
			if k < n && !strings.Contains(g, "„") && oddGloss.MatchString(g) {
				fmt.Fprintf(&b, "- %s: %s\n", l.Written, g)
				k++
			}
		}
	}
	return b.String()
}

// topTags lists the n most common counts.
func topTags(m map[string]int, n int) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b string) int {
		if m[a] != m[b] {
			return m[b] - m[a]
		}
		return strings.Compare(a, b)
	})
	var b strings.Builder
	for _, k := range keys[:min(n, len(keys))] {
		fmt.Fprintf(&b, "- `%s`: %d\n", k, m[k])
	}
	return b.String()
}
