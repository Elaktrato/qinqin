// Command russianpacks builds the packs that make Russian a study language
// (#705, #710). Run it from server/:
//
//	go run ./tools/russianpacks build --openrussian <clone> --version <version> --out <dir>
//	    [--pin tools/russianpacks/pin.json] [--overrides tools/russianpacks/stress-overrides.tsv]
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
// forms (forms.go, #716) reads the ru-words pack a build wrote and writes
// ru-forms, the form index the Russian lemmatiser reads; with
// --opencorpora, OpenCorpora's dictionary adds its forms when the licence
// statement read at pin time is CC BY-SA 3.0 (opencorpora.go):
//
//	go run ./tools/russianpacks forms --words <dir>/ru-words --version <version> --out <dir>
//	    [--opencorpora <dict.opcorpora.xml.zip> --opencorpora-statement <page> --by-sa-3 <legal code>]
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
` + formsUsage

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	cmd, rest := args[0], args[1:]
	if cmd == "forms" {
		return runForms(rest, out)
	}
	if cmd != "build" {
		return fmt.Errorf("unknown command %q\n%s", cmd, usage)
	}
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(out)
	var c buildConfig
	fs.StringVar(&c.openRussian, "openrussian", "", "a clone of the OpenRussian export at the pinned commit")
	fs.StringVar(&c.version, "version", "", "the packs' version")
	fs.StringVar(&c.out, "out", "", "the directory to write")
	fs.StringVar(&c.pin, "pin", "tools/russianpacks/pin.json", "the pin of the export (its commit and file hashes)")
	fs.StringVar(&c.overrides, "overrides", "tools/russianpacks/stress-overrides.tsv", "the teacher review's stress corrections")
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
