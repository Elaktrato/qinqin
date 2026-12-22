package main

import (
	"strings"
	"unicode"
)

// A lower-case frequency list cannot tell klasse (great) from Klasse
// (class): German Wiktionary's example sentences, written in their own
// case, tell how often a word is written each way. The count of such a
// word is shared between the two headwords in that proportion (caseShare).

// countCase counts the words of an example sentence by their case, all
// but those that take a capital anyway: the first word of a sentence, of
// a quotation, of a bracket or after a colon or a dash.
func (lx *lexicon) countCase(text string) {
	start := true
	runes := []rune(text)
	for i := 0; i < len(runes); {
		r := runes[i]
		if !unicode.IsLetter(r) {
			if strings.ContainsRune(".!?:\"„“”«»‚‘’›‹([–—", r) {
				start = true
			}
			i++
			continue
		}
		j := i
		for j < len(runes) && (unicode.IsLetter(runes[j]) || runes[j] == '-' && j+1 < len(runes) && unicode.IsLetter(runes[j+1])) {
			j++
		}
		if !start {
			word := string(runes[i:j])
			key := strings.ToLower(word)
			c := lx.cased[key]
			if c == nil {
				c = &[2]int{}
				lx.cased[key] = c
			}
			if unicode.IsUpper(r) {
				c[1]++
			} else {
				c[0]++
			}
		}
		start = false
		i = j
	}
}

// caseShare is the share of a lower-case list's word that goes to its
// capitalised headword when the lower-case one is a headword too: the
// capitalised share of the examples, each way counted once more so a word
// the examples never write still gets a little of both.
// A share under minCaseShare is none: the noun spelled like a function
// word (das Es, das Jetzt) takes nothing from it.
func (lx *lexicon) caseShare(lower string) float64 {
	c := lx.cased[lower]
	if c == nil {
		return 0.5
	}
	if share := float64(c[1]+1) / float64(c[0]+c[1]+2); share >= minCaseShare {
		return share
	}
	return 0
}

// minCaseShare is the least share caseShare gives: das Fest is an eighth
// of "fest", das Es a thousandth of "es".
const minCaseShare = 0.05
