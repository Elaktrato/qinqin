// Command wiktionary converts kaikki.org extracts of English Wiktionary
// (made by wiktextract, https://github.com/tatuylonen/wiktextract) into
// qinqin packs. Run it from server/:
//
//	go run ./tools/wiktionary pin --licence-checked YYYY-MM-DD [--extract Chinese] [--extract-date YYYY-MM-DD]
//	go run ./tools/wiktionary origins
//	go run ./tools/wiktionary dictionary --extract <name> --id <pack-id> --name <title>
//
// pin downloads the extracts pin.json names into the git-ignored
// plugins/upstream/wiktionary/ and records their SHA-256 and extract date
// and the date the owner read kaikki.org's and Wiktionary's licence pages.
// origins writes the character-origin pack plugins/data/han-origins-wiktionary
// from the Chinese extract; dictionary writes a dictionary pack (format
// "json") from any extract into plugins/upstream/wiktionary/packs/. Both
// refuse an unpinned extract, verify its hash and write the same files for
// the same extract. The rules: docs/contracts/origins/README.md (contract
// 74); the plan: docs/superpowers/plans/2026-12-01-202-wiktionary.md.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func main() {
	if err := run(context.Background(), os.Args[1:], os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "wiktionary:", err)
		os.Exit(1)
	}
}

const usage = `usage (from server/):
  go run ./tools/wiktionary pin --licence-checked YYYY-MM-DD [--extract NAME]... [--extract-date YYYY-MM-DD] [--repin]
  go run ./tools/wiktionary origins [--allow-size]
  go run ./tools/wiktionary dictionary --extract NAME --id PACK-ID --name TITLE [--allow-size]
common flags: --root (repository root, default ..), --pin, --upstream, --out`

// maxFileBytes is the per-file cap of a written pack, as for the Tatoeba
// packs; --allow-size lifts it.
const maxFileBytes = 24 << 20

var packID = regexp.MustCompile(`^[a-z][a-z0-9]*(?:-[a-z0-9]+)*$`)

type names []string

func (n *names) String() string     { return strings.Join(*n, ",") }
func (n *names) Set(v string) error { *n = append(*n, v); return nil }

func run(ctx context.Context, args []string, log io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	cmd, rest := args[0], args[1:]
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(log)
	root := fs.String("root", "..", "repository root")
	pinPath := fs.String("pin", "", "pin file (default <root>/server/tools/wiktionary/pin.json)")
	upstream := fs.String("upstream", "", "folder of the downloaded extracts and the reports (default <root>/plugins/upstream/wiktionary)")
	paths := func() (string, string) {
		pinFile, up := *pinPath, *upstream
		if pinFile == "" {
			pinFile = filepath.Join(*root, "server", "tools", "wiktionary", "pin.json")
		}
		if up == "" {
			up = filepath.Join(*root, "plugins", "upstream", "wiktionary")
		}
		return pinFile, up
	}
	switch cmd {
	case "pin":
		licence := fs.String("licence-checked", "", "the date (YYYY-MM-DD) you read kaikki.org's and Wiktionary's licence pages")
		repin := fs.Bool("repin", false, "replace a recorded hash: pin a new extract")
		date := fs.String("extract-date", "", "the extraction date kaikki.org states, when the server sends no Last-Modified header")
		var extracts names
		fs.Var(&extracts, "extract", "an extract to pin (repeatable; default every extract)")
		if err := fs.Parse(rest); err != nil {
			return err
		}
		if *licence == "" {
			return errors.New("pin: --licence-checked YYYY-MM-DD is required: read kaikki.org's and Wiktionary's licence pages first, and note in pin.json's licence.statement what they say")
		}
		pinFile, up := paths()
		return pinCmd(ctx, pinFile, up, *licence, *date, extracts, *repin, log)
	case "origins", "dictionary":
		out := fs.String("out", "", "pack folder (default <root>/plugins/data for origins, <upstream>/packs for dictionary)")
		allowSize := fs.Bool("allow-size", false, "write pack files above the 24 MiB per-file cap (recorded in ATTRIBUTION.md)")
		extract := fs.String("extract", "", "the extract to convert (dictionary)")
		id := fs.String("id", "", "the pack id (dictionary)")
		name := fs.String("name", "", "the pack name (dictionary)")
		if err := fs.Parse(rest); err != nil {
			return err
		}
		pinFile, up := paths()
		p, err := loadPin(pinFile)
		if err != nil {
			return err
		}
		cfg := buildConfig{Pin: p, Upstream: up, OutDir: *out, AllowSize: *allowSize, Log: log}
		if cmd == "origins" {
			*extract = originsExtract
		} else {
			switch {
			case !packID.MatchString(*id):
				return fmt.Errorf("dictionary: --id %q is not a pack id (lowercase words joined by hyphens)", *id)
			case strings.TrimSpace(*name) == "":
				return errors.New("dictionary: --name is required")
			}
			cfg.ID, cfg.Name = *id, strings.TrimSpace(*name)
		}
		e, ok := p.extract(*extract)
		if !ok {
			return fmt.Errorf("%s: pin.json lists no extract %q (it lists %v)", cmd, *extract, p.names())
		}
		if err := p.requirePinned(e); err != nil {
			return err
		}
		if err := fetchMissing(ctx, e, up, log); err != nil {
			return err
		}
		cfg.Extract = e
		if cmd == "origins" {
			if cfg.OutDir == "" {
				cfg.OutDir = filepath.Join(*root, "plugins", "data")
			}
			return buildOrigins(cfg)
		}
		if cfg.OutDir == "" {
			cfg.OutDir = filepath.Join(up, "packs")
		}
		return buildDictionary(cfg)
	}
	return fmt.Errorf("unknown command %q\n%s", cmd, usage)
}
