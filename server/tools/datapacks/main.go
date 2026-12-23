// Command datapacks ships the large bundled data packs as release assets
// instead of git files (#421). plugins/data/remote-packs.tsv pins each such
// pack: its manifest version and the size, SHA-256 and URL of a zip on a
// GitHub release of qinqin. The zip's one top folder is the pack directory,
// with its manifest.json, LICENSE and ATTRIBUTION.md. Run it from server/:
//
//	go run ./tools/datapacks fetch [--from <dir>] [--force] [--languages zh,ja [--meanings de]] [id...]
//	go run ./tools/datapacks pack --release data-YYYY-MM-DD id...
//	go run ./tools/datapacks check [id...]
//
// fetch downloads every pinned pack that is missing or out of date into
// plugins/data, checks its size and SHA-256 and unpacks
// it; --from takes the zips from a folder instead (a manual download, for a
// machine without internet); --languages and --meanings keep only the packs
// of those study languages and meaning languages (seedchoice.Choice.Wants:
// the image build's DATA_LANGUAGES and DATA_MEANINGS). pack builds the zips of pack directories into
// dist/data and pins them in the list under the release tag they will be
// uploaded to; the same files always give the same bytes. check rebuilds the
// zips of the pinned packs and fails unless they match the pins (the
// data-release workflow uses it before an upload).
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"syscall"

	"qinqin/internal/seedchoice"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "datapacks:", err)
		os.Exit(1)
	}
}

const usage = `usage (from server/):
  go run ./tools/datapacks fetch [--packs <dir>] [--from <dir>] [--force] [--languages zh,ja [--meanings de]] [id...]
  go run ./tools/datapacks pack --release data-YYYY-MM-DD [--out <dir>] [--base-url <url>] id...
  go run ./tools/datapacks check [--packs <dir>] [--out <dir>] [id...]
common flags: --root (repository root, default ..), --lock (default <root>/plugins/data/remote-packs.tsv)`

// defaultBaseURL is where qinqin's releases serve their assets.
const defaultBaseURL = "https://github.com/Elaktrato/qinqin/releases/download"

var releaseRe = regexp.MustCompile(`^data-[0-9]{4}-[0-9]{2}-[0-9]{2}(\.[0-9]+)?$`)

func run(ctx context.Context, args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	cmd, rest := args[0], args[1:]
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(out)
	root := fs.String("root", "..", "repository root")
	lockFlag := fs.String("lock", "", "the pinned list (default <root>/plugins/data/"+lockName+")")
	packsFlag := fs.String("packs", "", "the pack root (default <root>/plugins/data)")
	lockPath := func() string {
		if *lockFlag != "" {
			return *lockFlag
		}
		return filepath.Join(*root, "plugins", "data", lockName)
	}
	packsDir := func() string {
		if *packsFlag != "" {
			return *packsFlag
		}
		return filepath.Join(*root, "plugins", "data")
	}
	switch cmd {
	case "fetch":
		from := fs.String("from", "", "take <id>.zip from this folder instead of downloading it")
		force := fs.Bool("force", false, "replace a pack directory this tool did not write")
		languages := fs.String("languages", "", "only the packs of these study languages, comma-separated (default: every pack)")
		meanings := fs.String("meanings", "", "with --languages: the meaning languages besides English whose dictionaries come too")
		if err := fs.Parse(rest); err != nil {
			return err
		}
		entries, err := lockEntries(lockPath(), fs.Args())
		if err != nil {
			return err
		}
		choice, ok, err := seedchoice.Parse(*languages, *meanings)
		if err != nil {
			return fmt.Errorf("fetch: %w", err)
		}
		if ok && !choice.All {
			var kept []entry
			for _, e := range entries {
				if e.wanted(choice) {
					kept = append(kept, e)
				}
			}
			fmt.Fprintf(out, "fetch: the packs of %s: %d of %d\n", choice, len(kept), len(entries))
			entries = kept
		}
		f := &fetcher{Log: out}
		return f.fetchAll(ctx, packsDir(), *from, entries, *force)
	case "pack":
		release := fs.String("release", "", "the release tag the zips go to (data-YYYY-MM-DD)")
		outDir := fs.String("out", "", "where the zips are written (default <root>/dist/data)")
		baseURL := fs.String("base-url", defaultBaseURL, "the release download URL, without the tag")
		if err := fs.Parse(rest); err != nil {
			return err
		}
		if err := sameGo(*root); err != nil {
			return err
		}
		if !releaseRe.MatchString(*release) {
			return fmt.Errorf("pack: --release must be a tag like data-2026-12-15 (got %q)", *release)
		}
		return packCmd(lockPath(), packsDir(), zipDir(*root, *outDir), strings.TrimSuffix(*baseURL, "/")+"/"+*release, fs.Args(), out)
	case "check":
		outDir := fs.String("out", "", "where the rebuilt zips are written (default <root>/dist/data)")
		if err := fs.Parse(rest); err != nil {
			return err
		}
		entries, err := lockEntries(lockPath(), fs.Args())
		if err != nil {
			return err
		}
		return checkCmd(packsDir(), zipDir(*root, *outDir), entries, out)
	}
	return fmt.Errorf("unknown command %q\n%s", cmd, usage)
}

// sameGo refuses to pin with another Go than server/go.mod names: the pins
// rely on that Go's compression, which the data-release workflow uses to
// rebuild them. Without a go.mod under root (a test), it checks nothing.
func sameGo(root string) error {
	raw, err := os.ReadFile(filepath.Join(root, "server", "go.mod"))
	if err != nil {
		return nil
	}
	m := regexp.MustCompile(`(?m)^go ([0-9.]+)\s*$`).FindSubmatch(raw)
	if m == nil {
		return nil
	}
	if want := "go" + string(m[1]); runtime.Version() != want {
		return fmt.Errorf("pack: this is %s, server/go.mod names %s; the pins depend on its compression: run with GOTOOLCHAIN=%s", runtime.Version(), want, want)
	}
	return nil
}

func zipDir(root, outDir string) string {
	if outDir != "" {
		return outDir
	}
	return filepath.Join(root, "dist", "data")
}

func lockEntries(lock string, ids []string) ([]entry, error) {
	entries, err := readLock(lock)
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("%s lists no packs", lock)
	}
	return selectEntries(entries, ids)
}

// packCmd builds the zip of each named pack into outDir and pins it under releaseURL in the list.
func packCmd(lock, packs, outDir, releaseURL string, ids []string, out io.Writer) error {
	entries, err := readLock(lock)
	if err != nil {
		return err
	}
	// Ids are required: re-pinning an unchanged pack under a new release
	// would only upload it again.
	if len(ids) == 0 {
		return errors.New("pack: name the packs to pin (the ones you rebuilt)")
	}
	byID := map[string]int{}
	for i, e := range entries {
		byID[e.ID] = i
	}
	var pinned []entry
	for _, id := range ids {
		if !idRe.MatchString(id) {
			return fmt.Errorf("pack: %q is not a pack id", id)
		}
		dir := filepath.Join(packs, id)
		m, err := checkPackDir(dir, id)
		if err != nil {
			return err
		}
		zipFile := filepath.Join(outDir, id+".zip")
		size, sum, err := buildZip(dir, id, zipFile)
		if err != nil {
			return fmt.Errorf("%s: %w", id, err)
		}
		e := entry{ID: id, Version: m.Version, Bytes: size, SHA256: sum, URL: releaseURL + "/" + id + ".zip", Language: m.pinLanguage(), Gloss: m.pinGloss()}
		if err := e.validate(); err != nil {
			return err
		}
		if i, ok := byID[id]; ok {
			if old := entries[i]; old.URL == e.URL && old.SHA256 != e.SHA256 {
				return fmt.Errorf("pack: %s is already pinned at %s with other bytes; a published zip is never replaced: use a new tag (such as %s.2)", id, e.URL, path.Base(path.Dir(e.URL)))
			}
			entries[i] = e
		} else {
			byID[id] = len(entries)
			entries = append(entries, e)
		}
		pinned = append(pinned, e)
		fmt.Fprintf(out, "%-22s %s, %s -> %s\n", id, m.Version, sizeText(size), zipFile)
	}
	if err := os.WriteFile(lock, formatLock(entries), 0o644); err != nil {
		return err
	}
	// Only now that the list names them: each directory is a local build the
	// list pins, which fetch keeps while the pin stands and never replaces
	// without --force once it does not.
	for _, e := range pinned {
		digest, err := contentDigest(filepath.Join(packs, e.ID))
		if err != nil {
			return err
		}
		if err := writeState(packs, e.ID, state{Origin: originPacked, Archive: e.SHA256, Digest: digest}); err != nil {
			return err
		}
	}
	fmt.Fprintf(out, "pinned in %s. Upload the zips to the release (see docs/wiki/Data-and-licences.md), then commit the list.\n", lock)
	return nil
}

// checkCmd rebuilds the zip of every entry from its pack directory into
// outDir and fails unless each matches its pin.
func checkCmd(packs, outDir string, entries []entry, out io.Writer) error {
	var bad []string
	for _, e := range entries {
		dir := filepath.Join(packs, e.ID)
		m, err := checkPackDir(dir, e.ID)
		if err != nil {
			bad = append(bad, err.Error())
			continue
		}
		if m.Version != e.Version {
			bad = append(bad, fmt.Sprintf("%s: manifest version %q, pinned %q", e.ID, m.Version, e.Version))
			continue
		}
		if m.pinLanguage() != e.Language || m.pinGloss() != e.Gloss {
			bad = append(bad, fmt.Sprintf("%s: manifest languages %s/%s, pinned %s/%s", e.ID, m.pinLanguage(), m.pinGloss(), e.Language, e.Gloss))
			continue
		}
		size, sum, err := buildZip(dir, e.ID, filepath.Join(outDir, e.ID+".zip"))
		if err != nil {
			bad = append(bad, fmt.Sprintf("%s: %v", e.ID, err))
			continue
		}
		if size != e.Bytes || sum != e.SHA256 {
			bad = append(bad, fmt.Sprintf("%s: the rebuilt zip is %d bytes with SHA-256 %s, pinned %d bytes with %s", e.ID, size, sum, e.Bytes, e.SHA256))
			continue
		}
		fmt.Fprintf(out, "%-22s ok (%s)\n", e.ID, sizeText(size))
	}
	if len(bad) > 0 {
		return errors.New("check:\n  " + strings.Join(bad, "\n  "))
	}
	return nil
}
