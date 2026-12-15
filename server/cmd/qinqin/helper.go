package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"

	"qinqin/internal/config"
	"qinqin/internal/helperproc"
)

// The native helpers that parse untrusted input (Tesseract, for photos) run
// as a second unprivileged user (#574, QINQIN_HELPER_AS, 10002:10002 in the
// image), with no access to the data directory or the server's process.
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
	tools := map[string]string{}
	if path, err := exec.LookPath(config.TesseractPath(getenv)); err == nil {
		if abs, err := filepath.Abs(path); err == nil {
			tools["tesseract"] = abs
		}
	}
	if len(tools) == 0 {
		return // nothing to run apart
	}
	f, err := launchHelper(uid, gid, tools)
	if err != nil {
		log.Printf("QINQIN_HELPER_AS: the helper launcher did not start (%v); the helpers run as the server's user", err)
		return
	}
	helperproc.SetLauncher(f)
	log.Printf("QINQIN_HELPER_AS: OCR runs as uid %d", uid)
}

// helperExe is the binary the launcher runs (a test points it at a copy the
// helper user can run).
var helperExe = os.Executable

// launchHelper starts this binary as `helper-launcher name=path...` as
// uid:gid, with no supplementary groups, in its own session, and returns the
// server's end of its socket (the launcher's fd 3).
func launchHelper(uid, gid int, tools map[string]string) (*os.File, error) {
	self, err := helperExe()
	if err != nil {
		return nil, err
	}
	fds, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_SEQPACKET|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	ours := os.NewFile(uintptr(fds[0]), "helper launcher")
	theirs := os.NewFile(uintptr(fds[1]), "helper launcher (child)")
	defer theirs.Close()
	args := []string{helperLauncherArg}
	for name, path := range tools {
		args = append(args, name+"="+path)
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
	if err := cmd.Start(); err != nil {
		ours.Close()
		return nil, err
	}
	go func() { _ = cmd.Wait() }() // reaped by the server, often pid 1
	return ours, nil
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
	for _, a := range args {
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
	return helperproc.Serve(sock, tools, helperproc.Options{Sweep: true})
}
