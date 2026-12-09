package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"time"
)

// DefaultORTDylib is where the sidecar loads ONNX Runtime from when the
// operator sets no ORT_DYLIB_PATH: Alpine's onnxruntime package.
const DefaultORTDylib = "/usr/lib/libonnxruntime.so.1"

// detectTimeout bounds `qinqin-speech --version`.
const detectTimeout = 10 * time.Second

// maxHelloBytes caps what --version may print.
const maxHelloBytes = 4096

// Status is what Detect found: whether the natural voice can be offered at
// all, and if not, why (shown on Server admin → Speech). It never holds a
// user's text.
type Status struct {
	Available bool
	// Reason says why the engine is not available ("" when it is).
	Reason string
	// Protocol, ORTVersion and JPreprocess are the hello answer's.
	Protocol    int
	ORTVersion  string
	JPreprocess string
}

// Env is the whole environment of the sidecar: ORT_DYLIB_PATH and nothing
// else. ortDylib "" is the default library.
func Env(ortDylib string) []string {
	if ortDylib == "" {
		ortDylib = DefaultORTDylib
	}
	return []string{"ORT_DYLIB_PATH=" + ortDylib}
}

// Detect runs `<path> --version` (10 s at most, the sidecar's environment)
// and reads its hello. A missing binary, a failed run, an answer that is not
// a hello, a protocol other than Protocol, or ONNX Runtime that did not load
// (ortVersion null) give Available false with the reason. It never fails the
// server.
func Detect(ctx context.Context, path, ortDylib string) Status {
	if path == "" {
		return Status{Reason: "no speech engine is configured (QINQIN_SPEECH_ENGINE is empty)"}
	}
	ctx, cancel := context.WithTimeout(ctx, detectTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "--version")
	cmd.Env = Env(ortDylib)
	cmd.WaitDelay = 2 * time.Second
	out := &capBuffer{max: maxHelloBytes}
	cmd.Stdout = out
	cmd.Stderr = &capBuffer{max: 0} // drained, never shown
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		switch {
		case errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist):
			return Status{Reason: fmt.Sprintf("the speech engine is not installed (%s not found)", path)}
		case ctx.Err() != nil:
			return Status{Reason: "the speech engine did not answer --version within 10 s"}
		case errors.As(err, &exitErr):
			return Status{Reason: fmt.Sprintf("the speech engine failed to start (exit status %d)", exitErr.ExitCode())}
		default:
			return Status{Reason: "the speech engine cannot be run: " + err.Error()}
		}
	}
	if out.truncated {
		return Status{Reason: "the speech engine's --version answer is too long"}
	}
	return parseHello(out.buf.Bytes())
}

// parseHello reads the hello line of --version.
func parseHello(line []byte) Status {
	line = bytes.TrimSpace(line)
	var a answer
	if len(line) == 0 || line[0] != '{' || json.Unmarshal(line, &a) != nil || a.Type != "hello" || a.Protocol == nil {
		return Status{Reason: "the speech engine's --version answer is not a hello"}
	}
	st := Status{Protocol: *a.Protocol, JPreprocess: a.JPreprocess}
	if *a.Protocol != Protocol {
		st.Reason = fmt.Sprintf("the speech engine speaks protocol %d; this server speaks protocol %d (install the engine of this release)", *a.Protocol, Protocol)
		return st
	}
	if a.ORTVersion == nil || *a.ORTVersion == "" {
		st.Reason = "the speech engine cannot load ONNX Runtime (check the onnxruntime package or ORT_DYLIB_PATH)"
		return st
	}
	st.ORTVersion = *a.ORTVersion
	st.Available = true
	return st
}
