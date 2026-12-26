package main

import (
	"fmt"
	"io"
	"text/template"
	"unicode"
)

// The lithuanian command (#206) builds lt-sentences-tatoeba-en and
// lt-sentences-tatoeba-de: Tatoeba's Lithuanian sentences with one
// translation language each, filed under the lt-words (and lt-words-ai)
// entries their words are forms of, through the lt-forms (and lt-forms-ai)
// index, as the russian command files the Russian ones. The lithuanian-packs
// workflow downloads the files on the day it builds. A word spelled like a
// headword is a form of it (lt-forms has no row for a word that does not
// inflect, ir, labai, nor for an AI-written word), and a group carries its
// entry's accented form as its reading (rankà).

const lithuanianUsage = `  go run ./tools/tatoeba lithuanian --sentences lit.tsv --sentences eng.tsv --sentences deu.tsv
      [--cc0 lit_cc0.tsv ...] --links lit-eng_links.tsv [--links lit-deu_links.tsv] --tags tags.tsv --user-languages user_languages.tsv --reviews users_sentences.tsv
      --forms <lt-forms dir> [--forms <lt-forms-ai dir>] --words <lt-words dir> [--words <lt-words-ai dir>]
      --licence-page <tatoeba.org/en/downloads as read> --export-date YYYY-MM-DD --version <version> --out <dir> --reports <dir>
      [--rules rules.json] [--skip skip-lt.tsv]`

var lithuanianLang = &filedLang{
	code: "lt", name: "Lithuanian", issue: "#206",
	section:     func(r Rules) *FiledRules { return r.Lithuanian },
	letter:      func(c rune) bool { return unicode.Is(unicode.Latin, c) },
	stress:      true,
	headwords:   true,
	licence:     ltLicence,
	attribution: ltAttribution(),
	notice:      ltNotice, licenceText: ltLicenceText, attributionTemplate: ltAttributionTemplate,
}

func runLithuanian(args []string, log io.Writer) error {
	return runFiled(args, log, lithuanianLang, lithuanianUsage, "lithuanian", nil, buildLithuanian)
}

// buildLithuanian builds the Lithuanian packs and their reports.
func buildLithuanian(c filedConfig) error {
	c.lang = lithuanianLang
	return buildFiled(c)
}

// The Lithuanian packs' licence and credits: the sentences keep Tatoeba's
// CC BY 2.0 FR (some CC0 1.0); the filing under words derives from lt-forms
// and lt-words (English and German Wiktionary, CC BY-SA 4.0) and their
// AI-written companions (CC BY-SA 4.0), as the Portuguese packs' does from
// pt-forms (docs/sources.md, "Lithuanian (#206)").
const ltLicence = "CC BY 2.0 FR (some sentences CC0 1.0); filing under words from lt-forms and lt-words, CC BY-SA 4.0"

func ltAttribution() string {
	return "Tatoeba (https://tatoeba.org) and its contributors; each sentence shows its owner and links to its Tatoeba page (full list: the pack's credits.tsv)" +
		"; filed under the words of lt-words with the lt-forms index (English and German Wiktionary contributors via kaikki.org, CC BY-SA 4.0) " +
		"and of lt-words-ai with lt-forms-ai (written by an AI model for qinqin, CC BY-SA 4.0)"
}

func ltNotice(p FiledPack, date string, perWord int) string {
	tr := languageName[p.gloss()]
	return "Lithuanian example sentences with " + tr + " translations from [Tatoeba](https://tatoeba.org), downloaded on " + date +
		", written by Tatoeba's contributors and shared under [CC BY 2.0 FR](" + byURI + "); " +
		"some are [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/). " +
		"Each sentence shows its owner (as listed by Tatoeba) and links to its page on Tatoeba, where it is shown in the app; " +
		"all of them are also listed in the pack's credits.tsv.\n\n" +
		"qinqin chose these sentences with a program: it kept sentences with " + withArticle(tr) + " translation, dropped flagged, " +
		"negatively reviewed, duplicate and unsuitable ones and those with words its form index does not know, and filed each " +
		"under the dictionary words its words are forms of (lt-words, through the lt-forms index: Wiktionary, [CC BY-SA 4.0](" + bySAURI + "); " +
		"lt-words-ai, through lt-forms-ai: written by an AI model), at most " + fmt.Sprint(perWord) + " a word, shortest first; a word that could be a form of " +
		"several words is not filed. Agents acting as native-speaker teachers of Lithuanian reviewed the sentences shown for the " +
		"most frequent words and left out the faulty ones (wrong Lithuanian, a wrong word or translation; REVIEW-lt.md); no person " +
		"has reviewed the sentences. The selection and the filing were made automatically and may contain errors."
}

func ltLicenceText(tr string) string {
	return `Applies to: the Lithuanian sentences and their ` + tr + ` translations in this
directory (sentences.json, credits.tsv), which come from Tatoeba
(https://tatoeba.org), and the filing of the sentences under dictionary words,
which qinqin generated with the lt-forms form index.

Sentence text on Tatoeba is licensed under the Creative Commons Attribution
2.0 France licence (CC BY 2.0 FR). As that licence allows (section 4a), this
file gives its Uniform Resource Identifier instead of a copy:

    https://creativecommons.org/licenses/by/2.0/fr/legalcode

The owner of each sentence (as listed by Tatoeba) and its page are in
credits.tsv and, on every sentence of sentences.json, in "id" and "by" (and
"tid" and "tby" for its translation), and qinqin shows them with the sentence.
Sentences marked "CC0 1.0" there were also released by Tatoeba under CC0 1.0
Universal, whose legal code is at the end of this file.

The filing under words ("word", "reading" and "key" of sentences.json) derives
from the lt-forms and lt-words packs (English Wiktionary,
https://en.wiktionary.org, and German Wiktionary, https://de.wiktionary.org,
via kaikki.org) and the lt-forms-ai and lt-words-ai packs (written by an AI
model for qinqin), licensed under the Creative Commons Attribution-ShareAlike
4.0 International licence (CC BY-SA 4.0): ` + bySAURI + `
The full CC BY-SA 4.0 text ships with those packs.

CC0 1.0 Universal, verbatim from
https://creativecommons.org/publicdomain/zero/1.0/legalcode.txt

` + cc0Text
}

var ltAttributionTemplate = template.Must(template.New("attribution").Parse(`# {{.Name}}

Lithuanian example sentences with {{.Translation}} translations from Tatoeba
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
  through the form index {{.Forms}} (lt-words and lt-forms: English and German
  Wiktionary via kaikki.org; lt-words-ai and lt-forms-ai, when given: written
  by an AI model for qinqin; all CC BY-SA 4.0,
  https://creativecommons.org/licenses/by-sa/4.0/), by each entry's key; a
  group's reading is its entry's accented form.
- Source: Tatoeba's files downloaded on {{.ExportDate}} by the
  lithuanian-packs workflow (their URLs, sizes and SHA-256 are in that run's
  summary).
- Licence check: Tatoeba's downloads page as read on {{.ExportDate}}:
  {{.Statement}}
- Changes: qinqin's tool server/tools/tatoeba selected the sentences with
  rules.json (SHA-256 {{.RulesSum}}): only sentences with {{.ATranslation}}
  translation; orphaned, flagged, negatively reviewed, deny-listed,
  near-duplicate and too short or long (over {{.MaxRunes}} characters)
  sentences dropped, and those with a word the form index does not know; at
  most {{.MaxPerWord}} sentences per word, shortest first. A word that could be
  a form of several dictionary words, or of a word with several entries of
  its part of speech, is not filed. {{if .SkipLines}}The sentences of the skip list
  (server/tools/tatoeba/skip-lt.tsv, SHA-256 {{.SkipSum}}, {{.SkipLines}} lines,
  each with its reason) are left out; no person has reviewed the sentences.{{else}}No review by agents acting as teachers has been made yet
  (the skip list server/tools/tatoeba/skip-lt.tsv, SHA-256 {{.SkipSum}}, is
  empty), and no person has reviewed the sentences.{{end}} The selection and
  the filing were made by a program and may contain errors.
- Contents: {{.Sentences}} sentences under {{.Groups}} words.
`))
