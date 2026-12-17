// Command glosspacks builds the dictionary packs whose meanings are not in
// English (the manifest's glossLanguage): the Spanish and German JMdict and
// HanDeDict. Run it from server/:
//
//	go run ./tools/glosspacks jmdict --src JMdict.gz --lang es|de --out <dir>
//	go run ./tools/glosspacks handedict --src <file> --out <dir> [--version YYYY-MM-DD]
//
// jmdict streams the full multilingual JMdict of the EDRDG (JMdict.gz, not
// JMdict_e) and keeps the entries with a gloss in the language, each with
// only the glosses of that language (see filterJMdict). The pack it writes
// (jmdict-es or jmdict-de) is CC BY-SA 4.0 like JMdict, versioned by the
// JMdict creation date.
//
// handedict normalises HanDeDict, a Chinese–German dictionary in the
// CC-CEDICT line format, to what the cedict importer reads, and drops and
// counts the lines it would reject (see normaliseHanDeDict). The licence is
// read from the file's header; anything but a Creative Commons BY-SA
// licence fails the build.
//
// Every pack directory gets its data file (gzip with no name and no time,
// so the same input gives the same bytes), manifest.json, LICENSE,
// ATTRIBUTION.md and REPORT.md (the counts, also printed). The upstream
// servers are not reachable from every sandbox: the gloss-packs workflow
// downloads the files, runs this tool and uploads the packs and their
// release zips (docs/wiki/Data-and-licences.md).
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
		fmt.Fprintln(os.Stderr, "glosspacks:", err)
		os.Exit(1)
	}
}

const usage = `usage (from server/):
  go run ./tools/glosspacks jmdict --src JMdict.gz --lang es|de --out <dir>
  go run ./tools/glosspacks handedict --src <file> --out <dir> [--version YYYY-MM-DD]`

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	cmd, rest := args[0], args[1:]
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(out)
	src := fs.String("src", "", "the upstream file (plain, .gz or, for handedict, .zip)")
	dir := fs.String("out", "", "the pack directory to write (absent or empty)")
	switch cmd {
	case "jmdict":
		lang := fs.String("lang", "", "the gloss language to keep: es or de")
		if err := parseFlags(fs, rest); err != nil {
			return err
		}
		if *src == "" || *dir == "" || *lang == "" {
			return fmt.Errorf("jmdict needs --src, --lang and --out\n%s", usage)
		}
		return buildJMdict(*src, *lang, *dir, out)
	case "handedict":
		version := fs.String("version", "", "the download date (YYYY-MM-DD), the version when the file header states no date")
		if err := parseFlags(fs, rest); err != nil {
			return err
		}
		if *src == "" || *dir == "" {
			return fmt.Errorf("handedict needs --src and --out\n%s", usage)
		}
		return buildHanDeDict(*src, *version, *dir, out)
	}
	return fmt.Errorf("unknown command %q\n%s", cmd, usage)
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
