// Package helperproc runs the server's native helpers (Tesseract) as a
// second unprivileged user (#574): a code execution in a helper, which
// parses untrusted input, then lands as a user with no access to the data
// directory or the server's process.
//
// The root entry step (cmd/qinqin, runas.go) starts a launcher, this
// package's Serve, as the helper user before it drops to the server's user,
// and hands the server one end of a socket pair. For each run the server
// sends the tool's name, its arguments and environment, and four file
// descriptors (SCM_RIGHTS): a control socket and the child's stdin, stdout
// and stderr. The launcher starts the tool, kills it when the control
// socket closes (a cancelled run) and reports its exit status there. The
// launcher runs only the tools it was started with and passes only a few
// environment variables, so the server cannot make it run anything else.
// Without a launcher (a server that did not start as root, or no
// QINQIN_HELPER_AS) Run starts the tool itself, as before.
package helperproc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// maxMsg bounds one request or reply on the sockets.
const maxMsg = 64 * 1024

// allowedEnv are the environment variables a run may set.
var allowedEnv = map[string]bool{"OMP_THREAD_LIMIT": true, "TESSDATA_PREFIX": true}

var (
	mu       sync.Mutex
	launcher *os.File // the server's end of the launcher's socket; nil without one
	onStall  func()
)

// stallWait bounds the wait for the launcher's answer after a cancelled
// run (a test shortens it).
var stallWait = 30 * time.Second

// SetStalled names what happens when the launcher stops answering (a
// helper of its user may have stopped it, out of reach of its sweep): the
// server stops.
func SetStalled(f func()) {
	mu.Lock()
	defer mu.Unlock()
	onStall = f
}

func stalled() {
	mu.Lock()
	f := onStall
	mu.Unlock()
	if f != nil {
		f()
	}
}

// SetLauncher hands Run the server's end of a launcher's socket (nil: run
// the tools here).
func SetLauncher(f *os.File) {
	mu.Lock()
	defer mu.Unlock()
	launcher = f
}

// Enabled reports whether runs go through a launcher.
func Enabled() bool {
	mu.Lock()
	defer mu.Unlock()
	return launcher != nil
}

// Cmd is one run of a tool: what exec.Cmd would hold.
type Cmd struct {
	// Tool is the tool's name ("tesseract"), Path the binary when no
	// launcher runs it.
	Tool, Path string
	Args       []string
	Env        []string
	Stdin      io.Reader
	Stdout     io.Writer
	Stderr     io.Writer
	// WaitDelay bounds the wait for the output after the tool ended or the
	// run was cancelled.
	WaitDelay time.Duration
}

// ExitError is a run that ended with a non-zero status or a signal.
type ExitError struct{ Code int }

func (e *ExitError) Error() string { return fmt.Sprintf("exit status %d", e.Code) }

// Run runs c until it ends or ctx is done.
func Run(ctx context.Context, c Cmd) error {
	mu.Lock()
	sock := launcher
	mu.Unlock()
	if sock == nil {
		return runHere(ctx, c)
	}
	return runThrough(ctx, sock, c)
}

func runHere(ctx context.Context, c Cmd) error {
	cmd := exec.CommandContext(ctx, c.Path, c.Args...)
	cmd.Env = c.Env
	cmd.Stdin = c.Stdin
	cmd.Stdout = c.Stdout
	cmd.Stderr = c.Stderr
	cmd.WaitDelay = c.WaitDelay
	err := cmd.Run()
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return &ExitError{Code: exitErr.ExitCode()}
	}
	return err
}

type request struct {
	Tool string   `json:"tool"`
	Args []string `json:"args"`
	Env  []string `json:"env"`
}

type reply struct {
	Exit  *int   `json:"exit,omitempty"`
	Error string `json:"error,omitempty"`
}

// pipes are the child's stdio: theirs go to the launcher, ours stay here.
type pipes struct{ theirs, ours [3]*os.File }

func newPipes() (*pipes, error) {
	p := &pipes{}
	for i := range 3 {
		r, w, err := os.Pipe()
		if err != nil {
			p.closeAll()
			return nil, err
		}
		if i == 0 {
			p.theirs[i], p.ours[i] = r, w
		} else {
			p.theirs[i], p.ours[i] = w, r
		}
	}
	return p, nil
}

func (p *pipes) closeTheirs() {
	for _, f := range p.theirs {
		if f != nil {
			f.Close()
		}
	}
}

func (p *pipes) closeAll() {
	p.closeTheirs()
	for _, f := range p.ours {
		if f != nil {
			f.Close()
		}
	}
}

func runThrough(ctx context.Context, sock *os.File, c Cmd) error {
	fds, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_SEQPACKET|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return err
	}
	_ = unix.SetNonblock(fds[0], true)
	ctl := os.NewFile(uintptr(fds[0]), "helper control")
	ctlTheirs := os.NewFile(uintptr(fds[1]), "helper control (launcher)")
	defer ctl.Close()
	p, err := newPipes()
	if err != nil {
		ctlTheirs.Close()
		return err
	}
	defer p.closeAll()
	msg, err := json.Marshal(request{Tool: c.Tool, Args: c.Args, Env: c.Env})
	if err != nil {
		ctlTheirs.Close()
		return err
	}
	// One writer for both (as exec.Cmd does): one pipe, so that two copies
	// never write into it at once.
	shared := c.Stderr != nil && c.Stderr == c.Stdout
	errFd := int(p.theirs[2].Fd())
	if shared {
		errFd = int(p.theirs[1].Fd())
	}
	rights := unix.UnixRights(int(ctlTheirs.Fd()), int(p.theirs[0].Fd()), int(p.theirs[1].Fd()), errFd)
	err = send(ctx, sock, msg, rights)
	ctlTheirs.Close()
	p.closeTheirs()
	if err != nil {
		return fmt.Errorf("helper launcher: %w", err)
	}
	var wg sync.WaitGroup
	copyOut := func(dst io.Writer, src *os.File) {
		defer wg.Done()
		if dst == nil {
			dst = io.Discard
		}
		_, _ = io.Copy(dst, src)
		// After a failed write (output too large) keep draining, so the
		// child never blocks on a full pipe.
		_, _ = io.Copy(io.Discard, src)
	}
	wg.Add(2)
	go copyOut(c.Stdout, p.ours[1])
	if shared {
		go copyOut(nil, p.ours[2]) // unused: its write end is closed already
	} else {
		go copyOut(c.Stderr, p.ours[2])
	}
	go func() {
		if c.Stdin != nil {
			_, _ = io.Copy(p.ours[0], c.Stdin)
		}
		p.ours[0].Close()
	}()
	done := make(chan reply, 1)
	go func() {
		buf := make([]byte, maxMsg)
		n, err := ctl.Read(buf)
		var r reply
		if err != nil || n == 0 || json.Unmarshal(buf[:n], &r) != nil {
			r = reply{Error: "the helper launcher gave no answer"}
		}
		done <- r
	}()
	var r reply
	select {
	case r = <-done:
	case <-ctx.Done():
		// Shutting our side of the control socket makes the launcher kill
		// the tool's process group; it still answers once the tool is gone.
		// A launcher that does not (one stopped by a signal) is stalled.
		if raw, err := ctl.SyscallConn(); err == nil {
			_ = raw.Control(func(fd uintptr) { _ = unix.Shutdown(int(fd), unix.SHUT_WR) })
		}
		t := time.NewTimer(stallWait)
		select {
		case <-done:
		case <-t.C:
			stalled()
			ctl.Close()
			<-done
		}
		t.Stop()
		r = reply{Error: ctx.Err().Error()}
	}
	waitOutput(&wg, p, c.WaitDelay)
	switch {
	case ctx.Err() != nil:
		return ctx.Err()
	case r.Error != "":
		return errors.New("helper launcher: " + r.Error)
	case r.Exit == nil:
		return errors.New("helper launcher: no exit status")
	case *r.Exit != 0:
		return &ExitError{Code: *r.Exit}
	}
	return nil
}

// sendWait bounds a send to the launcher that its queue holds up (a
// launcher that stopped reading).
const sendWait = 5 * time.Second

// send writes one request to the launcher, giving up when ctx ends or after
// sendWait. It polls the descriptor itself (no deadline on the shared file,
// which another run's send would move).
func send(ctx context.Context, sock *os.File, msg, rights []byte) error {
	deadline := time.Now().Add(sendWait)
	raw, err := sock.SyscallConn()
	if err != nil {
		return err
	}
	var sendErr error
	err = raw.Control(func(fd uintptr) {
		for {
			sendErr = unix.Sendmsg(int(fd), msg, rights, nil, unix.MSG_DONTWAIT)
			if !errors.Is(sendErr, unix.EAGAIN) && !errors.Is(sendErr, unix.EINTR) {
				return
			}
			if ctx.Err() != nil {
				sendErr = ctx.Err()
				return
			}
			left := time.Until(deadline)
			if left <= 0 {
				sendErr = errors.New("the launcher takes no requests")
				stalled()
				return
			}
			wait := min(left, 100*time.Millisecond)
			_, _ = unix.Poll([]unix.PollFd{{Fd: int32(fd), Events: unix.POLLOUT}}, int(wait.Milliseconds())+1)
		}
	})
	if err != nil {
		return err
	}
	return sendErr
}

// waitOutput waits for the output copies; past delay (a grandchild that
// kept the pipes open) it closes our ends.
func waitOutput(wg *sync.WaitGroup, p *pipes, delay time.Duration) {
	finished := make(chan struct{})
	go func() {
		wg.Wait()
		close(finished)
	}()
	if delay <= 0 {
		delay = 2 * time.Second
	}
	t := time.NewTimer(delay)
	defer t.Stop()
	select {
	case <-finished:
	case <-t.C:
		p.ours[1].Close()
		p.ours[2].Close()
		<-finished
	}
}

// Options tune Serve.
type Options struct {
	// Sweep, for a launcher that has its user to itself (never in a test
	// or as root): whenever no run is active it kills every other process
	// of its user and reaps them (it is their subreaper), so a tool that
	// escaped its process group never outlives its run to watch later ones.
	Sweep bool
	// Ready writes Ready on sock once the setup is done, before the first
	// request is read.
	Ready bool
}

// Ready is what a launcher says once it serves.
const Ready = "ready"

// runs counts the active runs; the sweep holds it while it kills and reaps,
// so no run starts meanwhile.
type runs struct {
	mu     sync.Mutex
	active int
	sweep  bool
}

func (r *runs) begin() {
	r.mu.Lock()
	r.active++
	r.mu.Unlock()
}

func (r *runs) end() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.active--
	if r.active > 0 || !r.sweep {
		return
	}
	// Every process this user may signal but the launcher; then reap
	// what was reparented here (no run's child is left to wait for).
	_ = syscall.Kill(-1, syscall.SIGKILL)
	for {
		var ws syscall.WaitStatus
		if _, err := syscall.Wait4(-1, &ws, 0, nil); err != nil && !errors.Is(err, syscall.EINTR) {
			return // ECHILD: none left
		}
	}
}

// Serve is the launcher: it reads runs from sock (its fd 3) until the
// server closes it, starting only tools (name to path).
func Serve(sock *os.File, tools map[string]string, opt Options) error {
	active := &runs{sweep: opt.Sweep}
	if opt.Sweep {
		if err := unix.Prctl(unix.PR_SET_CHILD_SUBREAPER, 1, 0, 0, 0); err != nil {
			return err
		}
	}
	if opt.Ready {
		if _, err := sock.Write([]byte(Ready)); err != nil {
			return err
		}
	}
	buf := make([]byte, maxMsg)
	oob := make([]byte, unix.CmsgSpace(4*4))
	for {
		n, oobn, _, _, err := unix.Recvmsg(int(sock.Fd()), buf, oob, unix.MSG_CMSG_CLOEXEC)
		if errors.Is(err, unix.EINTR) {
			continue
		}
		if err != nil {
			return err
		}
		if n == 0 && oobn == 0 {
			return nil // the server is gone
		}
		files := receivedFiles(oob[:oobn])
		if len(files) != 4 {
			closeFiles(files)
			continue
		}
		var req request
		if err := json.Unmarshal(buf[:n], &req); err != nil {
			answer(files[0], reply{Error: "bad request"})
			closeFiles(files)
			continue
		}
		active.begin()
		go func() {
			defer active.end()
			start(req, tools, files)
		}()
	}
}

func receivedFiles(oob []byte) []*os.File {
	msgs, err := unix.ParseSocketControlMessage(oob)
	if err != nil {
		return nil
	}
	var files []*os.File
	for _, m := range msgs {
		fds, err := unix.ParseUnixRights(&m)
		if err != nil {
			continue
		}
		for _, fd := range fds {
			if len(files) == 0 {
				// The control socket: non-blocking, so that closing it
				// ends a read waiting on it.
				_ = unix.SetNonblock(fd, true)
			}
			files = append(files, os.NewFile(uintptr(fd), "helper fd"))
		}
	}
	return files
}

func closeFiles(files []*os.File) {
	for _, f := range files {
		f.Close()
	}
}

func answer(ctl *os.File, r reply) {
	b, err := json.Marshal(r)
	if err == nil {
		_, _ = ctl.Write(b)
	}
}

// start runs one request: files are the control socket, stdin, stdout and
// stderr.
func start(req request, tools map[string]string, files []*os.File) {
	ctl := files[0]
	defer closeFiles(files)
	path, ok := tools[req.Tool]
	if !ok {
		answer(ctl, reply{Error: "unknown tool"})
		return
	}
	var env []string
	for _, kv := range req.Env {
		k, _, _ := strings.Cut(kv, "=")
		if allowedEnv[k] {
			env = append(env, kv)
		}
	}
	cmd := exec.Command(path, req.Args...)
	cmd.Env = env
	cmd.Dir = "/"
	cmd.Stdin, cmd.Stdout, cmd.Stderr = files[1], files[2], files[3]
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		answer(ctl, reply{Error: "the tool could not start"})
		return
	}
	// Our copies of the stdio ends are the child's now.
	files[1].Close()
	files[2].Close()
	files[3].Close()
	exited := make(chan struct{})
	go func() {
		// A read returns when the server closes its end (a cancelled
		// run) or once we close ours after the tool ended.
		var b [1]byte
		_, _ = ctl.Read(b[:])
		select {
		case <-exited:
		default:
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
	}()
	err := cmd.Wait()
	close(exited)
	// Whatever the tool left in its process group goes with it.
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	code := 0
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		code = exitErr.ExitCode()
		if code < 0 {
			code = 128 + int(syscall.SIGKILL)
		}
	} else if err != nil {
		answer(ctl, reply{Error: "the tool failed"})
		return
	}
	answer(ctl, reply{Exit: &code})
}
