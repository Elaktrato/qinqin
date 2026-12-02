package offsite

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/netguard"
)

func sum(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// exercise runs the same round trip on any target.
func exercise(t *testing.T, tg Target) {
	t.Helper()
	ctx := context.Background()
	if err := tg.Prepare(ctx); err != nil {
		t.Fatalf("prepare: %v", err)
	}
	for _, n := range []string{"b", "a", "c"} {
		body := []byte("content of " + n)
		if err := tg.Put(ctx, n, strings.NewReader(string(body)), int64(len(body)), sum(body)); err != nil {
			t.Fatalf("put %s: %v", n, err)
		}
	}
	names, err := tg.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(names)
	if !slices.Equal(names, []string{"a", "b", "c"}) {
		t.Fatalf("list = %v", names)
	}
	rc, err := tg.Get(ctx, "b")
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(rc)
	rc.Close()
	if string(got) != "content of b" {
		t.Fatalf("get = %q", got)
	}
	if err := tg.Delete(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	if err := tg.Delete(ctx, "a"); err != nil {
		t.Fatalf("deleting a missing object: %v", err)
	}
	if _, err := tg.Get(ctx, "a"); CodeOf(err) != CodeNotFound {
		t.Fatalf("get of a deleted object: %v", err)
	}
	names, _ = tg.List(ctx)
	slices.Sort(names)
	if !slices.Equal(names, []string{"b", "c"}) {
		t.Fatalf("list after delete = %v", names)
	}
}

func TestS3RoundTrip(t *testing.T) {
	f, srv := newFakeS3(t)
	tg := f.target(srv, "qinqin/daily/")
	exercise(t, tg)
	// A key outside the prefix or in a sub-folder is never listed.
	f.objects["other/x"] = []byte("x")
	f.objects["qinqin/daily/sub/y"] = []byte("y")
	names, err := tg.List(context.Background())
	if err != nil || len(names) != 2 {
		t.Fatalf("list with foreign keys = %v, %v", names, err)
	}
	if got := f.keys(); !slices.Contains(got, "qinqin/daily/b") {
		t.Fatalf("stored keys = %v", got)
	}
}

func TestS3ErrorsAreCodedAndCarryNoSecret(t *testing.T) {
	f, srv := newFakeS3(t)
	tg := f.target(srv, "")
	tg.SecretKey = "wrong-secret"
	err := tg.Prepare(context.Background())
	if CodeOf(err) != CodeDenied {
		t.Fatalf("wrong secret: %v", err)
	}
	if strings.Contains(err.Error(), "wrong-secret") || strings.Contains(err.Error(), srv.URL) || strings.Contains(err.Error(), "127.0.0.1") {
		t.Fatalf("the error names a secret or the address: %v", err)
	}
	tg = f.target(srv, "")
	tg.Bucket = "missing"
	if err := tg.Prepare(context.Background()); CodeOf(err) != CodeNotFound {
		t.Fatalf("missing bucket: %v", err)
	}
	tg = f.target(srv, "")
	if err := tg.Put(context.Background(), "x", strings.NewReader("abc"), 3, sum([]byte("abd"))); CodeOf(err) != CodeTarget {
		t.Fatalf("a body that does not match its hash: %v", err)
	}
	if err := tg.Put(context.Background(), "x", strings.NewReader(""), MaxObject+1, ""); CodeOf(err) != CodeTooLarge {
		t.Fatalf("over 5 GiB: %v", err)
	}
}

func TestTargetsRefuseBlockedAddressesAndUntrustedCertificates(t *testing.T) {
	f, srv := newFakeS3(t)
	tg := f.target(srv, "")
	tg.Net.Policy = netguard.GuardPolicy{} // loopback not allowed
	if err := tg.Prepare(context.Background()); CodeOf(err) != CodeBlocked {
		t.Fatalf("loopback without the private switch: %v", err)
	}
	tg = f.target(srv, "")
	tg.Net.RootCAs = nil // the system pool does not know the test certificate
	if err := tg.Prepare(context.Background()); CodeOf(err) != CodeTLS {
		t.Fatalf("untrusted certificate: %v", err)
	}
}

func TestRedirectsAreNotFollowed(t *testing.T) {
	var hit bool
	other := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hit = true }))
	defer other.Close()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL+"/steal", http.StatusTemporaryRedirect)
	}))
	defer srv.Close()
	u, _ := ParseHTTPS(srv.URL+"/dav/", netguard.GuardPolicy{AllowPrivate: true})
	d := &WebDAV{Folder: u, Username: "me", Password: "pw", Net: testNet(srv)}
	if err := d.Put(context.Background(), "x", strings.NewReader("a"), 1, ""); CodeOf(err) != CodeTarget {
		t.Fatalf("redirect: %v", err)
	}
	if hit {
		t.Fatal("the redirect was followed (with the credentials)")
	}
}

func TestWebDAVRoundTripCreatesItsFolder(t *testing.T) {
	_, srv := newWebDAV(t, "me", "pa ss:word")
	u, err := ParseHTTPS(srv.URL+"/qinqin%20backups", netguard.GuardPolicy{AllowPrivate: true})
	if err != nil {
		t.Fatal(err)
	}
	exercise(t, &WebDAV{Folder: u, Username: "me", Password: "pa ss:word", Net: testNet(srv)})
	d := &WebDAV{Folder: u, Username: "me", Password: "wrong", Net: testNet(srv)}
	if _, err := d.List(context.Background()); CodeOf(err) != CodeDenied {
		t.Fatalf("wrong password: %v", err)
	}
}

func TestLocalRoundTrip(t *testing.T) {
	dir := t.TempDir()
	exercise(t, Local{Dir: dir})
	os.Mkdir(filepath.Join(dir, "sub"), 0o700)
	names, _ := Local{Dir: dir}.List(context.Background())
	if slices.Contains(names, "sub") {
		t.Fatal("a directory was listed")
	}
	st, _ := os.Stat(filepath.Join(dir, "b"))
	if st.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v", st.Mode())
	}
}

func TestCheckLocalDir(t *testing.T) {
	root := t.TempDir()
	data := filepath.Join(root, "data")
	out := filepath.Join(root, "nas")
	os.MkdirAll(filepath.Join(data, "backups"), 0o700)
	os.MkdirAll(out, 0o700)
	os.Symlink(filepath.Join(data, "backups"), filepath.Join(root, "sneaky"))
	if got, err := CheckLocalDir(out, data); err != nil || got != out {
		t.Fatalf("a good directory: %q, %v", got, err)
	}
	for _, bad := range []string{"", "relative/dir", filepath.Join(root, "missing"), filepath.Join(data, "backups"), data, root, filepath.Join(root, "sneaky")} {
		if _, err := CheckLocalDir(bad, data); !errors.Is(err, ErrLocalDir) {
			t.Errorf("CheckLocalDir(%q) accepted", bad)
		}
	}
}

func TestParseHTTPS(t *testing.T) {
	p := netguard.GuardPolicy{}
	for _, good := range []string{"https://s3.eu-central-1.amazonaws.com", "https://cloud.example.org/remote.php/dav/files/me/"} {
		if _, err := ParseHTTPS(good, p); err != nil {
			t.Errorf("%s: %v", good, err)
		}
	}
	for _, bad := range []string{"http://s3.example.com", "https://user:pw@example.com", "https://example.com/?x=1", "https://example.com/#f",
		"https://169.254.169.254/", "https://127.0.0.1/", "https://localhost/", "ftp://example.com", "https://exa mple.com/", ""} {
		if _, err := ParseHTTPS(bad, p); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	if _, err := ParseHTTPS("https://127.0.0.1:9000", netguard.GuardPolicy{AllowPrivate: true}); err != nil {
		t.Errorf("loopback with the private switch: %v", err)
	}
	if _, err := ParseHTTPS("https://169.254.169.254/", netguard.GuardPolicy{AllowPrivate: true}); err == nil {
		t.Error("metadata address accepted with the private switch")
	}
}

func TestS3Addressing(t *testing.T) {
	u, _ := ParseHTTPS("https://s3.example.com/base", netguard.GuardPolicy{})
	s := &S3{Endpoint: u, Bucket: "bkt", Prefix: "a/b/"}
	if got := s.objectURL("n").String(); got != "https://bkt.s3.example.com/base/a/b/n" {
		t.Errorf("virtual-hosted = %s", got)
	}
	s.PathStyle = true
	if got := s.objectURL("n").String(); got != "https://s3.example.com/base/bkt/a/b/n" {
		t.Errorf("path style = %s", got)
	}
	for in, want := range map[string]string{"": "", "/": "", "a": "a/", "/a/b/": "a/b/", " x.y_z-1 ": "x.y_z-1/"} {
		if got, err := NormalisePrefix(in); err != nil || got != want {
			t.Errorf("NormalisePrefix(%q) = %q, %v", in, got, err)
		}
	}
	for _, bad := range []string{"a//b", "a/../b", "..", "a b", "ä", strings.Repeat("a", 201)} {
		if _, err := NormalisePrefix(bad); err == nil {
			t.Errorf("NormalisePrefix(%q) accepted", bad)
		}
	}
}
