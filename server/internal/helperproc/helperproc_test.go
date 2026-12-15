package helperproc

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// withLauncher runs Serve in this process on one end of a socket pair and
// hands Run the other, as the root entry step does across users. Runs of
// the tools in names, and of those in routed, go through it.
func withLauncher(t *testing.T, names map[string]string, routed ...string) {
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
	for name := range names {
		routed = append(routed, name)
	}
	SetLauncher(ours, routed...)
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
	withLauncher(t, map[string]string{"cat": "/bin/cat"}, "sh")
	err := Run(context.Background(), Cmd{Tool: "sh", Path: "/bin/sh", Args: []string{"-c", "true"}})
	if err == nil || !strings.Contains(err.Error(), "unknown tool") {
		t.Fatalf("an unknown tool ran: %v", err)
	}
}

// A tool the launcher was not started with runs here (the server keeps a
// tool its helper user cannot run).
func TestOtherToolsRunHere(t *testing.T) {
	withLauncher(t, map[string]string{"cat": "/bin/cat"})
	if !Through("cat") || Through("sh") {
		t.Fatalf("cat through the launcher %v, sh %v", Through("cat"), Through("sh"))
	}
	var out bytes.Buffer
	err := Run(context.Background(), Cmd{Tool: "sh", Path: "/bin/sh", Args: []string{"-c", "echo here"}, Stdout: &out})
	if err != nil || out.String() != "here\n" {
		t.Fatalf("sh: %v %q", err, out.String())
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
	SetLauncher(ours, "sh")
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

// startScript starts sh with script, with pipes for stdin and stdout and
// one extra file (fd 3) holding "pack", and returns the process, the
// server's ends and its stderr.
func startScript(t *testing.T, script string) (*Process, *os.File, *os.File, *bytes.Buffer) {
	t.Helper()
	inR, inW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	outR, outW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	extra := filepath.Join(t.TempDir(), "model")
	if err := os.WriteFile(extra, []byte("pack"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(extra)
	if err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	p, err := Start(Cmd{Tool: "sh", Path: "/bin/sh", Args: []string{"-c", script}, Stdin: inR, Stdout: outW, Stderr: &stderr,
		ExtraFiles: []*os.File{f}, WaitDelay: time.Second})
	// The tool holds its own copies now.
	inR.Close()
	outW.Close()
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		p.Kill()
		<-p.Done()
		inW.Close()
		outR.Close()
	})
	return p, inW, outR, &stderr
}

// Start hands the tool its stdin and stdout as they are and its extra
// files from fd 3 on, here and through the launcher; it runs until its
// input ends.
func TestStart(t *testing.T) {
	for _, through := range []bool{false, true} {
		if through {
			withLauncher(t, map[string]string{"sh": "/bin/sh"})
		}
		p, in, out, stderr := startScript(t, `cat <&3; echo; read line; echo "got $line"; echo oops >&2; exit 4`)
		if _, err := in.Write([]byte("request\n")); err != nil {
			t.Fatal(err)
		}
		in.Close()
		b, err := io.ReadAll(out)
		if err != nil || string(b) != "pack\ngot request\n" {
			t.Fatalf("through %v: %v %q", through, err, b)
		}
		var exitErr *ExitError
		if err := p.Wait(); !errors.As(err, &exitErr) || exitErr.Code != 4 {
			t.Fatalf("through %v: exit %v", through, err)
		}
		if stderr.String() != "oops\n" {
			t.Fatalf("through %v: stderr %q", through, stderr.String())
		}
	}
}

// Kill ends a started tool, here and through the launcher.
func TestStartKill(t *testing.T) {
	for _, through := range []bool{false, true} {
		if through {
			withLauncher(t, map[string]string{"sh": "/bin/sh"})
			SetStalled(func() { t.Error("a healthy launcher was reported stalled") })
		}
		p, _, out, _ := startScript(t, `echo up; exec sleep 600`)
		up := make([]byte, 3)
		if _, err := io.ReadFull(out, up); err != nil {
			t.Fatalf("through %v: the tool did not start: %v", through, err)
		}
		p.Kill()
		p.Kill()
		if err := p.Wait(); err == nil {
			t.Fatalf("through %v: a killed tool ended well", through)
		}
		SetStalled(nil)
	}
}

func TestStartTakesFiles(t *testing.T) {
	if _, err := Start(Cmd{Tool: "sh", Path: "/bin/sh", Stdin: strings.NewReader(""), Stdout: io.Discard}); err == nil {
		t.Fatal("Start took a reader")
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	if _, err := Start(Cmd{Tool: "sh", Path: "/bin/sh", Stdin: r, Stdout: w, ExtraFiles: make([]*os.File, maxExtraFiles+1)}); err == nil {
		t.Fatal("Start took more extra files than a launcher receives")
	}
}

// A tool runs in a session of its own (pid = session = group), so that a
// process of another run cannot join its group to hide from the sweep.
func TestToolsRunInASessionOfTheirOwn(t *testing.T) {
	withLauncher(t, map[string]string{"sh": "/bin/sh"})
	var out bytes.Buffer
	// pid (comm) state ppid pgrp session: the shell's own line.
	err := Run(context.Background(), Cmd{Tool: "sh", Args: []string{"-c", `read -r line < /proc/self/stat; echo "$$ ${line##*) }"`}, Stdout: &out})
	if err != nil {
		t.Fatal(err)
	}
	f := strings.Fields(out.String())
	if len(f) < 5 || f[3] != f[0] || f[4] != f[0] {
		t.Fatalf("pid, state, ppid, group, session: %q", out.String())
	}
}

// The launcher's own environment for a tool replaces the request's.
func TestPinnedEnvironment(t *testing.T) {
	fds, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_SEQPACKET|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := unix.SetNonblock(fds[0], true); err != nil {
		t.Fatal(err)
	}
	ours := os.NewFile(uintptr(fds[0]), "server")
	theirs := os.NewFile(uintptr(fds[1]), "launcher")
	served := make(chan error, 1)
	go func() {
		served <- Serve(theirs, map[string]string{"sh": "/bin/sh"}, Options{Env: map[string][]string{"sh": {"TESSDATA_PREFIX=/pinned"}}})
	}()
	SetLauncher(ours, "sh")
	defer func() {
		SetLauncher(nil)
		ours.Close()
		<-served
		theirs.Close()
	}()
	var out bytes.Buffer
	err = Run(context.Background(), Cmd{Tool: "sh", Args: []string{"-c", `echo "$TESSDATA_PREFIX $ORT_DYLIB_PATH"`},
		Env: []string{"TESSDATA_PREFIX=/chosen", "ORT_DYLIB_PATH=/tmp/evil.so"}, Stdout: &out})
	if err != nil || strings.TrimSpace(out.String()) != "/pinned" {
		t.Fatalf("%v %q", err, out.String())
	}
}
