package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"qinqin/internal/atrest"
	"qinqin/internal/config"
	"qinqin/internal/secretbox"
)

// secretCmd runs `qinqin secret status|rotate|forget-unreadable [--data
// <dir>]` (#328). The secrets come from QINQIN_SECRET and
// QINQIN_SECRET_PREVIOUS, never from arguments: argv shows in the process
// list and shell history. Nothing it prints holds a secret or a
// fingerprint.
//
//	status             counts the sealed values per secret
//	rotate             re-seals what QINQIN_SECRET_PREVIOUS sealed under
//	                   QINQIN_SECRET, in one transaction; anything neither
//	                   opens refuses it and changes nothing
//	forget-unreadable  clears the values neither secret opens
func secretCmd(args []string, stdout, stderr io.Writer, getenv func(string) string) error {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return fmt.Errorf("%w: secret needs status, rotate or forget-unreadable", errUsage)
	}
	sub, args := args[0], args[1:]
	fset := flag.NewFlagSet("secret "+sub, flag.ContinueOnError)
	fset.SetOutput(stderr)
	data := fset.String("data", defaultData(), "data directory (default $QINQIN_DATA or ./data)")
	if err := fset.Parse(args); err != nil {
		return err
	}
	if fset.NArg() > 0 {
		return fmt.Errorf("%w: secret %s takes no arguments (the secrets come from QINQIN_SECRET and QINQIN_SECRET_PREVIOUS)", errUsage, sub)
	}
	switch sub {
	case "status", "rotate", "forget-unreadable":
	default:
		return fmt.Errorf("%w: unknown secret command %q (want status, rotate or forget-unreadable)", errUsage, sub)
	}
	sec := config.LoadSecrets(getenv)
	switch {
	case sec.State == secretbox.SecretMissing:
		return errors.New("secret: QINQIN_SECRET is not set")
	case sec.State != secretbox.SecretOK:
		return errors.New("secret: QINQIN_SECRET is not 32 bytes of base64")
	case sec.PreviousInvalid:
		return errors.New("secret: QINQIN_SECRET_PREVIOUS is not 32 bytes of base64")
	}
	sqlDB, err := openData(*data)
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	ctx := context.Background()
	switch sub {
	case "status":
		counts, err := atrest.Status(ctx, sqlDB, sec.Current, sec.Previous)
		if err != nil {
			return err
		}
		printCounts(stdout, counts, "previous")
		if n := atrest.Unreadable(counts); n > 0 {
			fmt.Fprintf(stdout, "%d sealed values open with neither secret: rotate with the right QINQIN_SECRET_PREVIOUS, or `qinqin secret forget-unreadable`\n", n)
		}
		return nil
	case "rotate":
		if sec.Previous == nil {
			fmt.Fprintln(stdout, "QINQIN_SECRET_PREVIOUS is not set: checking that every sealed value opens with QINQIN_SECRET")
		}
		counts, err := atrest.Rotate(ctx, sqlDB, sec.Previous, sec.Current)
		if err != nil {
			var ue *atrest.UnreadableError
			if errors.As(err, &ue) {
				printCounts(stdout, ue.Counts, "would move")
			}
			return fmt.Errorf("secret rotate: %w", err)
		}
		printCounts(stdout, counts, "moved")
		fmt.Fprintln(stdout, "done: every sealed value is sealed with QINQIN_SECRET; restart the server with it and remove QINQIN_SECRET_PREVIOUS")
		return nil
	default: // forget-unreadable
		got, err := atrest.Forget(ctx, sqlDB, sec.Current, sec.Previous)
		if err != nil {
			return err
		}
		for _, c := range got.Counts {
			fmt.Fprintf(stdout, "%-36s cleared %d\n", c.Name, c.Unreadable)
		}
		if len(got.KeptTOTP) > 0 {
			fmt.Fprintf(stdout, "kept the authenticator of %d users, which no secret opens: they sign in with a recovery code, or reset their two-step sign-in (Settings → Admin → Users, or qinqin recover --reset-mfa): %s\n",
				len(got.KeptTOTP), strings.Join(got.KeptTOTP, ", "))
		}
		return nil
	}
}

func printCounts(w io.Writer, counts []atrest.Count, previousLabel string) {
	fmt.Fprintf(w, "%-36s %8s %10s %11s\n", "sealed values", "current", previousLabel, "unreadable")
	for _, c := range counts {
		fmt.Fprintf(w, "%-36s %8d %10d %11d\n", c.Name, c.Current, c.Previous, c.Unreadable)
	}
}
