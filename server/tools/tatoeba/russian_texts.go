package main

import (
	"fmt"
	"text/template"
)

// The Russian packs' licence and credits. The sentences keep Tatoeba's
// CC BY 2.0 FR (some CC0 1.0); the filing under words derives from ru-forms
// (CC BY-SA 4.0), as the zh and ja packs' readings derive from their
// dictionaries (docs/sources.md, "Russian").
const ruLicence = "CC BY 2.0 FR (some sentences CC0 1.0); filing under words from ru-forms, CC BY-SA 4.0"

func ruAttribution() string {
	return "Tatoeba (https://tatoeba.org) and its contributors; each sentence shows its owner and links to its Tatoeba page (full list: the pack's credits.tsv)" +
		"; filed under words with the ru-forms index (OpenRussian.org and OpenCorpora, CC BY-SA 4.0)"
}

func ruNotice(p FiledPack, date string, perWord int) string {
	tr := languageName[p.gloss()]
	return "Russian example sentences with " + tr + " translations from [Tatoeba](https://tatoeba.org), downloaded on " + date +
		", written by Tatoeba's contributors and shared under [CC BY 2.0 FR](" + byURI + "); " +
		"some are [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/). " +
		"Each sentence shows its owner (as listed by Tatoeba) and links to its page on Tatoeba, where it is shown in the app; " +
		"all of them are also listed in the pack's credits.tsv.\n\n" +
		"qinqin chose these sentences with a program: it kept sentences with " + withArticle(tr) + " translation, dropped flagged, " +
		"negatively reviewed, duplicate and unsuitable ones and those with words its form index does not know, and filed each " +
		"under the dictionary words its words are forms of, through the ru-forms index (OpenRussian and OpenCorpora, " +
		"[CC BY-SA 4.0](" + bySAURI + ")), at most " + fmt.Sprint(perWord) + " a word, shortest first; a word that could be a form of " +
		"several words is not filed. Sentences that a review by agents acting as native-speaker teachers of Russian found " +
		"unnatural, wrong or unsuitable are left out; no person has reviewed them yet. The selection and the filing were " +
		"made automatically and may contain errors."
}

func ruLicenceText(tr string) string {
	return `Applies to: the Russian sentences and their ` + tr + ` translations in this
directory (sentences.json, credits.tsv), which come from Tatoeba
(https://tatoeba.org), and the filing of the sentences under dictionary words,
which qinqin generated with the ru-forms form index.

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
from the ru-forms pack (OpenRussian.org, https://en.openrussian.org, and
OpenCorpora, https://opencorpora.org), licensed under the Creative Commons
Attribution-ShareAlike 4.0 International licence (CC BY-SA 4.0): ` + bySAURI + `
The full CC BY-SA 4.0 text ships with that pack (ru-forms/LICENSE).

CC0 1.0 Universal, verbatim from
https://creativecommons.org/publicdomain/zero/1.0/legalcode.txt

` + cc0Text
}

var ruAttributionTemplate = template.Must(template.New("attribution").Parse(`# {{.Name}}

Russian example sentences with {{.Translation}} translations from Tatoeba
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
  through the form index {{.Forms}} (OpenRussian.org and OpenCorpora,
  CC BY-SA 4.0, https://creativecommons.org/licenses/by-sa/4.0/), by each
  entry's key.
- Source: Tatoeba's files downloaded on {{.ExportDate}} by the russian-packs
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
  its part of speech, is not filed. The sentences of the skip list
  (server/tools/tatoeba/skip-ru.tsv, SHA-256 {{.SkipSum}}, {{.SkipLines}} lines),
  which a review by agents acting as native-speaker teachers of Russian found
  unnatural, wrong or unsuitable, are left out; no person has reviewed them
  yet. The selection and the filing were made by a program and may contain
  errors.
- Contents: {{.Sentences}} sentences under {{.Groups}} words.
`))
