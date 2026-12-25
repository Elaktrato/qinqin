// Command collocationpacks builds a collocation pack (docs/contracts/collocations/): the words that go together, a
// word's typical partners in short phrases, for one language:
//
//	go run ./tools/collocationpacks build --language zh --input <kaikki.org extract of English Wiktionary's Chinese entries> \
//	    --version YYYY-MM-DD --out <dir>
//	go run ./tools/collocationpacks build --language ja --input <JMdict XML, plain or .gz> --version YYYY-MM-DD --out <dir>
//	go run ./tools/collocationpacks build --language de --input <German Wiktionary dump, pages-articles XML, plain or .bz2> \
//	    --version YYYY-MM-DD --out <dir>
//
// Chinese: the short usage examples of English Wiktionary (zh.go). Japanese: JMdict's noun + particle + verb
// expressions (ja.go). German: the "Charakteristische Wortkombinationen" of German Wiktionary (dewikt.go). It writes
// the pack folder <out>/<lang>-collocations and <lang>-collocations.report.md beside it.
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

const usage = "usage: go run ./tools/collocationpacks build --language <code> --input <file> --version YYYY-MM-DD --out <dir>"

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
	input := fs.String("input", "", "the source file (see the command's doc)")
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
	}
	size, sum, err := packkit.FileSHA256(*input)
	if err != nil {
		return err
	}
	f, err := openInput(*input)
	if err != nil {
		return err
	}
	ex, err := src.read(f)
	f.Close()
	if err != nil {
		return fmt.Errorf("%s: %w", *input, err)
	}
	if len(ex.rows) == 0 {
		return fmt.Errorf("%s: no collocations: is this %s?", *input, src.input)
	}
	var data bytes.Buffer
	if err := collocations.WriteRows(&data, ex.rows); err != nil {
		return err
	}
	m := manifestFor(*language, *version)
	in := inputLine{path: filepath.Base(*input), size: size, sha256: sum}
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
