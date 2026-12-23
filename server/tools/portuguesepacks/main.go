// Command portuguesepacks builds the packs that make European Portuguese a study language (#732, #736). Run it from
// server/:
//
//	go run ./tools/portuguesepacks build --enwikt <extract> --dewikt <extract> --version <version> --out <dir>
//	    [--enwikt-url <url>] [--dewikt-url <url>] [--overrides tools/portuguesepacks/variety-overrides.tsv] [--sample 300]
//	    [--dewikt-de <extract>] [--enwikt-en <extract>] [--dewikt-de-url <url>] [--enwikt-en-url <url>] [--fill-checks <tsv>]
//	    [--gloss-overrides <tsv>] [--ipa-overrides <tsv>] [--grammar-overrides <tsv>]
//	    [--frequency-list <pt_full.txt>] [--frequency-pin tools/ptfrequency/pin.json]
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
//     form with its lemma and grammemes, and the parts of each contraction; with --frequency-list, without the forms
//     of a rare verb that are another word's (aquela of aquelar: rarelemmas.go);
//
//   - REPORT.md: the counts; review-sample.tsv: the teacher review's sample.
//
// With --dewikt-de (kaikki.org's extract of German Wiktionary's German entries) and --enwikt-en (English Wiktionary's
// English entries), a word with no meaning in a pair takes the German (English) words whose translation table lists it
// (#742, Portuguese plan P4, fill.go; the teachers' check words in fill-checks.tsv), and filled.tsv lists them with
// what was held back, dropped or is to be read.
//
//	go run ./tools/portuguesepacks coverage --packs <dir> [--filled <dir>/filled.tsv] [--top 5000] [--out <dir>]
//
// coverage (#742, coverage.go) reads the packs of a build and pt-frequency and writes REPORT-coverage.md (how many of
// the most frequent European Portuguese words have a meaning in each pair, before and after the fill) and gaps.tsv
// (those that have none).
//
//	go run ./tools/portuguesepacks clitic-rules [--out ../plugins/data/pt-lemma/rules.json]
//
// clitic-rules writes the clitic rule table of the pt-lemma pack (#741, clitics.go): the rules that lead chama-se,
// fazê-lo and dar-lhe-ei back to their verb form.
//
//	go run ./tools/portuguesepacks decks --out ../plugins/data/pt-decks/decks.json [--words <build>/pt-words]
//
// decks (P17, #750, decks.go) writes the decks.json of pt-decks, the eight theme decks, from the reviewed
// theme-decks.json; with --words it checks that every key is a word of that pt-words build and that Brazilian words
// appear only in the Portugal and Brazil deck.
//
// The teacher review's fixes are read from variety-overrides.tsv, gloss-overrides.tsv, ipa-overrides.tsv and grammar-overrides.tsv
// (REVIEW.md); the extracts are never edited. The upstream servers are not reachable from every sandbox: the
// portuguese-packs workflow downloads the extracts, records their size, SHA-256 and kaikki.org's licence text, and
// runs build (docs/wiki/Data-and-licences.md).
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
  go run ./tools/portuguesepacks build --enwikt <extract> --dewikt <extract> --version <version> --out <dir> [--enwikt-url <url>] [--dewikt-url <url>] [--overrides <tsv>] [--sample N] [--dewikt-de <extract>] [--enwikt-en <extract>] [--dewikt-de-url <url>] [--enwikt-en-url <url>] [--fill-checks <tsv>] [--gloss-overrides <tsv>] [--ipa-overrides <tsv>] [--grammar-overrides <tsv>] [--frequency-list <pt_full.txt>] [--frequency-pin <json>]
  go run ./tools/portuguesepacks coverage --packs <dir> [--filled <tsv>] [--top N] [--out <dir>]
  go run ./tools/portuguesepacks clitic-rules [--out <rules.json>]
  go run ./tools/portuguesepacks decks --out <decks.json> [--words <pt-words dir>]`

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "build":
	case "coverage":
		return runCoverage(rest, out)
	case "decks":
		return runDecks(rest, out)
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
	fs.StringVar(&c.dewiktDE, "dewikt-de", "", "kaikki.org's extract of German Wiktionary's German entries, whose translation tables fill the German meanings (#742; optional)")
	fs.StringVar(&c.enwiktEN, "enwikt-en", "", "kaikki.org's extract of English Wiktionary's English entries, whose translation tables fill the English meanings (#742; optional)")
	fs.StringVar(&c.deDEURL, "dewikt-de-url", "https://kaikki.org/dewiktionary/Deutsch/", "where the German entries' extract was downloaded (for ATTRIBUTION.md)")
	fs.StringVar(&c.enENURL, "enwikt-en-url", "https://kaikki.org/dictionary/English/", "where the English entries' extract was downloaded (for ATTRIBUTION.md)")
	fs.StringVar(&c.fillChecks, "fill-checks", "tools/portuguesepacks/fill-checks.tsv", "the teacher review's check words for the fill (#742)")
	fs.StringVar(&c.glossOverrides, "gloss-overrides", "tools/portuguesepacks/gloss-overrides.tsv", "the teacher review's register labels and region warnings (#799)")
	fs.StringVar(&c.ipaOverrides, "ipa-overrides", "tools/portuguesepacks/ipa-overrides.tsv", "the teacher review's IPA of Portugal where Wiktionary's is not (#750)")
	fs.StringVar(&c.grammarOverrides, "grammar-overrides", "tools/portuguesepacks/grammar-overrides.tsv", "the teacher review's genders and plurals of Portugal where Wiktionary's are not (#860)")
	fs.StringVar(&c.frequencyList, "frequency-list", "", "FrequencyWords' pt_full.txt, as pt-frequency reads it: pt-forms leaves out rare verbs' forms that are another word's (optional)")
	fs.StringVar(&c.frequencyPin, "frequency-pin", "tools/ptfrequency/pin.json", "the size and SHA-256 the frequency list must have")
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
