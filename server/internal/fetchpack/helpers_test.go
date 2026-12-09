package fetchpack

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"qinqin/internal/pack"
)

// The fake upstream answers for these hosts; the test fetcher dials them at
// the TLS test server, whose certificate names them.
var fakeHosts = []string{"huggingface.co", "github.com", "cdn.test"}

const (
	jaBase = "https://huggingface.co/onnx-community/Kokoro-82M-v1.0-ONNX/resolve/1939ad2a8e416c0acfeecc08a694d14ef25f2231/"
	zhBase = "https://huggingface.co/onnx-community/Kokoro-82M-v1.1-zh-ONNX/resolve/6cc0f0d2ebe369a68b0df87c2b65c1af8c0ac3e3/"
	dictTo = "https://github.com/jpreprocess/jpreprocess/releases/download/v0.17.0/naist-jdic-jpreprocess.tar.gz"
)

func sum(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// upstream is a TLS server for fakeHosts that serves bodies by path (any
// host); a handler for a path replaces the plain answer.
type upstream struct {
	srv      *httptest.Server
	mu       sync.Mutex
	bodies   map[string][]byte
	handlers map[string]http.HandlerFunc
	agents   []string
}

func newUpstream(t *testing.T) (*upstream, *Fetcher) {
	t.Helper()
	u := &upstream{bodies: map[string][]byte{}, handlers: map[string]http.HandlerFunc{}}
	u.srv = httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u.mu.Lock()
		u.agents = append(u.agents, r.Header.Get("User-Agent"))
		h, okH := u.handlers[r.URL.Path]
		b, okB := u.bodies[r.URL.Path]
		u.mu.Unlock()
		switch {
		case okH:
			h(w, r)
		case okB:
			w.Write(b)
		default:
			http.NotFound(w, r)
		}
	}))
	cert, pool := testCert(t)
	u.srv.TLS = &tls.Config{Certificates: []tls.Certificate{cert}}
	u.srv.StartTLS()
	t.Cleanup(u.srv.Close)
	addr := u.srv.Listener.Addr().String()
	hosts := map[string]string{}
	for _, h := range fakeHosts {
		hosts[net.JoinHostPort(h, "443")] = addr
	}
	return u, &Fetcher{allowLoopback: true, rootCAs: pool, hosts: hosts}
}

// serve answers url's path with body.
func (u *upstream) serve(url string, body []byte) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.bodies[urlPath(url)] = body
}

// handle answers url's path with h.
func (u *upstream) handle(url string, h http.HandlerFunc) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.handlers[urlPath(url)] = h
}

// unhandle drops url's handler.
func (u *upstream) unhandle(url string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	delete(u.handlers, urlPath(url))
}

func urlPath(url string) string {
	rest := url[strings.Index(url, "://")+3:]
	return rest[strings.Index(rest, "/"):]
}

// testCert is a self-signed certificate for fakeHosts and its pool.
func testCert(t *testing.T) (tls.Certificate, *x509.CertPool) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "fetchpack test"},
		DNSNames:              fakeHosts,
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(leaf)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: leaf}, pool
}

// zhRecipe is a tiny Chinese recipe at the real URLs, served by u.
func zhRecipe(u *upstream) Recipe {
	r := Recipe{ID: "kokoro-zh", Type: pack.TypeSpeech, Language: "zh", Name: "Kokoro Chinese voice", Version: "1.1-zh-test",
		License: "Apache-2.0", Attribution: "test", LicenceFiles: []string{"APACHE-2.0.txt", "KOKORO-ATTRIBUTION.md"}}
	for _, f := range []struct{ name, role, voice, path, body string }{
		{"model_quantized.onnx", "model", "", "onnx/model_quantized.onnx", "not a model"},
		{"zf_001.bin", "voice", "female", "voices/zf_001.bin", "female voice"},
		{"zm_010.bin", "voice", "male", "voices/zm_010.bin", "male voice"},
		{"tokenizer.json", "tokenizer", "", "tokenizer.json", `{"model":{"vocab":{}}}`},
	} {
		url := zhBase + f.path
		u.serve(url, []byte(f.body))
		r.Files = append(r.Files, RemoteFile{Name: f.name, Role: f.role, Voice: f.voice, URL: url, Bytes: int64(len(f.body)), SHA256: sum([]byte(f.body))})
	}
	return r
}

// entry is one tar entry of a test archive.
type entry struct {
	name     string
	typ      byte
	body     string
	linkname string
	size     int64 // header size when not len(body)
}

// tarball builds a .tar.gz of entries.
func tarball(t *testing.T, entries []entry) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	for _, e := range entries {
		size := int64(len(e.body))
		if e.typ != tar.TypeReg {
			size = 0
		}
		hdr := &tar.Header{Name: e.name, Typeflag: e.typ, Mode: 0o644, Size: size, Linkname: e.linkname, ModTime: time.Unix(0, 0)}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatal(err)
		}
		if size > 0 {
			if _, err := tw.Write([]byte(e.body)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// dictEntries are the nine dictionary files plus the directory entry, as
// the real archive holds them.
func dictEntries() []entry {
	out := []entry{{name: pack.SpeechDictDir + "/", typ: tar.TypeDir}}
	for _, f := range pack.SpeechDictFiles {
		out = append(out, entry{name: pack.SpeechDictDir + "/" + f, typ: tar.TypeReg, body: "dictionary part " + f})
	}
	return out
}

// dictArchive is the Archive pinning dictEntries' members, for body.
func dictArchive(body []byte) Archive {
	a := Archive{URL: dictTo, Bytes: int64(len(body)), SHA256: sum(body)}
	for _, e := range dictEntries() {
		if e.typ != tar.TypeReg {
			continue
		}
		a.Members = append(a.Members, Member{Member: e.name, Name: e.name, Role: pack.RoleG2PDict, Bytes: int64(len(e.body)), SHA256: sum([]byte(e.body))})
	}
	return a
}

// jaRecipe is a tiny Japanese recipe with the dictionary archive, served by
// u. Its licence files leave out the jpreprocess LICENSE, whose text is not
// committed yet (pendingLicences).
func jaRecipe(t *testing.T, u *upstream) Recipe {
	t.Helper()
	r := Recipe{ID: "kokoro-ja", Type: pack.TypeSpeech, Language: "ja", Name: "Kokoro Japanese voice", Version: "1.0-test",
		License: "Apache-2.0 AND BSD-3-Clause", Attribution: "test", LicenceFiles: []string{"APACHE-2.0.txt", "NAIST-JDIC-NOTICE.txt", "KOKORO-ATTRIBUTION.md"}}
	for _, f := range []struct{ name, role, voice, path, body string }{
		{"model_quantized.onnx", "model", "", "onnx/model_quantized.onnx", "not a ja model"},
		{"jf_alpha.bin", "voice", "female", "voices/jf_alpha.bin", "female ja voice"},
		{"jm_kumo.bin", "voice", "male", "voices/jm_kumo.bin", "male ja voice"},
		{"tokenizer.json", "tokenizer", "", "tokenizer.json", `{"model":{"vocab":{"a":1}}}`},
	} {
		url := jaBase + f.path
		u.serve(url, []byte(f.body))
		r.Files = append(r.Files, RemoteFile{Name: f.name, Role: f.role, Voice: f.voice, URL: url, Bytes: int64(len(f.body)), SHA256: sum([]byte(f.body))})
	}
	body := tarball(t, dictEntries())
	u.serve(dictTo, body)
	r.Archives = []Archive{dictArchive(body)}
	return r
}

// requests is the User-Agent of every request so far.
func (u *upstream) requests() []string {
	u.mu.Lock()
	defer u.mu.Unlock()
	return append([]string(nil), u.agents...)
}
