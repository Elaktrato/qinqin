package helperproc

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// withLauncher runs Serve in this process on one end of a socket pair and
// hands Run the other, as the root entry step does across users.
func withLauncher(t *testing.T, names map[string]string) {
	t.Helper()
	fds, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_SEQPACKET|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	// Pollable, as the server's end is: sends go through the deadline path.
	if err := unix.SetNonblock(fds[0], true); err != nil {
		t.Fatal(err)
	}
	ours := os.NewFile(uintptr(fds[0]), "server")
	theirs := os.NewFile(uintptr(fds[1]), "launcher")
	served := make(chan error, 1)
	go func() { served <- Serve(theirs, names, Options{}) }()
	SetLauncher(ours)
	t.Cleanup(func() {
		SetLauncher(nil)
		ours.Close()
		if err := <-served; err != nil {
			t.Errorf("Serve: %v", err)
		}
		theirs.Close()
	})
}

func TestRunThroughTheLauncher(t *testing.T) {
	withLauncher(t, map[string]string{"cat": "/bin/cat", "sh": "/bin/sh"})
	if !Enabled() {
		t.Fatal("no launcher")
	}
	var out bytes.Buffer
	err := Run(context.Background(), Cmd{Tool: "cat", Stdin: strings.NewReader("photo bytes"), Stdout: &out})
	if err != nil || out.String() != "photo bytes" {
		t.Fatalf("cat: %v %q", err, out.String())
	}

	// One writer for stdout and stderr gets both, whole.
	out.Reset()
	err = Run(context.Background(), Cmd{Tool: "sh", Args: []string{"-c", "echo out; echo err >&2; echo out2"}, Stdout: &out, Stderr: &out})
	if err != nil || out.String() != "out\nerr\nout2\n" {
		t.Fatalf("shared writer: %v %q", err, out.String())
	}

	out.Reset()
	err = Run(context.Background(), Cmd{Tool: "sh", Args: []string{"-c", `echo "$OMP_THREAD_LIMIT $LD_PRELOAD $PWD"; exit 3`},
		Env: []string{"OMP_THREAD_LIMIT=1", "LD_PRELOAD=/tmp/evil.so"}, Stdout: &out})
	var exitErr *ExitError
	if !errors.As(err, &exitErr) || exitErr.Code != 3 {
		t.Fatalf("exit status: %v", err)
	}
	if got := strings.TrimSpace(out.String()); got != "1  /" {
		t.Fatalf("the tool saw %q: only the allowed variables, in /", got)
	}
}

func TestLauncherRefusesOtherTools(t *testing.T) {
	withLauncher(t, map[string]string{"cat": "/bin/cat"})
	err := Run(context.Background(), Cmd{Tool: "sh", Path: "/bin/sh", Args: []string{"-c", "true"}})
	if err == nil || !strings.Contains(err.Error(), "unknown tool") {
		t.Fatalf("an unknown tool ran: %v", err)
	}
}

// cancelOnRead cancels the run once Run starts feeding the tool's stdin,
// which it does after the launcher got the request.
type cancelOnRead struct{ cancel context.CancelFunc }

func (c cancelOnRead) Read([]byte) (int, error) {
	c.cancel()
	return 0, io.EOF
}

func TestCancelKillsTheTool(t *testing.T) {
	withLauncher(t, map[string]string{"sh": "/bin/sh"})
	// A healthy launcher answers once it killed the tool.
	SetStalled(func() { t.Error("a healthy launcher was reported stalled") })
	defer SetStalled(nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	err := Run(ctx, Cmd{Tool: "sh", Args: []string{"-c", "sleep 600 & wait"}, Stdin: cancelOnRead{cancel}})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("a cancelled run: %v", err)
	}
}

func TestRunHereWithoutALauncher(t *testing.T) {
	SetLauncher(nil)
	var out bytes.Buffer
	err := Run(context.Background(), Cmd{Tool: "cat", Path: "/bin/cat", Stdin: strings.NewReader("x"), Stdout: &out})
	if err != nil || out.String() != "x" {
		t.Fatalf("%v %q", err, out.String())
	}
	err = Run(context.Background(), Cmd{Tool: "sh", Path: "/bin/sh", Args: []string{"-c", "exit 2"}})
	var exitErr *ExitError
	if !errors.As(err, &exitErr) || exitErr.Code != 2 {
		t.Fatalf("exit status: %v", err)
	}
}

// TestStalledLauncherIsReported: a launcher that takes a request and then
// never answers, even once the run is cancelled (one stopped by a signal),
// is reported, so that the server stops.
func TestStalledLauncherIsReported(t *testing.T) {
	fds, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_SEQPACKET|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := unix.SetNonblock(fds[0], true); err != nil {
		t.Fatal(err)
	}
	ours := os.NewFile(uintptr(fds[0]), "server")
	silent := os.NewFile(uintptr(fds[1]), "a launcher that never answers")
	defer ours.Close()
	defer silent.Close()
	reported := make(chan struct{}, 1)
	SetLauncher(ours)
	SetStalled(func() { reported <- struct{}{} })
	saved := stallWait
	stallWait = time.Millisecond
	defer func() {
		SetLauncher(nil)
		SetStalled(nil)
		stallWait = saved
	}()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	err = Run(ctx, Cmd{Tool: "sh", Stdin: cancelOnRead{cancel}, WaitDelay: time.Millisecond})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("a cancelled run: %v", err)
	}
	select {
	case <-reported:
	default:
		t.Fatal("a launcher that never answered was not reported")
	}
}
