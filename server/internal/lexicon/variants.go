package lexicon

import (
	"slices"
	"strings"
)

// Variant-only entries (#835): an entry whose every meaning only points at
// another word as one of its spellings or forms ("(Brazil) nonstandard form
// of acabado", "alternative form of louro", "obsolete spelling of táxi",
// "alte Schreibweise von ação", "Nebenform von louro"). Such an entry has no
// meaning of its own: where the same written form is also an inflected form
// of a word (the form index), that word is what a learner means, and the
// lookup and the search put it first.

// A pointer gloss, its label notes at the start taken off, is up to
// maxQualifiers qualifier words (pointerQualifiers: "alternative",
// "Brazilian", "European Portuguese standard", "eye dialect"), a head noun
// (pointerHeads: form, spelling, variant; German Schreibweise, Schreibung,
// Form, Variante), its preposition ("of"; German "von", "zu" or "für") and
// the word, which never begins with an article ("musical form of the
// Baroque" is a meaning). A head without a qualifier points only when it
// says so itself (misspelling, Nebenform): "form of payment", "Form von
// etwas" are meanings, as is any qualifier off the list ("polite form of
// address", "any form of payment", "in Form von Geld").
const maxQualifiers = 4

// pointerHeads maps each head noun (lower case; German Form is "form" with
// its own prepositions) to its prepositions and whether it points without a
// qualifier.
var pointerHeads = map[string]struct {
	of    []string
	alone bool
}{
	"form":         {of: []string{"of", "von", "zu", "für"}},
	"spelling":     {of: []string{"of"}},
	"variant":      {of: []string{"of"}},
	"misspelling":  {of: []string{"of"}, alone: true},
	"schreibweise": {of: []string{"von", "zu", "für"}},
	"schreibung":   {of: []string{"von", "zu", "für"}},
	"variante":     {of: []string{"von", "zu", "für"}},
	"nebenform":    {of: []string{"von", "zu", "für"}, alone: true},
}

// pointerQualifiers are the words that may qualify a pointer's head (lower
// case): the kind of spelling or form and where it is used, in English and
// German.
var pointerQualifiers = setOf(
	// English
	"alternative", "alternate", "variant", "obsolete", "archaic", "dated", "old", "older", "former", "earlier",
	"nonstandard", "non-standard", "standard", "superseded", "deprecated", "pre-reform", "pre-1990",
	"prescribed", "proscribed", "rare", "uncommon", "informal", "colloquial", "eye", "dialect", "dialectal",
	"misspelt", "misspelled", "letter-case", "pronunciation", "spelling", "euphemistic", "abbreviated",
	"contracted", "brazilian", "brazil", "european", "portuguese", "portugal",
	// German
	"alte", "alten", "veraltete", "veralteten", "frühere", "früheren", "seltene", "seltenen", "ältere",
	"älteren", "nicht", "mehr", "gültige", "gültigen", "falsche", "umgangssprachliche",
	"brasilianische", "europäische", "portugiesische",
)

// pointerArticles never begin a pointer's word: "the form of the Baroque".
var pointerArticles = setOf("the", "a", "an", "one", "der", "die", "das", "den", "dem", "des",
	"ein", "eine", "einer", "eines", "einem", "einen")

func setOf(words ...string) map[string]bool {
	out := make(map[string]bool, len(words))
	for _, w := range words {
		out[w] = true
	}
	return out
}

// VariantPointer reports whether gloss g only points at another word as one
// of its spellings or forms (see maxQualifiers).
func VariantPointer(g string) bool {
	text := strings.TrimSpace(g)
	for _, n := range labelNotes(text) {
		rest, ok := strings.CutPrefix(strings.TrimSpace(text), "("+n+")")
		if !ok {
			break
		}
		text = strings.TrimSpace(rest)
	}
	words := strings.Fields(strings.ToLower(text))
	for i, w := range words {
		head, ok := pointerHeads[w]
		if !ok || i+2 >= len(words) || !slices.Contains(head.of, words[i+1]) || pointerArticles[words[i+2]] {
			if i >= maxQualifiers || !pointerQualifiers[strings.TrimSuffix(w, ",")] {
				return false
			}
			continue
		}
		return i > 0 || head.alone
	}
	return false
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
