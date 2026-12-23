package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"qinqin/tools/internal/packkit"
)

// aiWord is one answer of the AI: a gap word's part of speech and English
// meanings, or skip (not a Malay word: a name, English, Indonesian only, a
// typo) with why.
type aiWord struct {
	Word   string   `json:"word"`
	Pos    string   `json:"pos,omitempty"`
	Senses []string `json:"senses,omitempty"`
	Skip   bool     `json:"skip,omitempty"`
	Why    string   `json:"why,omitempty"`
}

// aiPos are the parts of speech an answer may name (kaikki's codes, as the
// extract's).
var aiPos = []string{"noun", "verb", "adj", "adv", "pron", "prep", "conj", "det", "num", "intj", "particle", "phrase", "classifier"}

const maxAISenses = 6

// readAnswers reads the AI's answers (JSONL, plain or .gz), checking each:
// a word once, a known part of speech and 1–6 meanings, or skip.
func readAnswers(path string) (map[string]aiWord, error) {
	f, err := packkit.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := map[string]aiWord{}
	_, err = packkit.EachLine(f, func(line []byte, n int) error {
		var a aiWord
		if err := json.Unmarshal(line, &a); err != nil {
			return fmt.Errorf("%s:%d: %w", path, n, err)
		}
		a.Word = strings.ToLower(packkit.CleanText(a.Word))
		switch {
		case !validForm(a.Word):
			return fmt.Errorf("%s:%d: word %q", path, n, a.Word)
		case out[a.Word].Word != "":
			return fmt.Errorf("%s:%d: %s answered twice", path, n, a.Word)
		case a.Skip && (len(a.Senses) > 0 || a.Pos != ""):
			return fmt.Errorf("%s:%d: %s: a skipped word has no meanings", path, n, a.Word)
		case !a.Skip && (!slices.Contains(aiPos, a.Pos) || len(a.Senses) == 0 || len(a.Senses) > maxAISenses):
			return fmt.Errorf("%s:%d: %s: want a part of speech (%s) and 1–%d meanings, or skip", path, n, a.Word, strings.Join(aiPos, ", "), maxAISenses)
		}
		for i, s := range a.Senses {
			a.Senses[i] = packkit.CleanText(s)
			if a.Senses[i] == "" || len(a.Senses[i]) > maxGlossBytes {
				return fmt.Errorf("%s:%d: %s: an empty or overlong meaning", path, n, a.Word)
			}
		}
		out[a.Word] = a
		return nil
	})
	return out, err
}

// readGapWords reads the words of gaps.tsv.
func readGapWords(path string) (map[string]bool, error) {
	f, err := packkit.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return gapWords(f)
}

func gapWords(r io.Reader) (map[string]bool, error) {
	out := map[string]bool{}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 1<<16), 1<<20)
	first := true
	for sc.Scan() {
		if first {
			first = false
			continue // the header
		}
		w, _, _ := strings.Cut(sc.Text(), "\t")
		if w != "" {
			out[w] = true
		}
	}
	return out, sc.Err()
}

// buildAI writes ms-en-ai: the answered meanings of this build's gap
// words, in the answers' order sorted by word.
func buildAI(gapsPath, glossesPath, version, dir string, out io.Writer) error {
	gaps, err := readGapWords(gapsPath)
	if err != nil {
		return err
	}
	answers, err := readAnswers(glossesPath)
	if err != nil {
		return err
	}
	var lines []dictLine
	words, skipped, unanswered := 0, 0, 0
	for _, w := range slices.Sorted(maps.Keys(gaps)) {
		a, ok := answers[w]
		switch {
		case !ok:
			unanswered++
			continue
		case a.Skip:
			skipped++
			continue
		}
		words++
		for _, s := range a.Senses {
			lines = append(lines, dictLine{Written: w, Key: w, Kind: "word", POS: []string{posName(a.Pos)}, Glosses: []string{s}})
		}
	}
	if words == 0 {
		return fmt.Errorf("%s: no gap word of %s has an answer", glossesPath, gapsPath)
	}
	data, err := packkit.EntriesFile(lines)
	if err != nil {
		return err
	}
	rep := fmt.Sprintf("%s: %d words with %d meanings; %d gap words skipped as no Malay word, %d not answered yet\n", idAI, words, len(lines), skipped, unanswered)
	fmt.Fprint(out, rep)
	m := aiManifest(version)
	return packkit.WritePack(dir, m, map[string][]byte{
		"dictionary.json": data,
		"LICENSE":         bySALicence("the AI-written meanings in this directory (dictionary.json), made with English Wiktionary's (" + enWiktURL + ") meanings as hints."),
		"ATTRIBUTION.md":  attribution(m, strings.TrimSpace(rep)),
	})
}
