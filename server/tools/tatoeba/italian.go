package main

import (
	"fmt"
	"io"
	"text/template"
	"unicode"
)

// The italian command builds it-sentences-tatoeba-en and
// it-sentences-tatoeba-de: Tatoeba's Italian sentences with one translation
// language each, filed under the it-words entries their words are forms of,
// through the it-forms index (server/tools/romancepacks), as the lithuanian
// command files the Lithuanian ones. The romance-packs workflow downloads the
// files on the day it builds. A word spelled like a headword is a form of it
// (it-forms has no row for a word that does not inflect: perché, molto), and an
// elided word keeps its apostrophe (dell'acqua: dell' and acqua; l'uomo: l' and
// uomo), as it-words writes it; po', mo' and the other truncated words keep
// theirs too.

const italianUsage = `  go run ./tools/tatoeba italian --sentences ita.tsv --sentences eng.tsv --sentences deu.tsv
      [--cc0 ita_cc0.tsv ...] --links ita-eng_links.tsv [--links ita-deu_links.tsv] --tags tags.tsv --user-languages user_languages.tsv --reviews users_sentences.tsv
      --forms <it-forms dir> --words <it-words dir>
      --licence-page <tatoeba.org/en/downloads as read> --export-date YYYY-MM-DD --version <version> --out <dir> --reports <dir>
      [--rules rules.json] [--skip skip-it.tsv]`

// italianFinals are the truncated words that end in an apostrophe (it-words
// headwords): po' (poco), mo' (modo) and be' (bene). The imperatives di',
// fa', va', sta' and da' are left out: they are also the common words di, fa,
// va, sta and da, and an apostrophe after one of them is more often a closing
// quotation mark ('Lui va').
var italianFinals = map[string]bool{"po": true, "mo": true, "be": true}

var italianLang = &filedLang{
	code: "it", name: "Italian", issue: "Italian plan",
	section:     func(r Rules) *FiledRules { return r.Italian },
	letter:      func(c rune) bool { return unicode.Is(unicode.Latin, c) },
	headwords:   true,
	elision:     &elision{finals: italianFinals},
	licence:     romanceLicence("it"),
	attribution: romanceAttribution("it"),
	notice:      itNotice, licenceText: romanceLicenceText("Italian", "it"), attributionTemplate: itAttributionTemplate,
}

func runItalian(args []string, log io.Writer) error {
	return runFiled(args, log, italianLang, italianUsage, "italian", nil, buildItalian)
}

// buildItalian builds the Italian packs and their reports.
func buildItalian(c filedConfig) error {
	c.lang = italianLang
	return buildFiled(c)
}

// romanceLicence is the licence of a Romance language's sentence packs (built
// from server/tools/romancepacks' packs): the sentences keep Tatoeba's CC BY
// 2.0 FR (some CC0 1.0); the filing under words derives from <code>-forms and
// <code>-words (English and German Wiktionary, CC BY-SA 4.0).
func romanceLicence(code string) string {
	return "CC BY 2.0 FR (some sentences CC0 1.0); filing under words from " + code + "-forms and " + code + "-words, CC BY-SA 4.0"
}

func romanceAttribution(code string) string {
	return "Tatoeba (https://tatoeba.org) and its contributors; each sentence shows its owner and links to its Tatoeba page (full list: the pack's credits.tsv)" +
		"; filed under the words of " + code + "-words with the " + code + "-forms index (English and German Wiktionary contributors via kaikki.org, CC BY-SA 4.0)"
}

func itNotice(p FiledPack, date string, perWord int) string {
	tr := languageName[p.gloss()]
	return "Italian example sentences with " + tr + " translations from [Tatoeba](https://tatoeba.org), downloaded on " + date +
		", written by Tatoeba's contributors and shared under [CC BY 2.0 FR](" + byURI + "); " +
		"some are [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/). " +
		"Each sentence shows its owner (as listed by Tatoeba) and links to its page on Tatoeba, where it is shown in the app; " +
		"all of them are also listed in the pack's credits.tsv.\n\n" +
		"qinqin chose these sentences with a program: it kept sentences with " + withArticle(tr) + " translation, dropped flagged, " +
		"negatively reviewed, duplicate and unsuitable ones and those with words its form index does not know, and filed each " +
		"under the dictionary words its words are forms of (it-words, through the it-forms index: Wiktionary, [CC BY-SA 4.0](" + bySAURI + ")), " +
		"at most " + fmt.Sprint(perWord) + " a word, shortest first; an elided word (dell', l') is filed under its own entry, and a word " +
		"that could be a form of several words is filed under the one the rules name or not at all. The sentences of qinqin's skip list " +
		"(skip-it.tsv) are left out; no person has reviewed the sentences. The selection and the filing were made automatically and may contain errors."
}

// romanceLicenceText is the LICENSE of a Romance language's sentence packs.
func romanceLicenceText(name, code string) func(tr string) string {
	return func(tr string) string {
		return `Applies to: the ` + name + ` sentences and their ` + tr + ` translations
in this directory (sentences.json, credits.tsv), which come from Tatoeba
(https://tatoeba.org), and the filing of the sentences under dictionary words,
which qinqin generated with the ` + code + `-forms form index.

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
` + code + `-forms and ` + code + `-words packs (English Wiktionary, https://en.wiktionary.org,
and German Wiktionary, https://de.wiktionary.org, via kaikki.org), licensed
under the Creative Commons Attribution-ShareAlike 4.0 International licence
(CC BY-SA 4.0): ` + bySAURI + `
The full CC BY-SA 4.0 text ships with those packs.

CC0 1.0 Universal, verbatim from
https://creativecommons.org/publicdomain/zero/1.0/legalcode.txt

` + cc0Text
	}
}

var itAttributionTemplate = template.Must(template.New("attribution").Parse(itAttributionText))

// itAttributionText is the ATTRIBUTION.md of the Italian packs (french.go adapts it).
const itAttributionText = `# {{.Name}}

Italian example sentences with {{.Translation}} translations from Tatoeba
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
  by each entry's key; an elided word (dell', l') keeps its apostrophe and is
  filed under its own entry.
- Source: Tatoeba's files downloaded on {{.ExportDate}} by the romance-packs
  workflow (their URLs, sizes and SHA-256 are in that run's summary).
- Licence check: Tatoeba's downloads page as read on {{.ExportDate}}:
  {{.Statement}}
- Changes: qinqin's tool server/tools/tatoeba selected the sentences with
  rules.json (SHA-256 {{.RulesSum}}): only sentences with {{.ATranslation}}
  translation; orphaned, flagged, negatively reviewed, deny-listed,
  near-duplicate and too short or long (over {{.MaxRunes}} characters)
  sentences dropped, and those with a word the form index does not know; at
  most {{.MaxPerWord}} sentences per word, shortest first. A word that could be
  a form of several dictionary words, or of a word with several entries of
  its part of speech, is filed under the one the rules in
  server/tools/tatoeba/rules.json name (a part-of-speech order and named
  readings), or not at all. {{if .SkipLines}}The sentences of the skip list
  (server/tools/tatoeba/skip-it.tsv, SHA-256 {{.SkipSum}}, {{.SkipLines}} lines,
  each with its reason) are left out; no person has reviewed the sentences.{{else}}No review by agents acting as teachers has been made yet
  (the skip list server/tools/tatoeba/skip-it.tsv, SHA-256 {{.SkipSum}}, is
  empty), and no person has reviewed the sentences.{{end}} The selection and
  the filing were made by a program and may contain errors.
- Contents: {{.Sentences}} sentences under {{.Groups}} words.
`
