// Command englishpacks builds the packs that make English a study language (English plan E2,
// docs/superpowers/plans/2026-12-24-english-plan.md), British English taught (owner, 2026-12-24). Run it from server/:
//
//	go run ./tools/englishpacks build --enwikt <extract> --dewikt <extract> --freq <en_full.txt> --version <version> --out <dir>
//	    [--enwikt-url <url>] [--dewikt-url <url>] [--freq-top 50000] [--sample 400] [--gloss-overrides <tsv>]
//	    [--freq-pin <json>] [--ai-glosses <jsonl.gz>]
//
// build reads kaikki.org's extracts (wiktextract JSONL, plain or .gz) of English Wiktionary's and German Wiktionary's
// English entries and a FrequencyWords list, and writes into <dir>:
//
//   - en-words: a language-only dictionary pack (format json, no meanings): one entry per English word and part of
//     speech, keyed "<word>|<part of speech>", with the British IPA (reading type ipa), the American IPA where it
//     differs (attr ipaUS), the attrs variety (US: a word or spelling of North America only) and spelling (the British
//     headword of a US spelling). Where Wiktionary keeps the meanings on the US spelling (color) and calls the British
//     one "Commonwealth standard spelling of color", the British spelling becomes the headword with those meanings
//     and the US spelling points to it;
//
//   - enwiktionary-en-en, dewiktionary-en-de and enwiktionary-en-hr: one meaning pack per language pair (format
//     glosses-json), keyed to en-words: English definitions; German meanings from the German lines of English
//     Wiktionary's translation tables, else (a word with no German line) from German Wiktionary; Croatian meanings from the
//     Croatian and Serbo-Croatian (Latin, not Serbian or Bosnian, tone marks taken off) lines of those tables;
//
//   - en-forms: the form index (format forms-tsv) of the head lines' forms and of the pages of inflected forms;
//
//   - en-frequency: FrequencyWords' list (format freq-csv), each form's count added to its headword (went: go) and an
//     American spelling's to its British headword;
//
//   - en-hr-ai (with --freq and the answers of --ai-glosses): Croatian meanings an AI model wrote for frequent words
//     without a Croatian line (aipack.go), and gaps.tsv, those words with their English definitions;
//
//   - REPORT.md: the counts; review-sample.tsv: the teacher review's sample.
//
// levels (levels.go) turns levels-placements.tsv into en-levels, the estimated A1–B2 word levels, bundled in
// plugins/data/en-levels: it checks every placed word against en-words and orders each level by en-frequency's ranks.
//
// decks (decks.go) checks the committed theme decks (plugins/data/en-decks) against an en-words build.
//
// Only the entries a learner needs are kept (keeper in build.go): words among the list's most frequent forms, words
// German Wiktionary explains and words with a German or Croatian translation line.
//
// The upstream servers are not reachable from every sandbox: the english-packs workflow downloads the extracts,
// records their size, SHA-256 and the Wiktionaries' licence text, and runs build (docs/wiki/Data-and-licences.md).
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "englishpacks:", err)
		os.Exit(1)
	}
}

const usage = `usage (from server/):
  go run ./tools/englishpacks build --enwikt <extract> --dewikt <extract> --freq <list> --version <version> --out <dir> [--enwikt-url <url>] [--dewikt-url <url>] [--freq-top N] [--sample N] [--gloss-overrides <tsv>]
  go run ./tools/englishpacks levels --frequency <en-frequency dir> --words <en-words dir> --version YYYY-MM-DD --out <dir> [--placements <tsv>]
  go run ./tools/englishpacks decks --words <en-words dir> [--decks <decks.json>]`

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "levels":
		return runLevels(rest, out)
	case "decks":
		return runDecks(rest, out)
	}
	if cmd != "build" {
		return fmt.Errorf("unknown command %q\n%s", cmd, usage)
	}
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(out)
	var c buildConfig
	fs.StringVar(&c.enwikt, "enwikt", "", "kaikki.org's extract of English Wiktionary's English entries (JSONL, plain or .gz)")
	fs.StringVar(&c.dewikt, "dewikt", "", "kaikki.org's extract of German Wiktionary's English entries (JSONL, plain or .gz)")
	fs.StringVar(&c.enURL, "enwikt-url", "https://kaikki.org/dictionary/English/", "where the English extract was downloaded (for ATTRIBUTION.md)")
	fs.StringVar(&c.deURL, "dewikt-url", "https://kaikki.org/dewiktionary/Englisch/", "where the German extract was downloaded (for ATTRIBUTION.md)")
	fs.StringVar(&c.freq, "freq", "", "a FrequencyWords list of English (word count per line): its most frequent forms keep their words")
	fs.IntVar(&c.freqTop, "freq-top", 50000, "how many of the list's forms keep their words")
	fs.StringVar(&c.freqPin, "freq-pin", "tools/englishpacks/pin.json", "the list's pin (its commit names en-frequency's source)")
	fs.StringVar(&c.version, "version", "", "the packs' version")
	fs.StringVar(&c.out, "out", "", "the directory to write")
	fs.StringVar(&c.glossOverrides, "gloss-overrides", "tools/englishpacks/gloss-overrides.tsv", "the teacher review's meaning fixes")
	fs.StringVar(&c.aiGlosses, "ai-glosses", "tools/englishpacks/ai-glosses.jsonl.gz", "the AI's Croatian meanings (en-hr-ai; with --freq)")
	fs.IntVar(&c.sample, "sample", 400, "the lines of review-sample.tsv")
	if err := fs.Parse(rest); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("build takes no arguments, only flags\n%s", usage)
	}
	if c.enwikt == "" || c.dewikt == "" || c.out == "" || c.version == "" {
		return fmt.Errorf("build needs --enwikt, --dewikt, --version and --out\n%s", usage)
	}
	if c.freq != "" {
		b, err := os.ReadFile(c.freqPin)
		if err != nil {
			return err
		}
		var pin struct {
			Commit string `json:"commit"`
		}
		if err := json.Unmarshal(b, &pin); err != nil || pin.Commit == "" {
			return fmt.Errorf("%s: no commit (%v)", c.freqPin, err)
		}
		c.freqCommit = pin.Commit
	}
	return build(c, out)
}
