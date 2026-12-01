package offsite

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/net/webdav"

	"qinqin/internal/netguard"
)

// fakeS3 is a minimal in-process S3: path-style PUT, GET, DELETE and
// ListObjectsV2 (with a small page size so continuation is exercised). It
// checks every request's signature (recomputed from the request it got)
// and that a PUT's body matches its signed payload hash.
type fakeS3 struct {
	t                 *testing.T
	bucket            string
	access, secret    string
	region            string
	pageSize          int
	mu                sync.Mutex
	objects           map[string][]byte
	requests          []string
	failPut, failList int // answer this status to PUT / list when non-zero
}

func newFakeS3(t *testing.T) (*fakeS3, *httptest.Server) {
	f := &fakeS3{t: t, bucket: "backups", access: "AKIDTEST", secret: "s3cr3t/KEY+value", region: "eu-central-1", pageSize: 2, objects: map[string][]byte{}}
	srv := httptest.NewTLSServer(f)
	t.Cleanup(srv.Close)
	return f, srv
}

func (f *fakeS3) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = append(f.requests, r.Method+" "+r.URL.RequestURI())
	// Signature: re-sign a copy with the same date and compare.
	at, err := time.Parse("20060102T150405Z", r.Header.Get("X-Amz-Date"))
	if err != nil {
		http.Error(w, "no date", http.StatusForbidden)
		return
	}
	cp, _ := http.NewRequest(r.Method, "https://"+r.Host+r.URL.RequestURI(), nil)
	for k, v := range r.Header {
		if k != "Authorization" && k != "X-Amz-Date" && k != "X-Amz-Content-Sha256" {
			cp.Header[k] = v
		}
	}
	signV4(cp, r.Header.Get("X-Amz-Content-Sha256"), f.access, f.secret, f.region, at)
	if cp.Header.Get("Authorization") != r.Header.Get("Authorization") {
		http.Error(w, "<Error><Code>SignatureDoesNotMatch</Code></Error>", http.StatusForbidden)
		return
	}
	if r.Method == http.MethodPut {
		h := sha256.Sum256(body)
		if hex.EncodeToString(h[:]) != r.Header.Get("X-Amz-Content-Sha256") {
			http.Error(w, "<Error><Code>XAmzContentSHA256Mismatch</Code></Error>", http.StatusBadRequest)
			return
		}
	}
	p := strings.TrimPrefix(r.URL.Path, "/")
	bucket, key, _ := strings.Cut(p, "/")
	if bucket != f.bucket {
		http.Error(w, "<Error><Code>NoSuchBucket</Code></Error>", http.StatusNotFound)
		return
	}
	switch {
	case r.Method == http.MethodGet && key == "" && r.URL.Query().Get("list-type") == "2":
		if f.failList != 0 {
			w.WriteHeader(f.failList)
			return
		}
		f.list(w, r.URL.Query())
	case r.Method == http.MethodPut && key != "":
		if f.failPut != 0 {
			w.WriteHeader(f.failPut)
			return
		}
		f.objects[key] = body
	case r.Method == http.MethodGet && key != "":
		b, ok := f.objects[key]
		if !ok {
			http.Error(w, "<Error><Code>NoSuchKey</Code></Error>", http.StatusNotFound)
			return
		}
		w.Write(b)
	case r.Method == http.MethodDelete && key != "":
		delete(f.objects, key)
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "unsupported", http.StatusNotImplemented)
	}
}

func (f *fakeS3) list(w http.ResponseWriter, q url.Values) {
	prefix, delim := q.Get("prefix"), q.Get("delimiter")
	size := f.pageSize
	if m, err := strconv.Atoi(q.Get("max-keys")); err == nil && m < size {
		size = m
	}
	var keys []string
	for k := range f.objects {
		if strings.HasPrefix(k, prefix) && (delim == "" || !strings.Contains(k[len(prefix):], delim)) {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	start := 0
	if tok := q.Get("continuation-token"); tok != "" {
		start, _ = strconv.Atoi(strings.TrimPrefix(tok, "tok "))
	}
	end := min(start+size, len(keys))
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?><ListBucketResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/">`)
	for _, k := range keys[start:end] {
		b.WriteString("<Contents><Key>")
		xml.EscapeText(&b, []byte(k))
		b.WriteString("</Key><Size>1</Size></Contents>")
	}
	if end < len(keys) {
		fmt.Fprintf(&b, "<IsTruncated>true</IsTruncated><NextContinuationToken>tok %d</NextContinuationToken>", end)
	} else {
		b.WriteString("<IsTruncated>false</IsTruncated>")
	}
	b.WriteString("</ListBucketResult>")
	w.Header().Set("Content-Type", "application/xml")
	w.Write(b.Bytes())
}

func (f *fakeS3) keys() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for k := range f.objects {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// testNet trusts srv's certificate and allows loopback.
func testNet(srv *httptest.Server) Net {
	pool := srv.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs
	return Net{Policy: netguard.GuardPolicy{AllowPrivate: true}, RootCAs: pool}
}

func (f *fakeS3) target(srv *httptest.Server, prefix string) *S3 {
	u, err := ParseHTTPS(srv.URL, netguard.GuardPolicy{AllowPrivate: true})
	if err != nil {
		f.t.Fatal(err)
	}
	return &S3{Endpoint: u, Region: f.region, Bucket: f.bucket, Prefix: prefix, PathStyle: true, AccessKey: f.access, SecretKey: f.secret, Net: testNet(srv)}
}

// newWebDAV serves an in-memory WebDAV folder tree (golang.org/x/net/webdav)
// behind Basic authentication.
func newWebDAV(t *testing.T, user, pass string) (*webdav.Handler, *httptest.Server) {
	h := &webdav.Handler{FileSystem: webdav.NewMemFS(), LockSystem: webdav.NewMemLS()}
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, p, ok := r.BasicAuth()
		if !ok || u != user || p != pass {
			w.Header().Set("WWW-Authenticate", `Basic realm="dav"`)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		h.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	return h, srv
}
