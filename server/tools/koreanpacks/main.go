// Command koreanpacks builds the packs that make Korean a study language
// (#209, Korean plan K2). Run it from server/:
//
//	go run ./tools/koreanpacks build --krdict <clone>/krdict --version <version> --out <dir>
//	    [--pin tools/koreanpacks/pin.json]
//
// build reads the Basic Korean Dictionary's full XML export (한국어기초사전,
// the National Institute of Korean Language; a clone of the mirror
// github.com/spellcheck-ko/korean-dict-nikl at the commit pin.json names,
// every file checked against its SHA-256 there), strips the stray control
// characters the export holds, and writes into <dir>:
//
//   - ko-words: a language-only dictionary pack (format json, no meanings,
//     CC BY-SA 2.0 KR): one entry per krdict entry, keyed krdict:<id> so
//     homonyms stay apart, with its part of speech, its standard
//     pronunciation (reading type pron, vowel length marks dropped) and as
//     attrs: unit (phrase, idiom, proverb, grammar; none for a word),
//     homonym, level (krdict's beginner, intermediate, advanced; not TOPIK),
//     category (semantic category), topic, usage (krdict's usage note),
//     origin and originKind (hanja, hanja-mixed, loan), forms (the sample
//     conjugated forms, JSON [{w, p}]) and related (JSON [{type, key,
//     word}]). Grammar expressions (문법‧표현) are entries of part of speech
//     grammar; phrases, idioms and proverbs keep krdict's headword as
//     written. The dictionary's media are never read into a pack;
//
//   - krdict-en and krdict-es: one meaning pack per language pair (format
//     glosses-json), each sense's equivalent split into short meanings
//     (meanings in words.go has the rule), corrected by overrides.tsv,
//     then cleared of placeholder, repeated and covered senses (senses.go);
//
//   - REPORT.md: the counts.
//
//     go run ./tools/koreanpacks lemma-rules [--out ../plugins/data/ko-lemma/rules.json]
//
// lemma-rules writes the rule table of the ko-lemma pack (lemma.go): the rules that lead
// 학교에서는, 갔어요 and 추워서 back to 학교, 가다 and 춥다.
//
//	go run ./tools/koreanpacks wiktionary --words <dir>/ko-words --extract <kaikki Korean JSONL> --version <v> --out <dir>
//
// wiktionary (Korean plan K4) writes ko-words-wiktionary (a language-only
// word pack, keys enwikt:<word>|<pos>) and enwiktionary-ko-en (their English
// meanings, coarse senses labelled and last) from kaikki.org's extract of
// English Wiktionary's Korean entries: the Hangul words of two syllables or
// more that ko-words lacks, with their pronunciation and Hanja when given
// (wiktionary.go).
//
//	go run ./tools/koreanpacks frequency --words <dir>/ko-words --words <dir>/ko-words-wiktionary
//	    --list ko_full.txt [--meanings <dir>/krdict-en ...] --version <v> --out <dir>
//
// frequency (K5a) checks FrequencyWords' ko_full.txt against
// frequency-pin.json and writes ko-frequency: each listed form's count added
// to the words the ko-lemma rules lead it to and to their particles (the
// rule for a form read several ways is in frequency.go and REPORT-frequency.md),
// less frequency-stoplist.tsv, with frequency-contractions.tsv for contracted
// spoken forms; with --meanings also gaps.tsv, the frequent words a pair has
// no meaning for.
//
//	go run ./tools/koreanpacks levels --words <dir>/ko-words --frequency <dir>/ko-frequency --version <v> --out <dir>
//
// levels (K5b) writes ko-levels: krdict's own learner levels (not TOPIK),
// each most frequent first, the advanced level split into its 2,000 most
// frequent words and the rest (levels.go).
//
//	go run ./tools/koreanpacks hanja --unihan ../plugins/data/unihan/Unihan.zip --version <Unihan version> --out ../plugins/data
//
// hanja (K9) writes ko-hanja-chars (a Korean character entry for every Hanja
// Unihan gives a Hangul reading) and ko-hanja (the 1,800 education Hanja as
// a levels pack) from the Unicode Unihan database (hanja.go).
//
//	go run ./tools/koreanpacks decks --out ../plugins/data/ko-decks/decks.json [--words <dir>/ko-words]
//
// decks (K17) writes the ko-decks theme decks' decks.json from
// theme-decks.json and, with --words, checks every deck word's krdict key
// against a ko-words build (decks.go).
//
//	go run ./tools/koreanpacks ai-input --krdict <clone>/krdict --order <dir>/ko-levels --out <dir>
//	go run ./tools/koreanpacks aipack --words <dir>/ko-words --meanings <dir>/krdict-en
//	    --glosses tools/koreanpacks/ai-glosses-de.jsonl.gz --version <v> --out <dir>
//
// ai-input writes the input batches of ko-de-ai, the AI-written German
// meanings of the beginner and intermediate words: per sense krdict's
// English and Spanish meanings and its English and Korean definitions
// (aiinput.go); aipack builds ko-de-ai from the AI's answers committed
// beside this file (ai.go).
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "koreanpacks:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) > 0 && args[0] == "lemma-rules" {
		fs := flag.NewFlagSet("lemma-rules", flag.ContinueOnError)
		fs.SetOutput(stderr)
		path := fs.String("out", "../plugins/data/ko-lemma/rules.json", "the rule table to write")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		return writeLemmaRules(*path)
	}
	if len(args) > 0 {
		switch args[0] {
		case "frequency":
			return runFrequency(args[1:], stdout)
		case "levels":
			return runLevels(args[1:], stdout)
		case "wiktionary":
			return runWiktionary(args[1:], stdout)
		case "hanja":
			return runHanja(args[1:], stdout)
		case "decks":
			return runDecks(args[1:], stdout)
		case "ai-input":
			return runAIInput(args[1:], stdout)
		case "aipack":
			return runAIPack(args[1:], stdout)
		}
	}
	if len(args) == 0 || args[0] != "build" {
		return errors.New("usage: koreanpacks build --krdict <dir> --version <version> --out <dir> [--pin <pin.json>] [--overrides <file>]\n       koreanpacks lemma-rules [--out <rules.json>]")
	}
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var c buildConfig
	fs.StringVar(&c.krdict, "krdict", "", "the export's krdict folder (001.xml ...)")
	fs.StringVar(&c.version, "version", "", "the packs' version")
	fs.StringVar(&c.out, "out", "", "the output folder")
	fs.StringVar(&c.pin, "pin", "tools/koreanpacks/pin.json", "the pin of the export")
	fs.StringVar(&c.overrides, "overrides", "", "a meaning-overrides file instead of the embedded overrides.tsv (tests)")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if c.krdict == "" || c.version == "" || c.out == "" {
		return errors.New("build needs --krdict, --version and --out")
	}
	return build(c, stdout)
}
