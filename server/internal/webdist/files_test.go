package webdist_test

import (
	"bytes"
	"compress/gzip"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"qinqin/internal/webdist"
)

func gz(t testing.TB, data []byte) []byte {
	t.Helper()
	var b bytes.Buffer
	zw := gzip.NewWriter(&b)
	if _, err := zw.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

const (
	appJS    = "_app/immutable/chunks/app.abc123.js"
	brStored = "brotli bytes" // the server never decodes a copy; any shorter bytes stand in
)

// compressedFS is a build with precompressed copies as adapter-static's
// precompress writes them: index.html and a hashed chunk with both, the
// worker with only a gzip copy, and a stylesheet whose copy is not smaller.
func compressedFS(t testing.TB) (fstest.MapFS, []byte) {
	js := []byte(strings.Repeat("export const word = 'qinqin';\n", 200))
	index := []byte("<!doctype html><title>qinqin</title>" + strings.Repeat("<p>qinqin</p>", 100))
	sw := []byte(strings.Repeat("self.addEventListener('fetch',()=>{});\n", 50))
	return fstest.MapFS{
		"index.html":                  {Data: index},
		"index.html.br":               {Data: []byte("index brotli")},
		"index.html.gz":               {Data: gz(t, index)},
		appJS:                         {Data: js},
		appJS + ".br":                 {Data: []byte(brStored)},
		appJS + ".gz":                 {Data: gz(t, js)},
		"service-worker.js":           {Data: sw},
		"service-worker.js.gz":        {Data: gz(t, sw)},
		"_app/immutable/assets/a.css": {Data: []byte("a{}")},
		"_app/immutable/assets/a.css.gz": {
			Data: []byte("a gzip copy longer than the file"),
		},
	}, js
}

func do(h http.Handler, method, target string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestETagAndNotModified(t *testing.T) {
	fsys, _ := compressedFS(t)
	h := webdist.Handler(fsys)
	for _, target := range []string{"/" + appJS, "/service-worker.js", "/", "/entry/5"} {
		first := do(h, http.MethodGet, target, nil)
		etag := first.Header().Get("ETag")
		if first.Code != http.StatusOK || !strings.HasPrefix(etag, `"`) || len(etag) != 34 {
			t.Fatalf("%s: status %d, ETag %q, want 200 and a strong 32-hex ETag", target, first.Code, etag)
		}
		again := do(h, http.MethodGet, target, map[string]string{"If-None-Match": etag})
		if again.Code != http.StatusNotModified || again.Body.Len() != 0 {
			t.Errorf("%s: revalidation = %d with %d bytes, want an empty 304", target, again.Code, again.Body.Len())
		}
		if got := again.Header().Get("ETag"); got != etag {
			t.Errorf("%s: 304 ETag = %q, want %q", target, got, etag)
		}
		if got, want := again.Header().Get("Cache-Control"), first.Header().Get("Cache-Control"); got != want {
			t.Errorf("%s: 304 Cache-Control = %q, want %q", target, got, want)
		}
		stale := do(h, http.MethodGet, target, map[string]string{"If-None-Match": `"0000"`})
		if stale.Code != http.StatusOK {
			t.Errorf("%s: stale validator = %d, want 200", target, stale.Code)
		}
	}
	// Different bytes, different validators.
	if a, b := do(h, http.MethodGet, "/"+appJS, nil).Header().Get("ETag"), do(h, http.MethodGet, "/", nil).Header().Get("ETag"); a == b {
		t.Errorf("two files share the ETag %s", a)
	}
}

func TestEncodingNegotiation(t *testing.T) {
	fsys, js := compressedFS(t)
	h := webdist.Handler(fsys)
	cases := []struct {
		accept, coding string
		body           []byte
	}{
		{"gzip, deflate, br, zstd", "br", []byte(brStored)},
		{"gzip, deflate", "gzip", fsys[appJS+".gz"].Data},
		{"br;q=0.5, gzip", "gzip", fsys[appJS+".gz"].Data},
		{"br, gzip;q=0.8", "br", []byte(brStored)},
		{"*", "br", []byte(brStored)},
		{"br;q=0, gzip;q=0", "", js},
		{"identity", "", js},
		{"", "", js},
	}
	identityETag := do(h, http.MethodGet, "/"+appJS, nil).Header().Get("ETag")
	for _, c := range cases {
		rec := do(h, http.MethodGet, "/"+appJS, map[string]string{"Accept-Encoding": c.accept})
		hd := rec.Header()
		if rec.Code != http.StatusOK || hd.Get("Content-Encoding") != c.coding || !bytes.Equal(rec.Body.Bytes(), c.body) {
			t.Errorf("Accept-Encoding %q: %d, coding %q, %d bytes; want 200, %q, %d bytes",
				c.accept, rec.Code, hd.Get("Content-Encoding"), rec.Body.Len(), c.coding, len(c.body))
		}
		if got := hd.Get("Content-Length"); got != strconv.Itoa(len(c.body)) {
			t.Errorf("Accept-Encoding %q: Content-Length %q, want %d", c.accept, got, len(c.body))
		}
		if got := hd.Get("Content-Type"); !strings.HasPrefix(got, "text/javascript") {
			t.Errorf("Accept-Encoding %q: Content-Type %q, want the file's own", c.accept, got)
		}
		if got := hd.Values("Vary"); len(got) != 1 || got[0] != "Accept-Encoding" {
			t.Errorf("Accept-Encoding %q: Vary %q, want Accept-Encoding", c.accept, got)
		}
		if got := hd.Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
			t.Errorf("Accept-Encoding %q: Cache-Control %q", c.accept, got)
		}
		if etag := hd.Get("ETag"); (c.coding == "") != (etag == identityETag) {
			t.Errorf("Accept-Encoding %q: ETag %s, identity %s: each stored form has its own", c.accept, etag, identityETag)
		}
	}
}

func TestCompressedRevalidation(t *testing.T) {
	fsys, _ := compressedFS(t)
	h := webdist.Handler(fsys)
	br := map[string]string{"Accept-Encoding": "br"}
	etag := do(h, http.MethodGet, "/", br).Header().Get("ETag")
	rec := do(h, http.MethodGet, "/", map[string]string{"Accept-Encoding": "br", "If-None-Match": etag})
	if rec.Code != http.StatusNotModified || rec.Header().Get("Content-Encoding") != "" || rec.Header().Get("Content-Length") != "" {
		t.Errorf("br revalidation = %d %v, want a bare 304", rec.Code, rec.Header())
	}
	if rec.Header().Get("Vary") != "Accept-Encoding" {
		t.Errorf("304 Vary = %q, want Accept-Encoding", rec.Header().Get("Vary"))
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("index 304 Cache-Control = %q, want no-store", got)
	}
	// A client holding the plain file's ETag that now accepts br gets the br
	// copy: the copy has its own validator, so the plain one does not match.
	plain := do(h, http.MethodGet, "/", nil).Header().Get("ETag")
	if plain == etag {
		t.Fatalf("plain and br ETags are both %s", plain)
	}
	rec = do(h, http.MethodGet, "/", map[string]string{"Accept-Encoding": "br", "If-None-Match": plain})
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Encoding") != "br" || rec.Header().Get("ETag") != etag ||
		rec.Body.String() != string(fsys["index.html.br"].Data) {
		t.Errorf("plain ETag with br = %d %v, want 200 with the br copy", rec.Code, rec.Header())
	}
}

func TestHeadOfCompressedCopy(t *testing.T) {
	fsys, _ := compressedFS(t)
	rec := do(webdist.Handler(fsys), http.MethodHead, "/"+appJS, map[string]string{"Accept-Encoding": "br"})
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 || rec.Header().Get("Content-Encoding") != "br" ||
		rec.Header().Get("Content-Length") != strconv.Itoa(len(brStored)) {
		t.Errorf("HEAD = %d, %d bytes, %v", rec.Code, rec.Body.Len(), rec.Header())
	}
}

func TestRangesAddressThePlainFile(t *testing.T) {
	fsys, js := compressedFS(t)
	h := webdist.Handler(fsys)
	rec := do(h, http.MethodGet, "/"+appJS, map[string]string{"Accept-Encoding": "br, gzip", "Range": "bytes=7-11"})
	if rec.Code != http.StatusPartialContent || rec.Header().Get("Content-Encoding") != "" || rec.Body.String() != string(js[7:12]) {
		t.Errorf("range = %d %q %q, want 206 of the plain bytes", rec.Code, rec.Header().Get("Content-Encoding"), rec.Body.String())
	}
	if got := rec.Header().Get("Content-Range"); got != "bytes 7-11/"+strconv.Itoa(len(js)) {
		t.Errorf("Content-Range = %q", got)
	}
	// If-Range with the plain file's validator resumes; another validator gets the whole file.
	etag := do(h, http.MethodGet, "/"+appJS, nil).Header().Get("ETag")
	rec = do(h, http.MethodGet, "/"+appJS, map[string]string{"Range": "bytes=0-3", "If-Range": etag})
	if rec.Code != http.StatusPartialContent {
		t.Errorf("If-Range current = %d, want 206", rec.Code)
	}
	rec = do(h, http.MethodGet, "/"+appJS, map[string]string{"Range": "bytes=0-3", "If-Range": `"old"`})
	if rec.Code != http.StatusOK || rec.Body.Len() != len(js) {
		t.Errorf("If-Range stale = %d with %d bytes, want the whole file", rec.Code, rec.Body.Len())
	}
	// A precondition other than If-None-Match is answered from the plain file.
	rec = do(h, http.MethodGet, "/"+appJS, map[string]string{"Accept-Encoding": "br", "If-Match": `"other"`})
	if rec.Code != http.StatusPreconditionFailed || rec.Header().Get("Content-Encoding") != "" {
		t.Errorf("If-Match mismatch = %d %q, want 412 without a coding", rec.Code, rec.Header().Get("Content-Encoding"))
	}
}

func TestMissingOrLargerCopyFallsBack(t *testing.T) {
	fsys, _ := compressedFS(t)
	h := webdist.Handler(fsys)
	// The worker has only a gzip copy: a br-only browser gets the plain file.
	rec := do(h, http.MethodGet, "/service-worker.js", map[string]string{"Accept-Encoding": "br"})
	if rec.Header().Get("Content-Encoding") != "" || rec.Body.String() != string(fsys["service-worker.js"].Data) {
		t.Errorf("br-only worker: coding %q", rec.Header().Get("Content-Encoding"))
	}
	if rec.Header().Get("Cache-Control") != "no-cache" || rec.Header().Get("Vary") != "Accept-Encoding" {
		t.Errorf("worker headers = %v", rec.Header())
	}
	rec = do(h, http.MethodGet, "/service-worker.js", map[string]string{"Accept-Encoding": "gzip, br"})
	if rec.Header().Get("Content-Encoding") != "gzip" {
		t.Errorf("gzip worker: coding %q, want gzip", rec.Header().Get("Content-Encoding"))
	}
	// A copy that is not smaller than the file is never sent, and the answer does not vary.
	rec = do(h, http.MethodGet, "/_app/immutable/assets/a.css", map[string]string{"Accept-Encoding": "gzip"})
	if rec.Header().Get("Content-Encoding") != "" || rec.Body.String() != "a{}" || rec.Header().Get("Vary") != "" {
		t.Errorf("larger copy: coding %q, body %q, Vary %q", rec.Header().Get("Content-Encoding"), rec.Body.String(), rec.Header().Get("Vary"))
	}
	// SPA fallback routes get the compressed index like / does.
	rec = do(h, http.MethodGet, "/entry/5", map[string]string{"Accept-Encoding": "br"})
	if rec.Header().Get("Content-Encoding") != "br" || rec.Body.String() != "index brotli" || rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("fallback: %v %q", rec.Header(), rec.Body.String())
	}
}

func TestCopiesAreNotServedAtTheirOwnPath(t *testing.T) {
	fsys, _ := compressedFS(t)
	fsys["release.tar.gz"] = &fstest.MapFile{Data: []byte("an archive with no plain file beside it")}
	h := webdist.Handler(fsys)
	index := string(fsys["index.html"].Data)
	for _, target := range []string{"/index.html.br", "/index.html.gz", "/" + appJS + ".br", "/service-worker.js.gz", "/_app/immutable/assets/a.css.gz"} {
		rec := do(h, http.MethodGet, target, nil)
		if rec.Code != http.StatusOK || rec.Body.String() != index || rec.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s = %d %q (Cache-Control %q), want the SPA index", target, rec.Code, rec.Body.String(), rec.Header().Get("Cache-Control"))
		}
	}
	// A .gz file that is not a copy of another file is served as itself.
	rec := do(h, http.MethodGet, "/release.tar.gz", nil)
	if rec.Body.String() != string(fsys["release.tar.gz"].Data) {
		t.Errorf("release.tar.gz body = %q", rec.Body.String())
	}
}

// noSeekFS hides Seek from the files of a MapFS.
type noSeekFS struct{ fstest.MapFS }

type noSeekFile struct{ fs.File }

func (f noSeekFS) Open(name string) (fs.File, error) {
	file, err := f.MapFS.Open(name)
	if err != nil {
		return nil, err
	}
	return noSeekFile{file}, nil
}

func TestFileThatCannotSeekIsAnError(t *testing.T) {
	fsys, _ := compressedFS(t)
	rec := do(webdist.Handler(noSeekFS{fsys}), http.MethodGet, "/"+appJS, map[string]string{"Accept-Encoding": "br"})
	hd := rec.Header()
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	// The failed file's headers are not left on the error answer.
	if hd.Get("Cache-Control") != "no-store" || hd.Get("Vary") != "" || hd.Get("ETag") != "" || hd.Get("Content-Encoding") != "" {
		t.Errorf("500 headers = %v", hd)
	}
}

// BenchmarkServeLargeChunk serves a 1.2 MB chunk (the size of the largest
// file of the real build) to a discarding writer: the bytes come straight
// from the file system, not from a per-request copy.
func BenchmarkServeLargeChunk(b *testing.B) {
	big := bytes.Repeat([]byte("export const word = 'qinqin';\n"), 1_242_000/30)
	h := webdist.Handler(fstest.MapFS{"index.html": {Data: []byte("<!doctype html>")}, appJS: {Data: big}})
	req := httptest.NewRequest(http.MethodGet, "/"+appJS, nil)
	w := discard{http.Header{}}
	b.ReportAllocs()
	for b.Loop() {
		clear(w.h)
		h.ServeHTTP(w, req)
	}
}

type discard struct{ h http.Header }

func (d discard) Header() http.Header               { return d.h }
func (discard) Write(p []byte) (int, error)         { return len(p), nil }
func (discard) WriteHeader(int)                     {}
func (discard) ReadFrom(r io.Reader) (int64, error) { return io.Copy(io.Discard, r) }
