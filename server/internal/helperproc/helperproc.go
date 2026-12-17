// Package helperproc runs the server's native helpers (Tesseract, the
// speech engine) as a
// second unprivileged user (#574): a code execution in a helper, which
// parses untrusted input, then lands as a user with no access to the data
// directory or the server's process.
//
// The root entry step (cmd/qinqin, runas.go) starts a launcher, this
// package's Serve, as the helper user before it drops to the server's user,
// and hands the server one end of a socket pair. For each run the server
// sends the tool's name, its arguments and environment, and its file
// descriptors (SCM_RIGHTS): a control socket, the child's stdin, stdout and
// stderr, and up to maxExtraFiles more (the child's fd 3 on: the speech
// engine's pack files, which the helper user could not open). The launcher
// starts the tool, kills it when the control socket closes (a cancelled
// run) and reports its exit status there. The launcher runs only the tools
// it was started with and passes only a few environment variables, so the
// server cannot make it run anything else. A tool the launcher was not
// started with (none: a server that did not start as root, or no
// QINQIN_HELPER_AS) runs here, as before.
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

// maxExtraFiles bounds the files a run passes beyond its stdio.
const maxExtraFiles = 8

// allowedEnv are the environment variables a run may set.
var allowedEnv = map[string]bool{"OMP_THREAD_LIMIT": true, "TESSDATA_PREFIX": true}

var (
	mu       sync.Mutex
	launcher *os.File        // the server's end of the launcher's socket; nil without one
	launched map[string]bool // the tools the launcher runs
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

// SetLauncher hands Run and Start the server's end of a launcher's socket
// and the tools it runs (nil: run every tool here).
func SetLauncher(f *os.File, tools ...string) {
	mu.Lock()
	defer mu.Unlock()
	launcher = f
	launched = map[string]bool{}
	for _, t := range tools {
		launched[t] = true
	}
}

// Enabled reports whether runs go through a launcher.
func Enabled() bool {
	mu.Lock()
	defer mu.Unlock()
	return launcher != nil
}

// Through reports whether tool runs through the launcher, as its user.
func Through(tool string) bool { return launcherFor(tool) != nil }

// launcherFor is the launcher's socket when it runs tool (nil: run it here).
func launcherFor(tool string) *os.File {
	mu.Lock()
	defer mu.Unlock()
	if launcher == nil || !launched[tool] {
		return nil
	}
	return launcher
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
	// ExtraFiles are the tool's fd 3 on (at most maxExtraFiles).
	ExtraFiles []*os.File
	// WaitDelay bounds the wait for the output after the tool ended or the
	// run was cancelled.
	WaitDelay time.Duration
}

// ExitError is a run that ended with a non-zero status or a signal.
type ExitError struct{ Code int }

// Error is "exit status" and the code, as os/exec writes it.
func (e *ExitError) Error() string { return fmt.Sprintf("exit status %d", e.Code) }

// Run runs c until it ends or ctx is done.
func Run(ctx context.Context, c Cmd) error {
	if len(c.ExtraFiles) > maxExtraFiles {
		return errors.New("helperproc: too many extra files")
	}
	sock := launcherFor(c.Tool)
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
	cmd.ExtraFiles = c.ExtraFiles
	cmd.WaitDelay = c.WaitDelay
	return exitError(cmd.Run())
}

// exitError is err with an *exec.ExitError as an *ExitError.
func exitError(err error) error {
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return &ExitError{Code: exitErr.ExitCode()}
	}
	return err
}

// Process is a tool that Start started: one that runs beside the server
// (the speech engine) until it ends or is killed.
type Process struct {
	done chan struct{}
	err  error // set before done closes
	kill func()
	pid  int // 0 through the launcher
}

// Pid is the tool's process id when it runs here (0 through the launcher).
func (p *Process) Pid() int { return p.pid }

// Done is closed once the tool has ended and its stderr is copied.
func (p *Process) Done() <-chan struct{} { return p.done }

// Wait waits for the tool's end: nil, an *ExitError or why it could not be
// told.
func (p *Process) Wait() error {
	<-p.done
	return p.err
}

// Kill ends the tool (SIGKILL). It returns at once; Done says when it is
// gone. Safe to call more than once and after the end.
func (p *Process) Kill() { p.kill() }

// Start starts c and returns once it runs. Its Stdin and Stdout must be
// *os.File: the tool gets them as they are, so the caller reads and writes
// them with deadlines; Stderr is copied (until WaitDelay after the end).
func Start(c Cmd) (*Process, error) {
	in, okIn := c.Stdin.(*os.File)
	out, okOut := c.Stdout.(*os.File)
	if !okIn || !okOut || in == nil || out == nil {
		return nil, errors.New("helperproc: Start takes files for stdin and stdout")
	}
	if len(c.ExtraFiles) > maxExtraFiles {
		return nil, errors.New("helperproc: too many extra files")
	}
	sock := launcherFor(c.Tool)
	if sock == nil {
		return startHere(c)
	}
	errR, errW, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	copied := make(chan struct{})
	p, err := spawn(context.Background(), sock, c, [3]*os.File{in, out, errW}, func() {
		waitCopy(copied, errR, c.WaitDelay)
	})
	errW.Close()
	if err != nil {
		errR.Close()
		return nil, err
	}
	go func() {
		defer close(copied)
		dst := c.Stderr
		if dst == nil {
			dst = io.Discard
		}
		_, _ = io.Copy(dst, errR)
		_, _ = io.Copy(io.Discard, errR)
	}()
	return p, nil
}

// waitCopy waits for a copy to finish; past delay (a grandchild that kept
// the pipe open) it closes the pipe's read end. Either way the end is
// closed once it returns.
func waitCopy(copied <-chan struct{}, r *os.File, delay time.Duration) {
	if delay <= 0 {
		delay = 2 * time.Second
	}
	t := time.NewTimer(delay)
	defer t.Stop()
	select {
	case <-copied:
	case <-t.C:
		r.Close()
		<-copied
	}
	r.Close()
}

func startHere(c Cmd) (*Process, error) {
	cmd := exec.Command(c.Path, c.Args...)
	cmd.Env = c.Env
	cmd.Dir = "/"
	cmd.Stdin = c.Stdin
	cmd.Stdout = c.Stdout
	cmd.Stderr = c.Stderr
	cmd.ExtraFiles = c.ExtraFiles
	cmd.WaitDelay = c.WaitDelay
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	p := &Process{done: make(chan struct{}), pid: cmd.Process.Pid}
	p.kill = func() { _ = cmd.Process.Kill() }
	go func() {
		p.err = exitError(cmd.Wait())
		close(p.done)
	}()
	return p, nil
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
	p, err := newPipes()
	if err != nil {
		return err
	}
	defer p.closeAll()
	// One writer for both (as exec.Cmd does): one pipe, so that two copies
	// never write into it at once.
	shared := c.Stderr != nil && c.Stderr == c.Stdout
	errEnd := p.theirs[2]
	if shared {
		errEnd = p.theirs[1]
	}
	proc, err := spawn(ctx, sock, c, [3]*os.File{p.theirs[0], p.theirs[1], errEnd}, nil)
	p.closeTheirs()
	if err != nil {
		return err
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
	select {
	case <-proc.Done():
	case <-ctx.Done():
		proc.Kill()
		<-proc.Done()
	}
	waitOutput(&wg, p, c.WaitDelay)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return proc.err
}

// spawn hands one run to the launcher: the tool's stdin, stdout and stderr
// (the launcher gets copies; the caller closes its own) and its extra
// files. The Process ends with the launcher's answer; after a Kill a
// launcher that does not answer within stallWait is stalled. after, when
// set, runs before Done closes.
func spawn(ctx context.Context, sock *os.File, c Cmd, stdio [3]*os.File, after func()) (*Process, error) {
	fds, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_SEQPACKET|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	_ = unix.SetNonblock(fds[0], true)
	ctl := os.NewFile(uintptr(fds[0]), "helper control")
	ctlTheirs := os.NewFile(uintptr(fds[1]), "helper control (launcher)")
	msg, err := json.Marshal(request{Tool: c.Tool, Args: c.Args, Env: c.Env})
	if err != nil {
		ctl.Close()
		ctlTheirs.Close()
		return nil, err
	}
	pass := []int{int(ctlTheirs.Fd())}
	for _, f := range stdio {
		pass = append(pass, int(f.Fd()))
	}
	for _, f := range c.ExtraFiles {
		pass = append(pass, int(f.Fd()))
	}
	err = send(ctx, sock, msg, unix.UnixRights(pass...))
	ctlTheirs.Close()
	if err != nil {
		ctl.Close()
		return nil, fmt.Errorf("helper launcher: %w", err)
	}
	replies := make(chan reply, 1)
	go func() {
		buf := make([]byte, maxMsg)
		n, err := ctl.Read(buf)
		var r reply
		if err != nil || n == 0 || json.Unmarshal(buf[:n], &r) != nil {
			r = reply{Error: "the helper launcher gave no answer"}
		}
		replies <- r
	}()
	killed := make(chan struct{})
	var once sync.Once
	p := &Process{done: make(chan struct{})}
	p.kill = func() {
		once.Do(func() {
			// Shutting our side of the control socket makes the launcher
			// kill the tool's process group; it still answers once the
			// tool is gone.
			if raw, err := ctl.SyscallConn(); err == nil {
				_ = raw.Control(func(fd uintptr) { _ = unix.Shutdown(int(fd), unix.SHUT_WR) })
			}
			close(killed)
		})
	}
	go func() {
		var r reply
		select {
		case r = <-replies:
		case <-killed:
			// A launcher that does not answer (one stopped by a signal) is
			// stalled.
			t := time.NewTimer(stallWait)
			select {
			case r = <-replies:
			case <-t.C:
				stalled()
				ctl.Close()
				r = <-replies
			}
			t.Stop()
		}
		ctl.Close()
		if after != nil {
			after()
		}
		p.err = r.err()
		close(p.done)
	}()
	return p, nil
}

// err is what the answer says of the run.
func (r reply) err() error {
	switch {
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
	// or as root): whenever a run ends it kills every other process of its
	// user outside the active runs' process groups and reaps them (it is
	// their subreaper), so a tool that escaped its process group never
	// outlives its run to watch later ones.
	Sweep bool
	// Ready writes Ready on sock once the setup is done, before the first
	// request is read.
	Ready bool
	// Env is what a tool's environment always holds ("KEY=value", by tool
	// name), set when the launcher started: it replaces a request's value
	// (the speech engine's ORT_DYLIB_PATH, a library it loads, so that the
	// server cannot pick another).
	Env map[string][]string
}

// Ready is what a launcher says once it serves.
const Ready = "ready"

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
	oob := make([]byte, unix.CmsgSpace(4*(4+maxExtraFiles)))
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
		if len(files) < 4 || len(files) > 4+maxExtraFiles {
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
			defer closeFiles(files)
			r, group := start(req, tools, opt.Env[req.Tool], files, active)
			// The sweep comes before the answer: the server's next run
			// starts only once nothing this one left outside its process
			// group is left.
			active.end(group)
			answer(files[0], r)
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

// start runs one request until the tool ends and returns the answer and
// the tool's process group (0 when it did not start): files are the
// control socket, stdin, stdout, stderr and the tool's extra files (its fd
// 3 on).
func start(req request, tools map[string]string, pinned []string, files []*os.File, active *runs) (reply, int) {
	ctl := files[0]
	path, ok := tools[req.Tool]
	if !ok {
		return reply{Error: "unknown tool"}, 0
	}
	env := append([]string(nil), pinned...)
	fixed := map[string]bool{}
	for _, kv := range pinned {
		k, _, _ := strings.Cut(kv, "=")
		fixed[k] = true
	}
	for _, kv := range req.Env {
		k, _, _ := strings.Cut(kv, "=")
		if allowedEnv[k] && !fixed[k] {
			env = append(env, kv)
		}
	}
	cmd := exec.Command(path, req.Args...)
	cmd.Env = env
	cmd.Dir = "/"
	cmd.Stdin, cmd.Stdout, cmd.Stderr = files[1], files[2], files[3]
	cmd.ExtraFiles = files[4:]
	// A session of its own (its process group too): a process of another
	// run cannot join its group (setpgid works only within a session) to
	// hide from the sweep.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := active.launch(cmd); err != nil {
		return reply{Error: "the tool could not start"}, 0
	}
	// Our copies of the stdio ends and the extra files are the child's now.
	closeFiles(files[1:])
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
		return reply{Error: "the tool failed"}, cmd.Process.Pid
	}
	return reply{Exit: &code}, cmd.Process.Pid
}
