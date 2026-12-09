package fetchpack

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"qinqin/internal/dbtest"
	"qinqin/internal/netguard"
	"qinqin/internal/pack"
	"qinqin/internal/packs"
)

// emptyDir fails unless dir holds nothing.
func emptyDir(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Fatalf("%s is not empty: %v", dir, names)
	}
}

// chunked answers body without a Content-Length, so only the capped,
// hashed stream can tell its size.
func chunked(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.(http.Flusher).Flush()
		w.Write([]byte(body))
	}
}

func TestFetchWritesACompletePack(t *testing.T) {
	u, f := newUpstream(t)
	r := zhRecipe(u)
	parent := t.TempDir()
	out := filepath.Join(parent, "kokoro-zh")
	var last Progress
	states := map[string]bool{}
	if err := f.Fetch(context.Background(), r, out, func(p Progress) { last = p; states[p.State] = true }); err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if last != (Progress{State: StateDone, Done: r.Bytes(), Total: r.Bytes()}) {
		t.Errorf("last progress = %+v", last)
	}
	for _, s := range []string{StateFetching, StateVerifying, StateDone} {
		if !states[s] {
			t.Errorf("no %s progress", s)
		}
	}
	p, err := pack.LoadPack(out)
	if err != nil {
		t.Fatalf("LoadPack: %v", err)
	}
	if p.Type != pack.TypeSpeech || p.Format != pack.FormatKokoroONNX || p.License != "Apache-2.0" {
		t.Errorf("manifest = %+v", p.Manifest)
	}
	if got := p.LicenceFiles(); strings.Join(got, ",") != "LICENSE,ATTRIBUTION.md" {
		t.Errorf("licence files = %v", got)
	}
	apache, _ := licenceText("APACHE-2.0.txt")
	if b, _ := os.ReadFile(filepath.Join(out, "LICENSE")); string(b) != string(apache) {
		t.Error("LICENSE is not the embedded Apache-2.0 text")
	}
	if b, _ := os.ReadFile(filepath.Join(out, "zf_001.bin")); string(b) != "female voice" {
		t.Errorf("zf_001.bin = %q", b)
	}
	entries, _ := os.ReadDir(parent)
	if len(entries) != 1 {
		t.Errorf("the work directory was left behind: %d entries in %s", len(entries), parent)
	}
	for _, a := range u.requests() {
		if a != UserAgent {
			t.Errorf("User-Agent %q", a)
		}
	}
}

func TestInstallImportsTheJapanesePack(t *testing.T) {
	u, f := newUpstream(t)
	r := jaRecipe(t, u)
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	store := t.TempDir()
	tmp := t.TempDir()
	line, err := f.Install(ctx, sqlDB, r, tmp, nil, packs.WithSpeechStore(store))
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	if !strings.Contains(line, "17 files") {
		t.Errorf("line = %q", line)
	}
	emptyDir(t, tmp)
	got, err := packs.Find(ctx, sqlDB, pack.TypeSpeech, "kokoro-ja")
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	if got.Version != "1.0-test" {
		t.Errorf("installed = %+v", got)
	}
	b, err := os.ReadFile(filepath.Join(store, "kokoro-ja", "1.0-test", "naist-jdic", "dict.words"))
	if err != nil || string(b) != "dictionary part dict.words" {
		t.Errorf("dict.words = %q, %v", b, err)
	}
	texts, err := packs.Texts(ctx, sqlDB, pack.TypeSpeech, "kokoro-ja")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, x := range texts {
		names = append(names, x.Name)
	}
	if strings.Join(names, ",") != "ATTRIBUTION.md,LICENSE,LICENSE-jpreprocess.txt,NOTICE-naist-jdic.txt" {
		t.Errorf("stored licence texts = %v", names)
	}
}

// fails runs an install of r and checks that it fails with want and leaves
// nothing behind.
func fails(t *testing.T, f *Fetcher, r Recipe, want error) error {
	t.Helper()
	sqlDB := dbtest.Open(t)
	store, tmp := t.TempDir(), t.TempDir()
	_, err := f.Install(context.Background(), sqlDB, r, tmp, nil, packs.WithSpeechStore(store))
	if !errors.Is(err, want) {
		t.Fatalf("Install = %v, want %v", err, want)
	}
	emptyDir(t, tmp)
	emptyDir(t, store)
	if _, err := packs.Find(context.Background(), sqlDB, pack.TypeSpeech, r.ID); !errors.Is(err, pack.ErrNotFound) {
		t.Errorf("Find after a failed install = %v", err)
	}
	return err
}

func TestDownloadRefusesAWrongSizeOrHash(t *testing.T) {
	for _, c := range []struct{ name, body string }{
		{"short", "female voic"},
		{"long", "female voice and more"},
		{"wrong hash", "female vOice"},
	} {
		t.Run(c.name, func(t *testing.T) {
			u, f := newUpstream(t)
			r := zhRecipe(u)
			u.handle(r.Files[1].URL, chunked(c.body))
			fails(t, f, r, ErrFailed)
		})
	}
	t.Run("announced size", func(t *testing.T) {
		u, f := newUpstream(t)
		r := zhRecipe(u)
		u.serve(r.Files[1].URL, []byte("female voice!"))
		fails(t, f, r, ErrFailed)
	})
	t.Run("status", func(t *testing.T) {
		u, f := newUpstream(t)
		r := zhRecipe(u)
		u.handle(r.Files[3].URL, func(w http.ResponseWriter, _ *http.Request) { http.Error(w, "gone", http.StatusGone) })
		fails(t, f, r, ErrFailed)
	})
}

func TestTheCapComesBeforeTheHash(t *testing.T) {
	// A body far beyond the pinned size is cut at size+1 bytes: the
	// download reads no more than that.
	u, f := newUpstream(t)
	r := zhRecipe(u)
	u.handle(r.Files[1].URL, func(w http.ResponseWriter, req *http.Request) {
		w.(http.Flusher).Flush()
		chunk := make([]byte, 32<<10)
		for i := 0; i < 1<<10; i++ { // 32 MiB at most
			_, err := w.Write(chunk)
			if err != nil || req.Context().Err() != nil {
				return
			}
		}
	})
	err := fails(t, f, r, ErrFailed)
	if !strings.Contains(err.Error(), "more than 12") {
		t.Errorf("error = %v", err)
	}
	// Through the progress count: the model's bytes, then the voice's 12
	// plus the one byte that shows it is too long, and nothing more.
	var most int64
	tmp := t.TempDir()
	f.Install(context.Background(), dbtest.Open(t), r, tmp, func(p Progress) { most = max(most, p.Done) }, packs.WithSpeechStore(t.TempDir()))
	if want := r.Files[0].Bytes + r.Files[1].Bytes + 1; most != want {
		t.Errorf("%d bytes read, want %d", most, want)
	}
	emptyDir(t, tmp)
}

func TestRedirects(t *testing.T) {
	redirect := func(to string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, to, http.StatusFound) }
	}
	t.Run("followed to the content host", func(t *testing.T) {
		u, f := newUpstream(t)
		r := zhRecipe(u)
		u.serve("https://cdn.test/blob/model", []byte("not a model"))
		u.handle(r.Files[0].URL, redirect("https://cdn.test/blob/model"))
		if err := f.Fetch(context.Background(), r, filepath.Join(t.TempDir(), "p"), nil); err != nil {
			t.Fatalf("Fetch: %v", err)
		}
	})
	t.Run("five hops", func(t *testing.T) {
		u, f := newUpstream(t)
		r := zhRecipe(u)
		u.serve("https://cdn.test/hop/5", []byte("not a model"))
		for i := 0; i < 5; i++ {
			u.handle(fmt.Sprintf("https://cdn.test/hop/%d", i), redirect(fmt.Sprintf("https://cdn.test/hop/%d", i+1)))
		}
		u.handle(r.Files[0].URL, redirect("https://cdn.test/hop/1"))
		if err := f.Fetch(context.Background(), r, filepath.Join(t.TempDir(), "p"), nil); err != nil {
			t.Fatalf("Fetch: %v", err)
		}
	})
	t.Run("too many hops", func(t *testing.T) {
		u, f := newUpstream(t)
		r := zhRecipe(u)
		for i := 0; i < 10; i++ {
			u.handle(fmt.Sprintf("https://cdn.test/hop/%d", i), redirect(fmt.Sprintf("https://cdn.test/hop/%d", i+1)))
		}
		u.serve("https://cdn.test/hop/10", []byte("not a model"))
		u.handle(r.Files[0].URL, redirect("https://cdn.test/hop/0"))
		err := fails(t, f, r, ErrFailed)
		if !strings.Contains(err.Error(), "redirects") {
			t.Errorf("error = %v", err)
		}
	})
	t.Run("to plain HTTP", func(t *testing.T) {
		u, f := newUpstream(t)
		r := zhRecipe(u)
		u.handle(r.Files[0].URL, redirect("http://cdn.test/blob/model"))
		fails(t, f, r, ErrFailed)
	})
	for _, to := range []string{"https://10.1.2.3/blob", "https://169.254.169.254/latest/meta-data", "https://[fd00::1]/blob", "https://192.168.1.1:8443/blob"} {
		t.Run("to a private address "+to, func(t *testing.T) {
			u, f := newUpstream(t)
			r := zhRecipe(u)
			u.handle(r.Files[0].URL, redirect(to))
			err := fails(t, f, r, ErrFailed)
			if !strings.Contains(err.Error(), "blocked") {
				t.Errorf("error = %v", err)
			}
		})
	}
}

func TestTheDialerRefusesPrivateAddresses(t *testing.T) {
	// The production fetcher: no loopback either. The dial is refused
	// before any connection, whatever name led there.
	var f Fetcher
	for _, a := range []string{"127.0.0.1", "::1", "10.0.0.1", "192.168.0.1", "169.254.169.254", "fd00::1", "100.64.0.1"} {
		if f.allowed(netip.MustParseAddr(a)) {
			t.Errorf("%s allowed", a)
		}
	}
	if !f.allowed(netip.MustParseAddr("140.82.112.3")) {
		t.Error("a public address refused")
	}
	u, test := newUpstream(t)
	r := zhRecipe(u)
	f.rootCAs, f.hosts = test.rootCAs, test.hosts // the loopback server, without allowLoopback
	_, err := f.client().Get(r.Files[0].URL)
	if !errors.Is(err, netguard.ErrBlocked) {
		t.Fatalf("Get = %v, want ErrBlocked", err)
	}
	// The test hook admits loopback only, never another private address.
	if test.allowed(netip.MustParseAddr("10.0.0.1")) || !test.allowed(netip.MustParseAddr("127.0.0.1")) {
		t.Error("the test policy is not loopback only")
	}
}

func TestTheClientUsesNoProxy(t *testing.T) {
	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:1")
	var f Fetcher
	tr := f.client().Transport.(*http.Transport)
	if tr.Proxy != nil {
		t.Error("the transport has a proxy function")
	}
	if !tr.DisableCompression {
		t.Error("the transport asks for compression")
	}
}

func TestCancelRemovesTheStage(t *testing.T) {
	u, f := newUpstream(t)
	r := zhRecipe(u)
	big := strings.Repeat("x", 1<<20)
	r.Files[0].Bytes, r.Files[0].SHA256 = int64(len(big)), sum([]byte(big))
	release := make(chan struct{})
	defer close(release)
	u.handle(r.Files[0].URL, func(w http.ResponseWriter, req *http.Request) {
		w.Write([]byte(big[:len(big)/2]))
		w.(http.Flusher).Flush()
		select {
		case <-req.Context().Done():
		case <-release:
		}
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	tmp := t.TempDir()
	var once sync.Once
	_, err := f.Install(ctx, dbtest.Open(t), r, tmp, func(p Progress) {
		if p.Done > 0 {
			once.Do(cancel)
		}
	}, packs.WithSpeechStore(t.TempDir()))
	if !errors.Is(err, context.Canceled) || errors.Is(err, ErrFailed) {
		t.Fatalf("Install = %v, want a cancellation", err)
	}
	emptyDir(t, tmp)

	out := filepath.Join(t.TempDir(), "p")
	ctx2, cancel2 := context.WithCancel(context.Background())
	var once2 sync.Once
	err = f.Fetch(ctx2, r, out, func(p Progress) {
		if p.Done > 0 {
			once2.Do(cancel2)
		}
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Fetch = %v, want a cancellation", err)
	}
	emptyDir(t, filepath.Dir(out))
}

func TestOneFetchAtATime(t *testing.T) {
	u, f := newUpstream(t)
	r := zhRecipe(u)
	started := make(chan struct{})
	release := make(chan struct{})
	u.handle(r.Files[0].URL, func(w http.ResponseWriter, req *http.Request) {
		close(started)
		select {
		case <-release:
		case <-req.Context().Done():
			return
		}
		w.Write([]byte("not a model"))
	})
	done := make(chan error, 1)
	go func() { done <- f.Fetch(context.Background(), r, filepath.Join(t.TempDir(), "a"), nil) }()
	select {
	case <-started:
	case <-time.After(10 * time.Second):
		t.Fatal("the first fetch did not start")
	}
	if err := f.Fetch(context.Background(), r, filepath.Join(t.TempDir(), "b"), nil); !errors.Is(err, ErrBusy) {
		t.Errorf("second Fetch = %v, want ErrBusy", err)
	}
	if _, err := f.Install(context.Background(), nil, r, t.TempDir(), nil); !errors.Is(err, ErrBusy) {
		t.Errorf("Install during a fetch = %v, want ErrBusy", err)
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatalf("first Fetch: %v", err)
	}
	// Free again.
	u.unhandle(r.Files[0].URL)
	if err := f.Fetch(context.Background(), r, filepath.Join(t.TempDir(), "c"), nil); err != nil {
		t.Errorf("Fetch after the first: %v", err)
	}
}

func TestNothingIsFetchedForAnUnpinnedRecipe(t *testing.T) {
	u, f := newUpstream(t)
	r := zhRecipe(u)
	r.Files[2].SHA256 = ""
	err := fails(t, f, r, ErrUnpinned)
	if len(u.requests()) != 0 {
		t.Errorf("%d requests for an unpinned recipe (%v)", len(u.requests()), err)
	}
	r = zhRecipe(u)
	// A licence text that is not embedded is refused before any request.
	r.LicenceFiles = append(r.LicenceFiles, "NOT-COMMITTED-LICENSE.txt")
	fails(t, f, r, ErrRecipe)
	if len(u.requests()) != 0 {
		t.Errorf("%d requests for a recipe without its licence text", len(u.requests()))
	}
}

func TestTimeoutScalesWithSize(t *testing.T) {
	if timeoutFor(0) != baseTimeout {
		t.Errorf("timeoutFor(0) = %v", timeoutFor(0))
	}
	// The larger model at the slowest rate still fits its timeout.
	if got := timeoutFor(127356597); got < 15*time.Minute || got > 20*time.Minute {
		t.Errorf("timeoutFor(127 MB) = %v", got)
	}
}
