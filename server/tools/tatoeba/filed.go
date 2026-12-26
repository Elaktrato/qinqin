package main

import (
	"strings"
	"text/template"
	"unicode"
)

// The filed sentence packs: Tatoeba's sentences of one language with one
// translation language each, lemmatised through the language's form index
// and filed under the entries of its words packs by entry key. Russian
// (#720, the russian command) and European Portuguese (#744, the portuguese
// command) are built this way; filedLang holds what differs between them.
type filedLang struct {
	code, name, issue string // "ru", "Russian", "#720"
	// section is the language's section of rules.json.
	section func(Rules) *FiledRules
	// letter reports a letter of the language's script: a word with any
	// other letter is not in the form index.
	letter func(rune) bool
	// stress: the groups carry the entry's stressed form as their reading
	// (Russian); without it they carry none.
	stress bool
	// headwords: a word spelled like a headword of the words packs is a
	// form of it (a form index that holds no row for the lemma itself).
	headwords bool
	// clitics: words with a hyphen are led to their verb forms by the
	// language's clitic rules (the pt-lemma pack, filedConfig.Lemma).
	clitics bool
	// lemmaTable: the language has no form index; its words are led to
	// the words packs' headwords by its lemma rules (ko-lemma,
	// filedConfig.Lemma), and a word read several ways goes to the reading
	// ranked first (korean_link.go).
	lemmaTable bool
	// contractions: English clitics after an apostrophe (english.go,
	// contraction): don't is read as do, I'm and Tom's as I and Tom.
	contractions bool
	// elision: a word before an apostrophe keeps it, as the words packs
	// write an elided word (Italian dell'acqua: dell' and acqua; l'uomo:
	// l' and uomo; the typographic ’ read as '), and a word in finals keeps
	// an apostrophe that ends it (po', mo'). nil: an apostrophe splits words
	// and is dropped.
	elision *elision
	// pieces: an elided word and the next that are one headword together are
	// one word, and a hyphenated word that is no headword is its pieces
	// (French aujourd'hui, dit-il: joinPieces in french.go).
	pieces bool
	// variety: the sentences go through the variety filter (variety.go),
	// with these names; nil: no filter.
	variety *varietyNames
	// The packs' licence, credit, notice, LICENSE and ATTRIBUTION.md.
	licence, attribution string
	notice               func(p FiledPack, date string, perWord int) string
	licenceText          func(translation string) string
	attributionTemplate  *template.Template
}

// elision is a language's rule for words written with an apostrophe
// (filedLang.elision).
type elision struct {
	// finals are the words (lower case, without the apostrophe) that keep an
	// apostrophe after them when no letter follows: the truncated words
	// (Italian po', mo', be'), never a quotation mark after any word.
	finals map[string]bool
}

// languageName names a pack's translation language in its texts.
var languageName = map[string]string{"en": "English", "de": "German", "hr": "Croatian"}

// withArticle is a language name with its indefinite article: "an English", "a German".
func withArticle(name string) string {
	if name != "" && strings.ContainsRune("AEIOU", rune(name[0])) {
		return "an " + name
	}
	return "a " + name
}

var russianLang = &filedLang{
	code: "ru", name: "Russian", issue: "#720",
	section:     func(r Rules) *FiledRules { return r.Russian },
	letter:      func(c rune) bool { return unicode.Is(unicode.Cyrillic, c) },
	stress:      true,
	licence:     ruLicence,
	attribution: ruAttribution(),
	notice:      ruNotice, licenceText: ruLicenceText, attributionTemplate: ruAttributionTemplate,
}
