package main

import (
	"fmt"
	"io"
	"text/template"
	"unicode"
)

// The malay command (#210) builds ms-sentences-tatoeba-en: Tatoeba's
// Standard Malay sentences (zsm, never Indonesian ind) with English
// translations, filed under the enwiktionary-ms-en words their words are
// or are built on, through the ms-forms index (server/tools/malaypacks), as
// the russian command files the Russian ones.

const malayUsage = `  go run ./tools/tatoeba malay --sentences zsm.tsv --sentences eng.tsv
      [--cc0 zsm_cc0.tsv ...] --links zsm-eng_links.tsv --tags tags.tsv --user-languages user_languages.tsv --reviews users_sentences.tsv
      --forms <ms-forms dir> --words <enwiktionary-ms-en dir> [--words <ms-en-ai dir>]
      --licence-page <tatoeba.org/en/downloads as read> --export-date YYYY-MM-DD --version <version> --out <dir> --reports <dir>
      [--rules rules.json] [--skip skip-ms.tsv]`

var malayLang = &filedLang{
	code: "ms", name: "Malay", issue: "#210",
	section:     func(r Rules) *FiledRules { return r.Malay },
	letter:      func(c rune) bool { return unicode.Is(unicode.Latin, c) },
	headwords:   true,
	licence:     msLicence,
	attribution: msAttribution(),
	notice:      msNotice, licenceText: msLicenceText, attributionTemplate: msAttributionTemplate,
}

func runMalay(args []string, log io.Writer) error {
	return runFiled(args, log, malayLang, malayUsage, "malay", nil, buildMalay)
}

// buildMalay builds the Malay pack and its reports.
func buildMalay(c filedConfig) error {
	c.lang = malayLang
	return buildFiled(c)
}

// The Malay pack's licence and credits: the sentences keep Tatoeba's CC BY
// 2.0 FR (some CC0 1.0); the filing under words derives from ms-forms
// (English Wiktionary, CC BY-SA 4.0).
const msLicence = "CC BY 2.0 FR (some sentences CC0 1.0); filing under words from ms-forms, CC BY-SA 4.0"

func msAttribution() string {
	return "Tatoeba (https://tatoeba.org) and its contributors; each sentence shows its owner and links to its Tatoeba page (full list: the pack's credits.tsv)" +
		"; filed under words with the ms-forms index (English Wiktionary contributors via kaikki.org and qinqin's affix rules, CC BY-SA 4.0)"
}

func msNotice(p FiledPack, date string, perWord int) string {
	tr := languageName[p.gloss()]
	return "Malay example sentences with " + tr + " translations from [Tatoeba](https://tatoeba.org), downloaded on " + date +
		", written by Tatoeba's contributors and shared under [CC BY 2.0 FR](" + byURI + "); " +
		"some are [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/). " +
		"Each sentence shows its owner (as listed by Tatoeba) and links to its page on Tatoeba, where it is shown in the app; " +
		"all of them are also listed in the pack's credits.tsv.\n\n" +
		"Only Tatoeba's Standard Malay sentences are used, never its Indonesian ones. qinqin chose these sentences with a program: it kept " +
		"sentences with " + withArticle(tr) + " translation, dropped flagged, negatively reviewed, duplicate and unsuitable ones and those with words " +
		"its form index does not know, and filed each under the dictionary words its words are or are built on, through the ms-forms " +
		"index (English Wiktionary and qinqin's affix rules, [CC BY-SA 4.0](" + bySAURI + ")), at most " + fmt.Sprint(perWord) +
		" a word, shortest first; a word that could come from several words is not filed. Sentences that a review by agents acting as " +
		"native-speaker teachers of Malay found unnatural, Indonesian, wrong or unsuitable are left out; no person has reviewed them yet. " +
		"The selection and the filing were made automatically and may contain errors."
}

func msLicenceText(tr string) string {
	return `Applies to: the Malay sentences and their ` + tr + ` translations in this
directory (sentences.json, credits.tsv), which come from Tatoeba
(https://tatoeba.org), and the filing of the sentences under dictionary words,
which qinqin generated with the ms-forms form index.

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
ms-forms and enwiktionary-ms-en packs (English Wiktionary,
https://en.wiktionary.org, via kaikki.org, and qinqin's affix rules), licensed
under the Creative Commons Attribution-ShareAlike 4.0 International licence
(CC BY-SA 4.0): ` + bySAURI + `
The full CC BY-SA 4.0 text ships with those packs.

CC0 1.0 Universal, verbatim from
https://creativecommons.org/publicdomain/zero/1.0/legalcode.txt

` + cc0Text
}

var msAttributionTemplate = template.Must(template.New("attribution").Parse(`# {{.Name}}

Malay example sentences with {{.Translation}} translations from Tatoeba
(https://tatoeba.org), a collection of sentences and translations written by
its contributors. Only Tatoeba's Standard Malay (zsm) sentences are used,
never its Indonesian (ind) ones.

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
  through the form index {{.Forms}} (English Wiktionary via kaikki.org and
  qinqin's affix rules, CC BY-SA 4.0,
  https://creativecommons.org/licenses/by-sa/4.0/), by each entry's key.
- Source: Tatoeba's files downloaded on {{.ExportDate}} by the malay-packs
  workflow (their URLs, sizes and SHA-256 are in that run's summary).
- Licence check: Tatoeba's downloads page as read on {{.ExportDate}}:
  {{.Statement}}
- Changes: qinqin's tool server/tools/tatoeba selected the sentences with
  rules.json (SHA-256 {{.RulesSum}}): only sentences with {{.ATranslation}}
  translation; orphaned, flagged, negatively reviewed, deny-listed,
  near-duplicate and too short or long (over {{.MaxRunes}} characters)
  sentences dropped, and those with a word the form index does not know; at
  most {{.MaxPerWord}} sentences per word, shortest first. A word that could
  come from several dictionary words, or from a word with several entries of
  its part of speech, is not filed. The sentences of the skip list
  (server/tools/tatoeba/skip-ms.tsv, SHA-256 {{.SkipSum}}, {{.SkipLines}} lines),
  which a review by agents acting as native-speaker teachers of Malay found
  unnatural, Indonesian, wrong or unsuitable, are left out; no person has
  reviewed them yet. The selection and the filing were made by a program and
  may contain errors.
- Contents: {{.Sentences}} sentences under {{.Groups}} words.
`))
