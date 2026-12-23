package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"qinqin/internal/helperproc"
	"qinqin/internal/speech/engine"
)

// freeUID skips a test whose launcher would sweep the processes of a uid
// something on this machine already runs as.
func freeUID(t *testing.T, uid int) {
	t.Helper()
	if pid, found := processOf(uid); found {
		t.Skipf("uid %d runs process %d here; its launcher would kill it", uid, pid)
	}
}

// TestMain lets the test binary stand in for qinqin when launchHelper
// starts it as the launcher (os.Executable is the test binary).
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == helperLauncherArg {
		if err := helperLauncherCmd(os.Args[2:]); err != nil {
			os.Stderr.WriteString(err.Error() + "\n")
			os.Exit(1)
		}
		os.Exit(0)
	}
	// The launchers the tests start end when the tests close them, which
	// stops a real server; here it is expected.
	launcherEnded = func(error) {}
	os.Exit(m.Run())
}

func TestServing(t *testing.T) {
	for args, want := range map[string]bool{
		"qinqin":                   true,
		"qinqin --addr :8080":      true,
		"qinqin serve --data /d":   true,
		"qinqin seed --packs /p":   false,
		"qinqin helper-launcher x": false,
	} {
		if got := serving(strings.Fields(args)); got != want {
			t.Errorf("serving(%q) = %v", args, got)
		}
	}
}

// TestHelperLauncherRunsAsTheHelperUserAsRoot: the launcher started as uid
// 10002 runs its tools as that user, which cannot read the server's files.
func TestHelperLauncherRunsAsTheHelperUserAsRoot(t *testing.T) {
	if os.Getuid() != 0 {
		t.Skip("needs root")
	}
	// A directory the helper user can enter, with a copy of the test
	// binary it can run.
	dir, err := os.MkdirTemp("", "qinqin-helper-")
	must(t, err)
	t.Cleanup(func() { os.RemoveAll(dir) })
	must(t, os.Chmod(dir, 0o755))
	self, err := os.ReadFile(os.Args[0])
	must(t, err)
	exe := filepath.Join(dir, "qinqin.test")
	must(t, os.WriteFile(exe, self, 0o755))
	saved := helperExe
	helperExe = func() (string, error) { return exe, nil }
	defer func() { helperExe = saved }()
	secret := filepath.Join(dir, "qinqin.db")
	must(t, os.WriteFile(secret, []byte("server data"), 0o600))
	must(t, os.Chown(secret, 10001, 10001))
	tools := map[string]string{"sh": "/bin/sh"}
	freeUID(t, 10002)
	f, err := launchHelper(10002, 10002, tools, nil)
	if err != nil {
		t.Fatal(err)
	}
	helperproc.SetLauncher(f, "sh")
	defer func() {
		helperproc.SetLauncher(nil)
		f.Close()
	}()
	var out bytes.Buffer
	err = helperproc.Run(context.Background(), helperproc.Cmd{Tool: "sh", Args: []string{"-c", `id -u; id -G; cat "$0" 2>/dev/null || echo denied; ls /proc/self/fd | tr '\n' ' '; echo; cat`, secret},
		Stdin: strings.NewReader("photo"), Stdout: &out})
	if err != nil {
		t.Fatal(err)
	}
	// Only its stdio (and the descriptor ls reads the list through): not
	// the launcher's socket to the server.
	if got := out.String(); got != "10002\n10002\ndenied\n0 1 2 3 \nphoto" {
		t.Fatalf("the helper ran as %q", got)
	}
}

// TestHelperLauncherSweepsEscapedProcessesAsRoot: a run that leaves a
// process in a session of its own (out of reach of the kill of its process
// group) does not outlive it: the launcher kills its user's other processes
// before the next run starts.
func TestHelperLauncherSweepsEscapedProcessesAsRoot(t *testing.T) {
	if os.Getuid() != 0 {
		t.Skip("needs root")
	}
	dir, err := os.MkdirTemp("", "qinqin-helper-")
	must(t, err)
	t.Cleanup(func() { os.RemoveAll(dir) })
	must(t, os.Chmod(dir, 0o755))
	self, err := os.ReadFile(os.Args[0])
	must(t, err)
	exe := filepath.Join(dir, "qinqin.test")
	must(t, os.WriteFile(exe, self, 0o755))
	saved := helperExe
	helperExe = func() (string, error) { return exe, nil }
	defer func() { helperExe = saved }()
	tools := map[string]string{"sh": "/bin/sh"}
	freeUID(t, 10003)
	f, err := launchHelper(10003, 10003, tools, nil)
	must(t, err)
	helperproc.SetLauncher(f, "sh")
	defer func() {
		helperproc.SetLauncher(nil)
		f.Close()
	}()
	// The pattern is built so that the shell running it does not match.
	const count = `n=0; for c in /proc/[0-9]*/cmdline; do tr '\0' ' ' < "$c" 2>/dev/null | grep -q "^slee[p] 600" && n=$((n+1)); done; echo $n`
	run := func(script string) string {
		var out bytes.Buffer
		if err := helperproc.Run(context.Background(), helperproc.Cmd{Tool: "sh", Args: []string{"-c", script}, Stdout: &out}); err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(out.String())
	}
	// Waits (no fixed sleep) until the escaped process runs.
	if got := run("setsid sleep 600 </dev/null >/dev/null 2>&1 & c() { " + count + "; }; while [ \"$(c)\" != 1 ]; do :; done; c"); got != "1" {
		t.Fatalf("the escaped process did not start: %q", got)
	}
	if got := run(count); got != "0" {
		t.Fatalf("%s processes of the last run outlived it", got)
	}
}

// TestProcessOf finds this test's own process by its uid, and none of a uid
// nobody runs as.
func TestProcessOf(t *testing.T) {
	if _, found := processOf(os.Getuid()); !found {
		t.Fatal("no process of this test's own uid")
	}
	if pid, found := processOf(4093000); found {
		t.Fatalf("process %d of an unused uid", pid)
	}
}

// TestHelperLauncherThatFailsItsSetupIsNotUsedAsRoot: a launcher that ends
// before it says it is ready (here: it cannot run the binary at all) is not
// used, and its end does not stop the server.
func TestHelperLauncherThatFailsItsSetupIsNotUsedAsRoot(t *testing.T) {
	if os.Getuid() != 0 {
		t.Skip("needs root")
	}
	saved := helperExe
	helperExe = func() (string, error) { return "/bin/false", nil }
	defer func() { helperExe = saved }()
	if f, err := launchHelper(10004, 10004, map[string]string{"sh": "/bin/sh"}, nil); err == nil {
		f.Close()
		t.Fatal("a launcher that never got ready was used")
	}
}

func TestHelperLauncherRefusesRoot(t *testing.T) {
	if os.Getuid() != 0 {
		t.Skip("needs root")
	}
	if err := helperLauncherCmd([]string{"sh=/bin/sh"}); err == nil {
		t.Fatal("the launcher ran as root")
	}
}

// TestAccessibleByFollowsLinksAsRoot: a binary reached through a link into a
// directory the helper user cannot enter is not usable by it.
func TestAccessibleByFollowsLinksAsRoot(t *testing.T) {
	if os.Getuid() != 0 {
		t.Skip("needs root")
	}
	base, err := os.MkdirTemp("", "qinqin-access-")
	must(t, err)
	t.Cleanup(func() { os.RemoveAll(base) })
	must(t, os.Chmod(base, 0o755))
	private := filepath.Join(base, "data")
	must(t, os.Mkdir(private, 0o700))
	must(t, os.Chown(private, 10001, 10001))
	bin := filepath.Join(private, "tesseract")
	must(t, os.WriteFile(bin, nil, 0o711))
	link := filepath.Join(base, "tesseract")
	must(t, os.Symlink(bin, link))
	if accessibleBy(link, 10002, 10002, 0o1) {
		t.Fatal("a link into the server's directory counted as usable")
	}
	must(t, os.Chmod(private, 0o711))
	if !accessibleBy(link, 10002, 10002, 0o1) {
		t.Fatal("a binary the helper user can run counted as unusable")
	}
	// A link inside a directory it cannot enter, to a binary it could run.
	hidden := filepath.Join(base, "hidden")
	must(t, os.Mkdir(hidden, 0o700))
	must(t, os.Chown(hidden, 10001, 10001))
	inner := filepath.Join(hidden, "tesseract")
	must(t, os.Symlink(bin, inner))
	if accessibleBy(inner, 10002, 10002, 0o1) {
		t.Fatal("a link the helper user cannot reach counted as usable")
	}
}

// TestHelpersApartFromARootServerAsRoot: a server that stays on uid 0 on
// purpose (an empty QINQIN_RUN_AS) still runs Tesseract as the helpers' user.
func TestHelpersApartFromARootServerAsRoot(t *testing.T) {
	if os.Getenv("QINQIN_TEST_DROP_CHILD") == "helpers" {
		exe := os.Getenv("QINQIN_TEST_HELPER_BIN")
		helperExe = func() (string, error) { return exe, nil }
		if err := dropRoot(os.Getenv); err != nil {
			os.Stdout.WriteString("error: " + err.Error())
			os.Exit(1)
		}
		os.Stdout.WriteString("uid=" + strconv.Itoa(os.Geteuid()) + " helpers=" + strconv.FormatBool(helperproc.Enabled()))
		os.Exit(0)
	}
	if os.Getuid() != 0 {
		t.Skip("needs root")
	}
	freeUID(t, 10005)
	dir, err := os.MkdirTemp("", "qinqin-helper-")
	must(t, err)
	t.Cleanup(func() { os.RemoveAll(dir) })
	must(t, os.Chmod(dir, 0o755))
	self, err := os.ReadFile(os.Args[0])
	must(t, err)
	exe := filepath.Join(dir, "qinqin.test")
	must(t, os.WriteFile(exe, self, 0o755))
	// The launcher needs a tool: a stand-in tesseract it can run.
	tess := filepath.Join(dir, "tesseract")
	must(t, os.WriteFile(tess, []byte("#!/bin/sh\n"), 0o755))
	cmd := exec.Command(os.Args[0], "-test.run=^TestHelpersApartFromARootServerAsRoot$")
	cmd.Env = append(os.Environ(), "QINQIN_TEST_DROP_CHILD=helpers", "QINQIN_TEST_HELPER_BIN="+exe,
		"QINQIN_RUN_AS=", "QINQIN_HELPER_AS=10005:10005", "QINQIN_TESSERACT="+tess, "QINQIN_DATA="+filepath.Join(dir, "data"))
	out, err := cmd.Output()
	if err != nil || string(out) != "uid=0 helpers=true" {
		t.Fatalf("%v: %s", err, out)
	}
}

// TestSpeechEngineRunsAsTheHelperUserAsRoot: through the launcher the speech
// engine runs as the helper user and loads a pack it could not reach by
// path (a folder of the server's user, files its own): the server hands it
// the files.
func TestSpeechEngineRunsAsTheHelperUserAsRoot(t *testing.T) {
	if os.Getuid() != 0 {
		t.Skip("needs root")
	}
	dir, err := os.MkdirTemp("", "qinqin-helper-")
	must(t, err)
	t.Cleanup(func() { os.RemoveAll(dir) })
	must(t, os.Chmod(dir, 0o755))
	self, err := os.ReadFile(os.Args[0])
	must(t, err)
	exe := filepath.Join(dir, "qinqin.test")
	must(t, os.WriteFile(exe, self, 0o755))
	saved := helperExe
	helperExe = func() (string, error) { return exe, nil }
	defer func() { helperExe = saved }()
	// The fake engine, which the helper user can run, and a log it can write.
	fake := filepath.Join(dir, "qinqin-speech")
	build := exec.Command("go", "build", "-o", fake, "qinqin/cmd/qinqin-speech-fake")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build the fake engine: %v\n%s", err, out)
	}
	must(t, os.Chmod(fake, 0o711))
	logs := filepath.Join(dir, "logs")
	must(t, os.Mkdir(logs, 0o777))
	must(t, os.Chmod(logs, 0o777))
	logPath := filepath.Join(logs, "fake.log")
	must(t, os.WriteFile(fake+".flags", []byte("--log\n"+logPath), 0o644))
	// The pack, in a folder only the server's user enters, as the server's
	// umask leaves it.
	data := filepath.Join(dir, "data")
	must(t, os.Mkdir(data, 0o700))
	pk := engine.Pack{Dir: filepath.Join(data, "pack"), Model: "model.onnx", Female: "f.bin", Male: "m.bin", Dict: "naist-jdic"}
	must(t, os.MkdirAll(filepath.Join(pk.Dir, pk.Dict), 0o700))
	for _, name := range []string{"model.onnx", "f.bin", "m.bin", "naist-jdic/sys.dic"} {
		must(t, os.WriteFile(filepath.Join(pk.Dir, name), []byte("x"), 0o600))
	}
	must(t, filepath.Walk(data, func(p string, _ os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		return os.Chown(p, 10001, 10001)
	}))

	freeUID(t, 10006)
	// The library the engine loads is the launcher's choice, not the server's.
	f, err := launchHelper(10006, 10006, map[string]string{engine.Tool: fake}, map[string][]string{engine.Tool: {"ORT_DYLIB_PATH=/usr/lib/pinned.so"}})
	must(t, err)
	helperproc.SetLauncher(f, engine.Tool)
	defer func() {
		helperproc.SetLauncher(nil)
		f.Close()
	}()
	st := engine.Detect(context.Background(), fake, "/tmp/evil.so")
	if !st.Available {
		t.Fatalf("the engine through the launcher: %s", st.Reason)
	}
	m := engine.NewManager(st, engine.Options{Path: fake, ORTDylib: "/tmp/evil.so", Logf: t.Logf})
	defer m.Shutdown(context.Background())
	if _, err := m.NJD(context.Background(), "ja", pk, "学校"); err != nil {
		t.Fatalf("njd: %v", err)
	}
	if _, err := m.Synth(context.Background(), "ja", pk, "female", []int{0, 92, 43, 0}, 1); err != nil {
		t.Fatalf("synth: %v", err)
	}
	b, err := os.ReadFile(logPath)
	must(t, err)
	if !strings.Contains(string(b), `"uid":10006`) {
		t.Fatalf("the engine did not run as the helper user:\n%s", b)
	}
	if !strings.Contains(string(b), `"env":["ORT_DYLIB_PATH=/usr/lib/pinned.so"]`) {
		t.Fatalf("the server chose the engine's library:\n%s", b)
	}
	// Its folder stays the server's alone.
	st2, err := os.Stat(pk.Dir)
	must(t, err)
	if st2.Mode().Perm() != 0o700 {
		t.Fatalf("the pack's folder is %o", st2.Mode().Perm())
	}
}

// TestHelperToolsKeepWhatTheHelperCannotUseAsRoot: a speech engine the
// helper user cannot run, or whose ONNX Runtime it cannot read, stays with
// the server; Tesseract is decided on its own.
func TestHelperToolsKeepWhatTheHelperCannotUseAsRoot(t *testing.T) {
	if os.Getuid() != 0 {
		t.Skip("needs root")
	}
	dir, err := os.MkdirTemp("", "qinqin-tools-")
	must(t, err)
	t.Cleanup(func() { os.RemoveAll(dir) })
	must(t, os.Chmod(dir, 0o755))
	tess := filepath.Join(dir, "tesseract")
	speech := filepath.Join(dir, "qinqin-speech")
	ort := filepath.Join(dir, "libonnxruntime.so")
	must(t, os.WriteFile(tess, nil, 0o711))
	must(t, os.WriteFile(speech, nil, 0o711))
	must(t, os.WriteFile(ort, nil, 0o644))
	private := filepath.Join(dir, "data")
	must(t, os.Mkdir(private, 0o700))
	must(t, os.Chown(private, 10001, 10001))
	hiddenORT := filepath.Join(private, "libonnxruntime.so")
	must(t, os.WriteFile(hiddenORT, nil, 0o644))
	env := func(kv ...string) func(string) string {
		m := map[string]string{"QINQIN_TESSERACT": tess, "QINQIN_SPEECH_ENGINE": speech, "ORT_DYLIB_PATH": ort}
		for i := 0; i+1 < len(kv); i += 2 {
			m[kv[i]] = kv[i+1]
		}
		return func(k string) string { return m[k] }
	}
	got, pinned := helperTools(env(), 10002, 10002)
	if got["tesseract"] != tess || got[engine.Tool] != speech {
		t.Fatalf("usable tools: %v", got)
	}
	// The library the engine loads is fixed at the start, not by the server.
	if fmt.Sprint(pinned) != "map[qinqin-speech:[ORT_DYLIB_PATH="+ort+"]]" {
		t.Fatalf("pinned environment: %v", pinned)
	}
	got, _ = helperTools(env("ORT_DYLIB_PATH", hiddenORT), 10002, 10002)
	if _, ok := got[engine.Tool]; ok || got["tesseract"] != tess {
		t.Fatalf("an ONNX Runtime the helper user cannot read: %v", got)
	}
	must(t, os.Chmod(speech, 0o700))
	got, _ = helperTools(env(), 10002, 10002)
	if _, ok := got[engine.Tool]; ok || got["tesseract"] != tess {
		t.Fatalf("an engine the helper user cannot run: %v", got)
	}
	got, _ = helperTools(env("QINQIN_SPEECH_ENGINE", filepath.Join(dir, "missing")), 10002, 10002)
	if _, ok := got[engine.Tool]; ok {
		t.Fatalf("a missing engine: %v", got)
	}
}

// TestHelperLauncherSweepsBesideALongRunAsRoot: while a run stays up (a
// speech engine between clips), what another run left outside its process
// group still goes when that run ends; the long run is left alone.
func TestHelperLauncherSweepsBesideALongRunAsRoot(t *testing.T) {
	if os.Getuid() != 0 {
		t.Skip("needs root")
	}
	dir, err := os.MkdirTemp("", "qinqin-helper-")
	must(t, err)
	t.Cleanup(func() { os.RemoveAll(dir) })
	must(t, os.Chmod(dir, 0o755))
	self, err := os.ReadFile(os.Args[0])
	must(t, err)
	exe := filepath.Join(dir, "qinqin.test")
	must(t, os.WriteFile(exe, self, 0o755))
	saved := helperExe
	helperExe = func() (string, error) { return exe, nil }
	defer func() { helperExe = saved }()
	freeUID(t, 10007)
	f, err := launchHelper(10007, 10007, map[string]string{"sh": "/bin/sh"}, nil)
	must(t, err)
	helperproc.SetLauncher(f, "sh")
	defer func() {
		helperproc.SetLauncher(nil)
		f.Close()
	}()
	// The long run: up until killed, echoing each line (it must still
	// answer after the sweeps, which stop it meanwhile).
	inR, inW, err := os.Pipe()
	must(t, err)
	outR, outW, err := os.Pipe()
	must(t, err)
	defer inW.Close()
	defer outR.Close()
	long, err := helperproc.Start(helperproc.Cmd{Tool: "sh", Args: []string{"-c", "echo up; while read -r l; do echo \"$l\"; done"}, Stdin: inR, Stdout: outW})
	inR.Close()
	outW.Close()
	must(t, err)
	defer func() {
		long.Kill()
		<-long.Done()
	}()
	up := make([]byte, 3)
	if _, err := io.ReadFull(outR, up); err != nil {
		t.Fatalf("the long run did not start: %v", err)
	}
	count := func(what string) string {
		// The pattern is built so that the shell running it does not match.
		return `n=0; for c in /proc/[0-9]*/cmdline; do tr '\0' ' ' < "$c" 2>/dev/null | grep -q "^` + what + `" && n=$((n+1)); done; echo $n`
	}
	run := func(script string) string {
		var out bytes.Buffer
		if err := helperproc.Run(context.Background(), helperproc.Cmd{Tool: "sh", Args: []string{"-c", script}, Stdout: &out}); err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(out.String())
	}
	escaped := count("slee[p] 601")
	if got := run("setsid sleep 601 </dev/null >/dev/null 2>&1 & c() { " + escaped + "; }; while [ \"$(c)\" != 1 ]; do :; done; c"); got != "1" {
		t.Fatalf("the escaped process did not start: %q", got)
	}
	if got := run(escaped); got != "0" {
		t.Fatalf("%s processes of the last run outlived it beside a long run", got)
	}
	// A process that keeps moving to a new pid (every 50 ms each one starts
	// the next in a new session and exits) is caught too. The first hop
	// returns once the second runs.
	if got := run(`export H=': hopmark; sleep 0.05; setsid sh -c "$H" </dev/null >/dev/null 2>&1 & exit'; sh -c "$H"; echo started`); got != "started" {
		t.Fatalf("the hopping process did not start: %q", got)
	}
	if got := run(count("sh -c : hopmar[k]")); got != "0" {
		t.Fatalf("%s hopping processes outlived their run", got)
	}
	// The long run was resumed: it still answers.
	if _, err := inW.Write([]byte("ping\n")); err != nil {
		t.Fatal(err)
	}
	must(t, outR.SetReadDeadline(time.Now().Add(10*time.Second)))
	pong := make([]byte, 5)
	if _, err := io.ReadFull(outR, pong); err != nil || string(pong) != "ping\n" {
		t.Fatalf("the long run does not answer after the sweeps: %v %q", err, pong)
	}
	select {
	case <-long.Done():
		t.Fatal("the long run ended")
	default:
	}
}
