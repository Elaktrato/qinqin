package main

import (
	_ "embed"
	"fmt"
	"os"
	"slices"
	"strings"
)

// croatianFixes is the reviewed list of corrections to the Croatian meanings of common German words
// (REVIEW-meanings.md): the pack (dewiktionary-hr or de-hr-ai), the word, the action, the meaning's line as the
// pack writes it (its glosses joined with "; "; "-" for add), the new text (glosses separated by " ; " for add, the
// line or the one gloss for replace; "-" for first), the article line an added meaning takes ("-": the word's first
// line's), and the reason. Actions: first moves the line first; add puts a new line first (the everyday meaning
// Wiktionary's translations miss: Fuß stopalo, Glas čaša); replace writes standard Croatian for a non-standard,
// misspelt or Cyrillic-lettered gloss (a whole line, or one gloss of every line that has it). The text of the packs is
// never edited by hand: the build applies these lines and reports the ones that match nothing.
//
//go:embed croatian-fixes.tsv
var croatianFixes string

const (
	fixFirst   = "first"
	fixAdd     = "add"
	fixReplace = "replace"
)

const fixesUsage = "the Croatian meaning corrections (default: the committed croatian-fixes.tsv; none: no corrections)"

// loadFixes reads the corrections: the committed list for "", none for "none", else the file at path.
func loadFixes(path string) (map[string]fixSet, error) {
	switch path {
	case "":
		return readFixes(croatianFixes)
	case "none":
		return map[string]fixSet{}, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return readFixes(string(b))
}

type meaningFix struct {
	line                         int
	action, match, text, article string
	used                         bool
}

// fixSet is the fixes of one pack by word.
type fixSet map[string][]*meaningFix

// readFixes reads croatian-fixes.tsv: the fixes of each pack.
func readFixes(src string) (map[string]fixSet, error) {
	out := map[string]fixSet{}
	for i, row := range strings.Split(src, "\n") {
		if row == "" || strings.HasPrefix(row, "#") {
			continue
		}
		f := strings.Split(row, "\t")
		if len(f) != 7 || f[1] == "" {
			return nil, fmt.Errorf("croatian-fixes.tsv line %d: want 7 tab-separated fields", i+1)
		}
		fx := &meaningFix{line: i + 1, action: f[2], match: f[3], text: f[4], article: f[5]}
		switch {
		case f[0] != idDictionary && f[0] != idAI:
			return nil, fmt.Errorf("croatian-fixes.tsv line %d: unknown pack %q", i+1, f[0])
		case fx.action == fixFirst && (fx.match == "-" || fx.text != "-"),
			fx.action == fixAdd && (fx.match != "-" || fx.text == "-"),
			fx.action == fixReplace && (fx.match == "-" || fx.text == "-" || fx.match == fx.text):
			return nil, fmt.Errorf("croatian-fixes.tsv line %d: %s needs a line and no text (first), a text (add) or both (replace)", i+1, fx.action)
		case fx.action != fixFirst && fx.action != fixAdd && fx.action != fixReplace:
			return nil, fmt.Errorf("croatian-fixes.tsv line %d: unknown action %q", i+1, fx.action)
		}
		if out[f[0]] == nil {
			out[f[0]] = fixSet{}
		}
		out[f[0]][f[1]] = append(out[f[0]][f[1]], fx)
	}
	return out, nil
}

// apply applies a word's fixes to its lines (in the order replace, first, add, so that the added meaning leads): the
// lines as they then stand. The first line keeps the word's attrs.
func (fs fixSet) apply(word string, lines []dictLine) []dictLine {
	fixes := fs[word]
	if len(fixes) == 0 || len(lines) == 0 {
		return lines
	}
	out := slices.Clone(lines)
	attrs := out[0].Attrs
	out[0].Attrs = nil
	text := func(l dictLine) string { return strings.Join(l.Glosses, "; ") }
	for _, action := range []string{fixReplace, fixFirst, fixAdd} {
		for _, fx := range fixes {
			if fx.action != action {
				continue
			}
			switch action {
			case fixReplace:
				for i := range out {
					if text(out[i]) == fx.match {
						out[i].Glosses, fx.used = splitGlosses(fx.text, "; "), true
						continue
					}
					if j := slices.Index(out[i].Glosses, fx.match); j >= 0 {
						g := slices.Clone(out[i].Glosses)
						g[j] = fx.text
						out[i].Glosses, fx.used = dedupe(g), true
					}
				}
			case fixFirst:
				if i := slices.IndexFunc(out, func(l dictLine) bool { return text(l) == fx.match }); i >= 0 {
					l := out[i]
					out = append([]dictLine{l}, slices.Delete(out, i, i+1)...)
					fx.used = true
				}
			case fixAdd:
				l := dictLine{Written: word, Kind: out[0].Kind, Readings: out[0].Readings, Glosses: splitGlosses(fx.text, " ; ")}
				if fx.article != "-" {
					l.Readings = []dictReading{{readingArticle, fx.article}}
					for _, r := range out[0].Readings {
						if r.Type == readingIPA {
							l.Readings = append(l.Readings, r)
						}
					}
				}
				out, fx.used = append([]dictLine{l}, out...), true
			}
		}
	}
	out[0].Attrs = attrs
	return out
}

// unused is the fixes that matched no line, as "line N (word)": the extract changed, review them.
func (fs fixSet) unused() []string {
	var out []string
	for word, fixes := range fs {
		for _, fx := range fixes {
			if !fx.used {
				out = append(out, fmt.Sprintf("line %d (%s)", fx.line, word))
			}
		}
	}
	slices.Sort(out)
	return out
}

func splitGlosses(s, sep string) []string {
	var out []string
	for _, g := range strings.Split(s, sep) {
		if g = strings.TrimSpace(g); g != "" {
			out = append(out, g)
		}
	}
	return dedupe(out)
}

func dedupe(gs []string) []string {
	var out []string
	for _, g := range gs {
		if !slices.Contains(out, g) {
			out = append(out, g)
		}
	}
	return out
}
