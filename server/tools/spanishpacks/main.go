// Command spanishpacks builds the packs that make Spanish a study language (#207, Spanish plan S2), the Spanish of
// Spain taught (owner, 2026-12-23). Run it from server/:
//
//	go run ./tools/spanishpacks build --enwikt <extract> --dewikt <extract> --version <version> --out <dir>
//	    [--enwikt-url <url>] [--dewikt-url <url>] [--sample 300]
//	    [--dewikt-de <extract>] [--enwikt-en <extract>] [--dewikt-de-url <url>] [--enwikt-en-url <url>] [--fill-checks <tsv>]
//	    [--gloss-overrides <tsv>]
//
// build reads kaikki.org's extracts (wiktextract JSONL, plain or .gz) of English Wiktionary's and German Wiktionary's
// Spanish entries and writes into <dir>:
//
//   - es-words: a language-only dictionary pack (format json, no meanings): one entry per Spanish word (English
//     Wiktionary's, then German Wiktionary's words it lacks), keyed "<word>|<part of speech>" ("|2" for a second
//     homograph), with the IPA of Spain (reading type ipa), the attrs grammar (gender, plural and feminine forms) and
//     conjugation (docs/contracts/inflection/), variety (ES, LatAm, old) and spelling (the headword of another
//     spelling);
//
//   - enwiktionary-es-en and dewiktionary-es-de: one meaning pack per language pair (format glosses-json), keyed to
//     es-words, the senses of Spain and of both first, Latin American ones last and labelled;
//
//   - es-forms: the form index (format forms-tsv) of es-words' tables and of English Wiktionary's form pages
//     (forms.go);
//
//   - REPORT.md: the counts; review-sample.tsv: the teacher review's sample.
//
// With --dewikt-de (kaikki.org's extract of German Wiktionary's German entries) and --enwikt-en (English Wiktionary's
// English entries), a word with no meaning in a pair takes the German (English) words whose translation table lists it
// (tools/internal/wiktfill; the teachers' check words in fill-checks.tsv), and filled.tsv lists them with what was
// held back, dropped or is to be read.
//
// The teacher review's meaning fixes (register labels, region warnings, a first meaning added or moved) are read from
// gloss-overrides.tsv (--gloss-overrides; "" reads none) and applied to the meaning packs (tools/internal/packkit's
// gloss overrides, shared with portuguesepacks); REPORT.md counts them and lists the lines finding no gloss.
//
//	go run ./tools/spanishpacks decks --out ../plugins/data/es-decks/decks.json [--words <build>/es-words]
//
// decks (#207, decks.go) writes the decks.json of es-decks, the eight theme decks, from theme-decks.json; with --words
// it checks that every key is a word of that es-words build and that Latin American words appear only in the Spain and
// Latin America deck, as the second word of a pair.
//
// The upstream servers are not reachable from every sandbox: the spanish-packs workflow downloads the extracts,
// records their size, SHA-256 and the Wiktionaries' licence text, and runs build (docs/wiki/Data-and-licences.md).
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
		fmt.Fprintln(os.Stderr, "spanishpacks:", err)
		os.Exit(1)
	}
}

const usage = `usage (from server/):
  go run ./tools/spanishpacks build --enwikt <extract> --dewikt <extract> --version <version> --out <dir> [--enwikt-url <url>] [--dewikt-url <url>] [--sample N] [--dewikt-de <extract>] [--enwikt-en <extract>] [--dewikt-de-url <url>] [--enwikt-en-url <url>] [--fill-checks <tsv>] [--gloss-overrides <tsv>]`

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "build":
	case "decks":
		return runDecks(rest, out)
	default:
		return fmt.Errorf("unknown command %q\n%s\n%s", cmd, usage, decksUsage)
	}
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(out)
	var c buildConfig
	fs.StringVar(&c.enwikt, "enwikt", "", "kaikki.org's extract of English Wiktionary's Spanish entries (JSONL, plain or .gz)")
	fs.StringVar(&c.dewikt, "dewikt", "", "kaikki.org's extract of German Wiktionary's Spanish entries (JSONL, plain or .gz)")
	fs.StringVar(&c.enURL, "enwikt-url", "https://kaikki.org/dictionary/Spanish/", "where the English extract was downloaded (for ATTRIBUTION.md)")
	fs.StringVar(&c.deURL, "dewikt-url", "https://kaikki.org/dewiktionary/Spanisch/", "where the German extract was downloaded (for ATTRIBUTION.md)")
	fs.StringVar(&c.version, "version", "", "the packs' version")
	fs.StringVar(&c.out, "out", "", "the directory to write")
	fs.StringVar(&c.dewiktDE, "dewikt-de", "", "kaikki.org's extract of German Wiktionary's German entries, whose translation tables fill the German meanings (optional)")
	fs.StringVar(&c.enwiktEN, "enwikt-en", "", "kaikki.org's extract of English Wiktionary's English entries, whose translation tables fill the English meanings (optional)")
	fs.StringVar(&c.deDEURL, "dewikt-de-url", "https://kaikki.org/dewiktionary/Deutsch/", "where the German entries' extract was downloaded (for ATTRIBUTION.md)")
	fs.StringVar(&c.enENURL, "enwikt-en-url", "https://kaikki.org/dictionary/English/", "where the English entries' extract was downloaded (for ATTRIBUTION.md)")
	fs.StringVar(&c.fillChecks, "fill-checks", "tools/spanishpacks/fill-checks.tsv", "the teacher review's check words for the fill")
	fs.StringVar(&c.glossOverrides, "gloss-overrides", "tools/spanishpacks/gloss-overrides.tsv", "the teacher review's meaning fixes (#207)")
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
