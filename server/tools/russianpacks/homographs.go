package main

import (
	"bufio"
	_ "embed"
	"fmt"
	"strings"
)

// Words of one written form (стать the verb and стать the noun, помо́чь and
// по́мочь) are separate ru-words entries (ruling 8.14), and where a frequency
// row, a level list or a search names only the form, the server takes the
// first of them it imported (lexicon.Store.BestWordReadingID: a stressed
// reading is compared without its marks, and words of one stressed form are
// told apart by nothing). homograph-order.tsv names, for the written forms
// whose first word in the export is the rarer one, the word a learner means
// first; build moves it before the others of its form (R5a, #715; REVIEW.md,
// "ru-frequency"). Nothing else changes: the words, their keys and tables
// stay as they are.
//
//go:embed homograph-order.tsv
var homographOrderTSV string

// homographStats counts what the order did, for REPORT.md.
type homographStats struct {
	moved        int
	unknown      []string // keys of the file that name no word (the first ten)
	unknownCount int
	inOrder      int // keys already first of their form
	listed       int
	conflicts    []string // forms the file names two first words for
}

// readHomographOrder reads the file: comment lines (#) and lines of a ru-words
// key and the reason, tab-separated.
func readHomographOrder(src string) ([]string, error) {
	var keys []string
	seen := map[string]bool{}
	sc := bufio.NewScanner(strings.NewReader(src))
	n := 0
	for sc.Scan() {
		n++
		line := strings.TrimRight(sc.Text(), "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) != 2 || !strings.Contains(cols[0], "|") || strings.TrimSpace(cols[1]) == "" {
			return nil, fmt.Errorf("homograph-order.tsv:%d: want a ru-words key (stressed form|part of speech) and the reason, tab-separated", n)
		}
		if seen[cols[0]] {
			return nil, fmt.Errorf("homograph-order.tsv:%d: %s twice", n, cols[0])
		}
		seen[cols[0]] = true
		keys = append(keys, cols[0])
	}
	return keys, sc.Err()
}

// orderHomographs moves each listed word before the other words of its
// written form (compared in lower case), keeping every other line in place.
func orderHomographs(lines []dictLine, first []string, st *homographStats) []dictLine {
	st.listed = len(first)
	byForm := map[string]string{}
	for _, k := range first {
		at := -1
		for j, l := range lines {
			if l.Key == k {
				at = j
				break
			}
		}
		if at < 0 {
			st.unknownCount++
			if len(st.unknown) < 10 {
				st.unknown = append(st.unknown, k)
			}
			continue
		}
		form := strings.ToLower(lines[at].Written)
		if prev, ok := byForm[form]; ok {
			st.conflicts = append(st.conflicts, prev+" and "+k)
			continue
		}
		byForm[form] = k
		head := at
		for j := range at {
			if strings.ToLower(lines[j].Written) == form {
				head = j
				break
			}
		}
		if head == at {
			st.inOrder++
			continue
		}
		l := lines[at]
		copy(lines[head+1:at+1], lines[head:at])
		lines[head] = l
		st.moved++
	}
	return lines
}

func homographReport(st homographStats) string {
	return fmt.Sprintf("- homograph-order.tsv: %d words listed, %d moved before the other words of their form, %d already first; naming no word: %d %s; a form named twice: %s\n",
		st.listed, st.moved, st.inOrder, st.unknownCount, strings.Join(st.unknown, ", "), strings.Join(st.conflicts, ", "))
}
