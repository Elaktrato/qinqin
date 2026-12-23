package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// wordnet is Wordnet Bahasa's Malay (zsm) lemmas with the English words of
// their Princeton WordNet 3.0 synsets: a hint for the AI, never shown as a
// meaning (most of its links are automatic and many are loose).
type wordnet struct {
	synsets map[string][]string // Malay lemma → synset ids (offset-pos), in file order
	english map[string][]string // synset id → its English words
}

// maxHintSynsets and maxHintWords bound the English hint of a gap word.
const (
	maxHintSynsets = 4
	maxHintWords   = 3
)

// readWordnet reads wn-data-zsm.tab (synset TAB zsm:lemma TAB lemma) and
// the data.noun, data.verb, data.adj and data.adv files of WordNet 3.0.
func readWordnet(tab, dict string) (*wordnet, error) {
	wn := &wordnet{synsets: map[string][]string{}, english: map[string][]string{}}
	f, err := os.Open(tab)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		cols := strings.Split(sc.Text(), "\t")
		if len(cols) != 3 || cols[1] != "zsm:lemma" {
			continue
		}
		lemma := strings.ToLower(strings.TrimSpace(cols[2]))
		wn.synsets[lemma] = append(wn.synsets[lemma], cols[0])
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(wn.synsets) == 0 {
		return nil, fmt.Errorf("%s: no zsm:lemma line: is this Wordnet Bahasa's wn-data-zsm.tab?", tab)
	}
	for _, p := range [][2]string{{"noun", "n"}, {"verb", "v"}, {"adj", "a"}, {"adv", "r"}} {
		raw, err := os.ReadFile(filepath.Join(dict, "data."+p[0]))
		if err != nil {
			return nil, err
		}
		for _, line := range strings.Split(string(raw), "\n") {
			fs := strings.Fields(line)
			if len(fs) < 5 || strings.HasPrefix(line, " ") {
				continue
			}
			n, err := strconv.ParseInt(fs[3], 16, 32)
			if err != nil || len(fs) < 4+2*int(n) {
				continue
			}
			var words []string
			for i := range int(n) {
				w := strings.ReplaceAll(fs[4+2*i], "_", " ")
				if j := strings.IndexByte(w, '('); j > 0 {
					w = w[:j] // happy(a)
				}
				words = append(words, w)
			}
			wn.english[fs[0]+"-"+p[1]] = words
			if p[1] == "a" {
				wn.english[fs[0]+"-s"] = words
			}
		}
	}
	return wn, nil
}

// hint is the English words of a Malay lemma's first synsets: "release,
// free; finish".
func (wn *wordnet) hint(k string) string {
	if wn == nil {
		return ""
	}
	var parts []string
	for i, id := range wn.synsets[k] {
		if i == maxHintSynsets {
			break
		}
		ws := wn.english[id]
		if len(ws) > maxHintWords {
			ws = ws[:maxHintWords]
		}
		if len(ws) > 0 {
			parts = append(parts, strings.Join(ws, ", "))
		}
	}
	return strings.Join(parts, "; ")
}

// gap is a frequent word no dictionary gives a meaning, with what may help
// write one.
type gap struct {
	word         string
	rank         int
	count        int64
	roots, hints string
}

// findGaps lists the frequent listed words without a meaning of their own
// that are Malay by Wordnet Bahasa or by the affix rules (the rest are
// names, English words and subtitle junk), most frequent first. A word the
// AI has answered stays a gap: it was one when it was asked.
func findGaps(lx *lexicon, listed []listedWord, limit int, known func(string) bool, idx map[string][]string, wn *wordnet, ai map[string]aiWord) []gap {
	var out []gap
	for i, l := range listed {
		if i == limit {
			break
		}
		if known(l.word) || stoplist[l.word] || !validForm(l.word) {
			continue
		}
		hint := wn.hint(l.word)
		if _, asked := ai[l.word]; !asked && hint == "" && len(idx[l.word]) == 0 {
			continue
		}
		var roots []string
		for _, r := range idx[l.word] {
			roots = append(roots, r+": "+lx.meaning(r))
		}
		out = append(out, gap{l.word, i + 1, l.count, strings.Join(roots, "; "), hint})
	}
	return out
}

// gapsFile is gaps.tsv: word, rank, count, roots, wordnet, with a header.
func gapsFile(gs []gap) []byte {
	var b bytes.Buffer
	b.WriteString("word\trank\tcount\troots\twordnet\n")
	clean := func(s string) string { return strings.NewReplacer("\t", " ", "\n", " ").Replace(s) }
	for _, g := range gs {
		fmt.Fprintf(&b, "%s\t%d\t%d\t%s\t%s\n", g.word, g.rank, g.count, clean(g.roots), clean(g.hints))
	}
	return b.Bytes()
}

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
