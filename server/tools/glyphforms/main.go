// Command glyphforms builds the glyph-forms pack (#312): the oracle bone,
// bronze, seal and clerical script forms of the characters qinqin's level
// lists name, from Wikimedia Commons' Ancient Chinese characters project
// (files named <character>-<script>.svg). Run it from server/, with the
// remote packs fetched (`make data`, for Unihan's variants):
//
//	go run ./tools/glyphforms [--out <dir>] [--limit N] [--date YYYY-MM-DD]
//
// For each character it tries the character itself, then its traditional
// and Z variants (Unihan), and takes per script the first one Commons has a
// file for. Every file's licence is read from its own Commons page
// (extmetadata LicenseShortName) and only public domain, CC0, CC BY and
// CC BY-SA 2.0-4.0 pass (glyphforms.AllowedLicence); anything else, a
// missing author on a CC BY file, a checksum mismatch or a drawing the
// picture gate refuses is left out and counted. The pack goes to
// plugins/data/glyph-forms (a remote pack, #421: `go run ./tools/datapacks
// pack` ships it) with REPORT.md, the coverage of HSK 1-4 and JLPT N5-N3.
//
// Commons is not reachable from every sandbox; the glyph-forms workflow runs
// this tool by hand and uploads the pack as a workflow artifact.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"qinqin/internal/glyphforms"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "glyphforms:", err)
		os.Exit(1)
	}
}

// config is one run's settings.
type config struct {
	root, out, unihan, api, agent, date string
	limit                               int
	delay                               time.Duration
	client                              *http.Client
}

// transport is nil (the default transport) except in tests.
var transport http.RoundTripper

// userAgent names the tool, as Wikimedia's policy asks of automated clients.
const userAgent = "qinqin-glyphforms/1.0 (data pack builder; https://github.com/Elaktrato/qinqin)"

func run(ctx context.Context, args []string, out io.Writer) error {
	fs := flag.NewFlagSet("glyphforms", flag.ContinueOnError)
	fs.SetOutput(out)
	var c config
	fs.StringVar(&c.root, "root", "..", "repository root")
	fs.StringVar(&c.out, "out", "", "the pack directory to write (default <root>/plugins/data/glyph-forms)")
	fs.StringVar(&c.unihan, "unihan", "", "Unihan.zip (default <root>/plugins/data/unihan/Unihan.zip)")
	fs.StringVar(&c.api, "api", "https://commons.wikimedia.org/w/api.php", "the Commons API")
	fs.StringVar(&c.agent, "user-agent", userAgent, "the User-Agent of every request")
	fs.StringVar(&c.date, "date", time.Now().UTC().Format(time.DateOnly), "the snapshot date (the pack version)")
	fs.IntVar(&c.limit, "limit", 0, "only the first N characters (a trial run)")
	fs.DurationVar(&c.delay, "delay", 200*time.Millisecond, "the pause between two requests")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return errors.New("glyphforms takes no arguments, only flags")
	}
	if _, err := time.Parse(time.DateOnly, c.date); err != nil {
		return fmt.Errorf("--date %q is not YYYY-MM-DD", c.date)
	}
	if c.out == "" {
		c.out = filepath.Join(c.root, "plugins", "data", "glyph-forms")
	}
	if c.unihan == "" {
		c.unihan = filepath.Join(c.root, "plugins", "data", "unihan", "Unihan.zip")
	}
	c.client = &http.Client{Timeout: 60 * time.Second, Transport: transport}

	chars, lists, err := loadCharacters(filepath.Join(c.root, "plugins", "data"))
	if err != nil {
		return err
	}
	if c.limit > 0 && c.limit < len(chars) {
		chars = chars[:c.limit]
	}
	variants, err := loadVariants(c.unihan)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%d characters from the level lists\n", len(chars))
	b := newBuild(c, out)
	if err := b.collect(ctx, chars, variants); err != nil {
		return err
	}
	if err := b.write(lists); err != nil {
		return err
	}
	// The pack must load as the server will load it.
	if _, err := glyphforms.Load(c.out); err != nil {
		return fmt.Errorf("the written pack does not load: %w", err)
	}
	return nil
}
