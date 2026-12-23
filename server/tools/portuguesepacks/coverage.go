package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"qinqin/tools/internal/wiktfill"
	"strconv"
	"strings"
)

// coverage (#742, Portuguese plan P4) measures the meaning packs of a build against pt-frequency: of the most frequent
// European Portuguese words (Brazilian words and spellings from before 1990 left out, as the Top decks leave them),
// how many have a meaning in each pair before the fill from translation tables (filled.tsv lists what it added) and
// after it. It writes REPORT-coverage.md and gaps.tsv (the words with no meaning in a pair, most frequent first).

const defaultTop = 5000

type coverageConfig struct {
	packs, filled, out string
	top                int
}

func runCoverage(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("coverage", flag.ContinueOnError)
	fs.SetOutput(out)
	var c coverageConfig
	fs.StringVar(&c.packs, "packs", "", "the directory holding pt-words, pt-frequency and the meaning packs")
	fs.StringVar(&c.filled, "filled", "", "the build's filled.tsv (without it, before and after are the same)")
	fs.StringVar(&c.out, "out", "", "where to write REPORT-coverage.md and gaps.tsv (default: --packs)")
	fs.IntVar(&c.top, "top", defaultTop, "how many of the most frequent words to measure")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 || c.packs == "" || c.top <= 0 {
		return fmt.Errorf("coverage needs --packs (and takes only flags)\n%s", usage)
	}
	if c.out == "" {
		c.out = c.packs
	}
	report, gaps, err := coverage(c)
	if err != nil {
		return err
	}
	fmt.Fprint(out, report)
	if err := os.WriteFile(filepath.Join(c.out, "gaps.tsv"), []byte(gaps), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(c.out, "REPORT-coverage.md"), []byte(report), 0o644)
}

// readPackEntries reads a pack file of the shape {"entries": [...]}.
func readPackEntries[T any](path string) ([]T, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f struct {
		Entries []T `json:"entries"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return f.Entries, nil
}

// readFreqTerms reads pt-frequency's freq.csv: its terms in rank order, with their ranks.
func readFreqTerms(path string) ([]string, []int, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	cr := csv.NewReader(bufio.NewReader(f))
	cr.FieldsPerRecord = 3
	head, err := cr.Read()
	if err != nil || strings.Join(head, ",") != "term,reading,rank" {
		return nil, nil, fmt.Errorf("%s: not a freq.csv (header %q, %v)", path, strings.Join(head, ","), err)
	}
	var terms []string
	var ranks []int
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", path, err)
		}
		r, err := strconv.Atoi(rec[2])
		if err != nil {
			return nil, nil, fmt.Errorf("%s: rank %q", path, rec[2])
		}
		terms, ranks = append(terms, rec[0]), append(ranks, r)
	}
	return terms, ranks, nil
}

// readFilled reads filled.tsv into pair → the keys the fill gave meanings (its lines of reason filled).
func readFilled(path string) (map[string]map[string]bool, error) {
	out := map[string]map[string]bool{}
	if path == "" {
		return out, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	for i, line := range strings.Split(strings.TrimRight(string(b), "\n"), "\n") {
		f := strings.Split(line, "\t")
		if i == 0 {
			if line != wiktfill.FilledHeader {
				return nil, fmt.Errorf("%s: header %q", path, line)
			}
			continue
		}
		if len(f) != 6 {
			return nil, fmt.Errorf("%s: line %d has %d fields, want 6", path, i+1, len(f))
		}
		if f[0] != wiktfill.ReasonFilled {
			continue
		}
		if out[f[1]] == nil {
			out[f[1]] = map[string]bool{}
		}
		out[f[1]][f[2]] = true
	}
	return out, nil
}

func coverage(c coverageConfig) (report, gaps string, err error) {
	words, err := readPackEntries[dictLine](filepath.Join(c.packs, idWords, "dictionary.json"))
	if err != nil {
		return "", "", err
	}
	terms, ranks, err := readFreqTerms(filepath.Join(c.packs, "pt-frequency", "freq.csv"))
	if err != nil {
		return "", "", err
	}
	filled, err := readFilled(c.filled)
	if err != nil {
		return "", "", err
	}
	// The taught entries of each written form: no other spelling, not Brazilian, not from before 1990.
	taught := map[string][]string{}
	for _, w := range words {
		if w.Attrs["spelling"] != "" || w.Attrs["variety"] == varietyBR || w.Attrs["variety"] == varietyPre1990 {
			continue
		}
		taught[w.Written] = append(taught[w.Written], w.Key)
	}
	pairs := []string{idMeaningEN, idMeaningDE}
	has := map[string]map[string]bool{}
	for _, p := range pairs {
		lines, err := readPackEntries[glossLine](filepath.Join(c.packs, p, "glosses.json"))
		if err != nil {
			return "", "", err
		}
		has[p] = map[string]bool{}
		for _, l := range lines {
			if len(l.Senses) > 0 {
				has[p][l.Key] = true
			}
		}
	}
	before, after := map[string]int{}, map[string]int{}
	var g strings.Builder
	g.WriteString("pair\trank\tword\tkeys\n")
	n := 0
	for i, t := range terms {
		keys := taught[t]
		if len(keys) == 0 {
			continue
		}
		if n == c.top {
			break
		}
		n++
		for _, p := range pairs {
			var a, b bool
			for _, k := range keys {
				if has[p][k] {
					a = true
					b = b || !filled[p][k]
				}
			}
			if a {
				after[p]++
			} else {
				fmt.Fprintf(&g, "%s\t%d\t%s\t%s\n", p, ranks[i], t, strings.Join(keys, " "))
			}
			if b {
				before[p]++
			}
		}
	}
	var b strings.Builder
	b.WriteString("\n## Meanings of the most frequent words\n\n")
	fmt.Fprintf(&b, "The first %d European Portuguese words of pt-frequency (Brazilian words and spellings from before 1990 left out) "+
		"with a meaning in each pair, before and after the fill from translation tables; gaps.tsv lists the rest.\n\n", n)
	b.WriteString("| pair | before | after |\n|---|---|---|\n")
	for _, p := range pairs {
		fmt.Fprintf(&b, "| %s | %s | %s |\n", p, share(before[p], n), share(after[p], n))
	}
	return b.String(), g.String(), nil
}

func share(k, n int) string {
	if n == 0 {
		return "0"
	}
	return fmt.Sprintf("%d (%.1f %%)", k, 100*float64(k)/float64(n))
}
