package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"qinqin/tools/internal/packkit"
)

// override is one line of variety-overrides.tsv: the fix of a word's variety or spelling link that Wiktionary's
// labels get wrong or leave out (Portuguese plan §4: fixes go in a committed file the build reads; the source is
// never edited).
type override struct {
	word, pos, variety, spelling, reason string
	line                                 int
}

// maxOverrides bounds the file.
const maxOverrides = 10000

// readOverrides reads variety-overrides.tsv: a header line, then word, part of speech (one the build writes: an
// unknown one fails, so a line never vanishes unnoticed), variety (PT, BR, pre1990, or - for none), spelling (the
// pt-PT headword this word is another spelling of; empty: the word is a headword) and the reason, tab-separated. Lines
// starting with # are comments. "" reads none.
func readOverrides(path string) ([]override, error) {
	if path == "" {
		return nil, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	ov, err := parseOverrides(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return ov, nil
}

func parseOverrides(r io.Reader) ([]override, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 1<<16), 1<<16)
	var out []override
	header := false
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimRight(sc.Text(), "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if !header {
			if strings.Join(f, "\t") != "word\tpos\tvariety\tspelling\treason" {
				return nil, fmt.Errorf("line %d: want the header word, pos, variety, spelling, reason", n)
			}
			header = true
			continue
		}
		if len(f) != 5 {
			return nil, fmt.Errorf("line %d: want 5 tab-separated fields, got %d", n, len(f))
		}
		o := override{word: strings.TrimSpace(f[0]), pos: strings.TrimSpace(f[1]), variety: strings.TrimSpace(f[2]),
			spelling: strings.TrimSpace(f[3]), reason: strings.TrimSpace(f[4]), line: n}
		switch {
		case o.word == "" || o.pos == "" || o.reason == "":
			return nil, fmt.Errorf("line %d: a word, a part of speech and a reason are required", n)
		case !knownPos(o.pos):
			return nil, fmt.Errorf("line %d: part of speech %q is none the build writes (%s)", n, o.pos, strings.Join(allPos(), ", "))
		case !slices.Contains([]string{varietyPT, varietyBR, varietyPre1990, "-"}, o.variety):
			return nil, fmt.Errorf("line %d: variety %q: want PT, BR, pre1990 or -", n, o.variety)
		case o.spelling == o.word:
			return nil, fmt.Errorf("line %d: %s cannot be a spelling of itself", n, o.word)
		case len(out) == maxOverrides:
			return nil, fmt.Errorf("more than %d lines", maxOverrides)
		}
		out = append(out, o)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// applyOverrides sets the variety and the spelling link of each word an override names, in the file's order. A word
// made a spelling of a headword (the headword with the line's part of speech; two such headwords are ambiguous and
// counted, the link kept) gives the headword its meanings when the headword has none in that language, and keeps only
// the line that names the headword. A word with no spelling on its line becomes a headword: a link it had is dropped,
// and it takes its former headword's meanings when it has none (setor, once a spelling of sector; among homographs,
// those of the European page that took them: Bahia from Baía, not the surname Baía). An override whose
// word is not in the extract is counted.
func (lx *lexicon) applyOverrides(ovs []override) {
	for _, o := range ovs {
		var hit []*lemma
		for _, l := range lx.byWord[o.word] {
			if l.pos == o.pos {
				hit = append(hit, l)
			}
		}
		if len(hit) == 0 {
			lx.st.overrideMissing++
			if len(lx.st.overrideExamples) < 10 {
				lx.st.overrideExamples = append(lx.st.overrideExamples, o.word+"|"+o.pos)
			}
			continue
		}
		lx.st.overrides++
		for _, l := range hit {
			l.variety, l.varietyFixed = o.variety, true
			if l.variety == "-" {
				l.variety = ""
			}
			if o.spelling == "" {
				if old := l.spelling; old != "" {
					l.spelling = ""
					hs := lx.sameWord(old, o.pos)
					if len(hs) > 1 {
						// Among homographs, the European page that took this word's meanings (Baía, the state).
						hs = slices.DeleteFunc(slices.Clone(hs), func(h *lemma) bool { return h.altTarget != l.word })
					}
					if len(hs) == 1 {
						takeMeanings(l, hs[0])
					}
				}
				continue
			}
			// A headword the extract makes a spelling of this word (espetador and espectador name each other) is the
			// headword the line names.
			for _, h := range lx.byWord[o.spelling] {
				if h.pos == o.pos && h.spelling == l.word && !h.varietyFixed {
					h.spelling, h.variety = "", ""
				}
			}
			switch hs := lx.sameWord(o.spelling, o.pos); len(hs) {
			case 0:
			case 1:
				takeMeanings(hs[0], l)
				// A European form that took this word's meanings is now its headword, of both countries.
				if h := hs[0]; h.formOf == l.word && !h.varietyFixed {
					h.variety, h.formOf = "", ""
				}
			default:
				lx.st.overrideAmbiguous++
			}
			l.spelling, l.en, l.de = o.spelling, nil, nil
		}
	}
}

// takeMeanings gives a headword the meanings of another spelling in each language it has none in.
func takeMeanings(head, from *lemma) {
	if len(head.en) == 0 {
		head.en = unlabelBrazil(from.en)
	}
	if len(head.de) == 0 {
		head.de = unlabelBrazil(from.de)
	}
}

// knownPos reports whether the build writes a part of speech.
func knownPos(pos string) bool { return slices.Contains(allPos(), pos) }

// allPos is the parts of speech the build writes for the extracts' common codes.
func allPos() []string {
	out := []string{"noun", "verb", "name", "contraction", "phrase", "article", "particle", "proverb", "other"}
	for _, v := range packkit.PosNames() {
		if !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	slices.Sort(out)
	return out
}
