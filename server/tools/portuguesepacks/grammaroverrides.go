package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

// grammarOverride is one line of grammar-overrides.tsv (#860, the decks' review; the number from #748, the Starter
// words): the gender, plural and number of Portugal of an entry whose Wiktionary head gives others (wok "f, m (less common)": o wok in Portugal; cover's plural coveres:
// covers is the one in use). Reviewed by agents acting as native European Portuguese teachers (REVIEW.md); the
// extracts are never edited.
type grammarOverride struct {
	key, gender, number, reason string
	plural                      []string
	line                        int
}

// maxGrammarOverrides bounds the file.
const maxGrammarOverrides = 1000

// readGrammarOverrides reads grammar-overrides.tsv: a header line, then the entry's key as the packs write it
// (word|noun[|n]), its gender (m, f, common; empty keeps the build's), its plurals ("; " between two; empty keeps the
// build's), its number (plural-only or singular-only, #748: os óculos; empty keeps the build's) and the reason,
// tab-separated. Lines starting with # are comments. "" reads none.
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
	header := false
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimRight(sc.Text(), "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if !header {
			if line != "key\tgender\tplural\tnumber\treason" {
				return nil, fmt.Errorf("line %d: want the header key, gender, plural, number, reason", n)
			}
			header = true
			continue
		}
		if len(f) != 5 {
			return nil, fmt.Errorf("line %d: want 5 tab-separated fields, got %d", n, len(f))
		}
		o := grammarOverride{key: strings.TrimSpace(f[0]), gender: strings.TrimSpace(f[1]), number: strings.TrimSpace(f[3]),
			reason: strings.TrimSpace(f[4]), line: n}
		for p := range strings.SplitSeq(f[2], ";") {
			if p = strings.TrimSpace(p); p != "" {
				o.plural = append(o.plural, p)
			}
		}
		parts := strings.Split(o.key, "|")
		switch {
		case o.reason == "" || o.gender == "" && len(o.plural) == 0 && o.number == "":
			return nil, fmt.Errorf("line %d: a key, a gender, a plural or a number, and a reason are required", n)
		case len(parts) < 2 || len(parts) > 3 || parts[0] == "" || parts[1] != "noun":
			return nil, fmt.Errorf("line %d: key %q: want a noun's key, word|noun[|n]", n, o.key)
		case o.gender != "" && !slices.Contains([]string{"m", "f", "common"}, o.gender):
			return nil, fmt.Errorf("line %d: gender %q: want m, f or common", n, o.gender)
		case o.number != "" && !slices.Contains([]string{"plural-only", "singular-only"}, o.number):
			return nil, fmt.Errorf("line %d: number %q: want plural-only or singular-only", n, o.number)
		case len(out) == maxGrammarOverrides:
			return nil, fmt.Errorf("more than %d lines", maxGrammarOverrides)
		}
		out = append(out, o)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// applyGrammarOverrides gives each entry a line names its gender and plurals. It runs once the keys are assigned and
// before the fill, whose gender check (D13) reads the gender. It returns the keys that found no entry, for REPORT.md.
func (lx *lexicon) applyGrammarOverrides(ovs []grammarOverride) (missed []string) {
	byKey := map[string]*lemma{}
	for _, l := range lx.lemmas {
		byKey[l.key] = l
	}
	for _, o := range ovs {
		l := byKey[o.key]
		var g grammar
		if l == nil || json.Unmarshal([]byte(l.attrs["grammar"]), &g) != nil {
			missed = append(missed, o.key)
			continue
		}
		if o.gender != "" {
			g.Gender = o.gender
		}
		if len(o.plural) > 0 {
			g.Plural = slices.Clone(o.plural)
		}
		if o.number != "" {
			g.Number = o.number
		}
		l.attrs["grammar"] = encodeGrammar(g)
	}
	return missed
}

// grammarOverridesReport is the REPORT.md section of the grammar overrides.
func grammarOverridesReport(ovs []grammarOverride, missed []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\n## Grammar overrides (grammar-overrides.tsv, #860)\n\n- applied: %d; finding no entry: %d\n", len(ovs)-len(missed), len(missed))
	for _, m := range missed {
		fmt.Fprintf(&b, "  - %s\n", m)
	}
	return b.String()
}
