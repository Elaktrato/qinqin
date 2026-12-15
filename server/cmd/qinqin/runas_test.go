package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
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
	for _, bad := range []string{"10001", "qinqin:qinqin", "0:0", "10001:0", "-1:5", "1:2:3"} {
		if _, _, ok, err := runAs(bad); ok || err == nil {
			t.Errorf("%q: ok=%v err=%v, want a refusal", bad, ok, err)
		}
	}
}

// recorder stands in for os.Lchown: the test cannot chown, so it records.
type recorder struct{ paths []string }

func (r *recorder) chown(p string, uid, gid int) error {
	if uid != 10001 || gid != 10001 {
		panic("wrong ids")
	}
	r.paths = append(r.paths, p)
	return nil
}

func TestHandOverGivesEveryEntryAndTheTopLast(t *testing.T) {
	dir := t.TempDir()
	must(t, os.MkdirAll(filepath.Join(dir, "backups", "old"), 0o700))
	must(t, os.WriteFile(filepath.Join(dir, "qinqin.db"), nil, 0o600))
	must(t, os.WriteFile(filepath.Join(dir, "backups", "old", "a.tar"), nil, 0o600))
	outside := filepath.Join(t.TempDir(), "host-file")
	must(t, os.WriteFile(outside, nil, 0o600))
	must(t, os.Symlink(outside, filepath.Join(dir, "link")))

	var r recorder
	n, err := handOver(dir, os.Getuid(), 10001, 10001, r.chown)
	if err != nil {
		t.Fatal(err)
	}
	if n != len(r.paths) || r.paths[len(r.paths)-1] != dir {
		t.Fatalf("the top must go last: %v", r.paths)
	}
	got := append([]string(nil), r.paths...)
	sort.Strings(got)
	want := []string{dir, filepath.Join(dir, "backups"), filepath.Join(dir, "backups", "old"), filepath.Join(dir, "backups", "old", "a.tar"), filepath.Join(dir, "link"), filepath.Join(dir, "qinqin.db")}
	sort.Strings(want)
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
	for _, p := range r.paths {
		if p == outside {
			t.Fatal("followed a link out of the directory")
		}
	}
}

func TestHandOverLeavesADirectoryAnotherUserOwns(t *testing.T) {
	dir := t.TempDir()
	must(t, os.WriteFile(filepath.Join(dir, "qinqin.db"), nil, 0o600))
	var r recorder
	n, err := handOver(dir, os.Getuid()+1, 10001, 10001, r.chown)
	if err != nil || n != 0 || len(r.paths) != 0 {
		t.Fatalf("n=%d err=%v paths=%v: an install already handed over is not walked again", n, err, r.paths)
	}
}

func TestHandOverMissingAndNotADirectory(t *testing.T) {
	var r recorder
	if n, err := handOver(filepath.Join(t.TempDir(), "none"), os.Getuid(), 10001, 10001, r.chown); n != 0 || err != nil {
		t.Fatalf("missing: n=%d err=%v", n, err)
	}
	f := filepath.Join(t.TempDir(), "file")
	must(t, os.WriteFile(f, nil, 0o600))
	if _, err := handOver(f, os.Getuid(), 10001, 10001, r.chown); err == nil {
		t.Fatal("a file was taken for the data directory")
	}
	link := filepath.Join(t.TempDir(), "link")
	must(t, os.Symlink(t.TempDir(), link))
	if _, err := handOver(link, os.Getuid(), 10001, 10001, r.chown); err == nil {
		t.Fatal("a link was followed")
	}
	if len(r.paths) != 0 {
		t.Fatalf("changed %v", r.paths)
	}
}

func TestHandOverKeepsTheTopWhenAnEntryFails(t *testing.T) {
	dir := t.TempDir()
	must(t, os.WriteFile(filepath.Join(dir, "qinqin.db"), nil, 0o600))
	var seen []string
	fail := func(p string, uid, gid int) error {
		seen = append(seen, p)
		if p != dir {
			return os.ErrPermission
		}
		return nil
	}
	if _, err := handOver(dir, os.Getuid(), 10001, 10001, fail); err == nil {
		t.Fatal("no error")
	}
	for _, p := range seen {
		if p == dir {
			t.Fatal("the top was handed over although an entry failed, so the next start would not finish the job")
		}
	}
}

func TestHandOverDirOnly(t *testing.T) {
	dir := t.TempDir()
	must(t, os.WriteFile(filepath.Join(dir, "request.json"), nil, 0o600))
	var r recorder
	done, err := handOverDirOnly(dir, os.Getuid(), 10001, 10001, r.chown)
	if err != nil || !done || len(r.paths) != 1 || r.paths[0] != dir {
		t.Fatalf("done=%v err=%v paths=%v", done, err, r.paths)
	}
	link := filepath.Join(t.TempDir(), "link")
	must(t, os.Symlink(dir, link))
	if _, err := handOverDirOnly(link, os.Getuid(), 10001, 10001, r.chown); err == nil {
		t.Fatal("a link was followed")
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

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// TestDropRootAsRoot runs only where the tests run as root (a container): a
// child of the test binary drops to 10001 and reports what it became, and
// the data directory it was given changes hands.
func TestDropRootAsRoot(t *testing.T) {
	if os.Getenv("QINQIN_TEST_DROP_CHILD") == "1" {
		if err := dropRoot(os.Getenv); err != nil {
			os.Stdout.WriteString("error: " + err.Error())
			os.Exit(1)
		}
		os.Stdout.WriteString("uid=" + strconv.Itoa(os.Getuid()) + " euid=" + strconv.Itoa(os.Geteuid()) + " gid=" + strconv.Itoa(os.Getgid()))
		if _, err := os.ReadFile(os.Getenv("QINQIN_DATA") + "/qinqin.db"); err != nil {
			os.Stdout.WriteString(" read=" + err.Error())
		}
		os.Exit(0)
	}
	if os.Getuid() != 0 {
		t.Skip("needs root")
	}
	data := filepath.Join(t.TempDir(), "data")
	must(t, os.MkdirAll(data, 0o700))
	must(t, os.Chmod(filepath.Dir(data), 0o755))
	must(t, os.Chmod(filepath.Dir(filepath.Dir(data)), 0o755))
	must(t, os.WriteFile(filepath.Join(data, "qinqin.db"), []byte("x"), 0o600))
	cmd := exec.Command(os.Args[0], "-test.run=^TestDropRootAsRoot$")
	cmd.Env = append(os.Environ(), "QINQIN_TEST_DROP_CHILD=1", "QINQIN_RUN_AS=10001:10001", "QINQIN_DATA="+data)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if string(out) != "uid=10001 euid=10001 gid=10001" {
		t.Fatalf("child said %q", out)
	}
	st, err := os.Stat(filepath.Join(data, "qinqin.db"))
	must(t, err)
	if st.Sys().(*syscall.Stat_t).Uid != 10001 {
		t.Fatal("the database still belongs to root")
	}
}
