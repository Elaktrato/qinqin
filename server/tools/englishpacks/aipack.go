package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"qinqin/tools/internal/packkit"
)

// en-hr-ai (English plan E4): Croatian meanings an AI model wrote for frequent English words whose entries have no
// Croatian translation line, reviewed once by agents acting as teachers. The answers are committed beside this file
// (ai-glosses.jsonl.gz, sorted by key); build writes the pack from them and gaps.tsv, the words still to answer.
const (
	idAI = "en-hr-ai"
	// gapWords is how many of en-frequency's words have their first entry's gap listed; gapAllWords how many have
	// every entry's gap with two English meanings or more listed (go the adjective is rarely met past them).
	gapWords    = 8000
	gapAllWords = 1500
)

// aiSense is one answered meaning: of is the 1-based index of the English definition (enwiktionary-en-en) it
// translates, hr the Croatian words.
type aiSense struct {
	Of int      `json:"of"`
	HR []string `json:"hr"`
}

// aiAnswer is one line of ai-glosses.jsonl.gz; no senses means the AI skipped the entry (a name, a letter).
type aiAnswer struct {
	Key    string    `json:"key"`
	Senses []aiSense `json:"senses"`
}

// gap is an entry without a Croatian line.
type gap struct {
	rank int
	l    *lemma
	en   []string
	de   []string
}

// noGapPos are the parts of speech the AI does not fill.
var noGapPos = []string{"name", "abbrev", "phrase", "proverb", "symbol", "letter"}

// readAnswers reads the AI's answers (JSONL, plain or .gz); a missing file is no answers.
func readAnswers(path string) (map[string][]aiSense, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return map[string][]aiSense{}, nil
	}
	r, err := packkit.Open(path)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return parseAnswers(r, path)
}

func parseAnswers(r io.Reader, path string) (map[string][]aiSense, error) {
	out := map[string][]aiSense{}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 1<<16), 1<<20)
	for n := 1; sc.Scan(); n++ {
		if strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		var a aiAnswer
		dec := json.NewDecoder(strings.NewReader(sc.Text()))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&a); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, n, err)
		}
		if _, dup := out[a.Key]; dup || a.Key == "" {
			return nil, fmt.Errorf("%s:%d: key %q empty or answered twice", path, n, a.Key)
		}
		out[a.Key] = a.Senses
	}
	return out, sc.Err()
}

// findGaps lists the entries of en-frequency's first gapWords words that have no Croatian line: the word's first
// entry, and for the first gapAllWords words also the others with two English meanings or more; and every other
// entry the AI has answered that still has none (so a new ranking does not drop an answer). Names, abbreviations,
// phrases and US spellings are never gaps.
func findGaps(lx *lexicon, ranked []string, hrLines, enLines, deLines []glossLine, answers map[string][]aiSense) []gap {
	senses := func(ls []glossLine) map[string][]string {
		m := map[string][]string{}
		for _, l := range ls {
			for _, s := range l.Senses {
				if len(s) > 0 {
					m[l.Key] = append(m[l.Key], s[0])
				}
			}
		}
		return m
	}
	en, de := senses(enLines), senses(deLines)
	hasHR := map[string]bool{}
	for _, l := range hrLines {
		hasHR[l.Key] = true
	}
	rank := map[string]int{}
	for i, w := range ranked {
		rank[w] = i + 1
	}
	byWord := map[string][]*lemma{}
	for _, l := range lx.lemmas {
		if !slices.Contains(noGapPos, l.pos) && l.variety != "US" {
			byWord[l.word] = append(byWord[l.word], l)
		}
	}
	var out []gap
	for _, l := range lx.lemmas {
		es := byWord[l.word]
		i := slices.Index(es, l)
		if i < 0 || hasHR[l.key] || len(en[l.key]) == 0 {
			continue
		}
		r := rank[l.word]
		listed := r > 0 && r <= gapWords && (i == 0 || r <= gapAllWords && len(en[l.key]) >= 2)
		if _, answered := answers[l.key]; !listed && !answered {
			continue
		}
		out = append(out, gap{rank: r, l: l, en: en[l.key], de: de[l.key]})
	}
	slices.SortStableFunc(out, func(a, b gap) int {
		return cmpRank(a.rank, b.rank)
	})
	return out
}

// cmpRank orders ranks, unranked (0) last.
func cmpRank(a, b int) int {
	switch {
	case a == b:
		return 0
	case a == 0:
		return 1
	case b == 0:
		return -1
	case a < b:
		return -1
	}
	return 1
}

// gapsTSV is gaps.tsv: rank (empty: unranked), key, word, part of speech, the English definitions numbered as the
// answers' "of" counts them, the German meanings, and whether the AI has answered.
func gapsTSV(gaps []gap, answers map[string][]aiSense) []byte {
	var b strings.Builder
	b.WriteString("rank\tkey\tword\tpos\ten\tde\tanswered\n")
	clean := strings.NewReplacer("\t", " ", "\n", " ")
	for _, g := range gaps {
		var en []string
		for i, s := range g.en {
			en = append(en, strconv.Itoa(i+1)+") "+clean.Replace(s))
		}
		r := ""
		if g.rank > 0 {
			r = strconv.Itoa(g.rank)
		}
		_, answered := answers[g.l.key]
		fmt.Fprintf(&b, "%s\t%s\t%s\t%s\t%s\t%s\t%t\n", r, g.l.key, g.l.word, g.l.pos, strings.Join(en, " ¦ "),
			clean.Replace(strings.Join(g.de, " ¦ ")), answered)
	}
	return []byte(b.String())
}

// labelRe is a definition's leading label ("(informal) "), left out of the hint.
var labelRe = regexp.MustCompile(`^\([^)]*\)\s*`)

// aiLines are en-hr-ai's meanings: each answered gap's senses, the Croatian words joined by commas, with the English
// definition they translate in brackets when the entry has several (like the translation tables' lines). An answer
// whose "of" names no definition is left out and counted.
func aiLines(gaps []gap, answers map[string][]aiSense) (lines []glossLine, skipped, badOf int) {
	for _, g := range gaps {
		ss, ok := answers[g.l.key]
		if !ok {
			continue
		}
		var senses [][]string
		for _, s := range ss {
			var hr []string
			for _, w := range s.HR {
				if w = strings.TrimSpace(w); w != "" && !slices.Contains(hr, w) {
					hr = append(hr, w)
				}
			}
			if s.Of < 1 || s.Of > len(g.en) || len(hr) == 0 {
				badOf++
				continue
			}
			text := strings.Join(hr, ", ")
			if len(ss) > 1 {
				text = "(" + shortHint(labelRe.ReplaceAllString(g.en[s.Of-1], "")) + ") " + text
			}
			senses = append(senses, []string{text})
		}
		if len(senses) == 0 {
			skipped++
			continue
		}
		lines = append(lines, glossLine{Word: g.l.word, Key: g.l.key, Senses: senses})
	}
	return lines, skipped, badOf
}

// writeAI writes gaps.tsv and, when there are answers, the en-hr-ai pack; it returns the report's section.
func writeAI(c buildConfig, lx *lexicon, ranked []string, hrLines, enLines, deLines []glossLine, inputs []string) (string, error) {
	answers, err := readAnswers(c.aiGlosses)
	if err != nil {
		return "", err
	}
	gaps := findGaps(lx, ranked, hrLines, enLines, deLines, answers)
	if err := os.WriteFile(filepath.Join(c.out, "gaps.tsv"), gapsTSV(gaps, answers), 0o644); err != nil {
		return "", err
	}
	open := 0
	for _, g := range gaps {
		if _, ok := answers[g.l.key]; !ok {
			open++
		}
	}
	report := fmt.Sprintf("\n## %s\n\n- gaps (entries without a Croatian line, gaps.tsv): %d, of them not answered yet: %d\n", idAI, len(gaps), open)
	if len(answers) == 0 {
		return report + "- no AI answers: the pack is not written\n", nil
	}
	lines, skipped, badOf := aiLines(gaps, answers)
	unused := len(answers) - len(lines) - skipped
	m := aiManifest(c.version)
	data, err := packkit.EntriesFile(lines)
	if err != nil {
		return "", err
	}
	report += fmt.Sprintf("- entries with AI meanings: %d; answers skipping the entry (names, letters): %d; senses naming no "+
		"definition: %d; answers for no gap (the entry has a Croatian line now, or is gone): %d\n", len(lines), skipped, badOf, unused)
	return report, packkit.WritePack(filepath.Join(c.out, idAI), m, map[string][]byte{
		"glosses.json": data,
		"LICENSE": []byte(packkit.BySALicence("the Croatian meanings in this directory (glosses.json), written by an AI model for qinqin " +
			"from English Wiktionary's definitions (" + enWiktURL + ") via kaikki.org.")),
		"ATTRIBUTION.md": []byte(attribution(m, append(slices.Clone(inputs), "AI answers: tools/englishpacks/ai-glosses.jsonl.gz",
			fmt.Sprintf("%d entries with AI meanings", len(lines)))...)),
	})
}

// aiManifest is en-hr-ai's manifest.
func aiManifest(version string) packkit.Manifest {
	return packkit.Manifest{
		ID: idAI, Name: "AI English–Croatian meanings", Version: version, Type: "dictionary", Language: "en",
		GlossLanguage: "hr", License: "CC BY-SA 4.0", Format: "glosses-json",
		Attribution: "Croatian meanings written by an AI model (Claude, Anthropic) for qinqin from English Wiktionary's definitions (" +
			enWiktURL + ", via kaikki.org); qinqin contributors",
		Notice: "Croatian meanings for the entries of frequent English words (a part of speech of a word) that [English Wiktionary](" +
			enWiktURL + ")'s translation tables give no Croatian line for. An AI model (Claude, by Anthropic) wrote them for qinqin from Wiktionary's English definitions, and " +
			"agents acting as teachers checked them once for wrong meanings and non-standard Croatian; nobody has checked them one by " +
			"one, so a meaning can be wrong or too narrow. Because they were made from Wiktionary's text, they are shared under the same " +
			"licence, [CC BY-SA 4.0](" + packkit.BySA4URI + "). They attach to the words of en-words (install it first). Report a wrong " +
			"meaning with the entry's correction button.",
	}
}
