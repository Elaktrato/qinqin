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
// capabilities to switch (cap_drop) is left as it is. A data directory another
// non-root user owns is not handed over: the process runs as that user. Only QINQIN_DATA is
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
	// Linux ids are 32 bits (and below 2^31 here, so they fit an int too).
	u64, err1 := strconv.ParseUint(u, 10, 31)
	g64, err2 := strconv.ParseUint(g, 10, 31)
	if err1 != nil || err2 != nil || u64 == 0 || g64 == 0 {
		return 0, 0, false, fmt.Errorf("QINQIN_RUN_AS must be two numbers above 0 (uid:gid), got %q", v)
	}
	return int(u64), int(g64), true, nil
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
	if err != nil {
		return err
	}
	if !ok {
		// Root on purpose (rootless Docker): the helpers still need not be.
		helpersApartFromRoot(getenv)
		return nil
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
	// A data directory that does not exist yet (a QINQIN_DATA with no
	// volume) is created for the new user: as that user the server could not
	// create it below root's directories.
	if _, err := os.Lstat(data); errors.Is(err, fs.ErrNotExist) && hasDropCaps() {
		if err := os.Mkdir(data, 0o700); err == nil {
			if err := os.Lchown(data, uid, gid); err != nil {
				return fmt.Errorf("QINQIN_RUN_AS: give the new data directory %s to uid %d: %w", data, uid, err)
			}
			log.Printf("created the data directory %s for uid %d", data, uid)
		}
	}
	handedBefore := false
	if real, err := filepath.EvalSymlinks(data); err == nil {
		if err := parentsRoots(real); err != nil {
			return fmt.Errorf("QINQIN_RUN_AS: the data directory %s cannot be checked safely (%v); move it, or set QINQIN_RUN_AS= to run as root", real, err)
		}
		if o, ok := ownerOf(real); ok && o == uid {
			handedBefore = true
		} else if ok && o != 0 {
			// Another non-root user owns it (a bind mount of a host
			// account, an earlier QINQIN_RUN_AS): root working there could
			// be steered by that user, so the process runs as that user.
			return dropToOwner(getenv, real, o, gid)
		}
	}
	if !hasDropCaps() {
		if handedBefore {
			return fmt.Errorf("QINQIN_RUN_AS: uid %d owns the data directory but the container has no CAP_SETUID, CAP_SETGID or CAP_CHOWN (cap_drop) to switch to it; keep those three, or start it with user: \"%d:%d\"", uid, uid, gid)
		}
		log.Printf("QINQIN_RUN_AS: the container has no CAP_CHOWN, CAP_SETUID or CAP_SETGID (cap_drop), so the server stays on uid 0 without them; keep those three, or start it with user: \"%d:%d\" on a volume that user owns", uid, gid)
		holdShared(data)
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
		f, owned, busy, err := lockData(data, uid)
		switch {
		case err != nil:
			log.Printf("QINQIN_RUN_AS: cannot lock %s (%v), so the server stays on uid 0", data, err)
			holdShared(data)
			helpersApartFromRoot(getenv)
			return nil
		case owned:
			f.Close()
			handedBefore = true
		case busy:
			log.Printf("QINQIN_RUN_AS: another process uses %s as root, so this one stays on uid 0 too; restart the container to hand it over", data)
			stayRoot(f)
			helpersApartFromRoot(getenv)
			return nil
		default:
			why := handOverAll(getenv, data, uid, gid)
			if why != "" {
				log.Printf("QINQIN_RUN_AS: %s, so the server stays on uid 0", why)
				stayRoot(f)
				helpersApartFromRoot(getenv)
				return nil
			}
			if f != nil {
				f.Close()
			}
		}
	}
	if handedBefore {
		// A database root wrote after the hand-over (a server backup
		// restored with a root shell, or an older image run for the way
		// back) would fail the server as uid: say which and how to give it
		// back, rather than crash on "unable to open database file". The
		// directory is not walked again (see above).
		if err := rootDatabaseAfterHandOver(data, uid, gid); err != nil {
			return err
		}
		// A backup or agent directory added after the hand-over (or a
		// fresh volume, which the image gives to the user already): the
		// directory itself, outside the data directory, on a path of
		// root's only, so nothing the user controls can redirect it.
		handOverHostDirsOnly(getenv, data, uid, gid)
	}
	return switchTo(getenv, uid, gid)
}

// helpersApartFromRoot starts the helper launcher for a process that stays
// on uid 0 while it still could switch: Tesseract then runs as the helpers'
// user rather than as root.
func helpersApartFromRoot(getenv func(string) string) {
	if hasDropCaps() {
		startHelperLauncher(getenv, 0)
	}
}

// switchTo drops the process to uid:gid for good, after starting the helper
// launcher (helper.go).
func switchTo(getenv func(string) string, uid, gid int) error {
	startHelperLauncher(getenv, uid)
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

// rootDatabaseAfterHandOver reports an error when uid owns the data directory
// data but the database (or its write-ahead log) in it belongs to someone
// else, as after a pre-update server backup is restored as root on the way
// back from an update: the server could not open it as uid. Other files an
// older image wrote as root (books, pictures) are not looked for: the
// directory is not walked, and the docs ask for a chown -R after running one.
func rootDatabaseAfterHandOver(data string, uid, gid int) error {
	if real, err := filepath.EvalSymlinks(data); err == nil {
		data = real
	}
	for _, name := range []string{"qinqin.db", "qinqin.db-wal", "qinqin.db-shm"} {
		if o, ok := ownerOf(filepath.Join(data, name)); ok && o != uid {
			return fmt.Errorf("QINQIN_RUN_AS: uid %d owns the data directory %s, but %s in it belongs to uid %d (written as root after the server moved to uid %d, by a restored backup for example); give the files back with chown -R %d:%d on the data directory (with the compose file: docker compose run --rm --no-deps --entrypoint chown qinqin -R %d:%d %s)", uid, data, name, o, uid, uid, gid, uid, gid, data)
		}
	}
	return nil
}

// dropToOwner runs the process as owner, the non-root user that owns the
// data directory data (resolved) instead of QINQIN_RUN_AS's uid: with its
// group, or runAsGid when that is root's. Nothing is handed over; a start that
// cannot switch refuses to run rather than stay root in that user's
// directory.
func dropToOwner(getenv func(string) string, data string, owner, runAsGid int) error {
	gid := runAsGid
	if g, ok := groupOf(data); ok && g != 0 {
		gid = g
	}
	if !hasDropCaps() {
		return fmt.Errorf("QINQIN_RUN_AS: uid %d owns the data directory %s but the container has no CAP_SETUID, CAP_SETGID or CAP_CHOWN (cap_drop) to switch to it; keep those three, or start it with user: \"%d:%d\"", owner, data, owner, gid)
	}
	// Files root wrote there before #574 (the database, the secrets) would
	// fail the server as that user: say which, rather than crash later.
	if name, o, found := foreignEntry(data, owner); found {
		return fmt.Errorf("QINQIN_RUN_AS: the data directory %s belongs to uid %d, so the server runs as that user, but %s in it belongs to uid %d; run chown -R %d:%d on the directory on the host (or chown -R 10001:10001 to run as the image's user)", data, owner, name, o, owner, gid)
	}
	for _, name := range []string{"QINQIN_COMMON_PASSWORDS_FILE", "QINQIN_METRICS_TOKEN_FILE", "QINQIN_UPDATE_PROVIDER_TOKEN_FILE", "QINQIN_UPDATE_URL_FILE"} {
		if p := strings.TrimSpace(getenv(name)); p != "" && !readableBy(p, owner, gid) {
			return fmt.Errorf("QINQIN_RUN_AS: the server runs as uid %d, the owner of the data directory %s, but %s (%s) is not readable by it; make it readable by that user on the host", owner, data, name, p)
		}
	}
	log.Printf("QINQIN_RUN_AS: the data directory %s belongs to uid %d, so the server runs as uid %d:%d; to run it as the QINQIN_RUN_AS user, run chown -R on it on the host", data, owner, owner, gid)
	backupLocal, agentDir := config.HostDirs(getenv, data)
	for _, dir := range []string{backupLocal, agentDir} {
		if dir == "" {
			continue
		}
		if o, ok := ownerOf(dir); ok && o != owner {
			log.Printf("QINQIN_RUN_AS: %s belongs to uid %d, not %d; run chown %d:%d on it on the host so the server can write there", dir, o, owner, owner, gid)
		}
	}
	return switchTo(getenv, owner, gid)
}

// rootHold keeps the data directory open with a shared lock for the life of
// a process that stays on uid 0, so that no other root start (a cron `docker
// exec`) hands the directory over while this one still writes to it as root.
var rootHold *os.File

// stayRoot keeps f (the data directory, locked) as the process's shared lock.
func stayRoot(f *os.File) {
	if f == nil {
		return
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_SH); err != nil {
		f.Close()
		return
	}
	rootHold = f
	log.Printf("QINQIN_RUN_AS: %s stays locked for this process on uid 0, so no other start hands it over meanwhile", rootHold.Name())
}

// holdShared opens the data directory with a shared lock for a process that
// stays on uid 0 before any hand-over was tried.
func holdShared(data string) {
	if f, err := os.Open(data); err == nil {
		stayRoot(f)
	}
}

// lockData opens the data directory and takes an exclusive lock without
// waiting. When another root process holds it (a root server that stayed on
// uid 0, or another start handing over), it waits for a shared lock instead
// and reports busy. owned reports whether uid owns the directory by then. A
// missing directory needs no lock (f is nil).
func lockData(data string, uid int) (f *os.File, owned, busy bool, err error) {
	f, err = os.Open(data)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, false, nil
	}
	if err != nil {
		return nil, false, false, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		if !errors.Is(err, syscall.EWOULDBLOCK) {
			f.Close()
			return nil, false, false, err
		}
		busy = true
		if err := syscall.Flock(int(f.Fd()), syscall.LOCK_SH); err != nil {
			f.Close()
			return nil, false, false, err
		}
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, false, false, err
	}
	return f, owner(st) == uid, busy, nil
}

// handOverHostDirsOnly gives a root-owned backup or agent directory outside
// the data directory to uid:gid after the hand-over: the directory itself
// only (the new user may have renamed a file of the host's to an archive's
// name in it while it was writable by others), checked like at the first
// start. Failures are logged; the process drops anyway.
func handOverHostDirsOnly(getenv func(string) string, data string, uid, gid int) {
	if real, err := filepath.EvalSymlinks(data); err == nil {
		data = real
	}
	backupLocal, agentDir := config.HostDirs(getenv, data)
	for _, dir := range []string{backupLocal, agentDir} {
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
		if n := rootArchives(dir); n > 0 {
			log.Printf("QINQIN_RUN_AS: %d qinqin-backup-* entries in %s still belong to root (only the directory changes hands after the first start); run chown %d:%d on them on the host to restore from them", n, dir, uid, gid)
		}
		if _, err := handOverDirOnly(dir, 0, uid, gid); err != nil {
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
		if err := hostDir(dir); err != nil {
			if o, ok := ownerOf(dir); ok && o == uid {
				// Already this user's: nothing to change, but no archives
				// either, reached through a path root does not control.
				if dir == backupLocal {
					backupLocal = ""
				} else {
					agentDir = ""
				}
				continue
			}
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
