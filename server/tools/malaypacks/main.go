// Command malaypacks builds the packs that make Malay (Standard Malay of
// Malaysia, #210) a study language with English meanings. Run it from
// server/:
//
//	go run ./tools/malaypacks build --extract <kaikki Malay extract> --freq ms_full.txt --version <version> --out <dir>
//	    [--wordnet wn-data-zsm.tab --wordnet-en <WordNet 3.0 dict dir>] [--answered ai-glosses.jsonl.gz]
//	    [--tokens <Tatoeba zsm sentences>]
//	go run ./tools/malaypacks aipack --gaps gaps.tsv --glosses ai-glosses.jsonl.gz --version <version> --out <dir>
//	go run ./tools/malaypacks levels --frequency <ms-frequency dir> --dict <dictionary pack dir> [--dict <dir> ...] --version YYYY-MM-DD --out <dir>
//	go run ./tools/malaypacks decks --dict <dictionary pack dir> [--dict <dir> ...] [--decks <decks.json>]
//
// build reads kaikki.org's extract of English Wiktionary's Malay entries
// (wiktextract JSONL, plain or .gz) and Hermit Dave's FrequencyWords list
// for Malay, and writes into <dir>:
//
//   - enwiktionary-ms-en: a dictionary pack (format json) of every Malay
//     word with an English meaning, each meaning as Wiktionary writes it,
//     its labels in front ("(Indonesia) ...", "(colloquial) ..."), and the
//     word's IPA;
//   - ms-forms: a form index pack (forms-tsv) that leads an affixed or
//     doubled word (mengatakan, dimakan, buku-buku) to its root word, from
//     Wiktionary's forms and form-of pages and from the affix rules
//     (affix.go), which run over the frequency list's words and the Tatoeba
//     sentences' words;
//   - ms-frequency: a frequency pack, each listed word's count added to the
//     word it is (a headword) or else the root the form index gives it;
//   - gaps.tsv: the frequent words no dictionary has, with what may help an
//     AI write their meanings (the root and its meaning, Wordnet Bahasa's
//     English words): what the AI fills in (ai-glosses.jsonl.gz);
//   - REPORT.md: the counts.
//
// aipack turns gaps.tsv and the AI's answers (one JSON object per line,
// {"word", "pos", "senses": [gloss, ...]} or {"word", "skip": true}) into
// ms-en-ai, the dictionary pack of AI-written meanings. Malay and Indonesian
// are kept apart: Indonesian-only meanings keep Wiktionary's "(Indonesia)"
// label, words with only such meanings take no frequency count, and Wordnet
// Bahasa is read only for its Malay (zsm) lemmas.
//
// levels (levels.go) turns levels-placements.tsv into ms-levels, the
// estimated A1–B2 word levels (bundled in plugins/data/ms-levels once the
// dictionary packs are pinned): it checks
// every placed word against the dictionary packs and orders each level by
// ms-frequency's ranks (REVIEW-levels.md).
//
// decks (decks.go) checks that every word of the committed theme decks
// (plugins/data/ms-decks) is a word of the dictionary packs.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "malaypacks:", err)
		os.Exit(1)
	}
}

const usage = `usage (from server/):
  go run ./tools/malaypacks build --extract <kaikki Malay extract> --freq <ms_full.txt> --version <version> --out <dir>
      [--wordnet wn-data-zsm.tab --wordnet-en <WordNet 3.0 dict dir>] [--answered <ai-glosses.jsonl.gz>] [--tokens <zsm sentences tsv>]
      [--gap-limit N]
  go run ./tools/malaypacks aipack --gaps gaps.tsv --glosses <ai-glosses.jsonl.gz> --version <version> --out <dir>
  go run ./tools/malaypacks levels --frequency <ms-frequency dir> --dict <dictionary pack dir> [--dict <dir> ...] --version YYYY-MM-DD --out <dir> [--placements <tsv>]
  go run ./tools/malaypacks decks --dict <dictionary pack dir> [--dict <dir> ...] [--decks <decks.json>]`

var dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

var versionRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.+@_-]{0,127}$`)

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	cmd, rest := args[0], args[1:]
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(out)
	version := fs.String("version", "", "the packs' version")
	dir := fs.String("out", "", "the directory the packs are written into")
	switch cmd {
	case "build":
		var c buildConfig
		fs.StringVar(&c.extract, "extract", "", "kaikki.org's extract of English Wiktionary's Malay entries (JSONL, plain or .gz)")
		fs.StringVar(&c.freq, "freq", "", "FrequencyWords' ms_full.txt")
		fs.StringVar(&c.wordnet, "wordnet", "", "Wordnet Bahasa's Malay lemmas (wn-data-zsm.tab)")
		fs.StringVar(&c.wordnetEn, "wordnet-en", "", "the Princeton WordNet 3.0 dict directory (data.noun, data.verb, ...)")
		fs.StringVar(&c.answered, "answered", "", "the AI's answers (ai-glosses.jsonl, plain or .gz): their words count as headwords")
		fs.StringVar(&c.tokens, "tokens", "", "Tatoeba's Malay sentences (zsm_sentences_detailed.tsv): their words get form index rows too")
		fs.StringVar(&c.senseFirst, "sense-first", "tools/malaypacks/sense-first.tsv", "the reviewed list of meanings to put first (word, gloss start, reason); empty for none")
		fs.IntVar(&c.gapLimit, "gap-limit", 8000, "how many of the most frequent listed words gaps.tsv considers")
		if err := fs.Parse(rest); err != nil {
			return err
		}
		if c.extract == "" || c.freq == "" || !versionRe.MatchString(*version) || *dir == "" || fs.NArg() > 0 {
			return errors.New(usage)
		}
		if (c.wordnet == "") != (c.wordnetEn == "") {
			return errors.New("--wordnet and --wordnet-en go together")
		}
		c.version, c.out = *version, *dir
		return build(c, out)
	case "aipack":
		gaps := fs.String("gaps", "", "gaps.tsv of the build")
		glosses := fs.String("glosses", "", "the AI's answers (ai-glosses.jsonl, plain or .gz)")
		if err := fs.Parse(rest); err != nil {
			return err
		}
		if *gaps == "" || *glosses == "" || !versionRe.MatchString(*version) || *dir == "" || fs.NArg() > 0 {
			return errors.New(usage)
		}
		return buildAI(*gaps, *glosses, *version, *dir, out)
	case "levels":
		var c levelsConfig
		var dicts stringList
		fs.StringVar(&c.frequency, "frequency", "", "the ms-frequency pack (a directory with manifest.json and freq.csv)")
		fs.Var(&dicts, "dict", "a Malay dictionary pack (a directory with dictionary.json): enwiktionary-ms-en, ms-en-ai; repeat the flag")
		fs.StringVar(&c.placements, "placements", "tools/malaypacks/levels-placements.tsv", "the teachers' level placements (REVIEW-levels.md)")
		if err := fs.Parse(rest); err != nil {
			return err
		}
		if c.frequency == "" || len(dicts) == 0 || c.placements == "" || *dir == "" || !dateRe.MatchString(*version) || fs.NArg() > 0 {
			return errors.New(levelsUsage)
		}
		c.dicts, c.version, c.out = dicts, *version, *dir
		return buildLevels(c, out)
	case "decks":
		var dicts stringList
		decks := fs.String("decks", "../plugins/data/ms-decks/decks.json", "the theme decks to check")
		fs.Var(&dicts, "dict", "a Malay dictionary pack (a directory with dictionary.json); repeat the flag")
		if err := fs.Parse(rest); err != nil {
			return err
		}
		if len(dicts) == 0 || *decks == "" || fs.NArg() > 0 {
			return errors.New(usage)
		}
		return checkDecks(*decks, dicts, out)
	}
	return errors.New(usage)
}
