// Command collocationpacks builds a collocation pack (docs/contracts/collocations/): the words that go together, a
// word's typical partners in short phrases, for one language:
//
//	go run ./tools/collocationpacks build --language zh --input <kaikki.org extract of English Wiktionary's Chinese entries> \
//	    --version YYYY-MM-DD --out <dir>
//	go run ./tools/collocationpacks build --language ja --input <JMdict XML, plain or .gz> --version YYYY-MM-DD --out <dir>
//	go run ./tools/collocationpacks build --language de --input <German Wiktionary dump, pages-articles XML, plain or .bz2> \
//	    --version YYYY-MM-DD --out <dir>
//	go run ./tools/collocationpacks build --language es --input <kaikki.org extract of English Wiktionary's Spanish entries> \
//	    --frequency <the es-frequency pack folder> --version YYYY-MM-DD --out <dir>     (also pt, fr, it, ru, en; lt without --frequency)
//	go run ./tools/collocationpacks build --language ko --input <the krdict folder of the Basic Korean Dictionary's export> \
//	    [--frequency <the ko-frequency pack folder>] --version YYYY-MM-DD --out <dir>
//
// Chinese: the short usage examples of English Wiktionary (zh.go). Japanese: JMdict's noun + particle + verb
// expressions (ja.go). German: the "Charakteristische Wortkombinationen" of German Wiktionary (dewikt.go). Spanish,
// Portuguese, French, Italian, Russian, English and Lithuanian: the short usage examples of English Wiktionary, the
// head words in the language's frequency pack (wikt.go). Korean: the phrase examples of the Basic Korean Dictionary
// (ko.go). With --frequency, a word lists its own phrases first and then those it partners, the most frequent other
// word first, up to the source's limit per word. It writes the pack folder <out>/<lang>-collocations and
// <lang>-collocations.report.md beside it.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"

	"qinqin/internal/collocations"
	"qinqin/tools/internal/packkit"
)

const usage = "usage: go run ./tools/collocationpacks build --language <code> --input <file or folder> [--frequency <pack folder>] --version YYYY-MM-DD --out <dir>"

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "collocationpacks:", err)
		os.Exit(1)
	}
}

var versionRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

func run(args []string, log io.Writer) error {
	if len(args) == 0 || args[0] != "build" {
		return errors.New(usage)
	}
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	language := fs.String("language", "", "the language code ("+languageList()+")")
	input := fs.String("input", "", "the source file, or for Korean the folder of its files (see the command's doc)")
	frequency := fs.String("frequency", "", "the language's frequency pack folder (<code>-frequency)")
	version := fs.String("version", "", "the pack version, the source's date (YYYY-MM-DD)")
	out := fs.String("out", "", "the folder to write the pack folder and its report into")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	src, ok := sources[*language]
	switch {
	case *input == "" || *out == "":
		return errors.New(usage)
	case !ok:
		return fmt.Errorf("--language %q: want one of %s", *language, languageList())
	case !versionRe.MatchString(*version):
		return fmt.Errorf("--version %q: want YYYY-MM-DD", *version)
	case src.needsFrequency && *frequency == "":
		return fmt.Errorf("--language %s needs --frequency (the %s-frequency pack folder)", *language, *language)
	}
	bi, in, err := openBuildInput(*input)
	if err != nil {
		return err
	}
	if *frequency != "" {
		if _, bi.ranks, err = packkit.ReadFrequencyRanks(*frequency, *language+"-frequency", *language); err != nil {
			return err
		}
	}
	ex, err := src.read(bi)
	if err != nil {
		return fmt.Errorf("%s: %w", *input, err)
	}
	ex.capPerWord(src.perWord, func(w string) int { return bi.ranks[w] })
	if len(ex.rows) == 0 {
		return fmt.Errorf("%s: no collocations: is this %s?", *input, src.input)
	}
	var data bytes.Buffer
	if err := collocations.WriteRows(&data, ex.rows); err != nil {
		return err
	}
	m := manifestFor(*language, *version)
	files := map[string][]byte{
		collocations.File: data.Bytes(),
		"LICENSE":         []byte(packkit.BySALicence("the collocations in this directory (" + collocations.File + "), " + src.licenceFrom + ".")),
		"ATTRIBUTION.md":  attributionText(m, src, in, len(ex.rows)),
	}
	dir := filepath.Join(*out, m.ID)
	if err := packkit.WritePack(dir, m, files); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(*out, m.ID+".report.md"), reportText(m, ex, in), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(log, "wrote %d collocations to %s\n", len(ex.rows), dir)
	return nil
}
