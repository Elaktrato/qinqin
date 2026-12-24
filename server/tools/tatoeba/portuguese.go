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

// The portuguese command (#744, Portuguese plan P6) builds
// pt-sentences-tatoeba-en and pt-sentences-tatoeba-de: Tatoeba's Portuguese
// sentences with one translation language each, filed under the pt-words
// entries their words are forms of, through the pt-forms index and the
// pt-lemma clitic rules (chama-se, dar-lhe-ei), as the russian command files
// the Russian ones. Tatoeba's por mixes both varieties, mostly Brazilian, so
// the sentences also go through the variety filter (variety.go): only
// European and neutral Portuguese is kept (ruling 8.11).

const portugueseUsage = `  go run ./tools/tatoeba portuguese --sentences por.tsv --sentences eng.tsv --sentences deu.tsv
      [--cc0 por_cc0.tsv ...] --links por-eng_links.tsv [--links por-deu_links.tsv] --tags tags.tsv --user-languages user_languages.tsv --reviews users_sentences.tsv
      --forms <pt-forms dir> --words <pt-words dir> [--lemma <pt-lemma dir>]
      --licence-page <tatoeba.org/en/downloads as read> --export-date YYYY-MM-DD --version <version> --out <dir> --reports <dir>
      [--rules rules.json] [--skip skip-pt.tsv]`

var portugueseLang = &filedLang{
	code: "pt", name: "European Portuguese", issue: "#744",
	section:   func(r Rules) *FiledRules { return r.Portuguese },
	letter:    func(c rune) bool { return unicode.Is(unicode.Latin, c) },
	headwords: true, clitics: true, variety: portugueseVariety,
	licence:     ptLicence,
	attribution: ptAttribution(),
	notice:      ptNotice, licenceText: ptLicenceText, attributionTemplate: ptAttributionTemplate,
}

func runPortuguese(args []string, log io.Writer) error {
	lemmaFlag := func(fs *flag.FlagSet, root *string) func(*filedConfig) error {
		dir := fs.String("lemma", "", "the pt-lemma pack (default <root>/plugins/data/pt-lemma)")
		return func(c *filedConfig) error {
			if c.Lemma = *dir; c.Lemma == "" {
				c.Lemma = filepath.Join(*root, "plugins", "data", "pt-lemma")
			}
			return nil
		}
	}
	return runFiled(args, log, portugueseLang, portugueseUsage, "portuguese", lemmaFlag, buildPortuguese)
}

// buildPortuguese builds the European Portuguese packs and their reports.
func buildPortuguese(c filedConfig) error {
	c.lang = portugueseLang
	if c.Lemma == "" {
		return fmt.Errorf("portuguese needs the pt-lemma pack (--lemma)")
	}
	raw, err := os.ReadFile(filepath.Join(c.Lemma, "rules.json"))
	if err != nil {
		return fmt.Errorf("pt-lemma: %w", err)
	}
	if c.clitics, err = lemma.Parse(raw); err != nil {
		return fmt.Errorf("pt-lemma: %w", err)
	}
	if c.clitics.Language != "pt" {
		return fmt.Errorf("%s: rules of language %q, want pt", c.Lemma, c.clitics.Language)
	}
	return buildFiled(c)
}

// The Portuguese packs' licence and credits: the sentences keep Tatoeba's
// CC BY 2.0 FR (some CC0 1.0); the filing under words derives from pt-forms
// (English and German Wiktionary, CC BY-SA 4.0), as the Russian packs' does
// from ru-forms (docs/sources.md, "Portuguese (European)").
const ptLicence = "CC BY 2.0 FR (some sentences CC0 1.0); filing under words from pt-forms, CC BY-SA 4.0"

func ptAttribution() string {
	return "Tatoeba (https://tatoeba.org) and its contributors; each sentence shows its owner and links to its Tatoeba page (full list: the pack's credits.tsv)" +
		"; filed under words with the pt-forms index (English and German Wiktionary contributors via kaikki.org, CC BY-SA 4.0)"
}

func ptNotice(p FiledPack, date string, perWord int) string {
	tr := languageName[p.gloss()]
	return "European Portuguese example sentences with " + tr + " translations from [Tatoeba](https://tatoeba.org), downloaded on " + date +
		", written by Tatoeba's contributors and shared under [CC BY 2.0 FR](" + byURI + "); " +
		"some are [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/). " +
		"Each sentence shows its owner (as listed by Tatoeba) and links to its page on Tatoeba, where it is shown in the app; " +
		"all of them are also listed in the pack's credits.tsv.\n\n" +
		"Tatoeba does not tell the Portuguese of Portugal and of Brazil apart, so qinqin kept only sentences that show no sign of " +
		"Brazilian Portuguese: it dropped those tagged Brazilian and those with a Brazilian word or spelling, a spelling from before " +
		"1990 or without its accent, the progressive with a gerund (estou falando), a pronoun before the verb at the start (Me diga) or a phrase " +
		"the teachers listed (todo mundo). " +
		"It kept sentences with " + withArticle(tr) + " translation, dropped flagged, negatively reviewed, duplicate and unsuitable ones and " +
		"those with words its form index does not know, and filed each under the dictionary words its words are forms of, through " +
		"the pt-forms index (Wiktionary, [CC BY-SA 4.0](" + bySAURI + ")), at most " + fmt.Sprint(perWord) + " a word: first those " +
		"without a usage less common in Portugal (você, em um), then the shortest; a word that could be a form of several words is not filed unless the word before it tells which. Sentences that a review by agents acting as " +
		"native-speaker teachers of European Portuguese found Brazilian, unnatural, wrong or unsuitable are left out; no person " +
		"has reviewed them yet. The selection and the filing were made automatically and may contain errors."
}

func ptLicenceText(tr string) string {
	return `Applies to: the European Portuguese sentences and their ` + tr + ` translations
in this directory (sentences.json, credits.tsv), which come from Tatoeba
(https://tatoeba.org), and the filing of the sentences under dictionary words,
which qinqin generated with the pt-forms form index.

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
pt-forms and pt-words packs (English Wiktionary, https://en.wiktionary.org,
and German Wiktionary, https://de.wiktionary.org, via kaikki.org), licensed
under the Creative Commons Attribution-ShareAlike 4.0 International licence
(CC BY-SA 4.0): ` + bySAURI + `
The full CC BY-SA 4.0 text ships with those packs. Words joined to their
pronouns by a hyphen (chama-se, dar-lhe-ei) were led to their verb with
qinqin's pt-lemma rules (CC BY-SA 4.0).

CC0 1.0 Universal, verbatim from
https://creativecommons.org/publicdomain/zero/1.0/legalcode.txt

` + cc0Text
}

var ptAttributionTemplate = template.Must(template.New("attribution").Parse(`# {{.Name}}

European Portuguese example sentences with {{.Translation}} translations from
Tatoeba (https://tatoeba.org), a collection of sentences and translations
written by its contributors.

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
  by each entry's key; words joined to pronouns by a hyphen (chama-se) are led
  to their verb by qinqin's pt-lemma rules (CC BY-SA 4.0).
- Source: Tatoeba's files downloaded on {{.ExportDate}} by the
  portuguese-packs workflow (their URLs, sizes and SHA-256 are in that run's
  summary).
- Licence check: Tatoeba's downloads page as read on {{.ExportDate}}:
  {{.Statement}}
- Changes: qinqin's tool server/tools/tatoeba selected the sentences with
  rules.json (SHA-256 {{.RulesSum}}): only sentences with {{.ATranslation}}
  translation; orphaned, flagged, negatively reviewed, deny-listed,
  near-duplicate and too short or long (over {{.MaxRunes}} characters)
  sentences dropped, and those with a word the form index does not know.
  Tatoeba has one code for the Portuguese of Portugal and of Brazil, so a
  variety filter dropped the sentences tagged Brazilian Portuguese and those
  with a Brazilian word or spelling, a spelling from before 1990 or without
  its accent, the progressive with a gerund, a pronoun before the verb at the start of a
  sentence or a phrase that agents acting as native-speaker teachers of
  European Portuguese listed as Brazilian. At most {{.MaxPerWord}} sentences
  per word: first those without a usage less common in Portugal (você, em
  um, colocar), then the shortest. A word that could be a form of several dictionary
  words, or of a word with several entries of its part of speech, is not
  filed. The sentences of the skip list (server/tools/tatoeba/skip-pt.tsv,
  SHA-256 {{.SkipSum}}, {{.SkipLines}} lines), which a review by agents acting
  as native-speaker teachers of European Portuguese found Brazilian,
  unnatural, wrong or unsuitable, are left out; no person has reviewed them
  yet. The selection and the filing were made by a program and may contain
  errors.
- Contents: {{.Sentences}} sentences under {{.Groups}} words.
`))
