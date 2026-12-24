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

	"qinqin/internal/helperproc"
)

// Tool is the sidecar's name for the helper launcher (cmd/qinqin, #622).
const Tool = "qinqin-speech"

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
	// Reason says why the engine is not available ("" when it is), in a
	// sentence for the server log.
	Reason string
	// Code is Reason's code on Server admin → Speech (fetch.json, speech:
	// engine.reason): ReasonMissing, ReasonFailed or ReasonProtocol; ""
	// when the engine is available.
	Code string
	// Protocol, ORTVersion and JPreprocess are the hello answer's.
	Protocol    int
	ORTVersion  string
	JPreprocess string
	// Espeak is the hello answer's espeak-ng version, "" when the engine
	// cannot load espeak-ng: then no Piper voice is offered (Kokoro still
	// is).
	Espeak string
}

// Piper reports whether the engine can serve Piper voices (espeak-ng
// loaded).
func (st Status) Piper() bool { return st.Available && st.Espeak != "" }

// The codes of an unavailable engine (Status.Code).
const (
	// ReasonMissing: no engine is configured, or the binary is not there (a
	// build without the engine).
	ReasonMissing = "missing"
	// ReasonFailed: the engine is there but gave no usable hello (it failed,
	// hung, printed something else, or cannot load ONNX Runtime).
	ReasonFailed = "failed"
	// ReasonProtocol: the engine speaks another protocol than this server.
	ReasonProtocol = "protocol"
)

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
		return Status{Code: ReasonMissing, Reason: "no speech engine is configured (QINQIN_SPEECH_ENGINE is empty)"}
	}
	ctx, cancel := context.WithTimeout(ctx, detectTimeout)
	defer cancel()
	out := &capBuffer{max: maxHelloBytes}
	err := helperproc.Run(ctx, helperproc.Cmd{Tool: Tool, Path: path, Args: []string{"--version"}, Env: Env(ortDylib),
		Stdout: out, Stderr: &capBuffer{max: 0}, // drained, never shown
		WaitDelay: 2 * time.Second})
	if err != nil {
		var exitErr *helperproc.ExitError
		switch {
		case errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist):
			return Status{Code: ReasonMissing, Reason: fmt.Sprintf("the speech engine is not installed (%s not found)", path)}
		case ctx.Err() != nil:
			return Status{Code: ReasonFailed, Reason: "the speech engine did not answer --version within 10 s"}
		case errors.As(err, &exitErr):
			return Status{Code: ReasonFailed, Reason: fmt.Sprintf("the speech engine failed to start (exit status %d)", exitErr.Code)}
		default:
			return Status{Code: ReasonFailed, Reason: "the speech engine cannot be run: " + err.Error()}
		}
	}
	if out.truncated {
		return Status{Code: ReasonFailed, Reason: "the speech engine's --version answer is too long"}
	}
	return parseHello(out.buf.Bytes())
}

// parseHello reads the hello line of --version.
func parseHello(line []byte) Status {
	line = bytes.TrimSpace(line)
	var a answer
	if len(line) == 0 || line[0] != '{' || json.Unmarshal(line, &a) != nil || a.Type != "hello" || a.Protocol == nil {
		return Status{Code: ReasonFailed, Reason: "the speech engine's --version answer is not a hello"}
	}
	st := Status{Protocol: *a.Protocol, JPreprocess: a.JPreprocess}
	if *a.Protocol != Protocol {
		st.Code = ReasonProtocol
		st.Reason = fmt.Sprintf("the speech engine speaks protocol %d; this server speaks protocol %d (install the engine of this release)", *a.Protocol, Protocol)
		return st
	}
	if a.ORTVersion == nil || *a.ORTVersion == "" {
		st.Code = ReasonFailed
		st.Reason = "the speech engine cannot load ONNX Runtime (check the onnxruntime package or ORT_DYLIB_PATH)"
		return st
	}
	st.ORTVersion = *a.ORTVersion
	if a.Espeak != nil {
		st.Espeak = *a.Espeak
	}
	st.Available = true
	return st
}
