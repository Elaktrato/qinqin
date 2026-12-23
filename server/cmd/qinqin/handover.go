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
)

// The hand-over's file system work (#574): walking a directory as root
// without being led outside it, and the checks on the paths around it.
// runas.go decides when it runs.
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
// directory, can still rename or delete it). It runs only while root owns
// the data directory (no process of the new user has run yet): the directory
// may already be uid's from a start that stopped short and stayed on uid 0,
// whose archives are root's. Later starts never hand archives over: the new
// user could rename a file of the host's to such a name.
func handOverBackups(dir string, from, uid, gid int) (changed, linked int, err error) {
	root, ok, err := openOwned(dir, from, uid)
	if err != nil || !ok {
		return 0, 0, err
	}
	defer root.Close()
	if top, err := root.Lstat("."); err != nil || (owner(top) != from && owner(top) != uid) {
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
		n, l, err := handArchive(root, name, from, uid, gid)
		if err != nil {
			return changed, linked, err
		}
		changed += n
		linked += l
	}
	n, err := handOne(root, ".", from, uid, gid)
	return changed + n, linked, err
}

// handArchive gives one archive in a backup directory to uid:gid through an
// open file, not by name, so that whoever else can write the directory
// cannot swap the name between the check and the change: a regular file
// from owns with one link only (linked reports one with more).
func handArchive(root *os.Root, name string, from, uid, gid int) (changed, linked int, err error) {
	f, err := root.OpenFile(name, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_NOCTTY, 0)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ELOOP) {
		return 0, 0, nil
	}
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return 0, 0, err
	}
	if !st.Mode().IsRegular() || owner(st) != from {
		return 0, 0, nil
	}
	if links(st) > 1 {
		return 0, 1, nil
	}
	if err := f.Chown(uid, gid); err != nil {
		return 0, 0, err
	}
	return 1, 0, nil
}

// rootArchives counts the qinqin-backup-* entries in dir that root owns
// (read only, nothing changed).
func rootArchives(dir string) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	n := 0
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "qinqin-backup-") {
			if o, ok := ownerOf(filepath.Join(dir, e.Name())); ok && o == 0 {
				n++
			}
		}
	}
	return n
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
	return accessibleBy(path, uid, gid, 0o4)
}

// accessibleBy is readableBy for any access bit (4 read, 1 execute or
// search).
func accessibleBy(path string, uid, gid int, bit fs.FileMode) bool {
	st, err := os.Stat(path)
	if err != nil {
		return true
	}
	// Every directory above it must let the user through: those on the
	// path as written and, through a link, those above where it leads.
	paths := []string{path}
	if real, err := filepath.EvalSymlinks(path); err == nil && real != path {
		paths = append(paths, real)
	}
	for _, p := range paths {
		abs, err := filepath.Abs(p)
		if err != nil {
			continue
		}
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
	return allows(st, uid, gid, bit)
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

// foreignDatabase reports the first of the database's files (qinqin.db and
// its -wal and -shm) in dir that uid does not own.
func foreignDatabase(dir string, uid int) (string, int, bool) {
	for _, name := range []string{"qinqin.db", "qinqin.db-wal", "qinqin.db-shm"} {
		if o, ok := ownerOf(filepath.Join(dir, name)); ok && o != uid {
			return name, o, true
		}
	}
	return "", 0, false
}

// foreignEntry reports the first database file directly in dir (no link
// followed) that uid does not own, with its owner: the server cannot run
// without writing those. Other entries another user owns (a mount point such
// as backups/ or updates/, lost+found) are only logged.
func foreignEntry(dir string, uid int) (string, int, bool) {
	if name, o, found := foreignDatabase(dir, uid); found {
		return name, o, true
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", 0, false
	}
	var others []string
	for _, e := range entries {
		if o, ok := ownerOf(filepath.Join(dir, e.Name())); ok && o != uid {
			others = append(others, e.Name())
		}
	}
	if len(others) > 0 {
		log.Printf("QINQIN_RUN_AS: %s in %s belong to another user; unless they are mounts or read-only, run chown -R %d on them on the host", strings.Join(others, ", "), dir, uid)
	}
	return "", 0, false
}

// groupOf reports the group of path (not following a link).
func groupOf(path string) (int, bool) {
	st, err := os.Lstat(path)
	if err != nil {
		return 0, false
	}
	if sys, ok := st.Sys().(*syscall.Stat_t); ok {
		return int(sys.Gid), true
	}
	return 0, false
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
