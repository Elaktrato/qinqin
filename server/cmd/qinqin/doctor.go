package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"qinqin/internal/config"
	"qinqin/internal/db"
	"qinqin/internal/doctor"
	"qinqin/internal/storage"
)

// doctorDisk reads the data volume for doctor (nil: storage.DiskOf; tests
// set it).
var doctorDisk func(string) *storage.Disk

// doctorCmd runs `qinqin doctor [--data <dir>] [--packs <roots>] [--json]
// [--quick] [--fix] [--remove-orphans]` (#309): the health checks of
// internal/doctor. It returns the exit code: 0 when no check found a
// problem, 1 when one did (after --fix: the report after the repairs).
//
// The database is opened without migrations (writable when it can be, so
// FTS5's integrity-check runs, else read-only) and only --fix and
// --remove-orphans write to it, and only when its migrations are this
// binary's. It may run while the server runs: the checks read a snapshot,
// the package rebuild takes the registry lock the server's builder takes,
// and the other repairs are ordinary write transactions.
func doctorCmd(args []string, stdout, stderr io.Writer) (int, error) {
	fset := flag.NewFlagSet("doctor", flag.ContinueOnError)
	fset.SetOutput(stderr)
	data := fset.String("data", defaultData(), "data directory (default $QINQIN_DATA or ./data)")
	roots := rootsFlag{roots: defaultPacks()}
	fset.Var(&roots, "packs", "seed roots holding the bundled packs and their UPSTREAM.sha256 (default $QINQIN_PACKS or plugins/data and its siblings)")
	asJSON := fset.Bool("json", false, "print the report as JSON (docs/contracts/health/)")
	quick := fset.Bool("quick", false, "the web's quick checks: quick_check and sizes instead of integrity_check and every SHA-256")
	fix := fset.Bool("fix", false, "apply the safe repairs (checkpoint, package rebuild, search reindex); never deletes user data")
	removeOrphans := fset.Bool("remove-orphans", false, "remove the folders of users who no longer exist (files: only with this flag)")
	if err := fset.Parse(args); err != nil {
		return 2, err
	}
	if fset.NArg() > 0 {
		return 2, fmt.Errorf("%w: doctor takes no arguments (got %q)", errUsage, fset.Arg(0))
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	registerLanguages()

	path := filepath.Join(*data, "qinqin.db")
	sqlDB, err := db.OpenExisting(path)
	if err != nil {
		if _, serr := os.Stat(path); serr != nil {
			return 1, fmt.Errorf("doctor: no database at %s (is --data right?)", path)
		}
		if sqlDB, err = db.OpenReadOnly(path); err != nil {
			return 1, err
		}
	}
	defer sqlDB.Close()
	mode := doctor.Full
	if *quick {
		mode = doctor.Quick
	}
	env := doctor.Env{DB: sqlDB, DataDir: *data, Roots: roots.roots, Settings: config.LoadDoctor(os.Getenv), Mode: mode, DiskOf: doctorDisk}
	rep := doctor.Run(ctx, env)

	if *fix || *removeOrphans {
		logf := func(format string, a ...any) { fmt.Fprintf(stderr, format+"\n", a...) }
		if !rep.SchemaMatches {
			logf("doctor: not repaired: the database's migrations are not this binary's (see database.migrations)")
		} else if err := repair(ctx, sqlDB, *data, rep, *fix, *removeOrphans, mode == doctor.Full, logf); err != nil {
			logf("doctor: %v", err)
		} else {
			rep = doctor.Run(ctx, env)
		}
	}

	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(rep); err != nil {
			return 1, err
		}
	} else {
		doctor.WriteText(stdout, rep, "qinqin doctor ("+*data+")")
	}
	if rep.Summary.Problem > 0 {
		return 1, nil
	}
	return 0, ctx.Err()
}

// repair applies the repairs the report asks for (fix) and removes the
// orphan user folders (removeOrphans), as the system actor "cli".
func repair(ctx context.Context, sqlDB *sql.DB, data string, rep *doctor.Report, fix, removeOrphans, deep bool, logf func(string, ...any)) error {
	rp := doctor.Repairer{DB: sqlDB, DataDir: data, Deep: deep, ActorName: "cli", Logf: logf}
	if fix {
		todo := rep.Repairable()
		if len(todo) == 0 {
			logf("doctor: nothing to repair")
		}
		for _, name := range todo {
			if _, err := rp.Run(ctx, name); err != nil {
				return err
			}
		}
	}
	if removeOrphans {
		if _, err := rp.RemoveOrphans(ctx); err != nil {
			return err
		}
	}
	return nil
}
