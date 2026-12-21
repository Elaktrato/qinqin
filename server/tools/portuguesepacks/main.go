// Command portuguesepacks builds the packs that make European Portuguese a study language (#732, #736). Run it from
// server/:
//
//	go run ./tools/portuguesepacks build --enwikt <extract> --dewikt <extract> --version <version> --out <dir>
//	    [--enwikt-url <url>] [--dewikt-url <url>] [--overrides tools/portuguesepacks/variety-overrides.tsv] [--sample 300]
//
// build reads kaikki.org's extracts (wiktextract JSONL, plain or .gz) of English Wiktionary's and German Wiktionary's
// Portuguese entries and writes into <dir>:
//
//   - pt-words: a language-only dictionary pack (format json, no meanings): one entry per Portuguese word (English
//     Wiktionary's, then German Wiktionary's words it lacks), keyed "<word>|<part of speech>" ("|2" for a second
//     homograph), with the IPA of Portugal (reading type ipa), the attrs grammar (gender, plural and feminine forms),
//     conjugation and comparison (docs/contracts/inflection/), and variety (PT, BR, pre1990) and spelling (the pt-PT
//     headword of another spelling): the headword is the European spelling (AO1990 as Portugal applies it);
//
//   - enwiktionary-pt-en and dewiktionary-pt-de: one meaning pack per language pair (format glosses-json), keyed to
//     pt-words, the senses of Portugal and of both countries first, Brazil-only ones last and labelled;
//
//   - pt-forms (#741): the form index (format forms-tsv) of pt-words' tables: every conjugated, plural and feminine
//     form with its lemma and grammemes, and the parts of each contraction;
//
//   - REPORT.md: the counts; review-sample.tsv: the teacher review's sample.
//
//     go run ./tools/portuguesepacks clitic-rules [--out ../plugins/data/pt-lemma/rules.json]
//
// clitic-rules writes the clitic rule table of the pt-lemma pack (#741, clitics.go): the rules that lead chama-se,
// fazê-lo and dar-lhe-ei back to their verb form.
//
// The teacher review's fixes are read from variety-overrides.tsv (REVIEW.md); the extracts are never edited. The
// upstream servers are not reachable from every sandbox: the portuguese-packs workflow downloads the extracts, records
// their size, SHA-256 and kaikki.org's licence text, and runs build (docs/wiki/Data-and-licences.md).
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
		fmt.Fprintln(os.Stderr, "portuguesepacks:", err)
		os.Exit(1)
	}
}

const usage = `usage (from server/):
  go run ./tools/portuguesepacks build --enwikt <extract> --dewikt <extract> --version <version> --out <dir> [--enwikt-url <url>] [--dewikt-url <url>] [--overrides <tsv>] [--sample N]
  go run ./tools/portuguesepacks clitic-rules [--out <rules.json>]`

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "build":
	case "clitic-rules":
		fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
		fs.SetOutput(out)
		path := fs.String("out", "../plugins/data/pt-lemma/rules.json", "the rule table to write")
		if err := fs.Parse(rest); err != nil {
			return err
		}
		if fs.NArg() > 0 {
			return fmt.Errorf("clitic-rules takes no arguments, only flags\n%s", usage)
		}
		return writeCliticRules(*path)
	default:
		return fmt.Errorf("unknown command %q\n%s", cmd, usage)
	}
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(out)
	var c buildConfig
	fs.StringVar(&c.enwikt, "enwikt", "", "kaikki.org's extract of English Wiktionary's Portuguese entries (JSONL, plain or .gz)")
	fs.StringVar(&c.dewikt, "dewikt", "", "kaikki.org's extract of German Wiktionary's Portuguese entries (JSONL, plain or .gz)")
	fs.StringVar(&c.enURL, "enwikt-url", "https://kaikki.org/dictionary/Portuguese/", "where the English extract was downloaded (for ATTRIBUTION.md)")
	fs.StringVar(&c.deURL, "dewikt-url", "https://kaikki.org/dewiktionary/Portugiesisch/", "where the German extract was downloaded (for ATTRIBUTION.md)")
	fs.StringVar(&c.version, "version", "", "the packs' version")
	fs.StringVar(&c.out, "out", "", "the directory to write")
	fs.StringVar(&c.overrides, "overrides", "tools/portuguesepacks/variety-overrides.tsv", "the teacher review's variety and spelling fixes")
	fs.IntVar(&c.sample, "sample", 300, "the lines of review-sample.tsv")
	if err := fs.Parse(rest); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("build takes no arguments, only flags\n%s", usage)
	}
	if c.enwikt == "" || c.dewikt == "" || c.out == "" || c.version == "" {
		return fmt.Errorf("build needs --enwikt, --dewikt, --version and --out\n%s", usage)
	}
	return build(c, out)
}
