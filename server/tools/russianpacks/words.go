package main

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// dictLine is one line of ru-words' dictionary.json (format json,
// server/internal/dict/import.go): the bare written form, the entry key, the
// part of speech (kept on a sense without glosses: the pack gives no
// meanings), the stressed form as the reading of type stress, and the
// grammar and tables as attrs.
type dictLine struct {
	Written  string            `json:"written"`
	Key      string            `json:"key"`
	Kind     string            `json:"kind"`
	POS      []string          `json:"pos"`
	Readings []dictReading     `json:"readings"`
	Attrs    map[string]string `json:"attrs,omitempty"`
}

type dictReading struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

// readingStress is the reading type of a Russian word's stressed form (#709).
const readingStress = "stress"

// glossLine is one line of a meaning pack's glosses.json (format
// glosses-json): the word, its stressed form and its ru-words key, and its
// senses in one language.
type glossLine struct {
	Word    string     `json:"word"`
	Reading string     `json:"reading"`
	Key     string     `json:"key"`
	Senses  [][]string `json:"senses"`
}

// Limits of a meaning line, as the glosses-json importer's.
const (
	maxSenses     = 32
	maxGlosses    = 20
	maxGlossRunes = 300
)

// word is one word of the export once read: its row and what the build made of it.
type word struct {
	row
	written, stress, key string
}

// key is the ru-words entry key of a word: its stressed form and its part
// of speech, so homographs (за́мок, замо́к) and a noun and a verb with one
// stressed form (стать) are separate entries, and the key stays the same
// whatever order the export lists its words in.
func key(stress, pos string) string { return stress + "|" + pos }

// buildStats counts the words.
type buildStats struct {
	words, duplicates int
	skipped           map[string]int // reason -> words left out
	skippedExamples   map[string][]string
	overrides         int
	posOverrides      int         // words moved to another part of speech (posoverrides.go)
	aspects           aspectStats // the aspect partner lists set by aspect-overrides.tsv
	stress            stressStats
	tables            tableStats
}

func (b *buildStats) skip(reason, example string) {
	b.skipped[reason]++
	if len(b.skippedExamples[reason]) < 10 {
		b.skippedExamples[reason] = append(b.skippedExamples[reason], example)
	}
}

// maxKeyRunes bounds a word's form, stressed form and key (the importers'
// limit for a meaning line's).
const maxKeyRunes = 100

// readWords turns the export's rows into words: the written and stressed
// forms (headword), the teacher review's override where one applies, and
// the key. A word whose headword is not Russian letters, or is too long, is
// left out; a second word with a key already taken (the export lists some
// words twice) makes no second entry but gives its meanings to the first.
func readWords(rows []row, ov overrides, st *buildStats) []word {
	var out []word
	for _, r := range rows {
		bare, accented := r.get("bare"), r.get("accented")
		if bare == "" {
			st.skip("no headword", accented)
			continue
		}
		cleanBare, ok := cleanForm(bare)
		if !ok {
			st.skip("not Russian letters", bare)
			continue
		}
		cleanBare = strings.ReplaceAll(cleanBare, string(sourceMark), "") // a grave accent in the bare form (поднакопѝть)
		if accented == "" {
			accented = bare
		}
		cleanAcc, ok := cleanForm(accented)
		if !ok {
			st.skip("not Russian letters", accented)
			continue
		}
		if _, ok := ov.remove[r.pos+"\t"+accented]; ok {
			st.skip("by the teacher review", bare)
			continue
		}
		written, stress := headword(cleanBare, cleanAcc, &st.stress)
		if fix, ok := ov.stress[r.pos+"\t"+accented]; ok {
			written, stress = fix.written, fix.stress
			st.overrides++
		}
		var moved bool
		if r, moved = ov.pos.apply(r, accented); moved {
			st.posOverrides++
		}
		k := key(stress, r.pos)
		if utf8.RuneCountInString(k) > maxKeyRunes {
			st.skip("longer than 100 characters", written)
			continue
		}
		if marks(stress) == 0 && vowelCount(stress) > 1 && !strings.ContainsAny(stress, "ёЁ") {
			st.stress.unmarked++
		}
		if marks(stress) > 1 {
			st.stress.twoMarks++
		}
		out = append(out, word{row: r, written: written, stress: stress, key: k})
	}
	return out
}

func vowelCount(s string) int {
	n := 0
	for _, r := range s {
		if isVowel(r) {
			n++
		}
	}
	return n
}

// dictionary makes ru-words' lines: one per key, in the export's order.
func dictionary(words []word, st *buildStats) []dictLine {
	// The words of each written form and part of speech, for the partners.
	byBare := map[string][]string{}
	for _, w := range words {
		k := w.pos + "\t" + w.written
		if !contains(byBare[k], w.stress) {
			byBare[k] = append(byBare[k], w.stress)
		}
	}
	partner := func(pos, cell string) []string {
		var out []string
		for _, p := range strings.Split(cell, ";") {
			p = strings.TrimSpace(p)
			if p == "" || p == "-" {
				continue
			}
			clean, ok := cleanForm(p)
			if !ok {
				continue
			}
			f := stressed(clean, &stressStats{})
			// A bare partner with one entry of its part of speech: that entry's stressed form.
			if s := byBare[pos+"\t"+plain(f)]; marks(f) == 0 && len(s) == 1 {
				f = s[0]
			}
			if !contains(out, f) {
				out = append(out, f)
			}
		}
		return out
	}
	seen := map[string]bool{}
	var out []dictLine
	for _, w := range words {
		if seen[w.key] {
			st.duplicates++
			continue
		}
		seen[w.key] = true
		st.words++
		attrs := map[string]string{}
		g := grammar{POS: w.pos}
		switch w.pos {
		case posNoun:
			g.Gender = genders[w.get("gender")]
			switch w.get("animate") {
			case "1":
				t := true
				g.Animate = &t
			case "0":
				f := false
				g.Animate = &f
			}
			g.Indeclinable = w.get("indeclinable") == "1"
			switch {
			case w.get("sg_only") == "1":
				g.Number = "singular-only"
			case w.get("pl_only") == "1":
				g.Number = "plural-only"
			}
			g.GenderPartners = partner(posNoun, w.get("partner"))
			if d := nounDeclension(w.row, &st.tables, &st.stress); d != "" {
				attrs["declension"] = d
			}
		case posVerb:
			g.Aspect = aspects[w.get("aspect")]
			g.AspectPartners = partner(posVerb, w.get("partner"))
			if c := conjugation(w.row, g.Aspect, &st.tables, &st.stress); c != "" {
				attrs["conjugation"] = c
			}
		case posAdjective:
			if d := adjectiveDeclension(w.row, &st.tables, &st.stress); d != "" {
				attrs["declension"] = d
			}
			if c := comparison(w.row, &st.tables, &st.stress); c != "" {
				attrs["comparison"] = c
			}
		}
		attrs["grammar"] = encode(g)
		out = append(out, dictLine{
			Written: w.written, Key: w.key, Kind: "word", POS: []string{w.pos},
			Readings: []dictReading{{readingStress, w.stress}}, Attrs: attrs,
		})
	}
	return out
}

// meaningStats counts one meaning pack.
type meaningStats struct {
	words, senses, glosses int
	none                   int // words without a meaning in the language
	cut                    int // glosses past 20 in a sense, or senses past 32, left out
	long                   int // glosses over 300 characters or with a control character, left out
}

// meanings makes a meaning pack's lines from the export's column
// (translations_en, translations_de): senses split on ";", glosses on ","
// outside brackets, in the export's order and words. Words whose key is a
// duplicate give their meanings to the one entry (the importer keeps
// identical senses once).
func meanings(words []word, columnName string, st *meaningStats) []glossLine {
	var out []glossLine
	for _, w := range words {
		senses := splitSenses(w.get(columnName), st)
		if len(senses) == 0 {
			st.none++
			continue
		}
		st.words++
		st.senses += len(senses)
		for _, s := range senses {
			st.glosses += len(s)
		}
		out = append(out, glossLine{Word: w.written, Reading: w.stress, Key: w.key, Senses: senses})
	}
	return out
}

// splitSenses splits a translations cell: senses on ";", glosses on ","
// (neither inside round brackets), each trimmed; empty ones dropped.
func splitSenses(cell string, st *meaningStats) [][]string {
	var senses [][]string
	for _, s := range splitOutside(cell, ';') {
		var gs []string
		for _, g := range splitOutside(s, ',') {
			g = strings.Join(strings.Fields(g), " ")
			switch {
			case g == "":
				continue
			case utf8.RuneCountInString(g) > maxGlossRunes || strings.ContainsFunc(g, unicode.IsControl):
				st.long++
				continue
			case len(gs) == maxGlosses:
				st.cut++
				continue
			}
			if !contains(gs, g) {
				gs = append(gs, g)
			}
		}
		if len(gs) == 0 {
			continue
		}
		if len(senses) == maxSenses {
			st.cut++
			continue
		}
		senses = append(senses, gs)
	}
	return senses
}

// splitOutside splits s on sep where it is not inside round brackets.
func splitOutside(s string, sep rune) []string {
	var out []string
	depth, start := 0, 0
	for i, r := range s {
		switch r {
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		case sep:
			if depth == 0 {
				out = append(out, s[start:i])
				start = i + utf8.RuneLen(r)
			}
		}
	}
	return append(out, s[start:])
}
