// Command familypacks builds a word family pack (docs/contracts/families/)
// for one language from kaikki.org's extract of English Wiktionary's
// entries of that language:
//
//	go run ./tools/familypacks build --extract <kaikki.org JSONL, plain or .gz> --language de \
//	    --version YYYY-MM-DD --out <dir>
//
// A link "word from source" comes from three places of the extract: the
// word's etymology templates that split it into words and affixes
// ({{af|de|fahren|-er}}, {{compound|de|Kind|Garten}}, {{ety|de|:af|…}}),
// its meanings that name a derivation ("agent noun of fahren", "female
// equivalent of Lehrer") and the source's "Derived terms" list. Both words
// must be dictionary words of the extract (not names, phrases, affixes or
// only inflected forms), the source no function word (über, ab, не), and a
// particle verb is not linked to its particle (zurückfahren from zurück).
// It writes the pack folder <out>/<lang>-families and <lang>-families.report.md beside it.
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

	"qinqin/internal/families"
	"qinqin/tools/internal/packkit"
)

const usage = "usage: go run ./tools/familypacks build --extract <kaikki.org extract of English Wiktionary> " +
	"--language <code> --version YYYY-MM-DD --out <dir>"

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "familypacks:", err)
		os.Exit(1)
	}
}

var versionRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

func run(args []string, log io.Writer) error {
	if len(args) == 0 || args[0] != "build" {
		return errors.New(usage)
	}
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	extract := fs.String("extract", "", "kaikki.org's extract of English Wiktionary's entries of the language (JSONL, plain or .gz)")
	language := fs.String("language", "", "the language code ("+languageList()+")")
	version := fs.String("version", "", "the pack version, the extract's date (YYYY-MM-DD)")
	out := fs.String("out", "", "the folder to write the pack folder and its report into")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	name, ok := languageNames[*language]
	switch {
	case *extract == "" || *out == "":
		return errors.New(usage)
	case !ok:
		return fmt.Errorf("--language %q: want one of %s", *language, languageList())
	case !versionRe.MatchString(*version):
		return fmt.Errorf("--version %q: want YYYY-MM-DD", *version)
	}
	size, sum, err := packkit.FileSHA256(*extract)
	if err != nil {
		return err
	}
	f, err := packkit.Open(*extract)
	if err != nil {
		return err
	}
	ex, err := read(f, *language)
	f.Close()
	if err != nil {
		return fmt.Errorf("%s: %w", *extract, err)
	}
	links, vias, drops := ex.kept()
	if len(links) == 0 {
		return fmt.Errorf("%s: no %s links: is this kaikki.org's extract of English Wiktionary's %s entries?", *extract, name, name)
	}
	var data bytes.Buffer
	if err := families.WriteLinks(&data, links); err != nil {
		return err
	}
	m := manifestFor(*language, *version)
	input := inputLine{path: filepath.Base(*extract), size: size, sha256: sum}
	files := map[string][]byte{
		families.File:    data.Bytes(),
		"LICENSE":        []byte(packkit.BySALicence("the word family links in this directory (" + families.File + "), from English Wiktionary (" + enWiktURL + ") via kaikki.org.")),
		"ATTRIBUTION.md": attributionText(m, name, input, len(links)),
	}
	dir := filepath.Join(*out, m.ID)
	if err := packkit.WritePack(dir, m, files); err != nil {
		return err
	}
	report := reportText(m, name, ex, links, vias, drops, input)
	if err := os.WriteFile(filepath.Join(*out, m.ID+".report.md"), report, 0o644); err != nil {
		return err
	}
	fmt.Fprintf(log, "wrote %d links to %s\n", len(links), dir)
	return nil
}
