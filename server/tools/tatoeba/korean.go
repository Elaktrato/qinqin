package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"text/template"
	"unicode"

	"qinqin/internal/lemma"
)

// The korean command (#209) builds ko-sentences-tatoeba-en and
// ko-sentences-tatoeba-de: Tatoeba's Korean sentences (kor) with English or
// German translations, filed under the ko-words entries their words are or
// are built on. Korean has no form index: the ko-lemma rules lead each word
// to its headword (korean_link.go).

const koreanUsage = `  go run ./tools/tatoeba korean --sentences kor.tsv --sentences eng.tsv --sentences deu.tsv
      [--cc0 kor_cc0.tsv ...] --links kor-eng_links.tsv --links kor-deu_links.tsv --tags tags.tsv --user-languages user_languages.tsv --reviews users_sentences.tsv
      --words <ko-words dir> [--lemma <ko-lemma dir>]
      --licence-page <tatoeba.org/en/downloads as read> --export-date YYYY-MM-DD --version <version> --out <dir> --reports <dir>
      [--rules rules.json] [--skip skip-ko.tsv]`

var koreanLang = &filedLang{
	code: "ko", name: "Korean", issue: "#209",
	section:     func(r Rules) *FiledRules { return r.Korean },
	letter:      func(c rune) bool { return unicode.Is(unicode.Hangul, c) },
	headwords:   true,
	lemmaTable:  true,
	licence:     koLicence,
	attribution: koAttribution(),
	notice:      koNotice, licenceText: koLicenceText, attributionTemplate: koAttributionTemplate,
}

func runKorean(args []string, log io.Writer) error {
	lemmaFlag := func(fs *flag.FlagSet, root *string) func(*filedConfig) error {
		dir := fs.String("lemma", "", "the ko-lemma pack (default <root>/plugins/data/ko-lemma)")
		return func(c *filedConfig) error {
			if c.Lemma = *dir; c.Lemma == "" {
				c.Lemma = filepath.Join(*root, "plugins", "data", "ko-lemma")
			}
			return nil
		}
	}
	return runFiled(args, log, koreanLang, koreanUsage, "korean", lemmaFlag, buildKorean)
}

// buildKorean reads the ko-lemma rules and builds the Korean packs and
// their reports.
func buildKorean(c filedConfig) error {
	c.lang = koreanLang
	if c.Lemma == "" {
		return fmt.Errorf("korean needs the ko-lemma pack (--lemma)")
	}
	var m struct{ ID, Version, Language, Type string }
	if err := readJSON(filepath.Join(c.Lemma, "manifest.json"), &m); err != nil {
		return fmt.Errorf("ko-lemma: %w", err)
	}
	if m.Language != "ko" || m.Type != "lemma-rules" {
		return fmt.Errorf("%s: not a lemma-rules pack of language ko", c.Lemma)
	}
	raw, err := os.ReadFile(filepath.Join(c.Lemma, "rules.json"))
	if err != nil {
		return fmt.Errorf("ko-lemma: %w", err)
	}
	if c.table, err = lemma.Parse(raw); err != nil {
		return fmt.Errorf("ko-lemma: %w", err)
	}
	if c.table.Language != "ko" {
		return fmt.Errorf("%s: rules of language %q, want ko", c.Lemma, c.table.Language)
	}
	c.tablePack = m.ID + " " + m.Version
	return buildFiled(c)
}

// The Korean packs' licence and credits: the sentences keep Tatoeba's CC BY
// 2.0 FR (some CC0 1.0); the filing under words derives from ko-words (the
// Basic Korean Dictionary, CC BY-SA 2.0 KR) through ko-lemma (CC BY-SA 4.0).
const koLicence = "CC BY 2.0 FR (some sentences CC0 1.0); filing under words from ko-words, CC BY-SA 2.0 KR"

func koAttribution() string {
	return "Tatoeba (https://tatoeba.org) and its contributors; each sentence shows its owner and links to its Tatoeba page (full list: the pack's credits.tsv)" +
		"; filed under the words of the Basic Korean Dictionary (National Institute of Korean Language, CC BY-SA 2.0 KR) with qinqin's ko-lemma rules (CC BY-SA 4.0)"
}

func koNotice(p FiledPack, date string, perWord int) string {
	tr := languageName[p.gloss()]
	return "Korean example sentences with " + tr + " translations from [Tatoeba](https://tatoeba.org), downloaded on " + date +
		", written by Tatoeba's contributors and shared under [CC BY 2.0 FR](" + byURI + "); " +
		"some are [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/). " +
		"Each sentence shows its owner (as listed by Tatoeba) and links to its page on Tatoeba, where it is shown in the app; " +
		"all of them are also listed in the pack's credits.tsv.\n\n" +
		"qinqin chose these sentences with a program: it kept sentences with " + withArticle(tr) + " translation, dropped flagged, negatively " +
		"reviewed, duplicate and unsuitable ones and those with words it could not lead to a dictionary word, and filed each under " +
		"the words of the National Institute of Korean Language's Basic Korean Dictionary ([CC BY-SA 2.0 KR](" + byKRURI + ")) its " +
		"words are or are built on, through qinqin's ko-lemma rules, at most " + fmt.Sprint(perWord) + " a word, shortest first; " +
		"a word read several ways goes to the most basic word, and is not filed when that does not decide. Sentences that a review " +
		"by agents acting as native-speaker teachers of Korean found unnatural, wrong or unsuitable are left out; no person has " +
		"reviewed them yet. The selection and the filing were made automatically and may contain errors."
}

// byKRURI is the CC BY-SA 2.0 KR licence of the Basic Korean Dictionary.
const byKRURI = "https://creativecommons.org/licenses/by-sa/2.0/kr/"

func koLicenceText(tr string) string {
	return `Applies to: the Korean sentences and their ` + tr + ` translations in this
directory (sentences.json, credits.tsv), which come from Tatoeba
(https://tatoeba.org), and the filing of the sentences under dictionary words,
which qinqin generated with the ko-words dictionary and the ko-lemma rules.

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
ko-words pack (the Basic Korean Dictionary, 한국어기초사전, of the National
Institute of Korean Language, https://krdict.korean.go.kr), licensed under the
Creative Commons Attribution-ShareAlike 2.0 Korea licence (CC BY-SA 2.0 KR):
` + byKRURI + `
The full licence text ships with that pack. The words were led to the
dictionary's headwords by qinqin's ko-lemma rules (CC BY-SA 4.0,
https://creativecommons.org/licenses/by-sa/4.0/).

CC0 1.0 Universal, verbatim from
https://creativecommons.org/publicdomain/zero/1.0/legalcode.txt

` + cc0Text
}

var koAttributionTemplate = template.Must(template.New("attribution").Parse(`# {{.Name}}

Korean example sentences with {{.Translation}} translations from Tatoeba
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
  (the Basic Korean Dictionary of the National Institute of Korean Language,
  CC BY-SA 2.0 KR, https://creativecommons.org/licenses/by-sa/2.0/kr/), by each
  entry's key; each word was led to its headword by the lemma rules
  {{.Forms}} (qinqin, CC BY-SA 4.0).
- Source: Tatoeba's files downloaded on {{.ExportDate}} by the korean-packs
  workflow (their URLs, sizes and SHA-256 are in that run's summary).
- Licence check: Tatoeba's downloads page as read on {{.ExportDate}}:
  {{.Statement}}
- Changes: qinqin's tool server/tools/tatoeba selected the sentences with
  rules.json (SHA-256 {{.RulesSum}}): only sentences with {{.ATranslation}}
  translation; orphaned, flagged, negatively reviewed, deny-listed,
  near-duplicate and too short or long (over {{.MaxRunes}} characters)
  sentences dropped, and those with a word the lemma rules lead to no
  dictionary word; at most {{.MaxPerWord}} sentences per word, shortest first.
  A word read several ways goes to the word with the most basic learner level,
  then the one fewer rules lead to, then a noun before a verb; a word still
  read several ways is not filed. The sentences of the skip list
  (server/tools/tatoeba/skip-ko.tsv, SHA-256 {{.SkipSum}}, {{.SkipLines}} lines),
  which a review by agents acting as native-speaker teachers of Korean found
  unnatural, wrong or unsuitable, are left out; no person has reviewed them
  yet. The selection and the filing were made by a program and may contain
  errors.
- Contents: {{.Sentences}} sentences under {{.Groups}} words.
`))
