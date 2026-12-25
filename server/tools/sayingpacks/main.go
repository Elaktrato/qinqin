// Command sayingpacks builds a saying pack (docs/contracts/sayings/) for
// one language from kaikki.org's extract of English Wiktionary's entries
// of that language:
//
//	go run ./tools/sayingpacks build --extract <kaikki.org JSONL, plain or .gz> --language zh \
//	    --version YYYY-MM-DD --out <dir>
//
// A saying is an entry that Wiktionary files as a Chinese chengyu, a
// Japanese yojijukugo, a proverb (part of speech "proverb") or an idiom (a
// phrase of several words with a meaning tagged idiomatic). It keeps the
// idiomatic meanings, the literal meaning ({{lit}}, "Literally, “…”"), the
// reading (pinyin, kana, the stressed Russian spelling), up to three
// examples with a translation and, where the etymology tells it, the origin.
// The most notable sayings come first: those with more translations,
// descendants and examples, and longer entries.
// It writes the pack folder <out>/<lang>-sayings and <lang>-sayings.report.md beside it.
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

	"qinqin/internal/sayings"
	"qinqin/tools/internal/packkit"
)

const usage = "usage: go run ./tools/sayingpacks build --extract <kaikki.org extract of English Wiktionary> " +
	"--language <code> --version YYYY-MM-DD --out <dir>"

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "sayingpacks:", err)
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
	list := ex.kept(*language)
	if len(list) < minSayings {
		return fmt.Errorf("%s: %d %s sayings, want at least %d: is this kaikki.org's extract of English Wiktionary's %s entries?",
			*extract, len(list), name, minSayings, name)
	}
	var data bytes.Buffer
	if err := sayings.Write(&data, list); err != nil {
		return err
	}
	m := manifestFor(*language, *version)
	input := inputLine{path: filepath.Base(*extract), size: size, sha256: sum}
	files := map[string][]byte{
		sayings.File:     data.Bytes(),
		"LICENSE":        []byte(packkit.BySALicence("the sayings in this directory (" + sayings.File + "), from English Wiktionary (" + enWiktURL + ") via kaikki.org.")),
		"ATTRIBUTION.md": attributionText(m, name, input, len(list)),
	}
	dir := filepath.Join(*out, m.ID)
	if err := packkit.WritePack(dir, m, files); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(*out, m.ID+".report.md"), reportText(m, name, ex, list, input), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(log, "wrote %d sayings to %s\n", len(list), dir)
	return nil
}
