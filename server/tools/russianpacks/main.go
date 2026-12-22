// Command russianpacks builds the packs that make Russian a study language
// (#705, #710). Run it from server/:
//
//	go run ./tools/russianpacks build --openrussian <clone> --version <version> --out <dir>
//	    [--pin tools/russianpacks/pin.json] [--overrides tools/russianpacks/stress-overrides.tsv]
//	    [--enwiktionary <kaikki.org Russian JSONL>] [--dewiktionary <kaikki.org Russisch JSONL>]
//
// build reads OpenRussian's published export (a clone of
// github.com/Badestrand/russian-dictionary at the commit pin.json names;
// every file is checked against its SHA-256 there, and the LICENSE against
// CC BY-SA 4.0) and writes into <dir>:
//
//   - ru-words: a language-only dictionary pack (format json, no meanings):
//     one entry per word with its stressed form (reading type stress), its
//     part of speech, its grammar (gender, animacy, aspect and partners,
//     singular or plural only, indeclinable) and its declension,
//     conjugation and comparison tables as attrs
//     (docs/contracts/inflection/);
//   - openrussian-en and openrussian-de: one meaning pack per language pair
//     (format glosses-json), the export's English and German meanings,
//     keyed to the ru-words entries;
//   - REPORT.md: the counts.
//
// With the kaikki.org extracts of English and German Wiktionary (#717,
// wiktionary.go, fill.go), build also fills in the stress of the export's
// words that have none, and writes:
//
//   - ru-words-wiktionary: a language-only pack of the words ru-words
//     lacks, with their stress, grammar and tables;
//   - enwiktionary-ru-en and dewiktionary-ru-de: Wiktionary's meanings for
//     the words with none in the pair (never one the export already gives);
//   - gaps.tsv (the frequent words still without a meaning in a pair) and
//     stress-filled.tsv (every stress filled in).
//
// forms (forms.go, #716) reads the ru-words pack a build wrote and writes
// ru-forms, the form index the Russian lemmatiser reads; with
// --opencorpora, OpenCorpora's dictionary adds its forms when the licence
// statement read at pin time is CC BY-SA 3.0 (opencorpora.go):
//
//	go run ./tools/russianpacks forms --words <dir>/ru-words --version <version> --out <dir>
//	    [--opencorpora <dict.opcorpora.xml.zip> --opencorpora-statement <page> --by-sa-3 <legal code>]
//	    [--opencorpora <pymorphy3-dicts-ru-<version>.tar.gz> --by-sa-3 <legal code>] (pymorphy.go)
//
// frequency (R5a, #715; frequency.go) reads the ru-words pack build wrote and
// FrequencyWords' Russian list and writes ru-frequency, the ranks that give
// the Top 500/1000/2000 decks:
//
//	go run ./tools/russianpacks frequency --words <dir>/ru-words --list ru_full.txt --version <version> --out <dir>
//
// levels (R5b, #718; levels.go) reads the ru-words pack build wrote and
// OpenRussian's levels and rank export (the release asset levels-pin.json
// pins, checked against its size and SHA-256) and writes ru-levels, the
// A1–C2 level decks ("OpenRussian levels (not official ТРКИ levels)"), with
// the teacher review's placements from levels-overrides.tsv:
//
//	go run ./tools/russianpacks levels --words <dir>/ru-words --openrussian-words <words-levels.csv> --version <version> --out <dir>
//
// decks (R17, #726; decks.go) writes the decks.json of ru-decks, the eight
// theme decks, from the reviewed theme-decks.json; with --words it checks
// that every deck word is a word of ru-words:
//
//	go run ./tools/russianpacks decks --out ../plugins/data/ru-decks/decks.json [--words <dir>/ru-words]
//
// build lists first, among words of one written form, the one
// homograph-order.tsv names (the word a learner means: стать the verb), so
// that rows naming only the form resolve to it (homographs.go).
//
// The teacher review's stress corrections are read from
// stress-overrides.tsv (REVIEW.md); the export's text is never edited.
// The russian-packs workflow clones the export and runs build
// (docs/wiki/Data-and-licences.md).
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "russianpacks:", err)
		os.Exit(1)
	}
}

const usage = `usage (from server/):
  go run ./tools/russianpacks build --openrussian <clone> --version <version> --out <dir> [--pin <pin.json>] [--overrides <tsv>]
      [--enwiktionary <jsonl[.gz]>] [--dewiktionary <jsonl[.gz]>]
` + formsUsage

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "build":
	case "forms":
		return runForms(rest, out)
	case "frequency":
		return runFrequency(rest, out)
	case "levels":
		return runLevels(rest, out)
	case "decks":
		return runDecks(rest, out)
	default:
		return fmt.Errorf("unknown command %q\n%s\n%s\n%s\n%s", cmd, usage, frequencyUsage, levelsUsage, decksUsage)
	}
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(out)
	var c buildConfig
	fs.StringVar(&c.openRussian, "openrussian", "", "a clone of the OpenRussian export at the pinned commit")
	fs.StringVar(&c.version, "version", "", "the packs' version")
	fs.StringVar(&c.out, "out", "", "the directory to write")
	fs.StringVar(&c.pin, "pin", "tools/russianpacks/pin.json", "the pin of the export (its commit and file hashes)")
	fs.StringVar(&c.overrides, "overrides", "tools/russianpacks/stress-overrides.tsv", "the teacher review's stress corrections")
	fs.StringVar(&c.enWiktionary, "enwiktionary", "", "kaikki.org's extract of English Wiktionary's Russian entries (JSONL, gzipped or not)")
	fs.StringVar(&c.deWiktionary, "dewiktionary", "", "kaikki.org's extract of German Wiktionary's Russian entries (JSONL, gzipped or not)")
	if err := fs.Parse(rest); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("build takes no arguments, only flags\n%s", usage)
	}
	if c.openRussian == "" || c.out == "" || c.version == "" || c.pin == "" {
		return fmt.Errorf("build needs --openrussian, --version, --out and --pin\n%s", usage)
	}
	return build(c, out)
}
