package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

func TestRunAs(t *testing.T) {
	if _, _, ok, err := runAs(""); ok || err != nil {
		t.Fatalf("empty: ok=%v err=%v", ok, err)
	}
	uid, gid, ok, err := runAs("10001:10002")
	if !ok || err != nil || uid != 10001 || gid != 10002 {
		t.Fatalf("got %d:%d ok=%v err=%v", uid, gid, ok, err)
	}
	for _, bad := range []string{"10001", "qinqin:qinqin", "0:0", "10001:0", "-1:5", "1:2:3", "4294967296:1", "2147483648:1"} {
		if _, _, ok, err := runAs(bad); ok || err == nil {
			t.Errorf("%q: ok=%v err=%v, want a refusal", bad, ok, err)
		}
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// Without root the tests hand entries to their own user, which the kernel
// allows: the walk, the counts and the refusals are what they check.
// TestDropRootAsRoot and TestHandOverAsRoot change real owners where the tests
// run as root (a container).
func me() (int, int) { return os.Getuid(), os.Getgid() }

func TestHandOverWalksEverythingButMountsAndLinks(t *testing.T) {
	// Where the kernel reports no mount id, the mount points by path decide
	// (these are not real mounts).
	saved := mountIDOf
	mountIDOf = func(*os.File, string) (uint64, bool, error) { return 0, false, nil }
	defer func() { mountIDOf = saved }()
	dir := t.TempDir()
	must(t, os.MkdirAll(filepath.Join(dir, "backups", "old"), 0o700))
	must(t, os.MkdirAll(filepath.Join(dir, "mnt", "inside"), 0o700))
	must(t, os.WriteFile(filepath.Join(dir, "qinqin.db"), nil, 0o600))
	must(t, os.WriteFile(filepath.Join(dir, "backups", "old", "a.tar"), nil, 0o600))
	outside := t.TempDir()
	must(t, os.WriteFile(filepath.Join(outside, "host-file"), nil, 0o600))
	must(t, os.Symlink(outside, filepath.Join(dir, "link")))
	uid, gid := me()
	// ., backups, backups/old, backups/old/a.tar, link (itself), qinqin.db,
	// linked and backups/linked-too; not mnt and mounted-file (mount
	// points), not shared (a link outside).
	// A file mount point is neither changed nor a problem.
	must(t, os.WriteFile(filepath.Join(dir, "mounted-file"), nil, 0o600))
	// A file whose hard links are all inside (a backup's staged avatar) is
	// handed over under both names; one with a link outside is skipped and
	// counted.
	must(t, os.WriteFile(filepath.Join(dir, "linked"), nil, 0o600))
	must(t, os.Link(filepath.Join(dir, "linked"), filepath.Join(dir, "backups", "linked-too")))
	must(t, os.WriteFile(filepath.Join(dir, "shared"), nil, 0o600))
	must(t, os.Link(filepath.Join(dir, "shared"), filepath.Join(outside, "shared-outside")))
	mounts := map[string]bool{filepath.Join(dir, "mnt"): true, filepath.Join(dir, "mounted-file"): true}
	n, linked, err := handOver(dir, uid, uid, gid, mounts)
	if err != nil || n != 8 || linked != 1 {
		t.Fatalf("n=%d linked=%d err=%v, want 8 entries and 1 file linked outside", n, linked, err)
	}
	// A relative directory is matched against absolute mount points.
	wd, _ := os.Getwd()
	must(t, os.Chdir(filepath.Dir(dir)))
	defer os.Chdir(wd)
	n, _, err = handOver(filepath.Base(dir), uid, uid, gid, mounts)
	if err != nil || n != 8 {
		t.Fatalf("relative: n=%d err=%v", n, err)
	}
	// A directory reached through a linked parent is matched against the
	// mount points by its real path.
	alias := filepath.Join(t.TempDir(), "alias")
	must(t, os.Symlink(filepath.Dir(dir), alias))
	n, _, err = handOver(filepath.Join(alias, filepath.Base(dir)), uid, uid, gid, mounts)
	if err != nil || n != 8 {
		t.Fatalf("through a linked parent: n=%d err=%v", n, err)
	}
}

func TestHandOverLeavesADirectoryAnotherUserOwns(t *testing.T) {
	dir := t.TempDir()
	must(t, os.WriteFile(filepath.Join(dir, "qinqin.db"), nil, 0o600))
	uid, gid := me()
	n, _, err := handOver(dir, uid+1, uid, gid, nil)
	if err != nil || n != 0 {
		t.Fatalf("n=%d err=%v: an install already handed over is not walked again", n, err)
	}
}

func TestHandOverMissingAndNotADirectory(t *testing.T) {
	uid, gid := me()
	if n, _, err := handOver(filepath.Join(t.TempDir(), "none"), uid, uid, gid, nil); n != 0 || err != nil {
		t.Fatalf("missing: n=%d err=%v", n, err)
	}
	f := filepath.Join(t.TempDir(), "file")
	must(t, os.WriteFile(f, nil, 0o600))
	if _, _, err := handOver(f, uid, uid, gid, nil); err == nil {
		t.Fatal("a file was taken for the data directory")
	}
}

func TestHandOverBackupsTakesOnlyQinqinArchives(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"qinqin-backup-2026-12-01.tar.gz.age", ".part-abc", "host-notes.txt", "qinqin-backup-linked.age"} {
		must(t, os.WriteFile(filepath.Join(dir, name), nil, 0o600))
	}
	must(t, os.Link(filepath.Join(dir, "qinqin-backup-linked.age"), filepath.Join(t.TempDir(), "elsewhere")))
	must(t, os.Mkdir(filepath.Join(dir, "qinqin-backup-dir"), 0o700))
	must(t, os.Symlink("/", filepath.Join(dir, "qinqin-backup-link")))
	uid, gid := me()
	n, linked, err := handOverBackups(dir, uid, uid, gid)
	if err != nil || n != 3 || linked != 1 {
		t.Fatalf("n=%d err=%v, want the two archives and the directory", n, err)
	}
	// Handed over before (the new user owns it): no archive changes hands,
	// since that user could have renamed a host file to such a name.
	n, _, err = handOverBackups(dir, uid+1, uid, gid)
	if err != nil || n != 0 {
		t.Fatalf("again: n=%d err=%v", n, err)
	}
}

func TestHandOverDirOnly(t *testing.T) {
	dir := t.TempDir()
	must(t, os.WriteFile(filepath.Join(dir, "request.json"), nil, 0o600))
	uid, gid := me()
	done, err := handOverDirOnly(dir, uid, uid, gid)
	if err != nil || !done {
		t.Fatalf("done=%v err=%v", done, err)
	}
	link := filepath.Join(t.TempDir(), "link")
	must(t, os.Symlink(dir, link))
	if _, err := handOverDirOnly(link, uid, uid, gid); err == nil {
		t.Fatal("a link was followed")
	}
}

func TestCapsAllowDrop(t *testing.T) {
	for status, want := range map[string]bool{
		"Name:\tqinqin\nCapEff:\t00000000a80425fb\n": true,  // Docker's default set
		"CapEff:\t0000000000000000\n":                false, // cap_drop: [ALL]
		"CapEff:\t00000000000000c0\n":                false, // SETUID, SETGID, no CHOWN
		"CapEff:\t00000000000000c1\n":                true,
	} {
		if got := capsAllowDrop(status); got != want {
			t.Errorf("%q: %v, want %v", status, got, want)
		}
	}
}

func TestParseMountInfo(t *testing.T) {
	m := parseMountInfo("36 35 98:0 /mnt1 /data/my\\040dir rw,noatime master:1 - ext3 /dev/root rw\n37 35 0:5 / /data rw - ext4 /dev/sda rw\n")
	if !m["/data/my dir"] || !m["/data"] || len(m) != 2 {
		t.Fatalf("%v", m)
	}
}

func TestDropRootLeavesANonRootProcessAlone(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("runs as root: dropRoot would switch this test process's user")
	}
	if err := dropRoot(func(string) string { return "10001:10001" }); err != nil {
		t.Fatal(err)
	}
}

// TestHandOverAsRoot changes real owners: an entry another user owns, a link
// and what it points at stay as they are.
func TestHandOverAsRoot(t *testing.T) {
	if os.Getuid() != 0 {
		t.Skip("needs root")
	}
	dir := t.TempDir()
	outside := filepath.Join(t.TempDir(), "host-file")
	must(t, os.WriteFile(outside, nil, 0o600))
	must(t, os.Symlink(outside, filepath.Join(dir, "link")))
	must(t, os.WriteFile(filepath.Join(dir, "theirs"), nil, 0o600))
	must(t, os.Chown(filepath.Join(dir, "theirs"), 4242, 4242))
	must(t, os.WriteFile(filepath.Join(dir, "qinqin.db"), nil, 0o600))
	// An avatar a cut-off backup left staged under tmp/, and a file with a
	// link outside.
	must(t, os.MkdirAll(filepath.Join(dir, "avatars"), 0o700))
	must(t, os.MkdirAll(filepath.Join(dir, "tmp", "backup-1"), 0o700))
	must(t, os.WriteFile(filepath.Join(dir, "avatars", "7.webp"), nil, 0o600))
	must(t, os.Link(filepath.Join(dir, "avatars", "7.webp"), filepath.Join(dir, "tmp", "backup-1", "7.webp")))
	must(t, os.WriteFile(filepath.Join(dir, "shared"), nil, 0o600))
	elsewhere := filepath.Join(filepath.Dir(outside), "shared-outside")
	must(t, os.Link(filepath.Join(dir, "shared"), elsewhere))
	if _, _, err := handOver(dir, 0, 10001, 10001, nil); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]int{dir: 10001, filepath.Join(dir, "qinqin.db"): 10001, filepath.Join(dir, "link"): 10001, filepath.Join(dir, "theirs"): 4242, outside: 0,
		filepath.Join(dir, "avatars", "7.webp"): 10001, filepath.Join(dir, "shared"): 0} {
		st, err := os.Lstat(name)
		must(t, err)
		if owner(st) != want {
			t.Errorf("%s belongs to %d, want %d", name, owner(st), want)
		}
	}
}

// TestDropRootRunsAsTheOwnerOfAnotherUsersDirectory: a host directory uid
// 1000 owns (a bind mount, or an earlier QINQIN_RUN_AS) is not taken over,
// and the server runs as its owner and group rather than stay root in a
// directory that user controls.
func TestDropRootRunsAsTheOwnerOfAnotherUsersDirectory(t *testing.T) {
	if os.Getenv("QINQIN_TEST_DROP_CHILD") == "2" {
		if err := dropRoot(os.Getenv); err != nil {
			os.Stdout.WriteString("error: " + err.Error())
			os.Exit(1)
		}
		os.Stdout.WriteString("uid=" + strconv.Itoa(os.Geteuid()) + " gid=" + strconv.Itoa(os.Getegid()))
		os.Exit(0)
	}
	if os.Getuid() != 0 {
		t.Skip("needs root")
	}
	data := filepath.Join(t.TempDir(), "data")
	must(t, os.MkdirAll(data, 0o700))
	// A mount point such as backups/ that root owns is only logged.
	must(t, os.Mkdir(filepath.Join(data, "backups"), 0o755))
	must(t, os.Chown(data, 1000, 1002))
	cmd := exec.Command(os.Args[0], "-test.run=^TestDropRootRunsAsTheOwnerOfAnotherUsersDirectory$")
	cmd.Env = append(os.Environ(), "QINQIN_TEST_DROP_CHILD=2", "QINQIN_RUN_AS=10001:10001", "QINQIN_DATA="+data)
	out, err := cmd.Output()
	if err != nil || string(out) != "uid=1000 gid=1002" {
		t.Fatalf("%v: %s", err, out)
	}
	st, err := os.Lstat(data)
	must(t, err)
	if owner(st) != 1000 {
		t.Fatalf("the directory now belongs to %d", owner(st))
	}
}

// TestDropRootAsRoot runs only where the tests run as root (a container): a
// child of the test binary drops to 10001 and reports what it became.
func TestDropRootAsRoot(t *testing.T) {
	if os.Getenv("QINQIN_TEST_DROP_CHILD") == "1" {
		if err := dropRoot(os.Getenv); err != nil {
			os.Stdout.WriteString("error: " + err.Error())
			os.Exit(1)
		}
		status, _ := os.ReadFile("/proc/self/status")
		var report []string
		for _, line := range strings.Split(string(status), "\n") {
			for _, k := range []string{"Uid:", "Gid:", "Groups:", "CapPrm:", "CapEff:", "CapAmb:"} {
				if strings.HasPrefix(line, k) {
					report = append(report, strings.Join(strings.Fields(line), " "))
				}
			}
		}
		if _, err := os.ReadFile(os.Getenv("QINQIN_DATA") + "/qinqin.db"); err != nil {
			report = append(report, "read="+err.Error())
		}
		os.Stdout.WriteString(strings.Join(report, "\n"))
		os.Exit(0)
	}
	if os.Getuid() != 0 {
		t.Skip("needs root")
	}
	base := t.TempDir()
	must(t, os.Chmod(base, 0o755))
	must(t, os.Chmod(filepath.Dir(base), 0o755))
	data := filepath.Join(base, "data")
	backups := filepath.Join(base, "backups")
	agent := filepath.Join(base, "updates")
	for _, d := range []string{data, backups, agent} {
		must(t, os.MkdirAll(d, 0o700))
	}
	must(t, os.WriteFile(filepath.Join(data, "qinqin.db"), []byte("x"), 0o600))
	must(t, os.WriteFile(filepath.Join(agent, "status.json"), nil, 0o644))
	cmd := exec.Command(os.Args[0], "-test.run=^TestDropRootAsRoot$")
	cmd.Env = append(os.Environ(), "QINQIN_TEST_DROP_CHILD=1", "QINQIN_RUN_AS=10001:10001", "QINQIN_DATA="+data,
		"QINQIN_BACKUP_LOCAL_DIR="+backups, "QINQIN_UPDATE_PROVIDER=agent", "QINQIN_UPDATE_AGENT_DIR="+agent)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	want := "Uid: 10001 10001 10001 10001\nGid: 10001 10001 10001 10001\nGroups:\nCapPrm: 0000000000000000\nCapEff: 0000000000000000\nCapAmb: 0000000000000000"
	if string(out) != want {
		t.Fatalf("child said\n%s\nwant\n%s", out, want)
	}
	for name, uid := range map[string]int{data: 10001, filepath.Join(data, "qinqin.db"): 10001, backups: 10001, agent: 10001, filepath.Join(agent, "status.json"): 0} {
		st, err := os.Lstat(name)
		must(t, err)
		if owner(st) != uid {
			t.Errorf("%s belongs to %d, want %d", name, owner(st), uid)
		}
	}
}

func TestReadableBy(t *testing.T) {
	dir := t.TempDir()
	must(t, os.Chmod(dir, 0o755))
	must(t, os.Chmod(filepath.Dir(dir), 0o755))
	f := filepath.Join(dir, "secret")
	must(t, os.WriteFile(f, []byte("x"), 0o600))
	uid, gid := me()
	if !readableBy(f, uid, gid) {
		t.Fatal("the owner cannot read 0600")
	}
	if readableBy(f, uid+1, gid+1) {
		t.Fatal("another user can read 0600")
	}
	must(t, os.Chmod(f, 0o640))
	if !readableBy(f, uid+1, gid) || readableBy(f, uid+1, gid+1) {
		t.Fatal("group bits misread")
	}
	must(t, os.Chmod(f, 0o644))
	if !readableBy(f, uid+1, gid+1) {
		t.Fatal("other bits misread")
	}
	if !readableBy(filepath.Join(dir, "none"), uid, gid) {
		t.Fatal("a missing file is the server's to report")
	}
	// A readable file in a directory the user cannot enter is unreadable.
	must(t, os.Chmod(dir, 0o700))
	if readableBy(f, uid+1, gid+1) {
		t.Fatal("a file in a closed directory was taken for readable")
	}
}

// TestDropRootStaysRootForAnUnreadableSecret: a root-only secret file worked
// before #574; the server keeps uid 0 rather than lose it.
func TestDropRootStaysRootForAnUnreadableSecret(t *testing.T) {
	if os.Getenv("QINQIN_TEST_DROP_CHILD") == "3" {
		if err := dropRoot(os.Getenv); err != nil {
			os.Stdout.WriteString("error: " + err.Error())
			os.Exit(1)
		}
		os.Stdout.WriteString("uid=" + strconv.Itoa(os.Geteuid()))
		os.Exit(0)
	}
	if os.Getuid() != 0 {
		t.Skip("needs root")
	}
	base := t.TempDir()
	data := filepath.Join(base, "data")
	must(t, os.MkdirAll(data, 0o700))
	secret := filepath.Join(base, "token")
	must(t, os.WriteFile(secret, []byte("x"), 0o400))
	cmd := exec.Command(os.Args[0], "-test.run=^TestDropRootStaysRootForAnUnreadableSecret$")
	cmd.Env = append(os.Environ(), "QINQIN_TEST_DROP_CHILD=3", "QINQIN_RUN_AS=10001:10001", "QINQIN_DATA="+data, "QINQIN_METRICS_TOKEN_FILE="+secret)
	out, err := cmd.Output()
	if err != nil || string(out) != "uid=0" {
		t.Fatalf("%v: %s", err, out)
	}
	st, err := os.Lstat(data)
	must(t, err)
	if owner(st) != 0 {
		t.Fatal("the data directory was handed over although the server stays root")
	}
}

// TestHandOverNotAgainAsRoot: handOver leaves a top directory the new user
// owns (a hand-over finished; that user may be running), even with root files
// in it.
func TestHandOverNotAgainAsRoot(t *testing.T) {
	if os.Getuid() != 0 {
		t.Skip("needs root")
	}
	dir := t.TempDir()
	must(t, os.WriteFile(filepath.Join(dir, "qinqin.db"), nil, 0o600))
	if _, _, err := handOver(dir, 0, 10001, 10001, nil); err != nil {
		t.Fatal(err)
	}
	must(t, os.WriteFile(filepath.Join(dir, "qinqin.db-wal"), nil, 0o600))
	n, _, err := handOver(dir, 0, 10001, 10001, nil)
	if err != nil || n != 0 {
		t.Fatalf("n=%d err=%v, want nothing", n, err)
	}
}

func TestHandOneSkipsAnEntryRemovedMeanwhile(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	must(t, err)
	defer root.Close()
	uid, gid := me()
	if n, err := handOne(root, "gone", uid, uid, gid); n != 0 || err != nil {
		t.Fatalf("n=%d err=%v", n, err)
	}
	w := walker{}
	w.keep(os.ErrNotExist)
	if w.err != nil {
		t.Fatal("a file removed meanwhile kept the process on uid 0")
	}
}

func TestInsideDir(t *testing.T) {
	for p, want := range map[string]bool{"/data": true, "/data/updates": true, "/data2": false, "/srv/updates": false, "/": false} {
		if _, got := insideDir(p, "/data"); got != want {
			t.Errorf("%s: %v", p, got)
		}
	}
}

// TestAgentDirLinkedOutOfTheDataDirectoryAsRoot: uid 10001 owns /data, so it
// could make <data>/updates a link to a root directory; the next root start
// must not hand that directory over, and, the data directory being 10001's
// already, drops to it rather than go on as root.
func TestAgentDirLinkedOutOfTheDataDirectoryAsRoot(t *testing.T) {
	if os.Getenv("QINQIN_TEST_DROP_CHILD") == "4" {
		if err := dropRoot(os.Getenv); err != nil {
			os.Stdout.WriteString("error: " + err.Error())
			os.Exit(1)
		}
		os.Stdout.WriteString("uid=" + strconv.Itoa(os.Geteuid()))
		os.Exit(0)
	}
	if os.Getuid() != 0 {
		t.Skip("needs root")
	}
	base := t.TempDir()
	data := filepath.Join(base, "data")
	target := filepath.Join(base, "bin")
	must(t, os.MkdirAll(data, 0o700))
	must(t, os.MkdirAll(target, 0o755))
	must(t, os.Chown(data, 10001, 10001))
	must(t, os.Symlink(target, filepath.Join(data, "updates")))
	cmd := exec.Command(os.Args[0], "-test.run=^TestAgentDirLinkedOutOfTheDataDirectoryAsRoot$")
	cmd.Env = append(os.Environ(), "QINQIN_TEST_DROP_CHILD=4", "QINQIN_RUN_AS=10001:10001", "QINQIN_DATA="+data, "QINQIN_UPDATE_PROVIDER=agent")
	out, err := cmd.Output()
	if err != nil || string(out) != "uid=10001" {
		t.Fatalf("%v: %s", err, out)
	}
	st, err := os.Lstat(target)
	must(t, err)
	if owner(st) != 0 {
		t.Fatal("root handed over a directory a link in the data directory named")
	}
	// The same link named outright as the agent's directory.
	cmd = exec.Command(os.Args[0], "-test.run=^TestAgentDirLinkedOutOfTheDataDirectoryAsRoot$")
	cmd.Env = append(os.Environ(), "QINQIN_TEST_DROP_CHILD=4", "QINQIN_RUN_AS=10001:10001", "QINQIN_DATA="+data, "QINQIN_UPDATE_PROVIDER=agent", "QINQIN_UPDATE_AGENT_DIR="+filepath.Join(data, "updates", "."))
	if out, err := cmd.Output(); err != nil || string(out) != "uid=10001" {
		t.Fatalf("%v: %s", err, out)
	}
	st, err = os.Lstat(target)
	must(t, err)
	if owner(st) != 0 {
		t.Fatal("root handed over a directory a link in the data directory named")
	}
}

func TestHostDirAsRoot(t *testing.T) {
	if os.Getuid() != 0 {
		t.Skip("needs root: the directories above must be root's")
	}
	base := t.TempDir()
	plain := filepath.Join(base, "backups")
	must(t, os.Mkdir(plain, 0o700))
	if err := hostDir(plain); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(base, "link")
	must(t, os.Symlink(plain, link))
	if hostDir(link) == nil {
		t.Fatal("a link was accepted")
	}
	theirs := filepath.Join(base, "theirs")
	must(t, os.Mkdir(theirs, 0o755))
	must(t, os.Chown(theirs, 10001, 10001))
	must(t, os.Mkdir(filepath.Join(theirs, "sub"), 0o700))
	if hostDir(filepath.Join(theirs, "sub")) == nil {
		t.Fatal("a directory below one uid 10001 owns was accepted")
	}
}

// TestDataBelowANewUsersDirectoryAsRoot: a data directory below one uid 10001
// owns (QINQIN_DATA=/data/sub) could be swapped for a link to any directory;
// it is not walked, and the command refuses to run rather than go on as root
// there.
func TestDataBelowANewUsersDirectoryAsRoot(t *testing.T) {
	if os.Getenv("QINQIN_TEST_DROP_CHILD") == "5" {
		if err := dropRoot(os.Getenv); err != nil {
			os.Stdout.WriteString("error: " + err.Error())
			os.Exit(1)
		}
		os.Stdout.WriteString("uid=" + strconv.Itoa(os.Geteuid()))
		os.Exit(0)
	}
	if os.Getuid() != 0 {
		t.Skip("needs root")
	}
	base := t.TempDir()
	parent := filepath.Join(base, "data")
	target := filepath.Join(base, "etc")
	must(t, os.MkdirAll(parent, 0o700))
	must(t, os.Chown(parent, 10001, 10001))
	must(t, os.MkdirAll(target, 0o755))
	must(t, os.WriteFile(filepath.Join(target, "passwd"), nil, 0o644))
	must(t, os.Symlink(target, filepath.Join(parent, "sub")))
	cmd := exec.Command(os.Args[0], "-test.run=^TestDataBelowANewUsersDirectoryAsRoot$")
	cmd.Env = append(os.Environ(), "QINQIN_TEST_DROP_CHILD=5", "QINQIN_RUN_AS=10001:10001", "QINQIN_DATA="+filepath.Join(parent, "sub"))
	out, err := cmd.Output()
	if err == nil || !strings.HasPrefix(string(out), "error: QINQIN_RUN_AS: the data directory") {
		t.Fatalf("%v: %s", err, out)
	}
	for _, p := range []string{target, filepath.Join(target, "passwd")} {
		st, err := os.Lstat(p)
		must(t, err)
		if owner(st) != 0 {
			t.Fatalf("%s was handed over through a link below the new user's directory", p)
		}
	}
}

// TestHandedOverDropsAnywayAsRoot: once uid 10001 owns the data directory, a
// reason to stop (here a secret it cannot read) no longer keeps root.
func TestHandedOverDropsAnywayAsRoot(t *testing.T) {
	if os.Getenv("QINQIN_TEST_DROP_CHILD") == "6" {
		if err := dropRoot(os.Getenv); err != nil {
			os.Stdout.WriteString("error: " + err.Error())
			os.Exit(1)
		}
		os.Stdout.WriteString("uid=" + strconv.Itoa(os.Geteuid()))
		os.Exit(0)
	}
	if os.Getuid() != 0 {
		t.Skip("needs root")
	}
	base := t.TempDir()
	data := filepath.Join(base, "data")
	must(t, os.MkdirAll(data, 0o700))
	must(t, os.Chown(data, 10001, 10001))
	secret := filepath.Join(base, "token")
	must(t, os.WriteFile(secret, []byte("x"), 0o400))
	cmd := exec.Command(os.Args[0], "-test.run=^TestHandedOverDropsAnywayAsRoot$")
	cmd.Env = append(os.Environ(), "QINQIN_TEST_DROP_CHILD=6", "QINQIN_RUN_AS=10001:10001", "QINQIN_DATA="+data, "QINQIN_METRICS_TOKEN_FILE="+secret)
	if out, err := cmd.Output(); err != nil || string(out) != "uid=10001" {
		t.Fatalf("%v: %s", err, out)
	}
}

// TestBackupDirAboveTheDataAsRoot: a backup directory that holds the data
// directory is not handed over (the new user would own the data's path).
func TestBackupDirAboveTheDataAsRoot(t *testing.T) {
	if os.Getenv("QINQIN_TEST_DROP_CHILD") == "7" {
		if err := dropRoot(os.Getenv); err != nil {
			os.Stdout.WriteString("error: " + err.Error())
			os.Exit(1)
		}
		os.Stdout.WriteString("uid=" + strconv.Itoa(os.Geteuid()))
		os.Exit(0)
	}
	if os.Getuid() != 0 {
		t.Skip("needs root")
	}
	base := t.TempDir()
	must(t, os.Chmod(base, 0o755))
	data := filepath.Join(base, "data")
	must(t, os.MkdirAll(data, 0o700))
	cmd := exec.Command(os.Args[0], "-test.run=^TestBackupDirAboveTheDataAsRoot$")
	cmd.Env = append(os.Environ(), "QINQIN_TEST_DROP_CHILD=7", "QINQIN_RUN_AS=10001:10001", "QINQIN_DATA="+data, "QINQIN_BACKUP_LOCAL_DIR="+base)
	if out, err := cmd.Output(); err != nil || string(out) != "uid=0" {
		t.Fatalf("%v: %s", err, out)
	}
	for _, p := range []string{base, data} {
		st, err := os.Lstat(p)
		must(t, err)
		if owner(st) != 0 {
			t.Fatalf("%s was handed over", p)
		}
	}
}

// TestBindMountBelowARenamedParentAsRoot: a bind mount from the same file
// system, nested below a directory, is left even when that directory has
// another name than the mount table says (uid 10001 can rename it during a
// root start). Mount ids decide, not paths.
func TestBindMountBelowARenamedParentAsRoot(t *testing.T) {
	if os.Getuid() != 0 {
		t.Skip("needs root")
	}
	base := t.TempDir()
	host := filepath.Join(base, "host")
	data := filepath.Join(base, "data")
	must(t, os.MkdirAll(host, 0o755))
	must(t, os.WriteFile(filepath.Join(host, "shadow"), nil, 0o600))
	must(t, os.MkdirAll(filepath.Join(data, "a", "m"), 0o700))
	if err := exec.Command("mount", "--bind", host, filepath.Join(data, "a", "m")).Run(); err != nil {
		t.Skipf("cannot bind-mount here: %v", err)
	}
	defer exec.Command("umount", filepath.Join(data, "b", "m")).Run()
	defer exec.Command("umount", filepath.Join(data, "a", "m")).Run()
	must(t, os.Rename(filepath.Join(data, "a"), filepath.Join(data, "b")))
	n, _, left, err := handOverReport(data, 0, 10001, 10001, mountPoints())
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{host, filepath.Join(host, "shadow")} {
		st, err := os.Lstat(p)
		must(t, err)
		if owner(st) != 0 {
			t.Fatalf("%s inside a bind mount was handed over (n=%d)", p, n)
		}
	}
	if len(left) != 1 || left[0] != filepath.Join(data, "b", "m") {
		t.Fatalf("left %v, want the mount point under its new name", left)
	}
}

// TestSecretInsideTheDataAsRoot: a root-only secret under the data directory
// (the compose file's example puts the common-passwords list there) is
// handed over with it and does not keep root.
func TestSecretInsideTheDataAsRoot(t *testing.T) {
	if os.Getenv("QINQIN_TEST_DROP_CHILD") == "8" {
		if err := dropRoot(os.Getenv); err != nil {
			os.Stdout.WriteString("error: " + err.Error())
			os.Exit(1)
		}
		os.Stdout.WriteString("uid=" + strconv.Itoa(os.Geteuid()))
		os.Exit(0)
	}
	if os.Getuid() != 0 {
		t.Skip("needs root")
	}
	base := t.TempDir()
	must(t, os.Chmod(base, 0o755))
	data := filepath.Join(base, "data")
	must(t, os.MkdirAll(data, 0o700))
	secret := filepath.Join(data, "common-passwords.txt.gz")
	must(t, os.WriteFile(secret, []byte("x"), 0o600))
	cmd := exec.Command(os.Args[0], "-test.run=^TestSecretInsideTheDataAsRoot$")
	cmd.Env = append(os.Environ(), "QINQIN_TEST_DROP_CHILD=8", "QINQIN_RUN_AS=10001:10001", "QINQIN_DATA="+data, "QINQIN_COMMON_PASSWORDS_FILE="+secret)
	if out, err := cmd.Output(); err != nil || string(out) != "uid=10001" {
		t.Fatalf("%v: %s", err, out)
	}
}

// TestDropRootRefusesRootFilesInAnotherUsersDirectory: a host directory
// uid 1000 owns with a database root wrote before #574 refuses to start,
// naming the file, instead of running as 1000 and failing on it later.
func TestDropRootRefusesRootFilesInAnotherUsersDirectory(t *testing.T) {
	if os.Getenv("QINQIN_TEST_DROP_CHILD") == "12" {
		if err := dropRoot(os.Getenv); err != nil {
			os.Stdout.WriteString("error: " + err.Error())
			os.Exit(1)
		}
		os.Stdout.WriteString("uid=" + strconv.Itoa(os.Geteuid()))
		os.Exit(0)
	}
	if os.Getuid() != 0 {
		t.Skip("needs root")
	}
	data := filepath.Join(t.TempDir(), "data")
	must(t, os.MkdirAll(data, 0o700))
	must(t, os.WriteFile(filepath.Join(data, "qinqin.db"), nil, 0o600))
	must(t, os.Chown(data, 1000, 1000))
	cmd := exec.Command(os.Args[0], "-test.run=^TestDropRootRefusesRootFilesInAnotherUsersDirectory$")
	cmd.Env = append(os.Environ(), "QINQIN_TEST_DROP_CHILD=12", "QINQIN_RUN_AS=10001:10001", "QINQIN_DATA="+data)
	out, err := cmd.Output()
	if err == nil || !strings.Contains(string(out), "qinqin.db in it belongs to uid 0") {
		t.Fatalf("%v: %s", err, out)
	}
}

// TestNoWalkAfterTheHandOverAsRoot: once uid 10001 owns the data directory, a
// root file it moved in (from a handed-over backup directory on the same
// mount, say) is not handed over by a later root start.
func TestNoWalkAfterTheHandOverAsRoot(t *testing.T) {
	if os.Getenv("QINQIN_TEST_DROP_CHILD") == "9" {
		if err := dropRoot(os.Getenv); err != nil {
			os.Stdout.WriteString("error: " + err.Error())
			os.Exit(1)
		}
		os.Stdout.WriteString("uid=" + strconv.Itoa(os.Geteuid()))
		os.Exit(0)
	}
	if os.Getuid() != 0 {
		t.Skip("needs root")
	}
	base := t.TempDir()
	data := filepath.Join(base, "data")
	must(t, os.MkdirAll(data, 0o700))
	must(t, os.Chown(data, 10001, 10001))
	hostFile := filepath.Join(data, "moved-in-shadow")
	must(t, os.WriteFile(hostFile, nil, 0o600))
	cmd := exec.Command(os.Args[0], "-test.run=^TestNoWalkAfterTheHandOverAsRoot$")
	cmd.Env = append(os.Environ(), "QINQIN_TEST_DROP_CHILD=9", "QINQIN_RUN_AS=10001:10001", "QINQIN_DATA="+data)
	if out, err := cmd.Output(); err != nil || string(out) != "uid=10001" {
		t.Fatalf("%v: %s", err, out)
	}
	st, err := os.Lstat(hostFile)
	must(t, err)
	if owner(st) != 0 {
		t.Fatal("a later root start handed over a root file in the data directory")
	}
}

// TestRootDatabaseAfterTheHandOverAsRoot: the way back from an update restores
// a pre-update server backup as root into the directory 10001 already owns; the
// next start of the new image names the root-owned database and the chown that
// fixes it instead of failing later on "unable to open database file", and
// hands nothing over by itself.
func TestRootDatabaseAfterTheHandOverAsRoot(t *testing.T) {
	if os.Getenv("QINQIN_TEST_DROP_CHILD") == "15" {
		if err := dropRoot(os.Getenv); err != nil {
			os.Stdout.WriteString("error: " + err.Error())
			os.Exit(1)
		}
		os.Stdout.WriteString("uid=" + strconv.Itoa(os.Geteuid()))
		os.Exit(0)
	}
	if os.Getuid() != 0 {
		t.Skip("needs root")
	}
	for _, c := range []struct {
		name, rootFile string
		viaLink        bool
	}{
		{"the database", "qinqin.db", false},
		{"its write-ahead log", "qinqin.db-wal", false},
		{"its shared memory", "qinqin.db-shm", false},
		{"QINQIN_DATA through a link", "qinqin.db", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			base := t.TempDir()
			must(t, os.Chmod(base, 0o755))
			data := filepath.Join(base, "data")
			must(t, os.MkdirAll(data, 0o700))
			must(t, os.Chown(data, 10001, 10001))
			for _, name := range []string{"qinqin.db", "qinqin.db-wal", "qinqin.db-shm"} {
				must(t, os.WriteFile(filepath.Join(data, name), nil, 0o600))
				if name != c.rootFile {
					must(t, os.Chown(filepath.Join(data, name), 10001, 10001))
				}
			}
			env := data
			if c.viaLink {
				env = filepath.Join(base, "link")
				must(t, os.Symlink(data, env))
			}
			run := func() (string, error) {
				cmd := exec.Command(os.Args[0], "-test.run=^TestRootDatabaseAfterTheHandOverAsRoot$")
				cmd.Env = append(os.Environ(), "QINQIN_TEST_DROP_CHILD=15", "QINQIN_RUN_AS=10001:10001", "QINQIN_DATA="+env)
				out, err := cmd.Output()
				return string(out), err
			}
			out, err := run()
			if err == nil || !strings.Contains(out, "data directory "+data+", but "+c.rootFile+" in it belongs to uid 0") || !strings.Contains(out, "chown -R 10001:10001") {
				t.Fatalf("%v: %s", err, out)
			}
			root := filepath.Join(data, c.rootFile)
			st, err := os.Lstat(root)
			must(t, err)
			if owner(st) != 0 {
				t.Fatal("the start handed the file over itself")
			}
			// Given back, the next start drops as before.
			must(t, os.Chown(root, 10001, 10001))
			if out, err := run(); err != nil || out != "uid=10001" {
				t.Fatalf("%v: %s", err, out)
			}
		})
	}
}

// TestHostDirAddedAfterTheHandOverAsRoot: a fresh volume (the image gives
// /data to 10001) with root-owned agent and backup directories from the host:
// the directories themselves are handed over, the data directory is not walked.
func TestHostDirAddedAfterTheHandOverAsRoot(t *testing.T) {
	if os.Getenv("QINQIN_TEST_DROP_CHILD") == "10" {
		if err := dropRoot(os.Getenv); err != nil {
			os.Stdout.WriteString("error: " + err.Error())
			os.Exit(1)
		}
		os.Stdout.WriteString("uid=" + strconv.Itoa(os.Geteuid()))
		os.Exit(0)
	}
	if os.Getuid() != 0 {
		t.Skip("needs root")
	}
	base := t.TempDir()
	data := filepath.Join(base, "data")
	agent := filepath.Join(base, "updates")
	must(t, os.MkdirAll(data, 0o700))
	must(t, os.Chown(data, 10001, 10001))
	must(t, os.MkdirAll(agent, 0o755))
	must(t, os.WriteFile(filepath.Join(agent, "status.json"), nil, 0o644))
	backups := filepath.Join(base, "backups")
	must(t, os.MkdirAll(backups, 0o777))
	renamed := filepath.Join(backups, "qinqin-backup-renamed.tar")
	must(t, os.WriteFile(renamed, nil, 0o600))
	cmd := exec.Command(os.Args[0], "-test.run=^TestHostDirAddedAfterTheHandOverAsRoot$")
	cmd.Env = append(os.Environ(), "QINQIN_TEST_DROP_CHILD=10", "QINQIN_RUN_AS=10001:10001", "QINQIN_DATA="+data, "QINQIN_UPDATE_PROVIDER=agent", "QINQIN_UPDATE_AGENT_DIR="+agent, "QINQIN_BACKUP_LOCAL_DIR="+backups)
	if out, err := cmd.Output(); err != nil || string(out) != "uid=10001" {
		t.Fatalf("%v: %s", err, out)
	}
	// Only the directories: an archive name in a backup directory others
	// could write to may be a host file the new user renamed.
	for p, want := range map[string]int{agent: 10001, filepath.Join(agent, "status.json"): 0, backups: 10001, renamed: 0} {
		st, err := os.Lstat(p)
		must(t, err)
		if owner(st) != want {
			t.Errorf("%s belongs to %d, want %d", p, owner(st), want)
		}
	}
}

// TestRootServerHoldsTheDataAsRoot: while a process that stayed on uid 0
// holds the data directory (a shared lock), another root start does not hand
// it over; once that process is gone, the next one does.
func TestRootServerHoldsTheDataAsRoot(t *testing.T) {
	if os.Getenv("QINQIN_TEST_DROP_CHILD") == "11" {
		if err := dropRoot(os.Getenv); err != nil {
			os.Stdout.WriteString("error: " + err.Error())
			os.Exit(1)
		}
		os.Stdout.WriteString("uid=" + strconv.Itoa(os.Geteuid()))
		os.Exit(0)
	}
	if os.Getuid() != 0 {
		t.Skip("needs root")
	}
	data := filepath.Join(t.TempDir(), "data")
	must(t, os.MkdirAll(data, 0o700))
	must(t, os.WriteFile(filepath.Join(data, "qinqin.db"), nil, 0o600))
	held, err := os.Open(data)
	must(t, err)
	must(t, syscall.Flock(int(held.Fd()), syscall.LOCK_SH))
	run := func() string {
		cmd := exec.Command(os.Args[0], "-test.run=^TestRootServerHoldsTheDataAsRoot$")
		cmd.Env = append(os.Environ(), "QINQIN_TEST_DROP_CHILD=11", "QINQIN_RUN_AS=10001:10001", "QINQIN_DATA="+data)
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		return string(out)
	}
	if got := run(); got != "uid=0" {
		t.Fatalf("with a root server holding the data: %s", got)
	}
	st, err := os.Lstat(filepath.Join(data, "qinqin.db"))
	must(t, err)
	if owner(st) != 0 {
		t.Fatal("handed over under a running root server")
	}
	held.Close()
	if got := run(); got != "uid=10001" {
		t.Fatalf("after the root server ended: %s", got)
	}
}

// TestMissingDataDirectoryIsCreatedForTheUserAsRoot: a QINQIN_DATA with no
// volume behind it is created for the new user, who could not create it.
func TestMissingDataDirectoryIsCreatedForTheUserAsRoot(t *testing.T) {
	if os.Getenv("QINQIN_TEST_DROP_CHILD") == "13" {
		if err := dropRoot(os.Getenv); err != nil {
			os.Stdout.WriteString("error: " + err.Error())
			os.Exit(1)
		}
		os.Stdout.WriteString("uid=" + strconv.Itoa(os.Geteuid()))
		os.Exit(0)
	}
	if os.Getuid() != 0 {
		t.Skip("needs root")
	}
	data := filepath.Join(t.TempDir(), "data")
	cmd := exec.Command(os.Args[0], "-test.run=^TestMissingDataDirectoryIsCreatedForTheUserAsRoot$")
	cmd.Env = append(os.Environ(), "QINQIN_TEST_DROP_CHILD=13", "QINQIN_RUN_AS=10001:10001", "QINQIN_DATA="+data)
	if out, err := cmd.Output(); err != nil || string(out) != "uid=10001" {
		t.Fatalf("%v: %s", err, out)
	}
	st, err := os.Lstat(data)
	must(t, err)
	if owner(st) != 10001 || st.Mode().Perm() != 0o700 {
		t.Fatalf("data directory: owner %d, mode %v", owner(st), st.Mode().Perm())
	}
}

// TestArchivesOfAStartThatStayedRootAsRoot: a first start handed the backup
// directory over but stopped short and stayed on uid 0, which then wrote
// archives as root; the next start, while root still owns the data
// directory, hands those archives over too.
func TestArchivesOfAStartThatStayedRootAsRoot(t *testing.T) {
	if os.Getenv("QINQIN_TEST_DROP_CHILD") == "14" {
		if err := dropRoot(os.Getenv); err != nil {
			os.Stdout.WriteString("error: " + err.Error())
			os.Exit(1)
		}
		os.Stdout.WriteString("uid=" + strconv.Itoa(os.Geteuid()))
		os.Exit(0)
	}
	if os.Getuid() != 0 {
		t.Skip("needs root")
	}
	base := t.TempDir()
	data := filepath.Join(base, "data")
	backups := filepath.Join(base, "backups")
	must(t, os.MkdirAll(data, 0o700))
	must(t, os.MkdirAll(backups, 0o700))
	must(t, os.Chown(backups, 10001, 10001))
	archive := filepath.Join(backups, "qinqin-backup-2026-12-15.tar.gz.age")
	must(t, os.WriteFile(archive, nil, 0o600))
	cmd := exec.Command(os.Args[0], "-test.run=^TestArchivesOfAStartThatStayedRootAsRoot$")
	cmd.Env = append(os.Environ(), "QINQIN_TEST_DROP_CHILD=14", "QINQIN_RUN_AS=10001:10001", "QINQIN_DATA="+data, "QINQIN_BACKUP_LOCAL_DIR="+backups)
	if out, err := cmd.Output(); err != nil || string(out) != "uid=10001" {
		t.Fatalf("%v: %s", err, out)
	}
	st, err := os.Lstat(archive)
	must(t, err)
	if owner(st) != 10001 {
		t.Fatalf("the archive still belongs to %d", owner(st))
	}
}
