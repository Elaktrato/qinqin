// Command lithuanianpacks builds the packs that make Lithuanian a study language (#206). Run it from server/:
//
//	go run ./tools/lithuanianpacks build --enwikt <extract> --dewikt <extract> --version <version> --out <dir>
//	    [--enwikt-url <url>] [--dewikt-url <url>]
//
// build reads kaikki.org's extracts (wiktextract JSONL, plain or .gz) of English Wiktionary's and German Wiktionary's
// Lithuanian entries and writes into <dir>:
//
//   - lt-words: a language-only dictionary pack (format json, no meanings): one entry per Lithuanian word (English
//     Wiktionary's, then German Wiktionary's words it lacks), keyed "<word>|<part of speech>" ("|2" for a second
//     homograph), with its accented spelling as a reading of type stress (docs/contracts/languages/accents.json), and
//     the attrs grammar (part of speech, gender), declension (seven cases), conjugation (present, past, past
//     frequentative, future, conditional, imperative) and comparison (docs/contracts/inflection/);
//
//   - enwiktionary-lt-en and dewiktionary-lt-de: one meaning pack per language pair (format glosses-json), keyed to
//     lt-words;
//
//   - lt-forms: the form index (format forms-tsv) of lt-words' tables and of the pages of inflected forms, each form
//     with its accented spelling;
//
//   - REPORT.md: the counts.
//
//     go run ./tools/lithuanianpacks frequency --packs <dir> --list lt_full.txt --version <version> --out <dir>
//     [--list-pin tools/lithuanianpacks/frequency-pin.json]
//
// frequency (frequency.go) reads the lt-words and lt-forms packs build wrote and FrequencyWords' Lithuanian list
// (checked against frequency-pin.json) and writes lt-frequency, the ranks that give the Top 500/1000/2000 decks: each
// listed form's count goes to the words whose headword it is, else to every word it is a form of, else (a form in ne-)
// to the verbs of the form without it; and REPORT-frequency.md.
//
// The upstream servers are not reachable from every sandbox: the lithuanian-packs workflow downloads the extracts,
// records their size, SHA-256 and Wiktionary's licence text, and runs build (docs/wiki/Data-and-licences.md).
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
		fmt.Fprintln(os.Stderr, "lithuanianpacks:", err)
		os.Exit(1)
	}
}

const usage = `usage (from server/):
  go run ./tools/lithuanianpacks build --enwikt <extract> --dewikt <extract> --version <version> --out <dir> [--enwikt-url <url>] [--dewikt-url <url>]
  go run ./tools/lithuanianpacks frequency --packs <dir> --list lt_full.txt --version <version> --out <dir> [--list-pin <json>]`

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "build":
	case "frequency":
		return runFrequency(rest, out)
	default:
		return fmt.Errorf("unknown command %q\n%s", cmd, usage)
	}
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(out)
	var c buildConfig
	fs.StringVar(&c.enwikt, "enwikt", "", "kaikki.org's extract of English Wiktionary's Lithuanian entries (JSONL, plain or .gz)")
	fs.StringVar(&c.dewikt, "dewikt", "", "kaikki.org's extract of German Wiktionary's Lithuanian entries (JSONL, plain or .gz)")
	fs.StringVar(&c.enURL, "enwikt-url", "https://kaikki.org/dictionary/Lithuanian/", "where the English extract was downloaded (for ATTRIBUTION.md)")
	fs.StringVar(&c.deURL, "dewikt-url", "https://kaikki.org/dewiktionary/Litauisch/", "where the German extract was downloaded (for ATTRIBUTION.md)")
	fs.StringVar(&c.version, "version", "", "the packs' version")
	fs.StringVar(&c.out, "out", "", "the directory to write")
	if err := fs.Parse(rest); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("build takes no arguments, only flags\n%s", usage)
	}
	return build(c)
}
