package main

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"text/template"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/lemmaforms"
)

// The french command builds fr-sentences-tatoeba-en and
// fr-sentences-tatoeba-de: Tatoeba's French sentences with one translation
// language each, filed under the fr-words entries their words are forms of,
// through the fr-forms index (server/tools/romancepacks), as the italian
// command files the Italian ones. An elided word keeps its apostrophe (l'homme:
// l' and homme; qu'il: qu' and il), as fr-words writes it, unless the whole is
// a headword (aujourd'hui, quelqu'un, d'accord). A word joined by hyphens that
// is no headword is read by its pieces (dit-il: dit and il; mange-t-il: mange and
// il, the t between them no word; va-t'en: va, t' and en), as the Reader reads
// it; peut-être, a-t-il and grand-mère stay whole.

const frenchUsage = `  go run ./tools/tatoeba french --sentences fra.tsv --sentences eng.tsv --sentences deu.tsv
      [--cc0 fra_cc0.tsv ...] --links fra-eng_links.tsv [--links fra-deu_links.tsv] --tags tags.tsv --user-languages user_languages.tsv --reviews users_sentences.tsv
      --forms <fr-forms dir> --words <fr-words dir>
      --licence-page <tatoeba.org/en/downloads as read> --export-date YYYY-MM-DD --version <version> --out <dir> --reports <dir>
      [--rules rules.json] [--skip skip-fr.tsv]`

var frenchLang = &filedLang{
	code: "fr", name: "French", issue: "French",
	section:     func(r Rules) *FiledRules { return r.French },
	letter:      func(c rune) bool { return unicode.Is(unicode.Latin, c) },
	headwords:   true,
	elision:     &elision{finals: map[string]bool{}},
	pieces:      true,
	licence:     romanceLicence("fr"),
	attribution: romanceAttribution("fr"),
	notice:      frNotice, licenceText: romanceLicenceText("French", "fr"), attributionTemplate: frAttributionTemplate,
}

func runFrench(args []string, log io.Writer) error {
	return runFiled(args, log, frenchLang, frenchUsage, "french", nil, buildFrench)
}

// buildFrench builds the French packs and their reports.
func buildFrench(c filedConfig) error {
	c.lang = frenchLang
	return buildFiled(c)
}

// joinPieces is the French reading of a sentence's words (filedLang.pieces):
// an elided word and the word after it that are one headword or one form of
// the form index together are one word (aujourd'hui, quelqu'un, quelqu'une,
// d'accord), and a hyphenated word that is neither (grands-mères, a form of
// grand-mère, stays whole) is its pieces, without the t that joins a verb to its pronoun
// (mange-t-il). Words of other languages pass unchanged.
func joinPieces(toks []wordToken, l *filedLang, words *wordIndex) []wordToken {
	if !l.pieces || words == nil {
		return toks
	}
	head := func(s string) bool {
		return len(words.headwords[strings.ToLower(s)]) > 0 || words.joined[lemmaforms.Key(l.code, s)]
	}
	var out []wordToken
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		if strings.HasSuffix(t.text, "'") && i+1 < len(toks) && !toks[i+1].pause && head(t.text+toks[i+1].text) {
			t.text += toks[i+1].text
			t.key = lemmaforms.Key(l.code, t.text)
			t.letters = t.letters && toks[i+1].letters
			i++
		}
		if !strings.ContainsAny(t.text, "-\u2011") || head(t.text) {
			out = append(out, t)
			continue
		}
		pieces := slices.DeleteFunc(strings.FieldsFunc(t.text, func(r rune) bool { return r == '-' || r == '\u2011' }),
			func(p string) bool { return p == "t" || p == "T" })
		// A verb and the pronouns after it (laisse-moi, dis-le, va-t'en): the
		// pronoun comes right after the verb.
		verbPronoun := len(pieces) > 1 && hyphenPronouns[strings.ToLower(pieces[1])]
		for n, p := range pieces {
			r, _ := utf8.DecodeRuneInString(p)
			pt := wordToken{text: p, key: lemmaforms.Key(l.code, p), capital: unicode.IsUpper(r), letters: t.letters}
			if n == 0 {
				pt.initial, pt.start, pt.pause, pt.verbFirst = t.initial, t.start, t.pause, verbPronoun
				pt.imperative = verbPronoun && objectPronouns[strings.ToLower(pieces[1])]
			} else {
				pt.pronounPiece = verbPronoun && hyphenPronouns[strings.ToLower(p)]
			}
			out = append(out, pt)
		}
		// va-t'en: the elided t' ends the token, en is the next one.
		if verbPronoun && strings.HasSuffix(t.text, "'") && i+1 < len(toks) && !toks[i+1].pause &&
			hyphenPronouns[strings.ToLower(toks[i+1].text)] {
			next := toks[i+1]
			next.pronounPiece = true
			out = append(out, next)
			i++
		}
	}
	return out
}

func frNotice(p FiledPack, date string, perWord int) string {
	tr := languageName[p.gloss()]
	return "French example sentences with " + tr + " translations from [Tatoeba](https://tatoeba.org), downloaded on " + date +
		", written by Tatoeba's contributors and shared under [CC BY 2.0 FR](" + byURI + "); " +
		"some are [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/). " +
		"Each sentence shows its owner (as listed by Tatoeba) and links to its page on Tatoeba, where it is shown in the app; " +
		"all of them are also listed in the pack's credits.tsv.\n\n" +
		"qinqin chose these sentences with a program: it kept sentences with " + withArticle(tr) + " translation, dropped flagged, " +
		"negatively reviewed, duplicate and unsuitable ones and those with words its form index does not know, and filed each " +
		"under the dictionary words its words are forms of (fr-words, through the fr-forms index: Wiktionary, [CC BY-SA 4.0](" + bySAURI + ")), " +
		"at most " + fmt.Sprint(perWord) + " a word, shortest first; an elided word (l', qu') is filed under its own entry, a word joined " +
		"by hyphens (dit-il) under the words of its pieces, and a word that could be a form of several words under the one the rules " +
		"name or not at all. The sentences of qinqin's skip list (skip-fr.tsv) are left out; no person has reviewed the sentences. " +
		"The selection and the filing were made automatically and may contain errors."
}

// frAttributionEdits turn the Italian ATTRIBUTION.md into the French one; french_test.go checks that each still
// matches the Italian text.
var frAttributionEdits = []string{
	"Italian example sentences", "French example sentences",
	"an elided word (dell', l') keeps its apostrophe and is\n  filed under its own entry.",
	"an elided word (l', qu') keeps its apostrophe and is\n  filed under its own entry, a word joined by hyphens (dit-il) under the\n  words of its pieces.",
	"skip-it.tsv", "skip-fr.tsv",
}

var frAttributionText = strings.NewReplacer(frAttributionEdits...).Replace(itAttributionText)

var frAttributionTemplate = template.Must(template.New("attribution").Parse(frAttributionText))

// hyphenPronouns are the pronouns a hyphen joins to a verb before them
// (laisse-moi, avez-vous, va-t'en), as in tools/ptfrequency/hyphen.go: when
// one follows the first piece, that piece is a verb when it can be
// (verbFirst) and the pronouns after it pronouns (pronounPiece).
var hyphenPronouns = map[string]bool{
	"je": true, "tu": true, "il": true, "elle": true, "on": true, "nous": true, "vous": true, "ils": true, "elles": true,
	"le": true, "la": true, "les": true, "lui": true, "leur": true, "moi": true, "toi": true, "y": true, "en": true,
	"ce": true, "te": true, "t'": true, "m'": true,
}

// objectPronouns are the hyphenPronouns that follow only an imperative (suis-moi,
// dis-le, va-t'en; not avez-vous, est-ce, a-t-il).
var objectPronouns = map[string]bool{
	"moi": true, "toi": true, "le": true, "la": true, "les": true, "lui": true, "leur": true, "y": true, "en": true,
	"m'": true, "t'": true,
}

// loadJoinedForms reads the keys of the forms written with a hyphen or an
// apostrophe from the form index (grands-mères, quelqu'une), which joinPieces
// keeps whole as the Reader does.
func loadJoinedForms(dirs []string, language string) (map[string]bool, error) {
	out := map[string]bool{}
	for _, dir := range dirs {
		r, err := openForms(dir)
		if err != nil {
			return nil, err
		}
		_, err = lemmaforms.Scan(language, r, func(row lemmaforms.Row) error {
			if strings.ContainsAny(row.Form, "-\u2011'\u2019") {
				out[lemmaforms.Key(language, row.Form)] = true
			}
			return nil
		})
		r.Close()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", dir, err)
		}
	}
	return out, nil
}
