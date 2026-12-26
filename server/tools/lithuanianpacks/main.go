// Command lithuanianpacks builds the packs that make Lithuanian a study language (#206). Run it from server/:
//
//	go run ./tools/lithuanianpacks build --enwikt <extract> --dewikt <extract> --version <version> --out <dir>
//	    [--enwikt-url <url>] [--dewikt-url <url>] [--ai-gaps tools/lithuanianpacks/ai-gaps.jsonl.gz] [--ai-de tools/lithuanianpacks/ai-de.jsonl.gz]
//	    [--gloss-overrides tools/lithuanianpacks/gloss-overrides.tsv]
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
//   - lt-forms: the form index (format forms-tsv) of lt-words' tables (participles declined: participles.go) and of
//     the pages of inflected forms, each form with its accented spelling, and the verb forms derived from the tables
//     (derive.go: negated forms; prefixed and reflexive verbs with no table conjugated from their verb's);
//
//   - lt-words-ai, lt-forms-ai, lt-en-ai and lt-de-ai: the AI-written packs, kept apart from Wiktionary's (ai.go):
//     the frequent words and forms Wiktionary lacks with their meanings, and German meanings for Wiktionary's words
//     with none, from the AI's answers committed beside this file;
//
//   - REPORT.md: the counts.
//
// The meanings a review found wrong (a missing everyday sense, a wrong first sense) are fixed by gloss-overrides.tsv
// (glossoverrides.go, REVIEW-meanings.md), applied to the pack that holds the word's meanings.
//
//	go run ./tools/lithuanianpacks frequency --packs <dir> --list lt_full.txt --version <version> --out <dir>
//	[--list-pin tools/lithuanianpacks/frequency-pin.json]
//
// frequency (frequency.go) reads the lt-words and lt-forms packs build wrote and FrequencyWords' Lithuanian list
// (checked against frequency-pin.json) and writes lt-frequency, the ranks that give the Top 500/1000/2000 decks: each
// listed form's count goes to the words whose headword it is, else to the words it is a form of, else (a form in ne-)
// to the verbs of the form without it, shared among several by their other evidence; REPORT-frequency.md; and unmatched.tsv, the most frequent forms with no word
// (the input of the AI's next round, ai.go).
//
//	go run ./tools/lithuanianpacks levels --packs <dir> --version YYYY-MM-DD --out <dir>
//	    [--placements tools/lithuanianpacks/levels-placements.tsv]
//
// levels (levels.go) writes lt-levels, the estimated A1–B2 word levels the teachers placed (levels-placements.tsv,
// REVIEW-levels.md), each level in lt-frequency's order.
//
//	go run ./tools/lithuanianpacks decks --packs <dir> [--out ../plugins/data/lt-decks/decks.json] [--check]
//
// decks (decks.go) writes the committed theme decks (plugins/data/lt-decks) from theme-decks.json, each word's written
// form and accents from lt-words or lt-words-ai, and with --check fails when the committed file no longer matches the packs.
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
  go run ./tools/lithuanianpacks build --enwikt <extract> --dewikt <extract> --version <version> --out <dir> [--enwikt-url <url>] [--dewikt-url <url>] [--ai-gaps <jsonl>] [--ai-de <jsonl>] [--gloss-overrides <tsv>]
  go run ./tools/lithuanianpacks frequency --packs <dir> --list lt_full.txt --version <version> --out <dir> [--list-pin <json>]
  go run ./tools/lithuanianpacks levels --packs <dir> --version YYYY-MM-DD --out <dir> [--placements <tsv>]
  go run ./tools/lithuanianpacks decks --packs <dir> [--out <decks.json>] [--check]`

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "build":
	case "frequency":
		return runFrequency(rest, out)
	case "levels":
		return runLevels(rest, out)
	case "decks":
		return runDecks(rest, out)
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
	fs.StringVar(&c.aiGaps, "ai-gaps", "tools/lithuanianpacks/ai-gaps.jsonl.gz", "the AI's words and forms for frequent forms Wiktionary lacks (\"\" leaves the AI packs out)")
	fs.StringVar(&c.aiDE, "ai-de", "tools/lithuanianpacks/ai-de.jsonl.gz", "the AI's German meanings for Wiktionary words with none (\"\" leaves the AI packs out)")
	fs.StringVar(&c.glossOverrides, "gloss-overrides", "tools/lithuanianpacks/gloss-overrides.tsv", "the reviewed fixes of meanings (\"\" reads none)")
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
