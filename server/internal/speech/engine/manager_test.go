package engine

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"qinqin/internal/pack"
)

// fakeBin is the test-only sidecar server/cmd/qinqin-speech-fake, built
// once by TestMain.
var fakeBin string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "qinqin-speech-fake-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fakeBin = filepath.Join(dir, "qinqin-speech-fake")
	build := exec.Command("go", "build", "-o", fakeBin, "qinqin/cmd/qinqin-speech-fake")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "build the fake speech engine: %v\n%s", err, out)
		os.RemoveAll(dir)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// fake links the fake engine under a new name with flags in its .flags
// file (the manager starts the sidecar without arguments, and a shell
// wrapper would add to its environment) and returns its path.
func fake(t *testing.T, flags ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "qinqin-speech")
	if err := os.Symlink(fakeBin, path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path+".flags", []byte(strings.Join(flags, "\n")), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// testPack makes a pack directory with the files a load names.
func testPack(t *testing.T, withDict bool) Pack {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"model.onnx", "f.bin", "m.bin"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	pk := Pack{Dir: dir, Model: "model.onnx", Female: "f.bin", Male: "m.bin"}
	if withDict {
		if err := os.Mkdir(filepath.Join(dir, "naist-jdic"), 0o700); err != nil {
			t.Fatal(err)
		}
		pk.Dict = "naist-jdic"
	}
	return pk
}

// logBuf collects the manager's log lines.
type logBuf struct {
	mu    sync.Mutex
	lines []string
}

func (l *logBuf) logf(format string, a ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, fmt.Sprintf(format, a...))
}

func (l *logBuf) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return strings.Join(l.lines, "\n")
}

// newTestManager detects the engine at path and makes its manager; the
// manager is shut down when the test ends.
func newTestManager(t *testing.T, path string, opt Options) (*Manager, *logBuf) {
	t.Helper()
	st := Detect(context.Background(), path, "")
	if !st.Available {
		t.Fatalf("the fake engine is not available: %s", st.Reason)
	}
	logs := &logBuf{}
	opt.Path = path
	opt.Logf = logs.logf
	m := NewManager(st, opt)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := m.Shutdown(ctx); err != nil {
			t.Errorf("shutdown: %v", err)
		}
	})
	return m, logs
}

// fakeLog reads the fake's --log file: one object per start and request.
func fakeLog(t *testing.T, path string) (starts []map[string]any, requests []map[string]any) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var v map[string]any
		if err := json.Unmarshal(sc.Bytes(), &v); err != nil {
			t.Fatal(err)
		}
		if v["start"] == true {
			starts = append(starts, v)
		} else {
			requests = append(requests, v)
		}
	}
	return starts, requests
}

func requestTypes(reqs []map[string]any) []string {
	var out []string
	for _, r := range reqs {
		out = append(out, fmt.Sprint(r["request"]))
	}
	return out
}

var ids = []int{0, 92, 43, 148, 0}

// currentProc is lang's running sidecar (nil when none).
func currentProc(m *Manager, lang string) *proc {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s := m.slots[lang]; s != nil {
		return s.p
	}
	return nil
}

// gone reports whether pid has been reaped (no zombie left).
func gone(pid int) bool {
	return errors.Is(syscall.Kill(pid, 0), syscall.ESRCH)
}

func eventually(t *testing.T, what string, within time.Duration, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(within)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("%s did not happen within %s", what, within)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestDetect(t *testing.T) {
	ctx := context.Background()
	st := Detect(ctx, fake(t), "")
	if !st.Available || st.Protocol != 2 || st.ORTVersion != "1.30.0" || st.JPreprocess != "0.17.0" || st.Espeak != "1.52.0" || st.Reason != "" || st.Code != "" || !st.Piper() {
		t.Errorf("a good engine: %+v", st)
	}
	// Without espeak-ng the engine still serves Kokoro, but no Piper voice.
	if st := Detect(ctx, fake(t, "--no-espeak"), ""); !st.Available || st.Espeak != "" || st.Piper() {
		t.Errorf("no espeak-ng: %+v", st)
	}
	// The code is what Server admin → Speech shows (fetch.json, speech).
	cases := map[string]struct {
		path string
		want string
		code string
	}{
		"missing":          {filepath.Join(t.TempDir(), "qinqin-speech"), "not installed", ReasonMissing},
		"not configured":   {"", "QINQIN_SPEECH_ENGINE is empty", ReasonMissing},
		"wrong protocol":   {fake(t, "--protocol", "1"), "protocol 1", ReasonProtocol},
		"no ONNX Runtime":  {fake(t, "--no-ort"), "ONNX Runtime", ReasonFailed},
		"fails to start":   {fake(t, "--version-exit", "4"), "exit status 4", ReasonFailed},
		"not an engine":    {"/bin/true", "not a hello", ReasonFailed},
		"not a executable": {writeFile(t, "plain", "x"), "cannot be run", ReasonFailed},
	}
	for name, c := range cases {
		st := Detect(ctx, c.path, "")
		if st.Available || !strings.Contains(st.Reason, c.want) || st.Code != c.code {
			t.Errorf("%s: %+v, want unavailable with %q, code %q", name, st, c.want, c.code)
		}
	}
}

func writeFile(t *testing.T, name, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// The sidecar starts on the first request, with ORT_DYLIB_PATH as its whole
// environment and the pack's files as descriptors.
func TestLazyStartWithAnEmptyEnvironment(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "fake.log")
	m, _ := newTestManager(t, fake(t, "--log", logPath), Options{Threads: 3})
	pk := testPack(t, false)
	if m.Running("zh") {
		t.Fatal("a sidecar runs before any request")
	}
	if _, err := os.Stat(logPath); !os.IsNotExist(err) {
		t.Fatal("Detect or NewManager started the sidecar in serve mode")
	}
	s, err := m.Synth(context.Background(), "zh", pk, "female", ids, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Values) != 12000 || s.NonFinite != 0 || math.Abs(float64(s.Values[25])-0.5*math.Sin(2*math.Pi*220*25/24000)) > 1e-6 {
		t.Errorf("samples: %d values, %d non-finite", len(s.Values), s.NonFinite)
	}
	if !m.Running("zh") || m.Running("ja") {
		t.Error("only the zh sidecar should run")
	}
	starts, reqs := fakeLog(t, logPath)
	if len(starts) != 1 {
		t.Fatalf("%d starts", len(starts))
	}
	env := fmt.Sprint(starts[0]["env"])
	if env != "[ORT_DYLIB_PATH="+DefaultORTDylib+"]" {
		t.Errorf("the sidecar's environment is %s", env)
	}
	if got := strings.Join(requestTypes(reqs), ","); got != "load,synth" {
		t.Errorf("requests %s", got)
	}
	// The pack's files come as descriptors (fd 3 on), named by the sidecar's
	// own /proc/self/fd paths (#622).
	load := reqs[0]["load"].(map[string]any)
	if load["model"] != "/proc/self/fd/3" || load["threads"] != 3.0 || load["dict"] != nil {
		t.Errorf("load %v", load)
	}
	voices := load["voices"].(map[string]any)
	if voices["female"] != "/proc/self/fd/4" || voices["male"] != "/proc/self/fd/5" {
		t.Errorf("voices %v", voices)
	}
	wantTargets(t, load, map[string]string{"/proc/self/fd/3": pk.Dir + "/model.onnx", "/proc/self/fd/4": pk.Dir + "/f.bin", "/proc/self/fd/5": pk.Dir + "/m.bin"})

	// The operator's ORT_DYLIB_PATH is passed instead of the default.
	logPath2 := filepath.Join(t.TempDir(), "fake.log")
	path := fake(t, "--log", logPath2)
	m2 := NewManager(Detect(context.Background(), path, "/opt/ort/libonnxruntime.so"), Options{Path: path, ORTDylib: "/opt/ort/libonnxruntime.so"})
	defer m2.Shutdown(context.Background())
	if _, err := m2.Synth(context.Background(), "zh", pk, "male", ids, 1); err != nil {
		t.Fatal(err)
	}
	starts, _ = fakeLog(t, logPath2)
	if env := fmt.Sprint(starts[0]["env"]); env != "[ORT_DYLIB_PATH=/opt/ort/libonnxruntime.so]" {
		t.Errorf("the sidecar's environment is %s", env)
	}
}

// Two requests at once are served one after the other by one sidecar.
func TestRequestsAreSerialized(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "fake.log")
	m, _ := newTestManager(t, fake(t, "--slow", "200ms", "--log", logPath), Options{})
	pk := testPack(t, false)
	start := time.Now()
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = m.Synth(context.Background(), "zh", pk, "female", ids, 1)
		}()
	}
	wg.Wait()
	if errs[0] != nil || errs[1] != nil {
		t.Fatal(errs)
	}
	if took := time.Since(start); took < 400*time.Millisecond {
		t.Errorf("two 200 ms syntheses took %s: they overlapped", took)
	}
	starts, reqs := fakeLog(t, logPath)
	if len(starts) != 1 || strings.Join(requestTypes(reqs), ",") != "load,synth,synth" {
		t.Errorf("%d starts, requests %v", len(starts), requestTypes(reqs))
	}
}

// A caller that gives up while waiting for the sidecar gets its context's
// error; the request in flight still completes.
func TestACallerMayStopWaiting(t *testing.T) {
	m, _ := newTestManager(t, fake(t, "--slow", "300ms"), Options{})
	pk := testPack(t, false)
	first := make(chan error, 1)
	go func() {
		_, err := m.Synth(context.Background(), "zh", pk, "female", ids, 1)
		first <- err
	}()
	eventually(t, "the first request", 5*time.Second, func() bool { return m.Running("zh") })
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := m.Synth(ctx, "zh", pk, "female", ids, 1); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("the waiting caller: %v", err)
	}
	if err := <-first; err != nil {
		t.Errorf("the request in flight: %v", err)
	}
	if _, err := m.Synth(context.Background(), "zh", pk, "female", ids, 1); err != nil {
		t.Errorf("the stream lost step: %v", err)
	}
}

// After Idle the sidecar is unloaded, its stdin closed, and it exits: the
// process is really gone and reaped.
func TestIdleUnloadEndsTheProcess(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "fake.log")
	m, logs := newTestManager(t, fake(t, "--log", logPath, "--stderr-lines", "3"), Options{Idle: 200 * time.Millisecond})
	pk := testPack(t, true)
	if _, err := m.NJD(context.Background(), "ja", pk, "学校"); err != nil {
		t.Fatal(err)
	}
	p := currentProc(m, "ja")
	if p == nil {
		t.Fatal("no sidecar")
	}
	pid := p.hp.Pid()
	eventually(t, "the idle stop", 5*time.Second, func() bool { return !m.Running("ja") })
	if p.exitCode() != 0 || p.killed.Load() {
		t.Errorf("the sidecar did not exit by itself: exit status %d", p.exitCode())
	}
	if !gone(pid) {
		t.Error("the sidecar's process is still there (a zombie?)")
	}
	_, reqs := fakeLog(t, logPath)
	if got := strings.Join(requestTypes(reqs), ","); got != "load,njd,unload" {
		t.Errorf("requests %s", got)
	}
	if !strings.Contains(logs.String(), "ja engine stopped (idle, exit status 0, 3 stderr lines)") {
		t.Errorf("log:\n%s", logs)
	}
	if strings.Contains(logs.String(), "diagnostic") {
		t.Error("the sidecar's stderr reached the log")
	}
	// The next request starts a new sidecar.
	if _, err := m.NJD(context.Background(), "ja", pk, "学校"); err != nil || !m.Running("ja") {
		t.Errorf("after the idle stop: %v", err)
	}
}

// A sidecar that does not exit when its stdin closes is killed 2 s later.
func TestIdleKillsASidecarThatStays(t *testing.T) {
	m, _ := newTestManager(t, fake(t, "--ignore-eof"), Options{Idle: 100 * time.Millisecond})
	pk := testPack(t, false)
	if _, err := m.Synth(context.Background(), "zh", pk, "female", ids, 1); err != nil {
		t.Fatal(err)
	}
	p := currentProc(m, "zh")
	start := time.Now()
	eventually(t, "the kill", 10*time.Second, func() bool { return !m.Running("zh") })
	if took := time.Since(start); took < waitDelay {
		t.Errorf("killed after %s, before the 2 s wait", took)
	}
	if !p.exited() || p.exitCode() != -1 || !gone(p.hp.Pid()) {
		t.Errorf("not killed and reaped: exit status %d", p.exitCode())
	}
}

// A crash fails the request (502) and the next request starts a new sidecar.
func TestACrashFailsTheRequestAndRestarts(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "fake.log")
	m, logs := newTestManager(t, fake(t, "--crash-once", filepath.Join(t.TempDir(), "crashed"), "--log", logPath), Options{})
	pk := testPack(t, false)
	_, err := m.Synth(context.Background(), "zh", pk, "female", ids, 1)
	if !errors.Is(err, ErrFailed) || !strings.Contains(err.Error(), "crash") {
		t.Fatalf("the crashed request: %v", err)
	}
	if m.Running("zh") {
		t.Error("the crashed sidecar is still listed as running")
	}
	if _, err := m.Synth(context.Background(), "zh", pk, "female", ids, 1); err != nil {
		t.Fatalf("after the crash: %v", err)
	}
	if starts, _ := fakeLog(t, logPath); len(starts) != 2 {
		t.Errorf("%d starts, want 2", len(starts))
	}
	if !strings.Contains(logs.String(), "zh engine stopped (crash, exit status 3") {
		t.Errorf("log:\n%s", logs)
	}
}

// A sidecar that does not answer within the timeout is killed; the next
// request starts a new one.
func TestAHangIsKilledAtTheTimeout(t *testing.T) {
	m, _ := newTestManager(t, fake(t, "--hang-once", filepath.Join(t.TempDir(), "hung")), Options{Timeout: 300 * time.Millisecond})
	pk := testPack(t, false)
	start := time.Now()
	_, err := m.Synth(context.Background(), "zh", pk, "female", ids, 1)
	if !errors.Is(err, ErrFailed) || !strings.Contains(err.Error(), "timeout") {
		t.Fatalf("the hung request: %v", err)
	}
	if took := time.Since(start); took < 300*time.Millisecond || took > 5*time.Second {
		t.Errorf("the timeout took %s", took)
	}
	if m.Running("zh") {
		t.Error("the hung sidecar still runs")
	}
	if _, err := m.Synth(context.Background(), "zh", pk, "female", ids, 1); err != nil {
		t.Fatalf("after the timeout: %v", err)
	}
}

// An answer above the caps kills the sidecar and fails the request.
func TestAnOversizeFrameKillsTheSidecar(t *testing.T) {
	for _, what := range []string{"header", "payload"} {
		t.Run(what, func(t *testing.T) {
			m, _ := newTestManager(t, fake(t, "--oversize", what), Options{})
			pk := testPack(t, false)
			_, err := m.Synth(context.Background(), "zh", pk, "female", ids, 1)
			if !errors.Is(err, ErrFailed) || !strings.Contains(err.Error(), "protocol") {
				t.Fatalf("%v", err)
			}
			if m.Running("zh") {
				t.Error("the sidecar still runs")
			}
		})
	}
}

// A wrong protocol hides the feature: no request reaches a sidecar.
func TestAWrongProtocolHidesTheFeature(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "fake.log")
	path := fake(t, "--protocol", "1", "--log", logPath)
	m := NewManager(Detect(context.Background(), path, ""), Options{Path: path})
	defer m.Shutdown(context.Background())
	if m.Available() {
		t.Fatal("available with protocol 1")
	}
	if _, err := m.Synth(context.Background(), "zh", testPack(t, false), "female", ids, 1); !errors.Is(err, ErrUnavailable) {
		t.Errorf("%v", err)
	}
	if _, err := os.Stat(logPath); !os.IsNotExist(err) {
		t.Error("a sidecar was started")
	}
}

// The samples come back as the sidecar made them, NaN included (the
// quality guard is the caller's).
func TestNonFiniteSamplesAreCounted(t *testing.T) {
	m, _ := newTestManager(t, fake(t, "--nan-once"), Options{})
	pk := testPack(t, false)
	s, err := m.Synth(context.Background(), "zh", pk, "female", ids, 1)
	if err != nil || s.NonFinite != len(s.Values) || !math.IsNaN(float64(s.Values[0])) {
		t.Fatalf("%d of %d non-finite, %v", s.NonFinite, len(s.Values), err)
	}
	s, err = m.Synth(context.Background(), "zh", pk, "female", ids, 1)
	if err != nil || s.NonFinite != 0 {
		t.Errorf("the second: %d non-finite, %v", s.NonFinite, err)
	}
}

// Shutdown kills a sidecar busy with a request; nothing starts after it.
func TestShutdownKills(t *testing.T) {
	path := fake(t, "--hang")
	m := NewManager(Detect(context.Background(), path, ""), Options{Path: path})
	pk := testPack(t, false)
	res := make(chan error, 1)
	go func() {
		_, err := m.Synth(context.Background(), "zh", pk, "female", ids, 1)
		res <- err
	}()
	eventually(t, "the start", 5*time.Second, func() bool { return m.Running("zh") })
	p := currentProc(m, "zh")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := m.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-res; !errors.Is(err, ErrFailed) {
		t.Errorf("the request in flight: %v", err)
	}
	if !p.exited() || !gone(p.hp.Pid()) {
		t.Error("the sidecar was not killed and reaped")
	}
	if _, err := m.Synth(context.Background(), "zh", pk, "female", ids, 1); !errors.Is(err, ErrClosed) {
		t.Errorf("after the shutdown: %v", err)
	}
	if err := m.Shutdown(ctx); err != nil {
		t.Errorf("a second shutdown: %v", err)
	}
	if err := (*Manager)(nil).Shutdown(ctx); err != nil {
		t.Errorf("a nil manager: %v", err)
	}
}

// An error frame is an *EngineError with the code only; a refused load
// stops the sidecar.
func TestErrorFrames(t *testing.T) {
	m, _ := newTestManager(t, fake(t, "--load-fails"), Options{})
	pk := testPack(t, false)
	_, err := m.Synth(context.Background(), "zh", pk, "male", ids, 1)
	var ee *EngineError
	if !errors.As(err, &ee) || ee.Code != "load_failed" || !errors.Is(err, ErrFailed) {
		t.Fatalf("a load of a missing voice: %v", err)
	}
	if strings.Contains(err.Error(), "cannot be loaded") {
		t.Error("the sidecar's message reached the error")
	}
	if m.Running("zh") {
		t.Error("a sidecar whose load failed still runs")
	}
}

// A pack file the server cannot open fails as a refused load would, and
// starts nothing.
func TestAMissingPackFileStartsNothing(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "fake.log")
	m, logs := newTestManager(t, fake(t, "--log", logPath), Options{})
	pk := testPack(t, false)
	if err := os.Remove(filepath.Join(pk.Dir, "m.bin")); err != nil {
		t.Fatal(err)
	}
	_, err := m.Synth(context.Background(), "zh", pk, "male", ids, 1)
	var ee *EngineError
	if !errors.As(err, &ee) || ee.Code != "load_failed" || !errors.Is(err, ErrFailed) {
		t.Fatalf("a missing voice: %v", err)
	}
	if m.Running("zh") {
		t.Error("a sidecar runs")
	}
	if _, err := os.Stat(logPath); !os.IsNotExist(err) {
		t.Error("the sidecar started")
	}
	if !strings.Contains(logs.String(), "zh engine not started: its pack files cannot be opened") {
		t.Errorf("log:\n%s", logs)
	}
}

// Requests the sidecar would refuse are refused before anything is sent.
func TestBadRequestsAreRefusedHere(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "fake.log")
	m, _ := newTestManager(t, fake(t, "--log", logPath), Options{})
	pk := testPack(t, false)
	ctx := context.Background()
	bad := map[string]error{}
	_, bad["voice"] = m.Synth(ctx, "zh", pk, "zf_001", ids, 1)
	_, bad["one id"] = m.Synth(ctx, "zh", pk, "female", []int{0}, 1)
	_, bad["id 300"] = m.Synth(ctx, "zh", pk, "female", []int{0, 300, 0}, 1)
	_, bad["speed"] = m.Synth(ctx, "zh", pk, "female", ids, 2.5)
	_, bad["NaN speed"] = m.Synth(ctx, "zh", pk, "female", ids, math.NaN())
	_, bad["language"] = m.Synth(ctx, "../zh", pk, "female", ids, 1)
	_, bad["njd without a dictionary"] = m.NJD(ctx, "zh", pk, "学校")
	_, bad["empty text"] = m.NJD(ctx, "ja", testPack(t, true), "")
	for name, p := range map[string]Pack{
		"a relative directory": {Dir: "packs/x", Model: "m", Female: "f", Male: "m"},
		"an unclean directory": {Dir: pk.Dir + "/../x", Model: "m", Female: "f", Male: "m"},
		"a .. name":            {Dir: pk.Dir, Model: "../model.onnx", Female: "f.bin", Male: "m.bin"},
		"an absolute name":     {Dir: pk.Dir, Model: "/etc/passwd", Female: "f.bin", Male: "m.bin"},
		"an empty name":        {Dir: pk.Dir, Model: "model.onnx", Female: "", Male: "m.bin"},
		"a .. dictionary":      {Dir: pk.Dir, Model: "model.onnx", Female: "f.bin", Male: "m.bin", Dict: "a/../../b"},
	} {
		_, bad[name] = m.Synth(ctx, "zh", p, "female", ids, 1)
	}
	for name, err := range bad {
		if !errors.Is(err, ErrBadRequest) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := os.Stat(logPath); !os.IsNotExist(err) {
		t.Error("a refused request started a sidecar")
	}
}

// An njd that has to start the sidecar loads the dictionary alone, never
// the model; the first synthesis loads the full pack, and an njd after it
// uses that load. After the idle stop the next njd again loads only the
// dictionary.
func TestNJDLoadsTheDictionaryAlone(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "fake.log")
	m, logs := newTestManager(t, fake(t, "--log", logPath), Options{Idle: 500 * time.Millisecond})
	pk := testPack(t, true)
	ctx := context.Background()
	for range 2 {
		if _, err := m.NJD(ctx, "ja", pk, "学校"); err != nil {
			t.Fatal(err)
		}
	}
	_, reqs := fakeLog(t, logPath)
	if got := strings.Join(requestTypes(reqs), ","); got != "load,njd,njd" {
		t.Fatalf("requests %s", got)
	}
	load := reqs[0]["load"].(map[string]any)
	if load["dict"] != "/proc/self/fd/6" || load["model"] != nil || load["voices"] != nil || load["threads"] != nil {
		t.Errorf("the njd's load %v", load)
	}
	wantTargets(t, load, map[string]string{"/proc/self/fd/6": pk.Dir + "/naist-jdic"})
	if !strings.Contains(logs.String(), "ja engine loaded its dictionary alone") {
		t.Errorf("log:\n%s", logs)
	}

	// A synthesis needs the model: the full pack is loaded into the same
	// sidecar, and an njd after it is answered by that load.
	if _, err := m.Synth(ctx, "ja", pk, "female", ids, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := m.NJD(ctx, "ja", pk, "学校"); err != nil {
		t.Fatal(err)
	}
	starts, reqs := fakeLog(t, logPath)
	if got := strings.Join(requestTypes(reqs), ","); len(starts) != 1 || got != "load,njd,njd,load,synth,njd" {
		t.Fatalf("%d starts, requests %s", len(starts), got)
	}
	full := reqs[3]["load"].(map[string]any)
	if full["model"] != "/proc/self/fd/3" || full["dict"] != "/proc/self/fd/6" {
		t.Errorf("the synthesis's load %v", full)
	}

	// After the idle stop an njd starts a sidecar with the dictionary alone.
	eventually(t, "the idle stop", 5*time.Second, func() bool { return !m.Running("ja") })
	if _, err := m.NJD(ctx, "ja", pk, "学校"); err != nil {
		t.Fatal(err)
	}
	starts, reqs = fakeLog(t, logPath)
	if got := strings.Join(requestTypes(reqs), ","); len(starts) != 2 || got != "load,njd,njd,load,synth,njd,unload,load,njd" {
		t.Fatalf("%d starts, requests %s", len(starts), got)
	}
	if again := reqs[7]["load"].(map[string]any); again["model"] != nil {
		t.Errorf("the njd after the idle stop loaded the model: %v", again)
	}
}

// A changed pack is loaded into a new sidecar, which gets its files: the
// one that holds the old pack's is stopped.
func TestAChangedPackIsLoadedAgain(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "fake.log")
	m, logs := newTestManager(t, fake(t, "--log", logPath), Options{})
	a, b := testPack(t, false), testPack(t, false)
	for _, pk := range []Pack{a, a, b} {
		if _, err := m.Synth(context.Background(), "zh", pk, "female", ids, 1); err != nil {
			t.Fatal(err)
		}
	}
	starts, reqs := fakeLog(t, logPath)
	if len(starts) != 2 || strings.Join(requestTypes(reqs), ",") != "load,synth,synth,unload,load,synth" {
		t.Errorf("%d starts, requests %v", len(starts), requestTypes(reqs))
	}
	wantTargets(t, reqs[4]["load"].(map[string]any), map[string]string{"/proc/self/fd/3": b.Dir + "/model.onnx"})
	if !strings.Contains(logs.String(), "zh engine stopped (reload, exit status 0") {
		t.Errorf("log:\n%s", logs)
	}
}

// wantTargets checks that a load's paths lead to the pack's files.
func wantTargets(t *testing.T, load map[string]any, want map[string]string) {
	t.Helper()
	targets, _ := load["targets"].(map[string]any)
	for fd, file := range want {
		if targets[fd] != file {
			t.Errorf("%s leads to %v, want %s", fd, targets[fd], file)
		}
	}
}

// Nothing the user typed reaches the manager's log or its errors.
func TestTheTextNeverReachesTheLogOrErrors(t *testing.T) {
	const marker = "MARKER-秘密-7f3a"
	m, logs := newTestManager(t, fake(t, "--crash-once", filepath.Join(t.TempDir(), "crashed"), "--stderr-lines", "2"), Options{})
	pk := testPack(t, true)
	var errs []error
	_, err := m.Synth(context.Background(), "ja", pk, "female", ids, 1) // crashes
	errs = append(errs, err)
	_, err = m.NJD(context.Background(), "ja", pk, marker)
	errs = append(errs, err)
	_, err = m.NJD(context.Background(), "ja", pk, marker+strings.Repeat("x", 1100)) // refused here
	errs = append(errs, err)
	for _, err := range errs {
		if err != nil && strings.Contains(err.Error(), marker) {
			t.Errorf("an error carries the text: %v", err)
		}
	}
	if strings.Contains(logs.String(), marker) {
		t.Errorf("the log carries the text:\n%s", logs)
	}
}

func TestPackFromManifest(t *testing.T) {
	file := func(name, role, voice string) pack.File {
		return pack.File{Name: name, Role: role, Voice: voice, Bytes: 1, SHA256: strings.Repeat("a", 64)}
	}
	m := pack.Manifest{ID: "kokoro-ja", Language: "ja", Files: []pack.File{
		file("LICENSE", pack.RoleLicence, ""),
		file("model_quantized.onnx", pack.RoleModel, ""),
		file("jm_kumo.bin", pack.RoleVoice, pack.VoiceMale),
		file("jf_alpha.bin", pack.RoleVoice, pack.VoiceFemale),
		file("tokenizer.json", pack.RoleTokenizer, ""),
		file("naist-jdic/dict.trie", pack.RoleG2PDict, ""),
	}}
	pk, err := PackFromManifest("/data/packs/speech/kokoro-ja/1", m)
	want := Pack{Dir: "/data/packs/speech/kokoro-ja/1", Model: "model_quantized.onnx", Female: "jf_alpha.bin", Male: "jm_kumo.bin", Dict: "naist-jdic"}
	if err != nil || pk != want {
		t.Errorf("%+v %v", pk, err)
	}
	m.Files = m.Files[:3]
	if _, err := PackFromManifest("/data/x", m); !errors.Is(err, ErrBadRequest) {
		t.Errorf("no female voice: %v", err)
	}
	if _, err := PackFromManifest("data/x", pack.Manifest{Files: want2(file)}); !errors.Is(err, ErrBadRequest) {
		t.Errorf("a relative directory: %v", err)
	}
}

func want2(file func(name, role, voice string) pack.File) []pack.File {
	return []pack.File{file("m.onnx", pack.RoleModel, ""), file("f.bin", pack.RoleVoice, pack.VoiceFemale), file("v.bin", pack.RoleVoice, pack.VoiceMale)}
}
