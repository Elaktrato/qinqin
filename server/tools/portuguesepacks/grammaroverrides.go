package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

// grammarOverride is one line of grammar-overrides.tsv (#748): the gender or number of a noun that Wiktionary's head
// leaves unmarked or marks otherwise than Portugal says it (óculos and calças are plural-only, "o bebé" is masculine for
// either sex in Portugal). The article a Starter card shows comes from these, so they are reviewed like the other
// overrides; the extracts are never edited.
type grammarOverride struct {
	word, pos, gender, number, reason string
}

// maxGrammarOverrides bounds the file.
const maxGrammarOverrides = 10000

// readGrammarOverrides reads grammar-overrides.tsv: a header line, then word, part of speech (one the build writes),
// gender (m, f, common, or - to keep the extract's), number (plural-only, singular-only, or - to keep the extract's) and
// the reason, tab-separated. Lines starting with # are comments. "" reads none.
func readGrammarOverrides(path string) ([]grammarOverride, error) {
	if path == "" {
		return nil, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	ov, err := parseGrammarOverrides(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return ov, nil
}

func parseGrammarOverrides(r io.Reader) ([]grammarOverride, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 1<<16), 1<<16)
	var out []grammarOverride
	seen := map[string]bool{}
	header := false
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimRight(sc.Text(), "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if !header {
			if strings.Join(f, "\t") != "word\tpos\tgender\tnumber\treason" {
				return nil, fmt.Errorf("line %d: want the header word, pos, gender, number, reason", n)
			}
			header = true
			continue
		}
		if len(f) != 5 {
			return nil, fmt.Errorf("line %d: want 5 tab-separated fields, got %d", n, len(f))
		}
		o := grammarOverride{word: strings.TrimSpace(f[0]), pos: strings.TrimSpace(f[1]), gender: strings.TrimSpace(f[2]),
			number: strings.TrimSpace(f[3]), reason: strings.TrimSpace(f[4])}
		switch {
		case o.word == "" || o.pos == "" || o.reason == "":
			return nil, fmt.Errorf("line %d: a word, a part of speech and a reason are required", n)
		case !knownPos(o.pos):
			return nil, fmt.Errorf("line %d: part of speech %q is none the build writes (%s)", n, o.pos, strings.Join(allPos(), ", "))
		case !slices.Contains([]string{"m", "f", "common", "-"}, o.gender):
			return nil, fmt.Errorf("line %d: gender %q: want m, f, common or -", n, o.gender)
		case !slices.Contains([]string{"plural-only", "singular-only", "-"}, o.number):
			return nil, fmt.Errorf("line %d: number %q: want plural-only, singular-only or -", n, o.number)
		case o.gender == "-" && o.number == "-":
			return nil, fmt.Errorf("line %d: %s changes nothing", n, o.word)
		case seen[o.word+"|"+o.pos]:
			return nil, fmt.Errorf("line %d: %s %s is listed twice", n, o.word, o.pos)
		case len(out) == maxGrammarOverrides:
			return nil, fmt.Errorf("more than %d lines", maxGrammarOverrides)
		}
		seen[o.word+"|"+o.pos] = true
		out = append(out, o)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// apply sets the gender and number a line names on the grammar of a word of its word and part of speech, and says
// whether the line names it.
func (o grammarOverride) apply(word, pos string, g *grammar) bool {
	if o.word != word || o.pos != pos {
		return false
	}
	if o.gender != "-" {
		g.Gender = o.gender
	}
	if o.number != "-" {
		g.Number = o.number
	}
	return true
}
