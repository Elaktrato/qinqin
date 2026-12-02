package main

import (
	"os"
	"path/filepath"
	"syscall"
)

// privateUmask makes every file and directory the process creates readable
// by its own user only (#328): the database, backups, uploads and caches
// hold password hashes, sealed secrets and people's data.
const privateUmask = 0o077

// setPrivateUmask applies privateUmask to the process (every command).
func setPrivateUmask() { syscall.Umask(privateUmask) }

// tightenData takes group and other access away from the data directory,
// the database and its journal files and backups/, which an older install
// (or a umask of 022) left readable by every user of the host. Entries that
// do not exist or that another user owns are left as they are; it reports
// what it changed.
func tightenData(dir string) []string {
	var changed []string
	for _, name := range []string{"", "qinqin.db", "qinqin.db-wal", "qinqin.db-shm", "qinqin.db-journal", "backups"} {
		p := filepath.Join(dir, name)
		st, err := os.Lstat(p)
		if err != nil || st.Mode()&os.ModeSymlink != 0 {
			continue
		}
		perm := st.Mode().Perm()
		if perm&0o077 == 0 {
			continue
		}
		if err := os.Chmod(p, perm&^0o077); err == nil {
			changed = append(changed, p)
		}
	}
	return changed
}
