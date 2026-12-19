package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"qinqin/internal/config"
	"qinqin/internal/pack"
	"qinqin/internal/packs"
	"qinqin/internal/seedchoice"
)

// seedCmd runs `qinqin seed --data <dir> --packs <dir>[,<dir>...]`.
func seedCmd(args []string, out io.Writer) error {
	fset := flag.NewFlagSet("seed", flag.ContinueOnError)
	data := fset.String("data", defaultData(), "data directory holding the SQLite database (default $QINQIN_DATA or ./data)")
	packs := rootsFlag{roots: defaultPacks()}
	fset.Var(&packs, "packs", "directories of seed packs to import: comma-separated and/or repeated (default $QINQIN_PACKS, or plugins/data, plugins/data-audio and plugins/data-local when those exist)")
	languages := fset.String("languages", "", "only the packs of these study languages, comma-separated, or all; leaves the demo packs out unless all (default: every pack of --packs when given, else $QINQIN_SEED_LANGUAGES, else the languages the first start installed, else all)")
	meanings := fset.String("meanings", "", "with --languages: the meaning languages besides English whose dictionaries come too, comma-separated (default $QINQIN_SEED_MEANINGS)")
	if err := fset.Parse(args); err != nil {
		return err
	}
	registerLanguages()
	sqlDB, err := openDataForSeed(*data)
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	ctx := context.Background()
	explicit := false
	fset.Visit(func(f *flag.Flag) { explicit = explicit || f.Name == "packs" })
	choice, from, err := seedCmdChoice(ctx, sqlDB, *languages, *meanings, explicit, os.Getenv)
	if err != nil {
		return err
	}
	if !choice.All {
		fmt.Fprintf(out, "seed: only the languages %s (%s)\n", choice, from)
	}
	// The demo packs come along unless languages were named on the command
	// line on purpose.
	if err := seedChosen(ctx, sqlDB, *data, packs.roots, choice, from != fromFlags, out); err != nil {
		return err
	}
	return rememberSeedChoice(ctx, sqlDB, choice, explicit)
}

// rememberSeedChoice records a seed's languages as the server's first
// choice when the first start has not installed any yet (the marker is
// unset or waiting for the first administrator) and the seed installed a
// dictionary: a fresh instance seeded
// from the command line then stops asking in Setup, and a later plain
// `qinqin seed` keeps to the same languages.
func rememberSeedChoice(ctx context.Context, sqlDB *sql.DB, choice seedchoice.Choice, explicitPacks bool) error {
	marker, err := packs.SeedMarker(ctx, sqlDB)
	if err != nil {
		return err
	}
	if marker == packs.SeedRunning {
		if explicitPacks {
			// Roots named on purpose (local packs) are not the bundled
			// packs the cut-short seed still owes.
			return nil
		}
		return finishCutSeed(ctx, sqlDB, choice)
	}
	if marker != "" && marker != packs.SeedWaiting {
		return nil
	}
	if ok, err := packs.HasDictionary(ctx, sqlDB); err != nil || !ok {
		return err
	}
	if !choice.All {
		if err := packs.SaveSeedChoice(ctx, sqlDB, choice); err != nil {
			return err
		}
	}
	return packs.SetSeedMarker(ctx, sqlDB, packs.SeedDone)
}

// finishCutSeed marks a first-start seed that was cut short (the marker is
// still running) done once `qinqin seed` installed everything it wanted:
// every pack, or the stored choice itself (plain `qinqin seed`, as the log
// and doctor advise). Setup then stops asking, and the next start does not
// import the same packs again.
func finishCutSeed(ctx context.Context, sqlDB *sql.DB, choice seedchoice.Choice) error {
	if !choice.All {
		stored, ok, err := packs.StoredSeedChoice(ctx, sqlDB)
		if err != nil || !ok || stored.String() != choice.String() {
			return err
		}
	}
	return packs.SetSeedMarker(ctx, sqlDB, packs.SeedDone)
}

// fromFlags is seedCmdChoice's source for --languages and --meanings.
const fromFlags = "--languages"

// fromStored is seedCmdChoice's source for the first start's languages.
const fromStored = "the languages this server installed at its first start, and the demo packs; --languages all installs every pack"

// seedCmdChoice is the languages `qinqin seed` installs: the flags, else
// every pack when --packs names the roots (packs the operator points at on
// purpose), else QINQIN_SEED_LANGUAGES and QINQIN_SEED_MEANINGS, else the
// languages the first start installed, else every pack; from names
// where it came from.
func seedCmdChoice(ctx context.Context, sqlDB *sql.DB, languages, meanings string, explicitPacks bool, getenv func(string) string) (seedchoice.Choice, string, error) {
	if c, ok, err := seedchoice.Parse(languages, meanings); err != nil || ok {
		if err != nil {
			err = fmt.Errorf("seed: --languages / --meanings: %w", err)
		}
		return c, fromFlags, err
	}
	if explicitPacks {
		return seedchoice.Every, "", nil
	}
	if c, ok, err := config.LoadSeedChoice(getenv); err != nil || ok {
		if err != nil {
			err = fmt.Errorf("seed: %w", err)
		}
		return c, "QINQIN_SEED_LANGUAGES", err
	}
	c, ok, err := packs.StoredSeedChoice(ctx, sqlDB)
	if err != nil || !ok {
		return seedchoice.Every, "", err
	}
	return c, fromStored, nil
}

// localPacks is the second default pack root, for packs that stay out of
// the repo (the root .gitignore lists it); it is used only when it exists.
const localPacks = "plugins/data-local"

// audioPacks is the default root of redistributable audio fetched by the
// maintainer scripts (gitignored for size); it is used only when it exists.
const audioPacks = "plugins/data-audio"

// strokePacks is the default root of the stroke-order data pack built by
// scripts/prepare-strokes-pack.mjs (gitignored for size); it is used only
// when it exists.
const strokePacks = "plugins/data-strokes"

// imagePacks is the default root of the images packs built by
// scripts/prepare-images-pack.mjs (CC BY-SA 4.0 pictures, gitignored for
// size, never embedded in the binary); it is used only when it exists.
const imagePacks = "plugins/data-images"

// defaultPacks is the --packs default: $QINQIN_PACKS (comma-separated; the
// image sets it to the packs it ships), or the repo's plugins/data followed
// by plugins/data-audio, plugins/data-strokes, plugins/data-images, then
// plugins/data-local, when those directories exist.
func defaultPacks() []string {
	if p := os.Getenv("QINQIN_PACKS"); p != "" {
		return splitRoots(p)
	}
	roots := []string{"plugins/data"}
	for _, extra := range []string{audioPacks, strokePacks, imagePacks, localPacks} {
		if info, err := os.Stat(extra); err == nil && info.IsDir() {
			roots = append(roots, extra)
		}
	}
	return roots
}

func splitRoots(s string) []string {
	var roots []string
	for _, r := range strings.Split(s, ",") {
		if r = strings.TrimSpace(r); r != "" {
			roots = append(roots, r)
		}
	}
	return roots
}

// rootsFlag is the --packs flag: every use adds its comma-separated
// directories, and the first use replaces the default roots.
type rootsFlag struct {
	roots []string
	set   bool
}

func (f *rootsFlag) String() string { return strings.Join(f.roots, ",") }

func (f *rootsFlag) Set(v string) error {
	if !f.set {
		f.roots, f.set = nil, true
	}
	f.roots = append(f.roots, splitRoots(v)...)
	return nil
}

// seedPack is one pack found under the packs directory.
type seedPack struct {
	dir  string
	pack pack.Pack
}

// importRank ranks pack types for seeding: the pack-type table's order
// (internal/pack). Dictionaries — including the character data of
// cedict, unihan, kanjidic2, and jmdict — come first: frequency, level and
// sentence packs refer to existing entries and skip the unknown ones, so
// they must follow; the types that refer to no entries at import time come
// last.
func importRank(typ string) int { return pack.Index(typ) }

// attaches reports a pack that adds to the entries of other packs of its own
// type and so imports after them: a glosses-json dictionary (#373) gives
// short senses to the words JMdict made.
func attaches(m pack.Manifest) bool {
	return m.Type == pack.TypeDictionary && m.Format == pack.FormatGlossesJSON
}

// seed imports every pack under the roots into sqlDB through
// packs.Import, which dispatches on each manifest's type (audio clips go to
// <dataDir>/audio). A pack is
// any directory holding a manifest.json; the walk does not descend into
// one. Packs import dictionaries first, then frequency packs, levels and
// sentences, each group in path order — so a frequency pack's priority
// (see freq.Import) is that order — and one line per pack goes to out. Imports replace a pack's own
// rows and touch nothing else, so seeding again is safe and leaves the
// counts unchanged. The first failing pack stops the seed, named in the
// error. Then the data packages of the seeded packs are built (and any
// other package a reconcile finds missing or stale) before seed returns.
func seed(ctx context.Context, sqlDB *sql.DB, dataDir string, roots []string, out io.Writer) error {
	return seedChosen(ctx, sqlDB, dataDir, roots, seedchoice.Every, true, out)
}

// seedChosen is seed for the packs choice wants (seedchoice.Choice.Wants;
// Every: all of them, the demo packs too), and the demo packs when demos.
func seedChosen(ctx context.Context, sqlDB *sql.DB, dataDir string, roots []string, choice seedchoice.Choice, demos bool, out io.Writer) error {
	for _, root := range roots {
		if w := remotePacksWarning(root, choice); w != "" {
			fmt.Fprintln(out, w)
		}
	}
	all, err := findPacks(roots)
	if err != nil {
		return err
	}
	var found []seedPack
	for _, p := range all {
		if m := p.pack.Manifest; (demos && demoPacks[m.ID]) || choice.Wants(m.Language, m.Languages, m.GlossLanguage) {
			found = append(found, p)
		}
	}
	if len(found) == 0 {
		return fmt.Errorf("seed: no packs (directories with a manifest.json) under %s", strings.Join(roots, ", "))
	}
	return seedPacks(ctx, sqlDB, dataDir, found, out)
}

// seedPacks imports the found packs in seed's order (see seed) and builds
// the data packages afterwards. The caller decides which packs are in
// found.
func seedPacks(ctx context.Context, sqlDB *sql.DB, dataDir string, found []seedPack, out io.Writer) error {
	sortSeedPacks(found)

	// Every import kicks its data packages; they build once, after the
	// imports (kicks of one id coalesce), and seed waits for them.
	builder := packageBuilder(sqlDB, dataDir, func(format string, args ...any) { fmt.Fprintf(out, format+"\n", args...) })
	for _, p := range found {
		line, err := packs.Import(ctx, sqlDB, p.pack, seedImportOptions(dataDir, builder.PackChanged)...)
		if err != nil {
			return fmt.Errorf("seed pack %s (%s): %w", p.pack.ID, p.dir, err)
		}
		fmt.Fprintf(out, "%-14s %-10s %s\n", p.pack.ID, p.pack.Type, line)
	}
	return buildPackages(ctx, builder, out)
}

// seedImportOptions are the stores a seeded pack's files go to under
// dataDir, and the package builder's kick (nil: none).
func seedImportOptions(dataDir string, onChange func(typ, packID, language string)) []packs.Option {
	opts := []packs.Option{packs.WithAudioStore(filepath.Join(dataDir, "audio")), packs.WithFontStore(filepath.Join(dataDir, "fonts")),
		packs.WithSpeechStore(packs.SpeechStore(dataDir))}
	if onChange != nil {
		opts = append(opts, packs.WithOnChange(onChange))
	}
	return opts
}

// sortSeedPacks puts found in seed's import order (see seed).
func sortSeedPacks(found []seedPack) {
	sort.SliceStable(found, func(i, j int) bool {
		ri, rj := importRank(found[i].pack.Type), importRank(found[j].pack.Type)
		if ri != rj {
			return ri < rj
		}
		if ai, aj := attaches(found[i].pack.Manifest), attaches(found[j].pack.Manifest); ai != aj {
			return aj
		}
		return found[i].dir < found[j].dir
	})
}

// findPacks loads every pack directory under each of roots; a root that
// does not exist is an error.
func findPacks(roots []string) ([]seedPack, error) {
	var found []seedPack
	for _, root := range roots {
		packs, err := findPacksIn(root)
		if err != nil {
			return nil, err
		}
		found = append(found, packs...)
	}
	return found, nil
}

func findPacksIn(root string) ([]seedPack, error) {
	var found []seedPack
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		if _, err := os.Stat(filepath.Join(path, "manifest.json")); err != nil {
			return nil // not a pack; keep walking
		}
		pk, err := pack.LoadPack(path)
		if err != nil {
			return fmt.Errorf("load pack %s: %w", path, err)
		}
		found = append(found, seedPack{dir: path, pack: pk})
		return filepath.SkipDir
	})
	if err != nil {
		return nil, fmt.Errorf("seed: walk %s: %w", root, err)
	}
	return found, nil
}
