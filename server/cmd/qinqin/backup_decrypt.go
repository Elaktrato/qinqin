package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"qinqin/internal/offsite"
)

// backupDecryptCmd runs `qinqin backup-decrypt --key <key file> --in
// <backup> --out <file|->`: the first step of restoring an off-site backup
// (#233) on any machine. The key file is the qinqin-backup-key-<id>.age the
// server keeps beside the backups; the passphrase comes from
// $QINQIN_BACKUP_PASSPHRASE when set, else one line of standard input after
// a prompt on stderr (a terminal echoes it). The output is the plain
// tar.gz of `qinqin backup`, restored the same way. It needs no data
// directory and no QINQIN_SECRET.
func backupDecryptCmd(args []string, stdin io.Reader, stdout, stderr io.Writer, getenv func(string) string) error {
	fset := flag.NewFlagSet("backup-decrypt", flag.ContinueOnError)
	fset.SetOutput(stderr)
	keyPath := fset.String("key", "", "the backup's key file, qinqin-backup-key-<id>.age (required)")
	in := fset.String("in", "", "the encrypted backup, qinqin-backup-<time>-<id>.tar.gz.age (required)")
	out := fset.String("out", "", "file to write the tar.gz to, or - for standard output (required)")
	if err := fset.Parse(args); err != nil {
		return err
	}
	if *keyPath == "" || *in == "" || *out == "" {
		return fmt.Errorf("%w: backup-decrypt needs --key, --in and --out", errUsage)
	}
	pass := getenv("QINQIN_BACKUP_PASSPHRASE")
	if pass == "" {
		fmt.Fprint(stderr, "Backup passphrase: ")
		line, err := bufio.NewReader(stdin).ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return fmt.Errorf("read passphrase: %w", err)
		}
		pass = strings.TrimRight(line, "\r\n")
	}
	key, err := os.Open(*keyPath)
	if err != nil {
		return err
	}
	defer key.Close()
	src, err := os.Open(*in)
	if err != nil {
		return err
	}
	defer src.Close()
	if *out == "-" {
		return decryptErr(offsite.DecryptBackup(key, pass, src, stdout))
	}
	tmp, err := os.CreateTemp(filepath.Dir(*out), ".qinqin-decrypt-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := offsite.DecryptBackup(key, pass, src, tmp); err != nil {
		tmp.Close()
		return decryptErr(err)
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), *out); err != nil {
		return err
	}
	fmt.Fprintf(stderr, "wrote %s; restore it like a server backup (tar xzf %s -C /data)\n", *out, *out)
	return nil
}

func decryptErr(err error) error {
	if errors.Is(err, offsite.ErrWrongPassphrase) {
		return errors.New("backup-decrypt: the passphrase does not open this key file")
	}
	return err
}
