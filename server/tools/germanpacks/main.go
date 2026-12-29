// Command germanpacks builds the packs that make German a study language
// for Croatian speakers. Run it from server/:
//
//	go run ./tools/germanpacks build --wiktionary <extract> --version YYYY-MM-DD --out <dir>
//	    [--freq de_full.txt] [--tatoeba-de deu.tsv --tatoeba-hr hrv.tsv --tatoeba-links links.tsv --tatoeba-version YYYY-MM-DD
//	     [--tatoeba-en eng.tsv [--tatoeba-links-en links-en.tsv]]]
//	go run ./tools/germanpacks aipack --gaps gaps.tsv --glosses ai-glosses.jsonl --version YYYY-MM-DD --out <dir> [--fixes <tsv>|none]
//	go run ./tools/germanpacks levels --frequency <de-frequency dir> --dict <dictionary pack dir> [--dict <dir> ...] --version YYYY-MM-DD --out <dir>
//
// build reads the kaikki.org extract of German Wiktionary's German entries
// (wiktextract's German edition, JSONL, plain or .gz) and writes into
// <dir>:
//
//   - dewiktionary-hr: a dictionary pack (format json, glossLanguage hr)
//     of every German word with a Croatian translation, its article and
//     plural, its IPA, and short entries for its irregular forms;
//   - de-frequency (with --freq): a frequency pack from Hermit Dave's
//     FrequencyWords list, the counts of a word's forms added to its
//     dictionary form;
//   - de-sentences-tatoeba-hr (with the --tatoeba flags): Tatoeba's German
//     sentences that have a Croatian translation, filed under the
//     dictionary forms of their words, and de-sentences-tatoeba-en (with
//     --tatoeba-en) the same with English translations; each states its
//     glossLanguage, so it comes only with that meaning language;
//   - gaps.tsv (with --freq): the frequent words without a Croatian
//     translation, with their German meanings: what the AI fills in;
//   - REPORT.md: the counts.
//
// aipack turns gaps.tsv and the AI's answers (one JSON object per line,
// {"word", "senses": [[gloss, ...], ...]}, plain or .gz) into the de-hr-ai
// dictionary pack. The answers are committed beside this file
// (ai-glosses.jsonl.gz, sorted by word); the workflow builds the pack from
// them and the build's gaps.tsv, so it is a remote pack like the others.
//
// levels (levels.go) turns levels-placements.tsv into de-levels, the
// estimated A1–B2 word levels, bundled in plugins/data/de-levels: it checks
// every placed word against the dictionary packs and orders each level by
// de-frequency's ranks (REVIEW-levels.md).
//
// The rule table plugins/data/de-lemma/rules.json decides which forms are
// regular (the lookup reaches them) and which get an entry of their own.
// The upstream servers are not reachable from every sandbox: the
// german-packs workflow downloads the files and runs build
// (docs/wiki/Data-and-licences.md).
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"

	"qinqin/internal/lemma"
	"qinqin/tools/internal/packkit"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "germanpacks:", err)
		os.Exit(1)
	}
}

const usage = `usage (from server/):
  go run ./tools/germanpacks build --wiktionary <extract> --version YYYY-MM-DD --out <dir> [--freq <list>] [--tatoeba-de <tsv> --tatoeba-hr <tsv> --tatoeba-links <tsv> --tatoeba-version YYYY-MM-DD [--tatoeba-en <tsv> [--tatoeba-links-en <tsv>]]] [--rules <rules.json>] [--gap-limit N] [--answered <ai-glosses>] [--per-word N] [--fixes <tsv>|none]
  go run ./tools/germanpacks aipack --gaps gaps.tsv --glosses ai-glosses.jsonl --version YYYY-MM-DD --out <dir> [--fixes <tsv>|none]
  go run ./tools/germanpacks english --extract <kaikki.org German extract of English Wiktionary> --version YYYY-MM-DD --out <dir> [--rules <rules.json>]
  go run ./tools/germanpacks forms --extract <kaikki.org German extract of English Wiktionary> --version YYYY-MM-DD --out <dir>
  go run ./tools/germanpacks levels --frequency <de-frequency dir> --dict <dictionary pack dir> [--dict <dir> ...] --version YYYY-MM-DD --out <dir>`

var dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	cmd, rest := args[0], args[1:]
	if cmd == "levels" {
		return runLevels(rest, out)
	}
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(out)
	dir := fs.String("out", "", "the directory to write")
	version := fs.String("version", "", "the version (YYYY-MM-DD): the extract's date, or the AI pack's")
	switch cmd {
	case "build":
		var c buildConfig
		fs.StringVar(&c.wiktionary, "wiktionary", "", "the German Wiktionary extract (JSONL, plain or .gz)")
		fs.StringVar(&c.freq, "freq", "", "a FrequencyWords list (word count per line)")
		fs.StringVar(&c.tatoebaDE, "tatoeba-de", "", "deu_sentences_detailed.tsv")
		fs.StringVar(&c.tatoebaHR, "tatoeba-hr", "", "hrv_sentences_detailed.tsv")
		fs.StringVar(&c.tatoebaLinks, "tatoeba-links", "", "the links between them (two ids per line)")
		fs.StringVar(&c.tatoebaVersion, "tatoeba-version", "", "the Tatoeba export date (YYYY-MM-DD)")
		fs.StringVar(&c.tatoebaEN, "tatoeba-en", "", "eng_sentences_detailed.tsv: also build de-sentences-tatoeba-en")
		fs.StringVar(&c.tatoebaLinksEN, "tatoeba-links-en", "", "the German–English links (default: --tatoeba-links)")
		fs.StringVar(&c.rules, "rules", "../plugins/data/de-lemma/rules.json", "the German rule table")
		fs.IntVar(&c.gapLimit, "gap-limit", 20000, "how many of the most frequent words gaps.tsv considers")
		fs.StringVar(&c.answered, "answered", "", "the AI answers (ai-glosses.jsonl, plain or .gz): their words stay in gaps.tsv past --gap-limit")
		fs.StringVar(&c.fixes, "fixes", "", fixesUsage)
		fs.IntVar(&c.perWord, "per-word", 5, "sentences per word")
		if err := parseFlags(fs, rest); err != nil {
			return err
		}
		c.out, c.version = *dir, *version
		if c.wiktionary == "" || c.out == "" || !dateRe.MatchString(c.version) {
			return fmt.Errorf("build needs --wiktionary, --out and --version YYYY-MM-DD\n%s", usage)
		}
		tat := []string{c.tatoebaDE, c.tatoebaHR, c.tatoebaLinks, c.tatoebaVersion}
		if n := countSet(tat...); n != 0 && (n != len(tat) || !dateRe.MatchString(c.tatoebaVersion)) {
			return fmt.Errorf("build needs all of --tatoeba-de, --tatoeba-hr, --tatoeba-links and --tatoeba-version YYYY-MM-DD, or none\n%s", usage)
		}
		if (c.tatoebaEN != "" || c.tatoebaLinksEN != "") && (c.tatoebaDE == "" || c.tatoebaEN == "") {
			return fmt.Errorf("build needs --tatoeba-en with the other --tatoeba flags\n%s", usage)
		}
		return build(c, out)
	case "aipack":
		gaps := fs.String("gaps", "", "gaps.tsv from build")
		glosses := fs.String("glosses", "", "the AI's answers (JSONL)")
		fixesPath := fs.String("fixes", "", fixesUsage)
		if err := parseFlags(fs, rest); err != nil {
			return err
		}
		if *gaps == "" || *glosses == "" || *dir == "" || !dateRe.MatchString(*version) {
			return fmt.Errorf("aipack needs --gaps, --glosses, --out and --version YYYY-MM-DD\n%s", usage)
		}
		return buildAI(*gaps, *glosses, *fixesPath, *version, *dir, out)
	case "english":
		extract := fs.String("extract", "", "kaikki.org's extract of English Wiktionary's German entries (JSONL, plain or .gz)")
		rules := fs.String("rules", "../plugins/data/de-lemma/rules.json", "the German rule table")
		if err := parseFlags(fs, rest); err != nil {
			return err
		}
		if *extract == "" || *dir == "" || !dateRe.MatchString(*version) {
			return fmt.Errorf("english needs --extract, --out and --version YYYY-MM-DD\n%s", usage)
		}
		return buildEnglish(*extract, *version, *rules, *dir, out)
	case "forms":
		extract := fs.String("extract", "", "kaikki.org's extract of English Wiktionary's German entries (JSONL, plain or .gz)")
		if err := parseFlags(fs, rest); err != nil {
			return err
		}
		if *extract == "" || *dir == "" || !dateRe.MatchString(*version) {
			return fmt.Errorf("forms needs --extract, --out and --version YYYY-MM-DD\n%s", usage)
		}
		return buildForms(*extract, *version, *dir, out)
	}
	return fmt.Errorf("unknown command %q\n%s", cmd, usage)
}

func countSet(vs ...string) int {
	n := 0
	for _, v := range vs {
		if v != "" {
			n++
		}
	}
	return n
}

func parseFlags(fs *flag.FlagSet, args []string) error {
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("%s takes no arguments, only flags", fs.Name())
	}
	return nil
}

// loadRules reads the German rule table.
func loadRules(path string) (*lemma.Table, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	t, err := lemma.Parse(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return t, nil
}

func buildAI(gapsPath, glossesPath, fixesPath, version, dir string, out io.Writer) error {
	gf, err := os.Open(gapsPath)
	if err != nil {
		return err
	}
	defer gf.Close()
	gaps, err := readGaps(gf)
	if err != nil {
		return err
	}
	af, err := openMaybeGzip(glossesPath)
	if err != nil {
		return err
	}
	defer af.Close()
	fixes, err := loadFixes(fixesPath)
	if err != nil {
		return err
	}
	lines, st, err := aiLines(gaps, af, fixes[idAI])
	if err != nil {
		return err
	}
	if st.entries == 0 {
		return errors.New("aipack: no AI answer matched a gap")
	}
	data, err := packkit.EntriesFile(lines)
	if err != nil {
		return err
	}
	m := aiManifest(version)
	report := fmt.Sprintf("%d gaps, %d words with AI meanings (%d senses), %d form lines, %d gaps without an answer, %d answers for unknown words\n",
		len(gaps), st.entries, st.senses, st.formLines, st.noAnswer, st.unknown)
	report += fmt.Sprintf("croatian-fixes.tsv lines that match nothing (review them): %v\n", fixes[idAI].unused())
	fmt.Fprint(out, report)
	return packkit.WritePack(dir, m, map[string][]byte{
		"dictionary.json": data,
		"LICENSE":         []byte(packkit.BySALicence("the Croatian meanings in this directory (dictionary.json), written by an AI model for qinqin from German Wiktionary's definitions (" + wiktURL + ").")),
		"ATTRIBUTION.md":  []byte(attribution(m, "Source list: the gaps.tsv of the germanpacks build, "+filepath.Base(gapsPath)+"; "+report)),
	})
}
