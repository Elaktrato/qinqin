package main

import (
	"fmt"
	"io"
	"strings"
	"text/template"
	"unicode"
)

// The english command (English plan) builds en-sentences-tatoeba-de and
// en-sentences-tatoeba-hr: Tatoeba's English sentences with German or
// Croatian translations, filed under the en-words entries their words are
// forms of, through the en-forms index (server/tools/englishpacks), as the
// russian command files the Russian ones. The english-packs workflow
// downloads the files on the day it builds. A word spelled like a headword
// is a form of it (en-forms has no row for a word that does not inflect:
// the, very).

const englishUsage = `  go run ./tools/tatoeba english --sentences eng.tsv --sentences deu.tsv --sentences hrv.tsv
      [--cc0 eng_cc0.tsv ...] --links eng-deu_links.tsv --links eng-hrv_links.tsv --tags tags.tsv --user-languages user_languages.tsv --reviews users_sentences.tsv
      --forms <en-forms dir> --words <en-words dir>
      --licence-page <tatoeba.org/en/downloads as read> --export-date YYYY-MM-DD --version <version> --out <dir> --reports <dir>
      [--rules rules.json] [--skip skip-en.tsv]`

var englishLang = &filedLang{
	code: "en", name: "English", issue: "English plan",
	section:      func(r Rules) *FiledRules { return r.English },
	letter:       func(c rune) bool { return unicode.Is(unicode.Latin, c) },
	headwords:    true,
	contractions: true,
	licence:      enLicence,
	attribution:  enAttribution(),
	notice:       enNotice, licenceText: enLicenceText, attributionTemplate: enAttributionTemplate,
}

func runEnglish(args []string, log io.Writer) error {
	return runFiled(args, log, englishLang, englishUsage, "english", nil, buildEnglish)
}

// buildEnglish builds the English packs and their reports.
func buildEnglish(c filedConfig) error {
	c.lang = englishLang
	return buildFiled(c)
}

// The English packs' licence and credits: the sentences keep Tatoeba's CC
// BY 2.0 FR (some CC0 1.0); the filing under words derives from en-forms
// and en-words (English Wiktionary, CC BY-SA 4.0).
const enLicence = "CC BY 2.0 FR (some sentences CC0 1.0); filing under words from en-forms and en-words, CC BY-SA 4.0"

func enAttribution() string {
	return "Tatoeba (https://tatoeba.org) and its contributors; each sentence shows its owner and links to its Tatoeba page (full list: the pack's credits.tsv)" +
		"; filed under the words of en-words with the en-forms index (English Wiktionary contributors via kaikki.org, CC BY-SA 4.0)"
}

func enNotice(p FiledPack, date string, perWord int) string {
	tr := languageName[p.gloss()]
	return "English example sentences with " + tr + " translations from [Tatoeba](https://tatoeba.org), downloaded on " + date +
		", written by Tatoeba's contributors and shared under [CC BY 2.0 FR](" + byURI + "); " +
		"some are [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/). " +
		"Each sentence shows its owner (as listed by Tatoeba) and links to its page on Tatoeba, where it is shown in the app; " +
		"all of them are also listed in the pack's credits.tsv.\n\n" +
		"qinqin chose these sentences with a program: it kept sentences with " + withArticle(tr) + " translation, dropped flagged, " +
		"negatively reviewed, duplicate and unsuitable ones and those with words its form index does not know, and filed each " +
		"under the dictionary words its words are forms of (en-words, through the en-forms index: Wiktionary, [CC BY-SA 4.0](" + bySAURI + ")), " +
		"at most " + fmt.Sprint(perWord) + " a word, shortest first; a word that could be a form of several words is filed under the one the rules name or not at all. " +
		"Tatoeba's English is British or American as each contributor wrote it. The sentences of qinqin's skip list (skip-en.tsv: " +
		"wrong English, a wrong word or translation) are left out; no person has reviewed the sentences. The selection and the " +
		"filing were made automatically and may contain errors."
}

func enLicenceText(tr string) string {
	return `Applies to: the English sentences and their ` + tr + ` translations in this
directory (sentences.json, credits.tsv), which come from Tatoeba
(https://tatoeba.org), and the filing of the sentences under dictionary words,
which qinqin generated with the en-forms form index.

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
en-forms and en-words packs (English Wiktionary, https://en.wiktionary.org,
via kaikki.org), licensed under the Creative Commons Attribution-ShareAlike
4.0 International licence (CC BY-SA 4.0): ` + bySAURI + `
The full CC BY-SA 4.0 text ships with those packs.

CC0 1.0 Universal, verbatim from
https://creativecommons.org/publicdomain/zero/1.0/legalcode.txt

` + cc0Text
}

var enAttributionTemplate = template.Must(template.New("attribution").Parse(`# {{.Name}}

English example sentences with {{.Translation}} translations from Tatoeba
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
  through the form index {{.Forms}} (English Wiktionary via kaikki.org,
  CC BY-SA 4.0, https://creativecommons.org/licenses/by-sa/4.0/), by each
  entry's key.
- Source: Tatoeba's files downloaded on {{.ExportDate}} by the english-packs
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
  server/tools/tatoeba/rules.json name (a part-of-speech order, named readings
  and lemmas), or not at all. {{if .SkipLines}}The sentences of the skip list
  (server/tools/tatoeba/skip-en.tsv, SHA-256 {{.SkipSum}}, {{.SkipLines}} lines,
  each with its reason) are left out; no person has reviewed the sentences.{{else}}No review by agents acting as teachers has been made yet
  (the skip list server/tools/tatoeba/skip-en.tsv, SHA-256 {{.SkipSum}}, is
  empty), and no person has reviewed the sentences.{{end}} The selection and
  the filing were made by a program and may contain errors.
- Contents: {{.Sentences}} sentences under {{.Groups}} words.
`))

// negatives are the negative contractions with the verb form each stands for
// (don't: do, won't: will); the n't is dropped, as the form index has no
// contractions.
var negatives = map[string]string{
	"don't": "do", "doesn't": "does", "didn't": "did", "isn't": "is", "aren't": "are", "wasn't": "was",
	"weren't": "were", "haven't": "have", "hasn't": "has", "hadn't": "had", "won't": "will", "wouldn't": "would",
	"can't": "can", "couldn't": "could", "shouldn't": "should", "mustn't": "must", "needn't": "need", "shan't": "shall",
	"ain't": "be",
}

// clitics are the endings after an apostrophe that are no word of their own
// for the filing: I'm, you're, we've, she'll, he'd, Tom's.
var clitics = map[string]bool{"s": true, "m": true, "re": true, "ve": true, "ll": true, "d": true}

// contraction reads an English word rs[i:j] followed by an apostrophe and a
// clitic: a negative contraction as its verb form (don't: do), a word with
// another clitic as the word alone (I'm: I). end is where the reading stops
// (after the clitic); ok is false for any other apostrophe (o'clock).
func contraction(rs []rune, i, j int) (read string, end int, ok bool) {
	if j+1 >= len(rs) || rs[j] != '\'' && rs[j] != '’' || !unicode.IsLetter(rs[j+1]) {
		return "", j, false
	}
	k := j + 1
	for k < len(rs) && unicode.IsLetter(rs[k]) {
		k++
	}
	word, clitic := string(rs[i:j]), strings.ToLower(string(rs[j+1:k]))
	if clitic == "t" {
		if v, ok := negatives[strings.ToLower(word)+"'t"]; ok {
			if unicode.IsUpper(rs[i]) {
				v = strings.ToUpper(v[:1]) + v[1:]
			}
			return v, k, true
		}
		return "", j, false
	}
	if clitics[clitic] {
		return word, k, true
	}
	return "", j, false
}
