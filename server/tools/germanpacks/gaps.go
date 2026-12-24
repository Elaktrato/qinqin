package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"qinqin/internal/lemma"
)

// A gap is a frequent lemma without a translation: the AI pack's to-do
// list. gaps.tsv has one per line, most frequent first:
//
//	rank, word, parts of speech (comma separated), article line, IPA,
//	irregular forms (kind:form, comma separated), German meanings
//	("1) …" joined with " ¦ ", a meaning's Croatian register note in
//	square brackets after its number: "5) [žargon, pogrdno] uncool"),
//	inflection tables (the entry attrs of
//	tables.go as one JSON object, "" when none)
//
// The fields never hold a tab or a line break (cleanText; JSON escapes
// both).
// The articles column gives each meaning its own article line, " ¦ "
// between them, when the word's noun entries differ ("-" for a meaning of
// no noun entry); empty otherwise.
const gapHeader = "rank\tword\tpos\tarticle\tipa\tforms\tmeanings\ttables\tarticles"

// maxGapSenses bounds the German meanings listed per gap.
const maxGapSenses = 6

// onlyNames reports whether every part of speech of l is a name or an
// abbreviation: such lemmas are not filled in.
func onlyNames(l *headword) bool {
	for _, p := range l.pos {
		if p != "name" && p != "abbrev" {
			return false
		}
	}
	return true
}

// gapsTSV lists the lemmas among the first limit ranked ones, and the
// later ranked ones in keep (words the AI has answered before, so a new
// frequency ranking does not drop them), that have no translation and at
// least one German meaning.
func (lx *lexicon) gapsTSV(rs []ranked, limit int, keep map[string]bool, rules *lemma.Table) ([]byte, int) {
	var buf bytes.Buffer
	buf.WriteString(gapHeader + "\n")
	n := 0
	for i, r := range rs {
		if i >= limit && !keep[r.word] {
			continue
		}
		l := lx.lemmas[r.word]
		if l == nil || len(l.trans) > 0 || len(l.senses) == 0 || onlyNames(l) {
			continue
		}
		var forms []string
		for _, f := range lx.irregularForms(l, rules) {
			forms = append(forms, f.kind+":"+f.form)
		}
		var meanings, articles []string
		for j, s := range l.senses {
			if j == maxGapSenses {
				break
			}
			k := s.index
			if k == "" {
				k = strconv.Itoa(j + 1)
			}
			m := k + ") "
			if s.note != "" {
				m += "[" + s.note + "] "
			}
			meanings = append(meanings, m+strings.ReplaceAll(s.gloss, "¦", "|"))
			if a := l.articleOf(s.entry); a != "" {
				articles = append(articles, a)
			}
		}
		tables := ""
		if a := l.tableAttrs(); a != nil {
			if b, err := json.Marshal(a); err == nil {
				tables = string(b)
			}
		}
		fmt.Fprintf(&buf, "%d\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", i+1, l.word, strings.Join(l.pos, ","), l.articleLine(), l.ipa,
			strings.Join(forms, ","), strings.Join(meanings, " ¦ "), tables, strings.Join(articles, " ¦ "))
		n++
	}
	return buf.Bytes(), n
}

// gap is one parsed line of gaps.tsv.
type gap struct {
	rank               int
	word, article, ipa string
	pos                []string
	forms              []formOf
	meanings           string
	tables             map[string]string // the entry attrs of its inflection tables
	articles           []string          // each meaning's article line when they differ ("-": none)
}

// readGaps parses gaps.tsv.
func readGaps(r io.Reader) ([]gap, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 1<<16), 1<<20)
	var out []gap
	line := 0
	for sc.Scan() {
		line++
		if line == 1 {
			if sc.Text() != gapHeader {
				return nil, fmt.Errorf("gaps: line 1 is not the header %q", gapHeader)
			}
			continue
		}
		f := strings.Split(sc.Text(), "\t")
		if len(f) != 9 {
			return nil, fmt.Errorf("gaps: line %d has %d fields, want 9", line, len(f))
		}
		rank, err := strconv.Atoi(f[0])
		if err != nil || f[1] == "" {
			return nil, fmt.Errorf("gaps: line %d: bad rank or empty word", line)
		}
		g := gap{rank: rank, word: f[1], article: f[3], ipa: f[4], meanings: f[6]}
		if f[7] != "" {
			if err := json.Unmarshal([]byte(f[7]), &g.tables); err != nil {
				return nil, fmt.Errorf("gaps: line %d: tables: %w", line, err)
			}
		}
		if f[2] != "" {
			g.pos = strings.Split(f[2], ",")
		}
		if f[8] != "" {
			g.articles = strings.Split(f[8], " ¦ ")
		}
		for _, kf := range strings.Split(f[5], ",") {
			if kind, form, ok := strings.Cut(kf, ":"); ok {
				if _, known := formTemplates[kind]; !known || form == "" {
					return nil, fmt.Errorf("gaps: line %d: bad form %q", line, kf)
				}
				g.forms = append(g.forms, formOf{form, kind})
			}
		}
		out = append(out, g)
	}
	return out, sc.Err()
}

// answeredWords is the words of an AI answers file (nil for no path).
func answeredWords(path string) (map[string]bool, error) {
	if path == "" {
		return nil, nil
	}
	f, err := openMaybeGzip(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	words := map[string]bool{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1<<16), 1<<20)
	for line := 1; sc.Scan(); line++ {
		if strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		var a aiGloss
		if err := json.Unmarshal(sc.Bytes(), &a); err != nil {
			return nil, fmt.Errorf("%s: line %d: %w", path, line, err)
		}
		words[a.Word] = true
	}
	return words, sc.Err()
}

// aiGloss is one line of the AI's answers (ai-glosses.jsonl): a gap's
// word and its Croatian meanings, one list per sense, most important
// first. An empty list means the AI found no meaning worth giving.
type aiGloss struct {
	Word   string     `json:"word"`
	Senses [][]string `json:"senses"`
}

type aiStats struct {
	entries, senses, formLines, noAnswer, unknown int
}

// maxAISenses and maxAIGlosses bound what one AI answer adds.
const (
	maxAISenses  = 6
	maxAIGlosses = 6
)

// aiLines builds the AI pack's dictionary lines from the gaps and the AI's
// answers, in gap order, then the form lines.
func aiLines(gaps []gap, answers io.Reader, fixes fixSet) ([]dictLine, aiStats, error) {
	var st aiStats
	byWord := map[string][][]string{}
	meaningOf := map[string][]int{}
	sc := bufio.NewScanner(answers)
	sc.Buffer(make([]byte, 0, 1<<16), 1<<20)
	known := map[string]bool{}
	for _, g := range gaps {
		known[g.word] = true
	}
	line := 0
	for sc.Scan() {
		line++
		if strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		var a aiGloss
		dec := json.NewDecoder(strings.NewReader(sc.Text()))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&a); err != nil {
			return nil, st, fmt.Errorf("ai glosses: line %d: %w", line, err)
		}
		if !known[a.Word] {
			st.unknown++
			continue
		}
		var senses [][]string
		var from []int // the meaning each kept sense answers
		for j, s := range a.Senses {
			var gl []string
			for _, g := range s {
				if g = cleanText(g); g != "" && len(g) <= maxGlossBytes && !slices.Contains(gl, g) && len(gl) < maxAIGlosses {
					gl = append(gl, g)
				}
			}
			if len(gl) > 0 && len(senses) < maxAISenses && !slices.ContainsFunc(senses, func(x []string) bool { return slices.Equal(x, gl) }) {
				senses = append(senses, gl)
				from = append(from, j)
			}
		}
		byWord[a.Word] = senses
		meaningOf[a.Word] = from
	}
	if err := sc.Err(); err != nil {
		return nil, st, err
	}
	var lines, forms []dictLine
	for _, g := range gaps {
		senses := byWord[g.word]
		if len(senses) == 0 {
			st.noAnswer++
			continue
		}
		st.entries++
		var rs []dictReading
		if g.article != "" {
			rs = append(rs, dictReading{readingArticle, g.article})
		}
		if g.ipa != "" {
			rs = append(rs, dictReading{readingIPA, g.ipa})
		}
		start := len(lines)
		for i, s := range senses {
			line := dictLine{Written: g.word, Kind: "word", Readings: rs, Glosses: s}
			// Its own noun entry's article (das Gehalt, die Gehälter: plaća).
			if j := meaningOf[g.word][i]; j < len(g.articles) {
				line.Readings = nil
				if a := g.articles[j]; a != "-" {
					line.Readings = append(line.Readings, dictReading{readingArticle, a})
				}
				if g.ipa != "" {
					line.Readings = append(line.Readings, dictReading{readingIPA, g.ipa})
				}
			}
			if i == 0 && len(g.tables) > 0 {
				line.Attrs = g.tables
			}
			lines = append(lines, line)
		}
		lines = append(lines[:start], fixes.apply(g.word, lines[start:])...)
		st.senses += len(lines) - start
		forms = append(forms, formLines(g.word, g.forms, lines[start:])...)
	}
	st.formLines = len(forms)
	return append(lines, forms...), st, nil
}
