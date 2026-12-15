package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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
	for _, bad := range []string{"10001", "qinqin:qinqin", "0:0", "10001:0", "-1:5", "1:2:3"} {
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
	dir := t.TempDir()
	must(t, os.MkdirAll(filepath.Join(dir, "backups", "old"), 0o700))
	must(t, os.MkdirAll(filepath.Join(dir, "mnt", "inside"), 0o700))
	must(t, os.WriteFile(filepath.Join(dir, "qinqin.db"), nil, 0o600))
	must(t, os.WriteFile(filepath.Join(dir, "backups", "old", "a.tar"), nil, 0o600))
	outside := t.TempDir()
	must(t, os.WriteFile(filepath.Join(outside, "host-file"), nil, 0o600))
	must(t, os.Symlink(outside, filepath.Join(dir, "link")))
	uid, gid := me()
	// ., backups, backups/old, backups/old/a.tar, link (itself), mnt (the
	// mount point itself is not entered), qinqin.db.
	n, err := handOver(dir, uid, uid, gid, map[string]bool{filepath.Join(dir, "mnt"): true})
	if err != nil || n != 6 {
		t.Fatalf("n=%d err=%v, want 6 entries", n, err)
	}
	// A relative directory is matched against absolute mount points.
	wd, _ := os.Getwd()
	must(t, os.Chdir(filepath.Dir(dir)))
	defer os.Chdir(wd)
	n, err = handOver(filepath.Base(dir), uid, uid, gid, map[string]bool{filepath.Join(dir, "mnt"): true})
	if err != nil || n != 6 {
		t.Fatalf("relative: n=%d err=%v", n, err)
	}
}

func TestHandOverLeavesADirectoryAnotherUserOwns(t *testing.T) {
	dir := t.TempDir()
	must(t, os.WriteFile(filepath.Join(dir, "qinqin.db"), nil, 0o600))
	uid, gid := me()
	n, err := handOver(dir, uid+1, uid, gid, nil)
	if err != nil || n != 0 {
		t.Fatalf("n=%d err=%v: an install already handed over is not walked again", n, err)
	}
}

func TestHandOverMissingAndNotADirectory(t *testing.T) {
	uid, gid := me()
	if n, err := handOver(filepath.Join(t.TempDir(), "none"), uid, uid, gid, nil); n != 0 || err != nil {
		t.Fatalf("missing: n=%d err=%v", n, err)
	}
	f := filepath.Join(t.TempDir(), "file")
	must(t, os.WriteFile(f, nil, 0o600))
	if _, err := handOver(f, uid, uid, gid, nil); err == nil {
		t.Fatal("a file was taken for the data directory")
	}
	link := filepath.Join(t.TempDir(), "link")
	must(t, os.Symlink(t.TempDir(), link))
	if _, err := handOver(link, uid, uid, gid, nil); err == nil {
		t.Fatal("a link was followed")
	}
}

func TestHandOverBackupsTakesOnlyQinqinArchives(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"qinqin-backup-2026-12-01.tar.gz.age", ".part-abc", "host-notes.txt"} {
		must(t, os.WriteFile(filepath.Join(dir, name), nil, 0o600))
	}
	must(t, os.Mkdir(filepath.Join(dir, "qinqin-backup-dir"), 0o700))
	uid, gid := me()
	n, err := handOverBackups(dir, uid, uid, gid)
	if err != nil || n != 3 {
		t.Fatalf("n=%d err=%v, want the two archives and the directory", n, err)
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
	if _, err := handOver(dir, 0, 10001, 10001, nil); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]int{dir: 10001, filepath.Join(dir, "qinqin.db"): 10001, filepath.Join(dir, "link"): 10001, filepath.Join(dir, "theirs"): 4242, outside: 0} {
		st, err := os.Lstat(name)
		must(t, err)
		if owner(st) != want {
			t.Errorf("%s belongs to %d, want %d", name, owner(st), want)
		}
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
		"QINQIN_BACKUP_LOCAL_DIR="+backups, "QINQIN_UPDATE_AGENT_DIR="+agent)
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
