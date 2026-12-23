package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"

	"qinqin/internal/config"
	"qinqin/internal/helperproc"
	"qinqin/internal/speech/engine"
)

// The native helpers that parse untrusted input (Tesseract, for photos; the
// speech engine, for learners' text and its packs, #622) run as a second
// unprivileged user (#574, QINQIN_HELPER_AS, 10002:10002 in the image),
// with no access to the data directory or the server's process.
// While still root, a `serve` start launches `qinqin helper-launcher` as that
// user and keeps one end of a socket pair to it; the server, once on its own
// user, sends each run there (internal/helperproc). Without QINQIN_HELPER_AS,
// or when the launcher cannot start, the server runs the helpers itself as
// before.

// helperLauncherArg is the command the launcher runs as.
const helperLauncherArg = "helper-launcher"

// serving reports whether args (os.Args) run the server: helpers are only
// launched for serve.
func serving(args []string) bool {
	// As main reads it: a first argument that is no flag names the command.
	if len(args) > 1 && args[1] != "" && args[1][0] != '-' {
		return args[1] == "serve"
	}
	return true
}

// startHelperLauncher starts the launcher as QINQIN_HELPER_AS before the
// process drops to serverUID. Failures are logged; the server then runs the
// helpers itself.
func startHelperLauncher(getenv func(string) string, serverUID int) {
	if !serving(os.Args) {
		return
	}
	uid, gid, ok, err := runAs(getenv("QINQIN_HELPER_AS"))
	if err != nil {
		log.Printf("QINQIN_HELPER_AS: %v; the helpers run as the server's user", strings.Replace(err.Error(), "QINQIN_RUN_AS", "QINQIN_HELPER_AS", 1))
		return
	}
	if !ok {
		return
	}
	if uid == serverUID {
		log.Printf("QINQIN_HELPER_AS: uid %d is the server's own; the helpers run as the server's user", uid)
		return
	}
	tools, env := helperTools(getenv, uid, gid)
	if len(tools) == 0 {
		return // nothing to run apart
	}
	// The launcher kills every process of its user between runs, so that
	// user must have none (a uid shared with the host, pid: host).
	if pid, found := processOf(uid); found {
		log.Printf("QINQIN_HELPER_AS: uid %d already runs process %d; give the helpers a uid of their own (the launcher kills its user's processes); the helpers run as the server's user", uid, pid)
		return
	}
	f, err := launchHelper(uid, gid, tools, env)
	if err != nil {
		log.Printf("QINQIN_HELPER_AS: the helper launcher did not start (%v); the helpers run as the server's user", err)
		return
	}
	names := make([]string, 0, len(tools))
	for name := range tools {
		names = append(names, name)
	}
	helperproc.SetLauncher(f, names...)
	helperproc.SetStalled(func() { launcherEnded(errors.New("it stopped answering")) })
	for _, name := range []string{"tesseract", engine.Tool} {
		if _, ok := tools[name]; ok {
			log.Printf("QINQIN_HELPER_AS: %s runs as uid %d", helperWhat[name], uid)
		}
	}
}

// helperWhat names the helpers in the log.
var helperWhat = map[string]string{"tesseract": "OCR", engine.Tool: "the speech engine"}

// helperTools are the tools the launcher runs as uid:gid (name to absolute
// path): each one found that the helper user can run and whose files it
// can read (Tesseract's models; ONNX Runtime for the speech engine, which
// gets its packs as descriptors). What the helper user cannot run or read
// (a binary or models of the server's user, under /data) stays with the
// server. env is what each tool's environment always holds: the speech
// engine's ORT_DYLIB_PATH, a library it loads, is fixed here so that the
// server cannot make it load another.
func helperTools(getenv func(string) string, uid, gid int) (tools map[string]string, env map[string][]string) {
	tools, env = map[string]string{}, map[string][]string{}
	found := func(name string) (string, bool) {
		path, err := exec.LookPath(name)
		if err != nil {
			return "", false
		}
		abs, err := filepath.Abs(path)
		return abs, err == nil
	}
	if abs, ok := found(config.TesseractPath(getenv)); ok {
		prefix := getenv("TESSDATA_PREFIX")
		switch {
		case !accessibleBy(abs, uid, gid, 0o1):
			log.Printf("QINQIN_HELPER_AS: uid %d cannot run %s; OCR runs as the server's user", uid, abs)
		case prefix != "" && !(accessibleBy(prefix, uid, gid, 0o4) && accessibleBy(prefix, uid, gid, 0o1)):
			log.Printf("QINQIN_HELPER_AS: uid %d cannot read TESSDATA_PREFIX (%s); OCR runs as the server's user", uid, prefix)
		default:
			tools["tesseract"] = abs
			warnReadable(abs, uid, gid)
		}
	}
	if abs, ok := found(config.SpeechEnginePath(getenv)); ok {
		ort := strings.TrimSpace(getenv("ORT_DYLIB_PATH"))
		if ort == "" {
			ort = engine.DefaultORTDylib
		}
		switch {
		case !accessibleBy(abs, uid, gid, 0o1):
			log.Printf("QINQIN_HELPER_AS: uid %d cannot run %s; the speech engine runs as the server's user", uid, abs)
		case !accessibleBy(ort, uid, gid, 0o4):
			log.Printf("QINQIN_HELPER_AS: uid %d cannot read ORT_DYLIB_PATH (%s); the speech engine runs as the server's user", uid, ort)
		default:
			tools[engine.Tool] = abs
			env[engine.Tool] = []string{"ORT_DYLIB_PATH=" + ort}
			warnReadable(abs, uid, gid)
		}
	}
	return tools, env
}

// helperExe is the binary the launcher runs (a test points it at a copy the
// helper user can run).
var helperExe = os.Executable

// launchHelper starts this binary as `helper-launcher name=path...
// env:name:KEY=value...` as uid:gid, with no supplementary groups, in its
// own session, and returns the server's end of its socket (the launcher's
// fd 3). env is what a tool's environment always holds.
func launchHelper(uid, gid int, tools map[string]string, env map[string][]string) (*os.File, error) {
	self, err := helperExe()
	if err != nil {
		return nil, err
	}
	fds, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_SEQPACKET|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	// Non-blocking: reads and sends on it honour deadlines.
	_ = unix.SetNonblock(fds[0], true)
	ours := os.NewFile(uintptr(fds[0]), "helper launcher")
	theirs := os.NewFile(uintptr(fds[1]), "helper launcher (child)")
	args := []string{helperLauncherArg}
	for name, path := range tools {
		args = append(args, name+"="+path)
	}
	for name, kvs := range env {
		for _, kv := range kvs {
			args = append(args, "env:"+name+":"+kv)
		}
	}
	cmd := exec.Command(self, args...)
	cmd.Env = []string{}
	cmd.Dir = "/"
	cmd.ExtraFiles = []*os.File{theirs}
	cmd.Stderr = os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Credential: &syscall.Credential{Uid: uint32(uid), Gid: uint32(gid), Groups: []uint32{}},
		Setsid:     true,
	}
	err = cmd.Start()
	// The child has its copy: ours must go, so that a launcher that ends
	// reads as the end of the socket.
	theirs.Close()
	if err != nil {
		ours.Close()
		return nil, err
	}
	// The launcher says it is ready once its setup is done; one that fails
	// before that is not trusted with the helpers, and its end is no reason
	// to stop.
	if err := awaitReady(ours); err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		ours.Close()
		return nil, err
	}
	go func() {
		// The launcher ends only once the server has (its socket closes)
		// or when something killed it: a helper of its own user that
		// escaped would then outlive every sweep. Stop, so that the
		// container restarts with none left, rather than go on without.
		launcherEnded(cmd.Wait())
	}()
	return ours, nil
}

// readyTimeout bounds the wait for a starting launcher.
var readyTimeout = 10 * time.Second

// awaitReady waits for the launcher's "ready".
func awaitReady(f *os.File) error {
	if err := f.SetReadDeadline(time.Now().Add(readyTimeout)); err != nil {
		return err
	}
	defer func() { _ = f.SetReadDeadline(time.Time{}) }()
	b := make([]byte, 16)
	n, err := f.Read(b)
	if err != nil {
		return fmt.Errorf("no answer from the launcher: %w", err)
	}
	if string(b[:n]) != helperproc.Ready {
		return errors.New("the launcher did not get ready")
	}
	return nil
}

// launcherEnded stops the server once its launcher is gone (a test that
// closes its launcher replaces it).
var launcherEnded = func(err error) {
	log.Fatalf("QINQIN_HELPER_AS: the helper launcher ended (%v); stopping so that a restart clears its user's processes", err)
}

// processOf reports a process that runs as uid (its real uid), from /proc.
func processOf(uid int) (int, bool) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return 0, false
	}
	want := strconv.Itoa(uid)
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		b, err := os.ReadFile(filepath.Join("/proc", e.Name(), "status"))
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(b), "\n") {
			if f := strings.Fields(line); len(f) > 1 && f[0] == "Uid:" && f[1] == want {
				return pid, true
			}
		}
	}
	return 0, false
}

// helperLauncherCmd is `qinqin helper-launcher name=path...`, started by
// startHelperLauncher with its socket on fd 3. It never runs as root.
func helperLauncherCmd(args []string) error {
	if os.Getuid() == 0 || os.Geteuid() == 0 {
		return fmt.Errorf("%s does not run as root", helperLauncherArg)
	}
	// A tool it starts runs as the same user: it must not inherit the
	// server's socket (fd 3 came without close-on-exec), nor attach to this
	// process to take it (ptrace, /proc/<pid>/fd).
	if err := unix.Prctl(unix.PR_SET_DUMPABLE, 0, 0, 0, 0); err != nil {
		return fmt.Errorf("%s: %w", helperLauncherArg, err)
	}
	unix.CloseOnExec(3)
	tools := map[string]string{}
	env := map[string][]string{}
	for _, a := range args {
		if spec, ok := strings.CutPrefix(a, "env:"); ok {
			name, kv, _ := strings.Cut(spec, ":")
			if k, _, ok := strings.Cut(kv, "="); !ok || name == "" || k == "" {
				return fmt.Errorf("%s: bad environment %q", helperLauncherArg, a)
			}
			env[name] = append(env[name], kv)
			continue
		}
		name, path, ok := strings.Cut(a, "=")
		if !ok || name == "" || !filepath.IsAbs(path) {
			return fmt.Errorf("%s: bad tool %q", helperLauncherArg, a)
		}
		tools[name] = path
	}
	sock := os.NewFile(3, "helper launcher socket")
	if typ, err := unix.GetsockoptInt(3, unix.SOL_SOCKET, unix.SO_TYPE); err != nil || typ != unix.SOCK_SEQPACKET {
		return fmt.Errorf("%s: fd 3 is not the server's socket", helperLauncherArg)
	}
	return helperproc.Serve(sock, tools, helperproc.Options{Sweep: true, Ready: true, Env: env})
}

// warnReadable logs a helper binary its user can read: a process running a
// binary its user can read is dumpable, so the other helper, as the same
// user, could attach to it or open its standard input. It still runs as the
// helpers' user, which is better than the server's.
func warnReadable(path string, uid, gid int) {
	if accessibleBy(path, uid, gid, 0o4) {
		log.Printf("QINQIN_HELPER_AS: uid %d can read %s; make it mode 0711 so that one helper cannot attach to another", uid, path)
	}
}
