package update

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeProvider struct {
	mu   sync.Mutex
	srv  *httptest.Server
	reqs []*http.Request
	// status to answer; 0 is 204
	status int
	block  chan struct{} // non-nil: wait until closed before answering
}

func newFakeProvider(t *testing.T, tls bool) *fakeProvider {
	t.Helper()
	f := &fakeProvider{}
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.reqs = append(f.reqs, r.Clone(context.Background()))
		status, block := f.status, f.block
		f.mu.Unlock()
		if block != nil {
			select {
			case <-block:
			case <-r.Context().Done():
				return
			}
		}
		if status == 0 {
			status = http.StatusNoContent
		}
		if status == http.StatusFound {
			http.Redirect(w, r, "https://example.org/elsewhere", status)
			return
		}
		w.WriteHeader(status)
	})
	f.srv = httptest.NewUnstartedServer(h)
	f.srv.Config.ErrorLog = log.New(io.Discard, "", 0) // the probe's bare handshakes
	if tls {
		f.srv.StartTLS()
	} else {
		f.srv.Start()
	}
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeProvider) requests() []*http.Request {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]*http.Request(nil), f.reqs...)
}

func providerFor(t *testing.T, f *fakeProvider, kind, path string, allowPrivate bool) *Provider {
	t.Helper()
	env := map[string]string{"QINQIN_UPDATE_PROVIDER": kind, "QINQIN_UPDATE_URL": f.srv.URL + path, "QINQIN_UPDATE_PROVIDER_TOKEN": fakeSecret}
	if allowPrivate {
		env["QINQIN_UPDATE_ALLOW_PRIVATE"] = "1"
	}
	c := NewProviderConfig(settingsOf(env), noFile, t.TempDir())
	if c.Problem != "" {
		t.Fatalf("config problem %q", c.Problem)
	}
	p := NewProvider(c)
	if f.srv.TLS != nil {
		p.SetRootsForTest(f.srv.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs)
	}
	return p
}

func kindOf(err error) string {
	var pe *ProviderError
	if errors.As(err, &pe) {
		return pe.Kind
	}
	if err != nil {
		return "other: " + err.Error()
	}
	return ""
}

var req = TriggerRequest{AttemptID: 7, Nonce: "n0nce", Image: ParseImage("ghcr.io/elaktrato/qinqin:latest"), Target: "0.10.0"}

func TestPortainerPostsTheWebhook(t *testing.T) {
	f := newFakeProvider(t, true)
	p := providerFor(t, f, KindPortainer, "/api/stacks/webhooks/"+fakeSecret, true)
	if err := p.Trigger(context.Background(), req); err != nil {
		t.Fatalf("trigger: %v", err)
	}
	got := f.requests()
	if len(got) != 1 || got[0].Method != http.MethodPost || got[0].URL.Path != "/api/stacks/webhooks/"+fakeSecret {
		t.Fatalf("requests %v", got)
	}
	if got[0].Header.Get("Authorization") != "" {
		t.Errorf("portainer got an Authorization header")
	}
}

func TestWatchtowerSendsTheTokenAndScopesTheImage(t *testing.T) {
	f := newFakeProvider(t, false)
	f.status = http.StatusOK
	p := providerFor(t, f, KindWatchtower, "", true)
	if err := p.Trigger(context.Background(), req); err != nil {
		t.Fatalf("trigger: %v", err)
	}
	got := f.requests()
	if len(got) != 1 || got[0].URL.Path != "/v1/update" || got[0].URL.Query().Get("image") != "ghcr.io/elaktrato/qinqin" {
		t.Fatalf("request %v", got[0].URL)
	}
	if got[0].Header.Get("Authorization") != "Bearer "+fakeSecret {
		t.Errorf("token header missing")
	}
}

func TestProviderFailureKinds(t *testing.T) {
	for _, c := range []struct {
		status int
		kind   string
	}{
		{http.StatusUnauthorized, FailUnauthorized},
		{http.StatusForbidden, FailUnauthorized},
		{http.StatusNotFound, FailRejected},
		{http.StatusInternalServerError, FailRejected},
		{http.StatusFound, FailRejected}, // never follows a redirect
	} {
		f := newFakeProvider(t, false)
		f.status = c.status
		p := providerFor(t, f, KindPortainer, "/hook", true)
		err := p.Trigger(context.Background(), req)
		if kindOf(err) != c.kind {
			t.Errorf("status %d: %q, want %q", c.status, kindOf(err), c.kind)
		}
		if err != nil && strings.Contains(err.Error(), f.srv.URL) {
			t.Errorf("error names the URL: %v", err)
		}
		if n := len(f.requests()); n != 1 {
			t.Errorf("status %d: %d requests (a redirect must not be followed)", c.status, n)
		}
	}
}

func TestLoopbackBlockedWithoutOptIn(t *testing.T) {
	f := newFakeProvider(t, true)
	// https to loopback passes the config only with the opt-in; build the
	// provider with it, then drop the opt-in to prove the dialer checks too.
	p := providerFor(t, f, KindPortainer, "/hook", true)
	p.cfg.AllowPrivate = false
	p.client = nil
	if err := p.Trigger(context.Background(), req); kindOf(err) != FailBlocked {
		t.Fatalf("loopback without opt-in: %q", kindOf(err))
	}
	if len(f.requests()) != 0 {
		t.Errorf("the request reached the server")
	}
}

func TestDialControlRefusesPlainHTTPToAPublicAddress(t *testing.T) {
	ctl := dialControl("http", true)
	if err := ctl("tcp", "93.184.216.34:80", nil); err == nil {
		t.Errorf("http to a public address allowed")
	}
	if err := ctl("tcp", "192.168.1.2:80", nil); err != nil {
		t.Errorf("http to a private address refused: %v", err)
	}
	if err := dialControl("https", true)("tcp", "93.184.216.34:443", nil); err != nil {
		t.Errorf("https to a public address refused: %v", err)
	}
	if err := dialControl("https", true)("tcp", "169.254.169.254:443", nil); err == nil {
		t.Errorf("metadata address allowed")
	}
	if err := dialControl("https", false)("tcp", "10.0.0.1:443", nil); err == nil {
		t.Errorf("private address allowed without opt-in")
	}
}

func TestTriggerTimeoutIsAKind(t *testing.T) {
	f := newFakeProvider(t, false)
	f.block = make(chan struct{})
	defer close(f.block)
	p := providerFor(t, f, KindPortainer, "/hook", true)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if err := p.Trigger(ctx, req); kindOf(err) != FailTimeout {
		t.Fatalf("slow provider: %q", kindOf(err))
	}
}

func TestUnreachableProvider(t *testing.T) {
	f := newFakeProvider(t, false)
	p := providerFor(t, f, KindPortainer, "/hook", true)
	f.srv.Close()
	if err := p.Trigger(context.Background(), req); kindOf(err) != FailUnreachable {
		t.Fatalf("closed server: %q", kindOf(err))
	}
}

func TestProbeConnectsWithoutARequest(t *testing.T) {
	for _, tls := range []bool{false, true} {
		f := newFakeProvider(t, tls)
		p := providerFor(t, f, KindPortainer, "/hook", true)
		if err := p.Probe(context.Background()); err != nil {
			t.Fatalf("tls=%v probe: %v", tls, err)
		}
		if n := len(f.requests()); n != 0 {
			t.Errorf("tls=%v: the probe sent %d HTTP requests", tls, n)
		}
		f.srv.Close()
		if err := p.Probe(context.Background()); kindOf(err) != FailUnreachable {
			t.Errorf("tls=%v closed: %q", tls, kindOf(err))
		}
	}
}

func agentProvider(t *testing.T, dir string) *Provider {
	t.Helper()
	c := NewProviderConfig(settingsOf(map[string]string{"QINQIN_UPDATE_PROVIDER": "agent", "QINQIN_UPDATE_AGENT_DIR": dir}), noFile, "/data")
	if c.Problem != "" {
		t.Fatal(c.Problem)
	}
	return NewProvider(c)
}

func TestAgentWritesTheRequest(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "updates")
	p := agentProvider(t, dir)
	r := req
	r.Image = ParseImage("ghcr.io/elaktrato/qinqin:v0.9.0")
	if err := p.Trigger(context.Background(), r); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "request.json"))
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if got["nonce"] != "n0nce" || got["tag"] != "v0.10.0" || got["id"] != float64(7) || got["version"] != float64(1) {
		t.Errorf("request %s", b)
	}
	if _, ok := got["image"]; ok {
		t.Errorf("the request names an image repository: %s", b)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Errorf("left temp files: %v", entries)
	}
	if err := p.Probe(context.Background()); err != nil {
		t.Errorf("probe: %v", err)
	}
}

func TestAgentNotWritable(t *testing.T) {
	// A path below a regular file is unwritable even for root.
	file := filepath.Join(t.TempDir(), "file")
	os.WriteFile(file, nil, 0o600)
	p := agentProvider(t, filepath.Join(file, "updates"))
	if err := p.Trigger(context.Background(), req); kindOf(err) != FailNotWritable {
		t.Fatalf("trigger: %q", kindOf(err))
	}
	if err := p.Probe(context.Background()); kindOf(err) != FailNotWritable {
		t.Fatalf("probe: %q", kindOf(err))
	}
}

func TestReadAgentStatus(t *testing.T) {
	dir := t.TempDir()
	if _, ok := ReadAgentStatus(dir); ok {
		t.Fatal("status without a file")
	}
	os.WriteFile(filepath.Join(dir, "status.json"), []byte(`{"nonce":"n0nce","state":"failed","at":"2026-12-01T10:00:00Z","message":"pull failed\u0007: `+strings.Repeat("x", 400)+`"}`), 0o600)
	st, ok := ReadAgentStatus(dir)
	if !ok || st.Nonce != "n0nce" || st.State != "failed" || st.At != "2026-12-01T10:00:00Z" {
		t.Fatalf("status %+v", st)
	}
	if len([]rune(st.Message)) > 200 || strings.ContainsRune(st.Message, '\a') {
		t.Errorf("message not capped or cleaned: %q", st.Message)
	}
	os.WriteFile(filepath.Join(dir, "status.json"), []byte(`{"nonce":"x","state":"rm -rf"}`), 0o600)
	if _, ok := ReadAgentStatus(dir); ok {
		t.Errorf("unknown state accepted")
	}
	os.WriteFile(filepath.Join(dir, "status.json"), []byte(strings.Repeat(" ", 5000)+`{}`), 0o600)
	if _, ok := ReadAgentStatus(dir); ok {
		t.Errorf("oversized status accepted")
	}
}
