package engine

import (
	"bufio"
	"bytes"
	"errors"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"
)

// waitDelay is how long Wait waits for the stderr copy after the sidecar
// exited (cmd.WaitDelay), and how long a stop waits for the sidecar to exit
// after its stdin closed before killing it.
const waitDelay = 2 * time.Second

// maxStderrBytes caps what is kept of the sidecar's stderr. It is never
// logged or shown: only its line count is.
const maxStderrBytes = 16 * 1024

// capBuffer keeps the first max bytes written to it and counts every byte
// and line, so a chatty child can never grow the server's memory.
type capBuffer struct {
	mu        sync.Mutex
	max       int
	buf       bytes.Buffer
	bytes     int64
	lines     int64
	truncated bool
}

func (c *capBuffer) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.bytes += int64(len(p))
	c.lines += int64(bytes.Count(p, []byte{'\n'}))
	if room := c.max - c.buf.Len(); room > 0 {
		if len(p) > room {
			c.buf.Write(p[:room])
			c.truncated = true
		} else {
			c.buf.Write(p)
		}
	} else if len(p) > 0 {
		c.truncated = true
	}
	return len(p), nil
}

// counts returns the bytes and lines written so far.
func (c *capBuffer) counts() (int64, int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.bytes, c.lines
}

// proc is one running sidecar. Its stdin and stdout are pipes the server
// owns (not exec's copies), so a kill can interrupt a blocked read or write
// at once with a deadline.
type proc struct {
	cmd    *exec.Cmd
	in     *os.File // the write end of the sidecar's stdin
	outR   *os.File // the read end of its stdout
	out    *bufio.Reader
	stderr *capBuffer
	done   chan struct{} // closed once the sidecar is reaped
	// killed and timedOut say why it ended, for the error and the log line.
	killed   atomic.Bool
	timedOut atomic.Bool
	close    sync.Once
}

// startProc starts the sidecar at path with only ORT_DYLIB_PATH in its
// environment, in the root directory, with no arguments.
func startProc(path, ortDylib string) (*proc, error) {
	inR, inW, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	outR, outW, err := os.Pipe()
	if err != nil {
		inR.Close()
		inW.Close()
		return nil, err
	}
	p := &proc{in: inW, outR: outR, out: bufio.NewReaderSize(outR, 64*1024), stderr: &capBuffer{max: maxStderrBytes}, done: make(chan struct{})}
	cmd := exec.Command(path)
	cmd.Env = Env(ortDylib)
	cmd.Dir = "/"
	cmd.Stdin = inR
	cmd.Stdout = outW
	cmd.Stderr = p.stderr
	cmd.WaitDelay = waitDelay
	p.cmd = cmd
	err = cmd.Start()
	// The child holds its own copies of these ends now.
	inR.Close()
	outW.Close()
	if err != nil {
		inW.Close()
		outR.Close()
		return nil, err
	}
	go func() {
		_ = cmd.Wait()
		close(p.done)
	}()
	return p, nil
}

// exited reports whether the sidecar has been reaped.
func (p *proc) exited() bool {
	select {
	case <-p.done:
		return true
	default:
		return false
	}
}

// kill ends the sidecar at once (SIGKILL) and interrupts a read or write
// that waits on it. Safe to call more than once and from any goroutine.
func (p *proc) kill() {
	p.killed.Store(true)
	if p.cmd.Process != nil {
		_ = p.cmd.Process.Kill()
	}
	now := time.Now()
	_ = p.outR.SetReadDeadline(now)
	_ = p.in.SetWriteDeadline(now)
}

// closeFiles closes the server's pipe ends once the sidecar is gone.
func (p *proc) closeFiles() {
	p.close.Do(func() {
		p.in.Close()
		p.outR.Close()
	})
}

// reap waits for the sidecar to be reaped and closes the pipes.
func (p *proc) reap() {
	<-p.done
	p.closeFiles()
}

// roundTrip writes one request and reads its answer. timeout bounds both:
// after it the sidecar is killed and the call fails with errTimeout. Any
// failure to write or read (a crash, a kill, a protocol violation) leaves
// the stream unusable; the caller kills and reaps the sidecar.
func (p *proc) roundTrip(req any, timeout time.Duration) (answer, []byte, error) {
	timer := time.AfterFunc(timeout, func() {
		p.timedOut.Store(true)
		p.kill()
	})
	defer timer.Stop()
	if err := writeFrame(p.in, req); err != nil {
		return answer{}, nil, p.failure(err)
	}
	a, payload, err := readFrame(p.out)
	if err != nil {
		return answer{}, nil, p.failure(err)
	}
	return a, payload, nil
}

// errTimeout is a request the sidecar did not answer in time.
var errTimeout = errors.New("speech engine: timed out")

// failure names what ended a round trip: the timeout, a kill, a protocol
// violation or the sidecar's end (a crash).
func (p *proc) failure(err error) error {
	switch {
	case p.timedOut.Load():
		return errTimeout
	case errors.Is(err, errProtocol):
		return err
	case p.killed.Load():
		return errKilled
	default:
		// End of output, a closed or broken pipe: the sidecar went away.
		return errCrashed
	}
}

var (
	errKilled  = errors.New("speech engine: stopped")
	errCrashed = errors.New("speech engine: the process ended")
)

// stop ends an idle sidecar politely: unload (bounded by timeout), then
// close its stdin (end of input: it exits 0), wait up to waitDelay, and kill
// it if it is still there. It returns once the sidecar is reaped.
func (p *proc) stop(timeout time.Duration) {
	if !p.exited() {
		if a, _, err := p.roundTrip(helloOrUnload("unload"), timeout); err != nil || a.Type != "unloaded" {
			p.kill()
		}
	}
	_ = p.in.Close()
	t := time.NewTimer(waitDelay)
	defer t.Stop()
	select {
	case <-p.done:
	case <-t.C:
		p.kill()
	}
	p.reap()
}

// helloOrUnload is a request with only a type.
func helloOrUnload(kind string) helloRequest { return helloRequest{Type: kind} }

// exitCode is the sidecar's exit status once reaped (-1 when it was
// killed by a signal or is still running).
func (p *proc) exitCode() int {
	if !p.exited() || p.cmd.ProcessState == nil {
		return -1
	}
	return p.cmd.ProcessState.ExitCode()
}
