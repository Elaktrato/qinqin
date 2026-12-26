package packkit

import (
	"encoding/json"
	"fmt"
	"strings"
)

// MaxBadLines is how many unreadable lines of an extract a report names.
const MaxBadLines = 5

// KeepBadLine adds "line n (word): error" to the list while it has fewer than MaxBadLines lines: the first lines of an
// extract that do not decode, so a change of its format is seen.
func KeepBadLine(list *[]string, b []byte, n int, err error) {
	if len(*list) >= MaxBadLines {
		return
	}
	var w struct {
		Word string `json:"word"`
	}
	_ = json.Unmarshal(b, &w)
	word := CleanText(w.Word)
	if r := []rune(word); len(r) > 40 {
		word = string(r[:40]) + "…"
	}
	msg := err.Error()
	if r := []rune(msg); len(r) > 200 {
		msg = string(r[:200]) + "…"
	}
	*list = append(*list, fmt.Sprintf("line %d (%s): %s", n, word, msg))
}

// BadLinesLine is a report's line naming the first unreadable lines of an extract, "" when every line read.
func BadLinesLine(what string, lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	return "- first unreadable lines of " + what + ": " + strings.Join(lines, "; ") + "\n"
}

// SkippedPos are the wiktextract parts of speech that never become dictionary entries: letters, affixes, symbols and
// redirects.
var SkippedPos = []string{"character", "symbol", "punct", "affix", "prefix", "suffix", "infix", "interfix", "circumfix", "soft-redirect", "romanization"}

// posNames are the extracts' part-of-speech codes as the packs write them; a code not listed is written as given.
var posNames = map[string]string{
	"adj": "adjective", "adv": "adverb", "pron": "pronoun", "prep": "preposition", "conj": "conjunction",
	"det": "determiner", "num": "numeral", "intj": "interjection", "prep_phrase": "phrase", "abbrev": "abbreviation",
}

// PosName is a wiktextract part-of-speech code as the packs write it (adj: adjective), "other" for none.
func PosName(code string) string {
	if n, ok := posNames[code]; ok {
		return n
	}
	if code == "" {
		return "other"
	}
	return code
}

// PosNames are the names PosName gives the extracts' abbreviated codes (adjective, adverb …), in no order.
func PosNames() []string {
	out := make([]string, 0, len(posNames))
	for _, v := range posNames {
		out = append(out, v)
	}
	return out
}
