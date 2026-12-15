package main

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"qinqin/internal/config"
)

// The image starts as root only to hand its files to an unprivileged user
// (#574). QINQIN_RUN_AS ("uid:gid", set by the Dockerfile) names that user:
// a process started as root with it set gives the data directory, a local
// backup directory and the host agent's shared directory to that user where
// root still owns them (an install from before #574), then drops to it for
// good before anything else runs, every command alike (a `docker compose exec
// qinqin qinqin seed` too). A process that is not root (a `user:` override,
// rootless Docker, a plain binary on a host) or that has no QINQIN_RUN_AS is
// left as it is. Dropping a user needs no new privilege, so the compose file's
// no-new-privileges holds.

// runAs reads QINQIN_RUN_AS: ok is false when it is empty.
func runAs(v string) (uid, gid int, ok bool, err error) {
	if v == "" {
		return 0, 0, false, nil
	}
	u, g, found := strings.Cut(v, ":")
	if !found {
		return 0, 0, false, fmt.Errorf("QINQIN_RUN_AS must be uid:gid, got %q", v)
	}
	uid, err1 := strconv.Atoi(u)
	gid, err2 := strconv.Atoi(g)
	if err1 != nil || err2 != nil || uid <= 0 || gid <= 0 {
		return 0, 0, false, fmt.Errorf("QINQIN_RUN_AS must be two numbers above 0 (uid:gid), got %q", v)
	}
	return uid, gid, true, nil
}

// lchownFunc is os.Lchown, swapped in tests (which cannot chown).
type lchownFunc func(path string, uid, gid int) error

// handOver gives every entry under dir that the user from owns to uid:gid,
// without following a link or leaving dir's file system (a bind mount below
// it keeps its owners). dir itself goes last, so an interrupted run is redone
// at the next start; a dir that from no longer owns is taken as done and not
// walked. It returns how many entries it changed and the first error.
func handOver(dir string, from, uid, gid int, chown lchownFunc) (int, error) {
	top, err := os.Lstat(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if top.Mode()&fs.ModeSymlink != 0 || !top.IsDir() {
		return 0, fmt.Errorf("%s is not a directory", dir)
	}
	topSt, ok := top.Sys().(*syscall.Stat_t)
	if !ok || int(topSt.Uid) != from {
		return 0, nil
	}
	changed := 0
	var first error
	walkErr := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if first == nil {
				first = err
			}
			if d != nil && d.IsDir() && p != dir {
				return fs.SkipDir
			}
			return nil
		}
		if p == dir {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			if first == nil {
				first = err
			}
			return nil
		}
		st, ok := info.Sys().(*syscall.Stat_t)
		if !ok {
			return nil
		}
		if st.Dev != topSt.Dev {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if int(st.Uid) != from {
			return nil
		}
		if err := chown(p, uid, gid); err != nil {
			if first == nil {
				first = err
			}
			return nil
		}
		changed++
		return nil
	})
	if walkErr != nil && first == nil {
		first = walkErr
	}
	if first != nil {
		return changed, first
	}
	if err := chown(dir, uid, gid); err != nil {
		return changed, err
	}
	return changed + 1, nil
}

// handOverDirOnly gives dir itself, not what is in it, to uid:gid when from
// owns it: the host agent's shared directory, whose entries the agent treats
// as the container's anyway (deploy/host-agent/README.md).
func handOverDirOnly(dir string, from, uid, gid int, chown lchownFunc) (bool, error) {
	st, err := os.Lstat(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if st.Mode()&fs.ModeSymlink != 0 || !st.IsDir() {
		return false, fmt.Errorf("%s is not a directory", dir)
	}
	if sys, ok := st.Sys().(*syscall.Stat_t); !ok || int(sys.Uid) != from {
		return false, nil
	}
	return true, chown(dir, uid, gid)
}

// dropRoot is the first step of every command: see the top of this file.
// getenv is os.Getenv. It returns an error only when the process must not go
// on as root (a QINQIN_RUN_AS it cannot read, or a failed drop).
func dropRoot(getenv func(string) string) error {
	if os.Getuid() != 0 {
		return nil
	}
	uid, gid, ok, err := runAs(getenv("QINQIN_RUN_AS"))
	if err != nil || !ok {
		return err
	}
	data := getenv("QINQIN_DATA")
	if data == "" {
		data = "./data"
	}
	backupLocal, agentDir := config.HostDirs(getenv)
	for _, dir := range []string{data, backupLocal} {
		if dir == "" {
			continue
		}
		n, err := handOver(dir, 0, uid, gid, os.Lchown)
		if n > 0 {
			log.Printf("gave %d entries in %s to uid %d (#574: the server no longer runs as root)", n, dir, uid)
		}
		if err != nil {
			log.Printf("could not give everything in %s to uid %d: %v; fix it with chown -R %d:%d on the host", dir, uid, err, uid, gid)
		}
	}
	if agentDir != "" {
		if _, err := handOverDirOnly(agentDir, 0, uid, gid, os.Lchown); err != nil {
			log.Printf("could not give %s to uid %d: %v; the host agent's requests will fail", agentDir, uid, err)
		}
	}
	if err := syscall.Setgroups([]int{}); err != nil {
		return fmt.Errorf("drop supplementary groups: %w", err)
	}
	if err := syscall.Setgid(gid); err != nil {
		return fmt.Errorf("switch to gid %d: %w", gid, err)
	}
	if err := syscall.Setuid(uid); err != nil {
		return fmt.Errorf("switch to uid %d: %w", uid, err)
	}
	if os.Getuid() != uid || os.Geteuid() != uid {
		return fmt.Errorf("still running as uid %d after switching to %d", os.Geteuid(), uid)
	}
	// root's home is not this user's: anything that looks there must not fail
	// halfway through.
	if getenv("HOME") == "/root" {
		_ = os.Setenv("HOME", "/")
	}
	for _, name := range []string{"QINQIN_COMMON_PASSWORDS_FILE", "QINQIN_METRICS_TOKEN_FILE", "QINQIN_UPDATE_PROVIDER_TOKEN_FILE", "QINQIN_UPDATE_URL_FILE"} {
		if p := getenv(name); p != "" {
			if f, err := os.Open(p); err != nil {
				log.Printf("%s: uid %d cannot read %s (%v): make it readable by that user, e.g. chown %d on the host", name, uid, p, err, uid)
			} else {
				f.Close()
			}
		}
	}
	return nil
}
