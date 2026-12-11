package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"syscall"

	"qinqin/internal/fetchpack"
)

// speechPacks is the default root `qinqin packs fetch` writes into
// (gitignored: models and voices are never committed). seed reads it only
// when named: `qinqin seed --packs plugins/data,plugins/data-speech`.
const speechPacks = "plugins/data-speech"

// packFetcher downloads and verifies a recipe's pack into the new directory
// out (fetchpack.Fetcher.Fetch); the tests give a fake.
type packFetcher interface {
	Fetch(ctx context.Context, r fetchpack.Recipe, out string, progress func(fetchpack.Progress)) error
}

// packsCmd runs `qinqin packs fetch <id> [--out <dir>] [--print-hashes]`
// with the real fetcher and the embedded recipes.
func packsCmd(args []string, stdout, stderr io.Writer) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return packsCmdWith(ctx, args, stdout, stderr, &fetchpack.Fetcher{}, fetchpack.Find)
}

// packsCmdWith is packsCmd with its fetcher and recipe lookup.
//
//	fetch <id>      downloads the pinned files of the recipe <id> (the same
//	                code as Server admin → Packs → Available to install,
//	                without the install), checks every size and SHA-256, and
//	                writes a complete pack to --out (default
//	                plugins/data-speech/<id>), which must not exist; then
//	                `qinqin seed --packs <its parent>` installs it on a server
//	                without internet.
//	--print-hashes  prints the size and SHA-256 of every file of the fetched
//	                pack, read back from disk.
func packsCmdWith(ctx context.Context, args []string, stdout, stderr io.Writer, f packFetcher, find func(string) (fetchpack.Recipe, bool)) error {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return fmt.Errorf("%w: packs needs a command: fetch <id> [--out <dir>] [--print-hashes]", errUsage)
	}
	sub, args := args[0], args[1:]
	if sub != "fetch" {
		return fmt.Errorf("%w: unknown packs command %q (want fetch)", errUsage, sub)
	}
	// The id comes first; flags may follow it (flag stops at the first
	// argument that is not one).
	var id string
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		id, args = args[0], args[1:]
	}
	fset := flag.NewFlagSet("packs fetch", flag.ContinueOnError)
	fset.SetOutput(stderr)
	out := fset.String("out", "", "directory to write the pack to; it must not exist (default "+speechPacks+"/<id>)")
	printHashes := fset.Bool("print-hashes", false, "print the size and SHA-256 of every fetched file")
	if err := fset.Parse(args); err != nil {
		return err
	}
	if id == "" && fset.NArg() == 1 {
		id = fset.Arg(0)
	} else if fset.NArg() > 0 {
		return fmt.Errorf("%w: packs fetch takes one pack id", errUsage)
	}
	if id == "" {
		return fmt.Errorf("%w: packs fetch needs a pack id (%s)", errUsage, strings.Join(recipeIDs(), ", "))
	}
	r, ok := find(id)
	if !ok {
		return fmt.Errorf("%w: no recipe for %q (want one of %s)", errUsage, id, strings.Join(recipeIDs(), ", "))
	}
	dir := *out
	if dir == "" {
		dir = filepath.Join(speechPacks, r.ID)
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return err
	}
	fmt.Fprintf(stderr, "fetching %s %s (%s, %s) into %s\n", r.ID, r.Version, r.License, mib(r.Bytes()), dir)
	err := f.Fetch(ctx, r, dir, progressPrinter(stderr))
	switch {
	case errors.Is(err, fetchpack.ErrUnpinned):
		return fmt.Errorf("packs fetch %s: the recipe is not fully pinned in this build; nothing was fetched: %w", r.ID, err)
	case err != nil:
		return fmt.Errorf("packs fetch %s: nothing was written: %w", r.ID, err)
	}
	fmt.Fprintf(stdout, "%s %s: fetched and verified into %s\n", r.ID, r.Version, dir)
	if *printHashes {
		if err := printFileHashes(stdout, dir); err != nil {
			return err
		}
	}
	fmt.Fprintf(stdout, "install it with: qinqin seed --packs %s\n", filepath.Dir(dir))
	return nil
}

// recipeIDs are the ids of the embedded recipes.
func recipeIDs() []string {
	rs, _ := fetchpack.Recipes()
	ids := make([]string, 0, len(rs))
	for _, r := range rs {
		ids = append(ids, r.ID)
	}
	return ids
}

// progressPrinter prints each state of the fetch once, and the download in
// steps of a tenth.
func progressPrinter(w io.Writer) func(fetchpack.Progress) {
	last, step := "", int64(-1)
	return func(p fetchpack.Progress) {
		if p.State != last {
			last = p.State
			fmt.Fprintf(w, "%s\n", p.State)
		}
		if p.State == fetchpack.StateFetching && p.Total > 0 {
			if s := p.Done * 10 / p.Total; s != step {
				step = s
				fmt.Fprintf(w, "  %s of %s\n", mib(p.Done), mib(p.Total))
			}
		}
	}
}

// mib words n bytes in MiB.
func mib(n int64) string { return fmt.Sprintf("%.1f MiB", float64(n)/(1<<20)) }

// printFileHashes prints "<sha256>  <bytes>  <name>" for every regular file
// under dir, in name order.
func printFileHashes(w io.Writer, dir string) error {
	type row struct {
		name, sum string
		size      int64
	}
	var rows []row
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		h := sha256.New()
		n, err := io.Copy(h, f)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		rows = append(rows, row{filepath.ToSlash(rel), hex.EncodeToString(h.Sum(nil)), n})
		return nil
	})
	if err != nil {
		return err
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].name < rows[j].name })
	for _, r := range rows {
		fmt.Fprintf(w, "%s  %d  %s\n", r.sum, r.size, r.name)
	}
	return nil
}
