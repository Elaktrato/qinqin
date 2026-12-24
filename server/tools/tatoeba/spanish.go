package main

import (
	"fmt"
	"io"
	"regexp"
	"text/template"
	"unicode"
)

// The spanish command (#207, Spanish plan S4) builds es-sentences-tatoeba-en
// and es-sentences-tatoeba-de: Tatoeba's Spanish sentences with one
// translation language each, filed under the es-words entries their words are
// forms of through the es-forms index (which holds the verbs with their
// pronouns joined too: dámelo, háblame), as the portuguese command files the
// Portuguese ones. Tatoeba's spa mixes the Spanish of Spain and of Latin
// America, so the sentences go through the variety filter (variety.go) with
// the spanish section's values: the Spanish of Spain is taught (owner,
// 2026-12-23), so a sentence tagged Latin American, or with a Latin American
// word (es-words' variety LatAm, or on the rules' list: vos), is dropped, and
// one with ustedes comes after the others of its word.

const spanishUsage = `  go run ./tools/tatoeba spanish --sentences spa.tsv --sentences eng.tsv --sentences deu.tsv
      [--cc0 spa_cc0.tsv ...] --links spa-eng_links.tsv [--links spa-deu_links.tsv] --tags tags.tsv --user-languages user_languages.tsv --reviews users_sentences.tsv
      --forms <es-forms dir> --words <es-words dir>
      --licence-page <tatoeba.org/en/downloads as read> --export-date YYYY-MM-DD --version <version> --out <dir> --reports <dir>
      [--rules rules.json] [--skip skip-es.tsv]`

// Markers of the Spanish variety filter, as variety-es.tsv and the report
// name them (the accent, progressive and proclisis markers stay Portuguese
// only: the spanish section names no such rules).
const (
	markLatAmTag  = "tagged Latin American Spanish"
	markLatAmWord = "a Latin American word"
	markOldSpell  = "a spelling no longer used"
)

// spanishVariety are the Spanish names: es-words' variety LatAm and old.
var spanishVariety = &varietyNames{
	other: "LatAm", old: "old", tag: markLatAmTag, word: markLatAmWord, oldMark: markOldSpell,
	marks: []string{markLatAmTag, markLatAmWord, markOldSpell, markAccent, markPhrase}, keptTagged: "Spanish of Spain",
	tagRe: regexp.MustCompile(`spain|espan|castil|peninsul|europe|latin|americ|mexic|argentin|rioplat|colombi|chile|venezuel|peru|cuba|urugua|puerto ric|caribe|andin|centroameric|vose|check|native|^@|\bes ?(es|mx|ar|419)\b`),
}

var spanishLang = &filedLang{
	code: "es", name: "Spanish", issue: "#207",
	section:   func(r Rules) *FiledRules { return r.Spanish },
	letter:    func(c rune) bool { return unicode.Is(unicode.Latin, c) },
	headwords: true, variety: spanishVariety,
	licence:     esLicence,
	attribution: esAttribution(),
	notice:      esNotice, licenceText: esLicenceText, attributionTemplate: esAttributionTemplate,
}

func runSpanish(args []string, log io.Writer) error {
	return runFiled(args, log, spanishLang, spanishUsage, "spanish", nil, buildSpanish)
}

// buildSpanish builds the Spanish packs and their reports.
func buildSpanish(c filedConfig) error {
	c.lang = spanishLang
	return buildFiled(c)
}

// The Spanish packs' licence and credits: the sentences keep Tatoeba's
// CC BY 2.0 FR (some CC0 1.0); the filing under words derives from es-forms
// (English and German Wiktionary, CC BY-SA 4.0; docs/sources.md, "Spanish").
const esLicence = "CC BY 2.0 FR (some sentences CC0 1.0); filing under words from es-forms, CC BY-SA 4.0"

func esAttribution() string {
	return "Tatoeba (https://tatoeba.org) and its contributors; each sentence shows its owner and links to its Tatoeba page (full list: the pack's credits.tsv)" +
		"; filed under words with the es-forms index (English and German Wiktionary contributors via kaikki.org, CC BY-SA 4.0)"
}

func esNotice(p FiledPack, date string, perWord int) string {
	tr := languageName[p.gloss()]
	return "Spanish example sentences with " + tr + " translations from [Tatoeba](https://tatoeba.org), downloaded on " + date +
		", written by Tatoeba's contributors and shared under [CC BY 2.0 FR](" + byURI + "); " +
		"some are [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/). " +
		"Each sentence shows its owner (as listed by Tatoeba) and links to its page on Tatoeba, where it is shown in the app; " +
		"all of them are also listed in the pack's credits.tsv.\n\n" +
		"Tatoeba does not tell the Spanish of Spain and of Latin America apart, so qinqin kept only sentences that show no sign of " +
		"Latin American Spanish: it dropped those tagged Latin American and those with a Latin American word (vos, computadora, celular) " +
		"or a phrase the teachers listed. " +
		"It kept sentences with " + withArticle(tr) + " translation, dropped flagged, negatively reviewed, duplicate and unsuitable ones and " +
		"those with words its form index does not know, and filed each under the dictionary words its words are forms of, through " +
		"the es-forms index (Wiktionary, [CC BY-SA 4.0](" + bySAURI + ")), at most " + fmt.Sprint(perWord) + " a word: first those " +
		"without ustedes (Spain says vosotros among friends), then the shortest; a word that could be a form of several words is filed under the one spelled like it. " +
		"Sentences that a review by agents acting as native-speaker teachers of Spanish from Spain found Latin American, unnatural, " +
		"wrong or unsuitable are left out; no person has reviewed them yet. The selection and the filing were made automatically and may contain errors."
}

func esLicenceText(tr string) string {
	return `Applies to: the Spanish sentences and their ` + tr + ` translations
in this directory (sentences.json, credits.tsv), which come from Tatoeba
(https://tatoeba.org), and the filing of the sentences under dictionary words,
which qinqin generated with the es-forms form index.

Sentence text on Tatoeba is licensed under the Creative Commons Attribution
2.0 France licence (CC BY 2.0 FR). As that licence allows (section 4a), this
file gives its Uniform Resource Identifier instead of a copy:

    https://creativecommons.org/licenses/by/2.0/fr/legalcode

The owner of each sentence (as listed by Tatoeba) and its page are in
credits.tsv and, on every sentence of sentences.json, in "id" and "by" (and
"tid" and "tby" for its translation), and qinqin shows them with the sentence.
Sentences marked "CC0 1.0" there were also released by Tatoeba under CC0 1.0
Universal, whose legal code is at the end of this file.

The filing under words ("word" and "key" of sentences.json) derives from the
es-forms and es-words packs (English Wiktionary, https://en.wiktionary.org,
and German Wiktionary, https://de.wiktionary.org, via kaikki.org), licensed
under the Creative Commons Attribution-ShareAlike 4.0 International licence
(CC BY-SA 4.0): ` + bySAURI + `
The full CC BY-SA 4.0 text ships with those packs.

CC0 1.0 Universal, verbatim from
https://creativecommons.org/publicdomain/zero/1.0/legalcode.txt

` + cc0Text
}

var esAttributionTemplate = template.Must(template.New("attribution").Parse(`# {{.Name}}

Spanish example sentences with {{.Translation}} translations from Tatoeba
(https://tatoeba.org), a collection of sentences and translations written by
its contributors.

- Licence: sentence text CC BY 2.0 FR
  (https://creativecommons.org/licenses/by/2.0/fr/); sentences Tatoeba also
  releases under CC0 1.0 are marked "CC0 1.0" in credits.tsv. See LICENSE.
- Owners: the app shows, under every Tatoeba sentence, "Tatoeba · <owner>"
  linked to the sentence's page on Tatoeba; the pack carries them on every
  sentence of sentences.json ("id" and "by": its Tatoeba id and owner; "tid" and
  "tby": the id and owner of its translation), so they are available offline.
  credits.tsv lists every sentence of this pack with its Tatoeba id, page
  (https://tatoeba.org/en/sentences/show/<id>), licence and owner (the Tatoeba
  username listed for it), and the same for its translation.
- Filing: the sentences are filed under the words of {{.Words}}
  through the form index {{.Forms}} (English and German Wiktionary via
  kaikki.org, CC BY-SA 4.0, https://creativecommons.org/licenses/by-sa/4.0/),
  by each entry's key; the verbs with their pronouns joined (dámelo) are forms
  in that index.
- Source: Tatoeba's files downloaded on {{.ExportDate}} by the spanish-packs
  workflow (their URLs, sizes and SHA-256 are in that run's summary).
- Licence check: Tatoeba's downloads page as read on {{.ExportDate}}:
  {{.Statement}}
- Changes: qinqin's tool server/tools/tatoeba selected the sentences with
  rules.json (SHA-256 {{.RulesSum}}): only sentences with {{.ATranslation}}
  translation; orphaned, flagged, negatively reviewed, deny-listed,
  near-duplicate and too short or long (over {{.MaxRunes}} characters)
  sentences dropped, and those with a word the form index does not know.
  Tatoeba has one code for the Spanish of Spain and of Latin America, so a
  variety filter dropped the sentences tagged Latin American Spanish and those
  with a Latin American word or a phrase that agents acting as native-speaker
  teachers of Spanish from Spain listed. At most {{.MaxPerWord}} sentences per
  word: first those without ustedes, then the shortest. The sentences of the
  skip list (server/tools/tatoeba/skip-es.tsv, SHA-256 {{.SkipSum}},
  {{.SkipLines}} lines), which a review by agents acting as native-speaker
  teachers of Spanish from Spain found Latin American, unnatural, wrong or
  unsuitable, are left out; no person has reviewed them yet. The selection and
  the filing were made by a program and may contain errors.
- Contents: {{.Sentences}} sentences under {{.Groups}} words.
`))
