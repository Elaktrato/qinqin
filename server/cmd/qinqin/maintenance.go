package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"qinqin/internal/config"
	"qinqin/internal/maintenance"
)

// maintenanceCmd runs `qinqin maintenance on|off|status [--data <dir>]`
// (#340): the maintenance switch for when the web is down. It writes the
// same row and audit entry (actor "cli") as Settings, Admin, Maintenance;
// a running server applies it to the next request.
//
//	on      [--message <text>] [--until <RFC 3339> | --for <duration>]
//	off
//	status
func maintenanceCmd(args []string, stdout, stderr io.Writer, getenv func(string) string, now func() time.Time) error {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return fmt.Errorf("%w: maintenance needs on, off or status", errUsage)
	}
	sub, args := args[0], args[1:]
	switch sub {
	case "on", "off", "status":
	default:
		return fmt.Errorf("%w: unknown maintenance command %q (want on, off or status)", errUsage, sub)
	}
	fset := flag.NewFlagSet("maintenance "+sub, flag.ContinueOnError)
	fset.SetOutput(stderr)
	data := fset.String("data", defaultData(), "data directory (default $QINQIN_DATA or ./data)")
	var message, until string
	var dur time.Duration
	if sub == "on" {
		fset.StringVar(&message, "message", "", "the message everyone sees (at most 500 characters)")
		fset.StringVar(&until, "until", "", "the expected end, as an RFC 3339 time (information only)")
		fset.DurationVar(&dur, "for", 0, "the expected end, as a duration from now (90m, 2h)")
	}
	if err := fset.Parse(args); err != nil {
		return err
	}
	if fset.NArg() > 0 {
		return fmt.Errorf("%w: maintenance %s takes no arguments", errUsage, sub)
	}
	var end time.Time
	switch {
	case until != "" && dur != 0:
		return fmt.Errorf("%w: give --until or --for, not both", errUsage)
	case until != "":
		t, err := time.Parse(time.RFC3339, until)
		if err != nil {
			return fmt.Errorf("%w: --until wants an RFC 3339 time such as 2026-12-02T18:00:00Z", errUsage)
		}
		end = t
	case dur < 0:
		return fmt.Errorf("%w: --for must be positive", errUsage)
	case dur > 0:
		end = now().Add(dur)
	}
	// QINQIN_MAINTENANCE in this environment (the server's, in a container)
	// forces it on: status says so and off refuses.
	forced, err := config.Maintenance(getenv)
	if err != nil {
		return err
	}
	sqlDB, err := openData(*data)
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	sw := &maintenance.Switch{DB: sqlDB, Forced: forced, Now: now}
	ctx := context.Background()
	var st maintenance.State
	switch sub {
	case "status":
		st, err = sw.State(ctx)
	default:
		st, err = sw.Set(ctx, maintenance.Actor{Name: "cli"}, maintenance.Change{Active: sub == "on", Message: message, Until: end})
	}
	if err != nil {
		return fmt.Errorf("maintenance: %w", err)
	}
	printMaintenance(stdout, st)
	return nil
}

func printMaintenance(w io.Writer, st maintenance.State) {
	if !st.Active {
		fmt.Fprintln(w, "maintenance: off (the server accepts changes)")
		return
	}
	fmt.Fprintln(w, "maintenance: on (the server refuses changes; reads and administrators go on)")
	if st.Forced {
		fmt.Fprintln(w, "forced by QINQIN_MAINTENANCE: remove it and restart the server to end maintenance")
	}
	if !st.Since.IsZero() {
		fmt.Fprintf(w, "since: %s\n", st.Since.UTC().Format(time.RFC3339))
	}
	if !st.Until.IsZero() {
		fmt.Fprintf(w, "expected end: %s\n", st.Until.UTC().Format(time.RFC3339))
	}
	if st.Message != "" {
		fmt.Fprintf(w, "message: %s\n", st.Message)
	}
}
