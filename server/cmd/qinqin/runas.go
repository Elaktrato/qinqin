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
// qinqin qinqin seed` too). A process that is not root (a `user:` override, a
// plain binary on a host), that has no QINQIN_RUN_AS or that lacks the
// capabilities to switch (cap_drop) is left as it is. Only QINQIN_DATA is
// handed over, not a --data flag. Dropping a user needs no new privilege, so the compose file's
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

// handOver gives every entry under dir that the user from owns to uid:gid.
// It holds each directory open as an os.Root and descends only into a
// subdirectory it opened itself and found to be the same directory it listed
// (os.SameFile), so a link swapped in for a directory halfway (a process of
// the new user may already run: a `docker compose exec` next to the server)
// is never followed; a link itself is changed, never followed. It enters and
// changes no mount point below dir: an entry whose mount id (statx) differs
// from dir's is left, decided per entry through the directory's handle, so a
// renamed parent cannot lead into a mount; where the kernel reports no mount
// id, mounts (by path) and the device decide (mounts lists them; an entry on another
// device counts as one), so a bind mount keeps its owners, and it changes a
// file with more than one hard link only when it found every one of its names
// inside dir (a backup's staged copy of an avatar), since another name may be
// outside. dir itself
// goes last, so an interrupted run is redone at the next start (dropRoot walks
// only while root owns dir). It returns how many
// entries it changed, how many it skipped as hard links, and the first error.
func handOver(dir string, from, uid, gid int, mounts map[string]bool) (changed, linked int, err error) {
	changed, linked, _, err = handOverReport(dir, from, uid, gid, mounts)
	return changed, linked, err
}

// handOverReport is handOver that also returns the mount points (or entries
// on another device) it left although from owns them, for the log.
func handOverReport(dir string, from, uid, gid int, mounts map[string]bool) (changed, linked int, mountsLeft []string, err error) {
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		dir = real
	}
	root, ok, err := openOwned(dir, from, from)
	if err != nil || !ok {
		return 0, 0, nil, err
	}
	defer root.Close()
	top, err := root.Lstat(".")
	if err != nil {
		return 0, 0, nil, err
	}
	w := walker{from: from, uid: uid, gid: gid, mounts: mounts, dev: device(top), multi: map[uint64]*linkSet{}}
	if f, err := root.Open("."); err == nil {
		w.mnt, w.hasMnt, err = mountIDOf(f, "")
		f.Close()
		if err != nil {
			return 0, 0, nil, err
		}
	} else {
		return 0, 0, nil, err
	}
	w.dir(root, dir, ".")
	// Files whose every hard link is inside dir, through the top root.
	for _, ls := range w.multi {
		if uint64(len(ls.names)) != ls.nlink {
			w.linked++
			continue
		}
		for _, name := range ls.names {
			st, err := root.Lstat(name)
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil || !os.SameFile(st, ls.first) {
				w.keep(fmt.Errorf("%s changed while it was walked", filepath.Join(dir, name)))
				break
			}
			n, err := handOne(root, name, from, uid, gid)
			if err != nil {
				w.keep(err)
			}
			w.changed += n
		}
	}
	if w.err != nil {
		return w.changed, w.linked, w.mountsLeft, w.err
	}
	n, err := handOne(root, ".", from, uid, gid)
	return w.changed + n, w.linked, w.mountsLeft, err
}

// mountIDOf is mountID; a test swaps it to check the fallback by path.
var mountIDOf = mountID

type walker struct {
	from, uid, gid  int
	mounts          map[string]bool
	dev             uint64
	changed, linked int
	err             error
	multi           map[uint64]*linkSet // by inode: root-owned files with more than one link
	mountsLeft      []string
	mnt             uint64 // the top directory's mount id, when hasMnt
	hasMnt          bool
}

// otherMount reports whether name in the directory d (open as f) is on
// another mount than the top directory, or is a mount point listed by path.
func (w *walker) otherMount(f *os.File, name, full string, st fs.FileInfo) (bool, error) {
	if w.hasMnt {
		id, ok, err := mountIDOf(f, name)
		if err != nil {
			return false, err
		}
		if ok {
			return id != w.mnt, nil
		}
	}
	return w.mounts[full] || device(st) != w.dev, nil
}

// linkSet is the names inside dir of one file with several hard links.
type linkSet struct {
	first fs.FileInfo
	nlink uint64
	names []string // relative to dir
}

func (w *walker) keep(err error) {
	// The running server (a `docker compose exec` beside it) creates and
	// removes files all the time: one gone meanwhile is no error.
	if errors.Is(err, fs.ErrNotExist) {
		return
	}
	if w.err == nil {
		w.err = err
	}
}

// dir hands over what is in the directory r (at path p, rel inside the top
// directory), depth first.
func (w *walker) dir(r *os.Root, p, rel string) {
	f, err := r.Open(".")
	if err != nil {
		w.keep(err)
		return
	}
	defer f.Close()
	entries, err := fs.ReadDir(r.FS(), ".")
	if err != nil {
		w.keep(err)
		return
	}
	for _, e := range entries {
		name := e.Name()
		full := filepath.Join(p, name)
		relName := filepath.Join(rel, name)
		st, err := r.Lstat(name)
		if err != nil {
			w.keep(err)
			continue
		}
		other, err := w.otherMount(f, name, full, st)
		if err != nil {
			w.keep(err)
			continue
		}
		if other {
			if owner(st) == w.from {
				w.mountsLeft = append(w.mountsLeft, full)
			}
			continue
		}
		if st.IsDir() {
			sub, err := r.OpenRoot(name)
			if err != nil {
				w.keep(err)
				continue
			}
			if st2, err := sub.Lstat("."); err != nil || !os.SameFile(st, st2) {
				sub.Close()
				w.keep(fmt.Errorf("%s changed while it was walked", full))
				continue
			}
			if w.hasMnt {
				sf, err := sub.Open(".")
				if err != nil {
					sub.Close()
					w.keep(err)
					continue
				}
				id, ok, err := mountIDOf(sf, "")
				sf.Close()
				if err != nil || (ok && id != w.mnt) {
					sub.Close()
					w.keep(fmt.Errorf("%s changed while it was walked", full))
					continue
				}
			}
			w.dir(sub, full, relName)
			sub.Close()
		} else if links(st) > 1 {
			if owner(st) == w.from {
				ino := inode(st)
				ls := w.multi[ino]
				if ls == nil {
					ls = &linkSet{first: st, nlink: links(st)}
					w.multi[ino] = ls
				}
				ls.names = append(ls.names, relName)
			}
			continue
		}
		n, err := handOne(r, name, w.from, w.uid, w.gid)
		if err != nil {
			w.keep(err)
		}
		w.changed += n
	}
}

func device(st fs.FileInfo) uint64 {
	if sys, ok := st.Sys().(*syscall.Stat_t); ok {
		return uint64(sys.Dev)
	}
	return 0
}

func inode(st fs.FileInfo) uint64 {
	if sys, ok := st.Sys().(*syscall.Stat_t); ok {
		return uint64(sys.Ino)
	}
	return 0
}

func links(st fs.FileInfo) uint64 {
	if sys, ok := st.Sys().(*syscall.Stat_t); ok {
		return uint64(sys.Nlink)
	}
	return 1
}

// handOverBackups gives the local backup directory itself, and the archives
// qinqin wrote into it (qinqin-backup-*, a left-over .part-*), to uid:gid;
// anything else a host keeps there stays root's (the new user, owning the
// directory, can still rename or delete it). Archives change hands only
// at the first hand-over, while root still owns the directory: afterwards the
// new user could rename a file of the host's to such a name.
func handOverBackups(dir string, from, uid, gid int) (changed, linked int, err error) {
	root, ok, err := openOwned(dir, from, uid)
	if err != nil || !ok {
		return 0, 0, err
	}
	defer root.Close()
	if top, err := root.Lstat("."); err != nil || owner(top) != from {
		return 0, 0, err
	}
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return 0, 0, err
	}
	for _, e := range entries {
		name := e.Name()
		if !e.Type().IsRegular() || !(strings.HasPrefix(name, "qinqin-backup-") || strings.HasPrefix(name, ".part-")) {
			continue
		}
		st, err := root.Lstat(name)
		if err != nil {
			return changed, linked, err
		}
		if links(st) > 1 {
			if owner(st) == from {
				linked++
			}
			continue
		}
		n, err := handOne(root, name, from, uid, gid)
		if err != nil {
			return changed, linked, err
		}
		changed += n
	}
	n, err := handOne(root, ".", from, uid, gid)
	return changed + n, linked, err
}

// handOverDirOnly gives dir itself, not what is in it, to uid:gid when from
// owns it: the host agent's shared directory, whose entries the agent treats
// as the container's anyway (deploy/host-agent/README.md).
func handOverDirOnly(dir string, from, uid, gid int) (bool, error) {
	root, ok, err := openOwned(dir, from, uid)
	if err != nil || !ok {
		return false, err
	}
	defer root.Close()
	n, err := handOne(root, ".", from, uid, gid)
	return n == 1, err
}

// openOwned opens dir as an os.Root when it is a directory (not a link) that
// from or to owns (to: handed over before, maybe with root's files written in
// it since, by a start that stayed on uid 0); ok is false, with no error,
// when it is missing or another user owns it.
func openOwned(dir string, from, to int) (*os.Root, bool, error) {
	st, err := os.Lstat(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if st.Mode()&fs.ModeSymlink != 0 || !st.IsDir() {
		return nil, false, fmt.Errorf("%s is not a directory", dir)
	}
	if o := owner(st); o != from && o != to {
		return nil, false, nil
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, false, err
	}
	// The directory may have been swapped between the Lstat and the open.
	if st2, err := root.Lstat("."); err != nil || !os.SameFile(st, st2) {
		root.Close()
		return nil, false, fmt.Errorf("%s changed while it was opened", dir)
	}
	return root, true, nil
}

// handOne changes one entry inside root when from still owns it.
// An entry the running server removed meanwhile is no error.
func handOne(root *os.Root, name string, from, uid, gid int) (int, error) {
	st, err := root.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if owner(st) != from {
		return 0, nil
	}
	if err := root.Lchown(name, uid, gid); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return 0, nil
		}
		return 0, err
	}
	return 1, nil
}

func owner(st fs.FileInfo) int {
	if sys, ok := st.Sys().(*syscall.Stat_t); ok {
		return int(sys.Uid)
	}
	return -1
}

// hostDir checks a directory outside the data directory before root changes
// its owner: every directory above it must be root's and no link, and it no
// link, so that nothing uid 10001 can write (the data directory, a directory
// handed over before) can point root's chown somewhere else.
func hostDir(abs string) error {
	if err := parentsRoots(abs); err != nil {
		return err
	}
	st, err := os.Lstat(filepath.Clean(abs))
	if err == nil && st.Mode()&fs.ModeSymlink != 0 {
		return fmt.Errorf("%s is a link", abs)
	}
	return nil
}

// insideDir reports whether p is dir or below it, as paths.
func insideDir(p, dir string) (string, bool) {
	rel, err := filepath.Rel(dir, p)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return rel, true
}

// handOverInside gives the directory rel inside the data directory (the
// agent's default <data>/updates, often a mount point the walk leaves) to
// uid:gid through an os.Root on the data directory, so no link inside leads
// out, and only when it is a directory, not a link.
func handOverInside(data, rel string, from, uid, gid int) error {
	root, err := os.OpenRoot(data)
	if err != nil {
		return err
	}
	defer root.Close()
	st, err := root.Lstat(rel)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if st.Mode()&fs.ModeSymlink != 0 || !st.IsDir() {
		return fmt.Errorf("%s is not a directory", filepath.Join(data, rel))
	}
	_, err = handOne(root, rel, from, uid, gid)
	return err
}

// readableBy reports whether the file at path (links followed, as the server
// opens it) grants uid:gid read access by its mode bits; a missing file counts
// as readable (the server reports it itself).
func readableBy(path string, uid, gid int) bool {
	st, err := os.Stat(path)
	if err != nil {
		return true
	}
	// Every directory above it must let the user through.
	if abs, err := filepath.Abs(path); err == nil {
		for d := filepath.Dir(abs); ; d = filepath.Dir(d) {
			ds, err := os.Stat(d)
			if err == nil && !allows(ds, uid, gid, 0o1) {
				return false
			}
			if d == "/" || d == "." {
				break
			}
		}
	}
	return allows(st, uid, gid, 0o4)
}

// allows reports whether st's mode bits grant uid:gid the access bit (4 read,
// 1 search) as owner, group or other.
func allows(st fs.FileInfo, uid, gid int, bit fs.FileMode) bool {
	sys, ok := st.Sys().(*syscall.Stat_t)
	if !ok {
		return true
	}
	perm := st.Mode().Perm()
	switch {
	case int(sys.Uid) == uid:
		return perm&(bit<<6) != 0
	case int(sys.Gid) == gid:
		return perm&(bit<<3) != 0
	default:
		return perm&bit != 0
	}
}

// ownerOf is the owner of path (not following a last link); ok is false when
// it cannot be read (it does not exist yet).
func ownerOf(path string) (int, bool) {
	st, err := os.Lstat(path)
	if err != nil {
		return 0, false
	}
	return owner(st), true
}

// mountPoints lists the mount points of this process's mount namespace
// (/proc/self/mountinfo), so that the hand-over enters none: a bind mount from
// the host keeps its owners.
func mountPoints() map[string]bool {
	b, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return nil
	}
	return parseMountInfo(string(b))
}

func parseMountInfo(s string) map[string]bool {
	out := map[string]bool{}
	for _, line := range strings.Split(s, "\n") {
		f := strings.Fields(line)
		if len(f) < 5 {
			continue
		}
		out[filepath.Clean(unescapeMount(f[4]))] = true
	}
	return out
}

// unescapeMount undoes mountinfo's octal escapes (\040 for a space).
func unescapeMount(s string) string {
	if !strings.Contains(s, "\\") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+3 < len(s) {
			if v, err := strconv.ParseUint(s[i+1:i+4], 8, 8); err == nil {
				b.WriteByte(byte(v))
				i += 3
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// hasDropCaps reports whether the process holds CAP_CHOWN, CAP_SETGID and
// CAP_SETUID (bits 0, 6 and 7 of CapEff in /proc/self/status): a container
// started with cap_drop: [ALL] has root's uid but cannot hand anything over
// or switch users, and runs on as before.
func hasDropCaps() bool {
	b, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return true
	}
	return capsAllowDrop(string(b))
}

// capsAllowDrop reads CapEff from a /proc/<pid>/status text.
func capsAllowDrop(status string) bool {
	for _, line := range strings.Split(status, "\n") {
		if v, ok := strings.CutPrefix(line, "CapEff:"); ok {
			caps, err := strconv.ParseUint(strings.TrimSpace(v), 16, 64)
			if err != nil {
				return true
			}
			const need = 1<<0 | 1<<6 | 1<<7
			return caps&need == need
		}
	}
	return true
}

// dropRoot is the first step of every command: see the top of this file.
// getenv is os.Getenv. It returns an error only when the process must not go
// on as root (a QINQIN_RUN_AS it cannot read, or a failed drop).
//
// The hand-over happens only while root owns the data directory (no process
// of the new user has run yet, so nothing in it can be that user's doing);
// when it cannot be done safely or completely, the process stays on uid 0.
// Once the new user owns the data directory, a root start does not walk it
// again and always drops: going on as root in a directory that user controls
// would let it steer root's writes.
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
	if abs, err := filepath.Abs(data); err == nil {
		data = abs
	}
	// The data directory's path, as set and as resolved, must have only
	// root's directories above it: below one the new user owns, a link could
	// point it anywhere, and neither handing over nor going on as root there
	// is safe.
	if err := parentsRoots(data); err != nil {
		return fmt.Errorf("QINQIN_RUN_AS: the data directory %s cannot be checked safely (%v); move it, or set QINQIN_RUN_AS= to run as root", data, err)
	}
	handedBefore := false
	if real, err := filepath.EvalSymlinks(data); err == nil {
		if err := parentsRoots(real); err != nil {
			return fmt.Errorf("QINQIN_RUN_AS: the data directory %s cannot be checked safely (%v); move it, or set QINQIN_RUN_AS= to run as root", real, err)
		}
		if o, ok := ownerOf(real); ok && o == uid {
			handedBefore = true
		}
	}
	if !hasDropCaps() {
		if handedBefore {
			return fmt.Errorf("QINQIN_RUN_AS: uid %d owns the data directory but the container has no CAP_SETUID, CAP_SETGID or CAP_CHOWN (cap_drop) to switch to it; keep those three, or start it with user: \"%d:%d\"", uid, uid, gid)
		}
		log.Printf("QINQIN_RUN_AS: the container has no CAP_CHOWN, CAP_SETUID or CAP_SETGID (cap_drop), so the server stays on uid 0 without them; keep those three, or start it with user: \"%d:%d\" on a volume that user owns", uid, gid)
		return nil
	}
	// The hand-over runs only while root owns the data directory, which
	// changes hands last: once uid owns it, a full hand-over finished, and a
	// root start never walks what that user controls again (it could have
	// moved root files of the host in, or race the walk).
	if !handedBefore {
		// Two root starts at once (a restart and a cron `docker exec`):
		// the second waits for the first and then sees its result, so no
		// walk runs once the new user may already be running.
		unlock, owned, err := lockData(data, uid)
		if err != nil {
			log.Printf("QINQIN_RUN_AS: cannot lock %s (%v), so the server stays on uid 0", data, err)
			return nil
		}
		handedBefore = owned
		if !handedBefore {
			why := handOverAll(getenv, data, uid, gid)
			unlock()
			if why != "" {
				log.Printf("QINQIN_RUN_AS: %s, so the server stays on uid 0", why)
				return nil
			}
		} else {
			unlock()
		}
	}
	if handedBefore {
		// A backup or agent directory added after the hand-over (or a
		// fresh volume, which the image gives to the user already): the
		// directory itself, outside the data directory, on a path of
		// root's only, so nothing the user controls can redirect it.
		handOverHostDirsOnly(getenv, data, uid, gid)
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
	return nil
}

// lockData takes an exclusive lock on the data directory and reports whether
// uid owns it by then. A missing directory needs no lock.
func lockData(data string, uid int) (unlock func(), owned bool, err error) {
	f, err := os.Open(data)
	if errors.Is(err, fs.ErrNotExist) {
		return func() {}, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		f.Close()
		return nil, false, err
	}
	unlock = func() {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		f.Close()
	}
	st, err := f.Stat()
	if err != nil {
		unlock()
		return nil, false, err
	}
	return unlock, owner(st) == uid, nil
}

// handOverHostDirsOnly gives a root-owned backup or agent directory outside
// the data directory to uid:gid after the hand-over: the directory itself
// (with qinqin's archives in a backup directory root still owns, which the
// new user could not write to), checked like at the first start. Failures
// are logged; the process drops anyway.
func handOverHostDirsOnly(getenv func(string) string, data string, uid, gid int) {
	if real, err := filepath.EvalSymlinks(data); err == nil {
		data = real
	}
	backupLocal, agentDir := config.HostDirs(getenv, data)
	for i, dir := range []string{backupLocal, agentDir} {
		if dir == "" {
			continue
		}
		if abs, err := filepath.Abs(dir); err == nil {
			dir = filepath.Clean(abs)
		}
		if _, in := insideDir(dir, data); in {
			continue // the data directory is not walked again
		}
		if _, in := insideDir(data, dir); in {
			continue
		}
		if o, ok := ownerOf(dir); !ok || o != 0 {
			continue
		}
		if err := hostDir(dir); err != nil {
			log.Printf("QINQIN_RUN_AS: %s is not handed over (%v); run chown %d:%d on it on the host", dir, err, uid, gid)
			continue
		}
		var err error
		if i == 0 {
			_, _, err = handOverBackups(dir, 0, uid, gid)
		} else {
			_, err = handOverDirOnly(dir, 0, uid, gid)
		}
		if err != nil {
			log.Printf("QINQIN_RUN_AS: could not give %s to uid %d (%v); run chown %d:%d on it on the host", dir, uid, err, uid, gid)
		} else {
			log.Printf("gave %s to uid %d", dir, uid)
		}
	}
}

// handOverAll checks the directories and hands them over (data is absolute,
// not yet resolved). It returns why it stopped short, or "" when all is done.
func handOverAll(getenv func(string) string, data string, uid, gid int) string {
	// QINQIN_DATA may be a link the admin set up (dropRoot checked the
	// directories above it and above what it names).
	if real, err := filepath.EvalSymlinks(data); err == nil {
		data = real
	}
	backupLocal, agentDir := config.HostDirs(getenv, data)
	// The backup and agent directories are not resolved: inside the data
	// directory, which the new user owns, a link could name any directory.
	agentRel := ""
	for _, p := range []*string{&backupLocal, &agentDir} {
		if *p == "" {
			continue
		}
		if abs, err := filepath.Abs(*p); err == nil {
			*p = filepath.Clean(abs)
		}
	}
	if backupLocal != "" {
		if _, in := insideDir(backupLocal, data); in {
			backupLocal = "" // refused by the server's own check (offsite.CheckLocalDir)
		}
	}
	if agentDir != "" {
		if rel, in := insideDir(agentDir, data); in {
			agentRel, agentDir = rel, ""
		}
	}
	for _, dir := range []string{backupLocal, agentDir} {
		if dir == "" {
			continue
		}
		if _, in := insideDir(data, dir); in {
			// Handing it over would give the new user a directory above its
			// data, and with it the data directory's path.
			return fmt.Sprintf("%s holds the data directory; give the backup or agent directory a place of its own", dir)
		}
		if o, ok := ownerOf(dir); ok && o == uid {
			continue // already this user's: nothing to change
		}
		if err := hostDir(dir); err != nil {
			return fmt.Sprintf("%s is not handed over (%v); name it by a path without links, or run chown %d:%d on it on the host", dir, err, uid, gid)
		}
	}
	for _, dir := range []string{data, backupLocal, agentDir} {
		if dir == "" {
			continue
		}
		if o, ok := ownerOf(dir); ok && o != 0 && o != uid {
			// A host directory another user owns, which root could use
			// anyway: handing it over is the host's call.
			return fmt.Sprintf("%s belongs to uid %d; to run the server as uid %d, run chown %d:%d on that directory on the host (chown -R for the data directory)", dir, o, uid, uid, gid)
		}
	}
	for _, name := range []string{"QINQIN_COMMON_PASSWORDS_FILE", "QINQIN_METRICS_TOKEN_FILE", "QINQIN_UPDATE_PROVIDER_TOKEN_FILE", "QINQIN_UPDATE_URL_FILE"} {
		p := strings.TrimSpace(getenv(name))
		if abs, err := filepath.Abs(p); err == nil && p != "" {
			if _, in := insideDir(filepath.Clean(abs), data); in {
				continue // handed over with the data directory
			}
		}
		if p != "" && !readableBy(p, uid, gid) {
			return fmt.Sprintf("%s (%s) is not readable by uid %d; make it readable by that user on the host (e.g. chown %d)", name, p, uid, uid)
		}
	}
	// The backup and agent directories first: the data directory, whose
	// owner says whether a hand-over happened, changes hands last.
	if backupLocal != "" {
		n, linked, err := handOverBackups(backupLocal, 0, uid, gid)
		if err != nil {
			return fmt.Sprintf("could not give %s and its qinqin-backup-* archives to uid %d (%v)", backupLocal, uid, err)
		}
		if n > 0 {
			log.Printf("gave %s and its qinqin-backup-* archives (%d entries) to uid %d", backupLocal, n, uid)
		}
		if linked > 0 {
			log.Printf("left %d archives in %s to root: each has a second hard link", linked, backupLocal)
		}
	}
	if agentDir != "" {
		if _, err := handOverDirOnly(agentDir, 0, uid, gid); err != nil {
			return fmt.Sprintf("could not give %s to uid %d (%v)", agentDir, uid, err)
		}
	}
	if agentRel != "" && agentRel != "." {
		if err := handOverInside(data, agentRel, 0, uid, gid); err != nil {
			return fmt.Sprintf("could not give %s to uid %d (%v)", filepath.Join(data, agentRel), uid, err)
		}
	}
	n, linked, mountsLeft, err := handOverReport(data, 0, uid, gid, mountPoints())
	for _, m := range mountsLeft {
		log.Printf("left %s to root: it is a mount point; if the server writes there, run chown -R %d:%d on its host directory", m, uid, gid)
	}
	if n > 0 {
		log.Printf("gave %d entries in %s to uid %d (#574: the server no longer runs as root)", n, data, uid)
	}
	if linked > 0 {
		log.Printf("left %d files in %s to root: each has a hard link outside it; chown them to %d:%d on the host if the server needs them", linked, data, uid, gid)
	}
	if err != nil {
		return fmt.Sprintf("could not give everything in %s to uid %d (%v); the next start tries again, or run chown -R %d:%d on it on the host", data, uid, err, uid, gid)
	}
	// A file system that accepts a chown and keeps the old owner (CIFS
	// without unix extensions, some FUSE mounts) would leave the new user
	// without its data.
	for _, dir := range []string{data, backupLocal, agentDir} {
		if dir == "" {
			continue
		}
		if o, ok := ownerOf(dir); ok && o != uid {
			return fmt.Sprintf("%s still belongs to uid %d after the hand-over (its file system keeps owners); set QINQIN_RUN_AS= to keep root quietly", dir, o)
		}
	}
	return ""
}

// parentsRoots checks that every directory above p is root's and no link.
func parentsRoots(p string) error {
	clean := filepath.Clean(p)
	if !filepath.IsAbs(clean) || clean == "/" {
		return fmt.Errorf("%s is not an absolute directory", p)
	}
	for d := filepath.Dir(clean); ; d = filepath.Dir(d) {
		st, err := os.Lstat(d)
		if err != nil {
			return err
		}
		if st.Mode()&fs.ModeSymlink != 0 || !st.IsDir() || owner(st) != 0 {
			return fmt.Errorf("%s is a link or not root's", d)
		}
		if d == "/" {
			return nil
		}
	}
}
