// Command romancepacks builds the packs that make a Romance language a study language from Wiktionary: French (the
// French of France taught) first, and Italian. Each language's settings are in its own file (lang_fr.go, lang_it.go); the rest is
// shared, ported from spanishpacks. Run it from server/:
//
//	go run ./tools/romancepacks build --language fr --enwikt <extract> --dewikt <extract> --version <version> --out <dir>
//	    [--enwikt-url <url>] [--dewikt-url <url>] [--sample 300]
//	    [--dewikt-de <extract>] [--enwikt-en <extract>] [--dewikt-de-url <url>] [--enwikt-en-url <url>] [--fill-checks <tsv>]
//	    [--gloss-overrides <tsv>]
//
// build reads kaikki.org's extracts (wiktextract JSONL, plain or .gz) of English Wiktionary's and German Wiktionary's
// entries of the language and writes into <dir> (for --language fr):
//
//   - fr-words: a language-only dictionary pack (format json, no meanings): one entry per word (English Wiktionary's,
//     then German Wiktionary's words it lacks), keyed "<word>|<part of speech>" ("|2" for a second homograph), with the
//     IPA of the taught variety (reading type ipa), the attrs grammar (gender, plural and feminine forms) and
//     conjugation (docs/contracts/inflection/), variety (FR, regional, old) and spelling (the headword of another
//     spelling);
//
//   - enwiktionary-fr-en and dewiktionary-fr-de: one meaning pack per language pair (format glosses-json), keyed to
//     fr-words, the senses of the taught variety and of all first, regional ones last and labelled;
//
//   - fr-forms: the form index (format forms-tsv) of fr-words' tables and of English Wiktionary's form pages
//     (forms.go);
//
//   - REPORT.md: the counts; review-sample.tsv: the teacher review's sample.
//
// With --dewikt-de (kaikki.org's extract of German Wiktionary's German entries) and --enwikt-en (English Wiktionary's
// English entries), a word with no meaning in a pair takes the German (English) words whose translation table lists it
// (tools/internal/wiktfill; the teachers' check words in fill-checks-<code>.tsv), and filled.tsv lists them with what
// was held back, dropped or is to be read.
//
// The teacher review's meaning fixes are read from gloss-overrides-<code>.tsv (--gloss-overrides; "" reads none) and
// applied to the meaning packs (tools/internal/packkit's gloss overrides); REPORT.md counts them and lists the lines
// finding no gloss.
//
// The upstream servers are not reachable from every sandbox: the romance-packs workflow downloads the extracts,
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
		fmt.Fprintln(os.Stderr, "romancepacks:", err)
		os.Exit(1)
	}
}

const usage = `usage (from server/):
  go run ./tools/romancepacks build --language <code> --enwikt <extract> --dewikt <extract> --version <version> --out <dir> [--enwikt-url <url>] [--dewikt-url <url>] [--sample N] [--dewikt-de <extract>] [--enwikt-en <extract>] [--dewikt-de-url <url>] [--enwikt-en-url <url>] [--fill-checks <tsv>] [--gloss-overrides <tsv>]`

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	cmd, rest := args[0], args[1:]
	if cmd == "decks" {
		return runDecks(rest, out)
	}
	if cmd != "build" {
		return fmt.Errorf("unknown command %q\n%s\n%s", cmd, usage, decksUsage)
	}
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(out)
	var c buildConfig
	var code string
	fs.StringVar(&code, "language", "", "the language to build ("+languageCodes()+")")
	fs.StringVar(&c.enwikt, "enwikt", "", "kaikki.org's extract of English Wiktionary's entries of the language (JSONL, plain or .gz)")
	fs.StringVar(&c.dewikt, "dewikt", "", "kaikki.org's extract of German Wiktionary's entries of the language (JSONL, plain or .gz)")
	fs.StringVar(&c.enURL, "enwikt-url", "", "where the English extract was downloaded (for ATTRIBUTION.md; default: the language's kaikki.org page)")
	fs.StringVar(&c.deURL, "dewikt-url", "", "where the German extract was downloaded (for ATTRIBUTION.md; default: the language's kaikki.org page)")
	fs.StringVar(&c.version, "version", "", "the packs' version")
	fs.StringVar(&c.out, "out", "", "the directory to write")
	fs.StringVar(&c.dewiktDE, "dewikt-de", "", "kaikki.org's extract of German Wiktionary's German entries, whose translation tables fill the German meanings (optional)")
	fs.StringVar(&c.enwiktEN, "enwikt-en", "", "kaikki.org's extract of English Wiktionary's English entries, whose translation tables fill the English meanings (optional)")
	fs.StringVar(&c.deDEURL, "dewikt-de-url", "https://kaikki.org/dewiktionary/Deutsch/", "where the German entries' extract was downloaded (for ATTRIBUTION.md)")
	fs.StringVar(&c.enENURL, "enwikt-en-url", "https://kaikki.org/dictionary/English/", "where the English entries' extract was downloaded (for ATTRIBUTION.md)")
	fs.StringVar(&c.fillChecks, "fill-checks", "", "the teacher review's check words for the fill (default tools/romancepacks/fill-checks-<code>.tsv)")
	fs.StringVar(&c.glossOverrides, "gloss-overrides", "-", "the teacher review's meaning fixes (default tools/romancepacks/gloss-overrides-<code>.tsv; \"\" reads none)")
	fs.IntVar(&c.sample, "sample", 300, "the lines of review-sample.tsv")
	if err := fs.Parse(rest); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("build takes no arguments, only flags\n%s", usage)
	}
	if code == "" || c.enwikt == "" || c.dewikt == "" || c.out == "" || c.version == "" {
		return fmt.Errorf("build needs --language, --enwikt, --dewikt, --version and --out\n%s", usage)
	}
	lg, err := languageOf(code)
	if err != nil {
		return err
	}
	c.lang = lg
	if c.enURL == "" {
		c.enURL = lg.EnwiktURL
	}
	if c.deURL == "" {
		c.deURL = lg.DewiktURL
	}
	if c.fillChecks == "" {
		c.fillChecks = "tools/romancepacks/fill-checks-" + code + ".tsv"
	}
	if c.glossOverrides == "-" {
		c.glossOverrides = "tools/romancepacks/gloss-overrides-" + code + ".tsv"
	}
	return build(c, out)
}
