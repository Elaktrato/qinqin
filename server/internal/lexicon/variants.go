package lexicon

import (
	"regexp"
	"strings"
)

// Variant-only entries (#835): an entry whose every meaning only points at
// another word as one of its spellings or forms ("(Brazil) nonstandard form
// of acabado", "alternative form of louro", "obsolete spelling of táxi",
// "alte Schreibweise von ação", "Nebenform von louro"). Such an entry has no
// meaning of its own: where the same written form is also an inflected form
// of a word (the form index), that word is what a learner means, and the
// lookup and the search put it first.

// variantPointer is a gloss that points at another word, its label notes at
// the start taken off: up to four words that qualify the pointer
// ("alternative", "Brazilian", "European Portuguese standard", "eye
// dialect"; never an article: "a form of government" is a meaning), then
// form, spelling, misspelling or variant and "of" with the word; in German
// Schreibweise, Form, Nebenform or Variante and "von" or "zu".
var variantPointer = regexp.MustCompile(`^(?i:(?:[\p{L}-]+ ){0,4}(?:form|spelling|misspelling|variant) of \S|(?:[\p{L}-]+ ){0,3}(?:schreibweise|form|nebenform|variante) (?:von|zu) \S|misspelling of \S)`)

// articles never qualify a pointer: "a form of government" is a meaning.
var articles = map[string]bool{"a": true, "an": true, "the": true, "one": true, "eine": true, "die": true, "der": true, "das": true}

// VariantPointer reports whether gloss g only points at another word as one
// of its spellings or forms (see variantPointer).
func VariantPointer(g string) bool {
	text := strings.TrimSpace(g)
	for _, n := range labelNotes(text) {
		rest, ok := strings.CutPrefix(strings.TrimSpace(text), "("+n+")")
		if !ok {
			break
		}
		text = strings.TrimSpace(rest)
	}
	if !variantPointer.MatchString(text) {
		return false
	}
	first, _, _ := strings.Cut(text, " ")
	return !articles[strings.ToLower(first)]
}

// VariantOnly reports whether every gloss of every sense of e only points at
// another word (VariantPointer): an entry with at least one sense, each with
// at least one gloss. A sense with a meaning of its own, or without glosses
// (a picture, a rich sense), makes it no variant-only entry.
func VariantOnly(e Entry) bool {
	if len(e.Senses) == 0 {
		return false
	}
	for _, s := range e.Senses {
		if len(s.Glosses) == 0 {
			return false
		}
		for _, g := range s.Glosses {
			if !VariantPointer(g) {
				return false
			}
		}
	}
	return true
}
