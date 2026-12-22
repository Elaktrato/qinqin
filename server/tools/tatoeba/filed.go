package main

import (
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
	// headwords: a word spelled like a headword of the words packs is a
	// form of it (a form index that holds no row for the lemma itself).
	headwords bool
	// The packs' licence, credit, notice, LICENSE and ATTRIBUTION.md.
	licence, attribution string
	notice               func(p FiledPack, date string, perWord int) string
	licenceText          func(translation string) string
	attributionTemplate  *template.Template
}

// languageName names a pack's translation language in its texts.
var languageName = map[string]string{"en": "English", "de": "German"}

var russianLang = &filedLang{
	code: "ru", name: "Russian", issue: "#720",
	section:     func(r Rules) *FiledRules { return r.Russian },
	letter:      func(c rune) bool { return unicode.Is(unicode.Cyrillic, c) },
	licence:     ruLicence,
	attribution: ruAttribution(),
	notice:      ruNotice, licenceText: ruLicenceText, attributionTemplate: ruAttributionTemplate,
}
