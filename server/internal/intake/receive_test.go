package intake

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const boundary = "qinqinboundary"

// formBody is a multipart body: fields in order, then the file part in
// field with filename and content, then more fields.
func formBody(before map[string]string, field, filename string, content []byte, after map[string]string) []byte {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	mw.SetBoundary(boundary)
	for k, v := range before {
		mw.WriteField(k, v)
	}
	if field != "" {
		w, _ := mw.CreateFormFile(field, filename)
		w.Write(content)
	}
	for k, v := range after {
		mw.WriteField(k, v)
	}
	mw.Close()
	return buf.Bytes()
}

func formRequest(body io.Reader) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/upload", body)
	r.Header.Set("Content-Type", "multipart/form-data; boundary="+boundary)
	return r
}

func refusalOf(t *testing.T, err error) Refusal {
	t.Helper()
	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("want an *Error, got %v", err)
	}
	return e.Refusal
}

var pngHead = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")

func TestReceiveMemoryFileAndFieldsInAnyOrder(t *testing.T) {
	rule := Photo
	body := formBody(nil, "file", `C:\photos\evil`+"\u202E"+`gpj.png`, pngHead, map[string]string{"workspace": "7", "other": "x"})
	up, err := Receive(httptest.NewRecorder(), formRequest(bytes.NewReader(body)), rule, "")
	if err != nil {
		t.Fatalf("Receive: %v", err)
	}
	if !up.Present || !bytes.Equal(up.Data, pngHead) || up.Size != int64(len(pngHead)) || up.Type != TypePNG {
		t.Fatalf("upload %+v", up)
	}
	if up.Name != "evilgpj.png" || up.Fields["workspace"] != "7" || up.Fields["other"] != "" {
		t.Fatalf("name %q fields %v", up.Name, up.Fields)
	}
}

// endless is a body that never ends; read counts what was taken from it.
type endless struct {
	prefix []byte
	fill   byte
	read   int64
}

func (e *endless) Read(p []byte) (int, error) {
	n := 0
	for n < len(p) {
		if len(e.prefix) > 0 {
			c := copy(p[n:], e.prefix)
			e.prefix = e.prefix[c:]
			n += c
			continue
		}
		p[n] = e.fill
		n++
	}
	e.read += int64(n)
	return n, nil
}

func TestReceiveEnforcesTheCapWhileReading(t *testing.T) {
	rule := TextImport
	rule.MaxBytes = 1 << 20
	head := "--" + boundary + "\r\nContent-Disposition: form-data; name=\"file\"; filename=\"a.txt\"\r\n\r\n"
	body := &endless{prefix: []byte(head), fill: 'a'}
	_, err := Receive(httptest.NewRecorder(), formRequest(body), rule, "")
	if r := refusalOf(t, err); r.Code != "too_large" || r.Status != http.StatusRequestEntityTooLarge {
		t.Fatalf("refusal %+v", r)
	}
	if body.read > rule.MaxBytes+Overhead+64<<10 {
		t.Fatalf("read %d bytes of an endless body for a %d byte cap", body.read, rule.MaxBytes)
	}
}

func TestReceiveRefusesTheTypeBeforeReadingTheRest(t *testing.T) {
	head := "--" + boundary + "\r\nContent-Disposition: form-data; name=\"file\"; filename=\"a.txt\"\r\n\r\n"
	body := &endless{prefix: append([]byte(head), pngHead...), fill: 0}
	_, err := Receive(httptest.NewRecorder(), formRequest(body), TextImport, "")
	if r := refusalOf(t, err); r.Code != "import_unsupported" || r.Status != http.StatusUnsupportedMediaType {
		t.Fatalf("refusal %+v", r)
	}
	if body.read > 64<<10 {
		t.Fatalf("read %d bytes before refusing the type", body.read)
	}
}

func TestReceiveToDiskAndCleanup(t *testing.T) {
	dir := t.TempDir()
	dst := filepath.Join(dir, "up.zip")
	zipData := buildZip(t, zentry{name: "a", body: []byte("x")})
	up, err := Receive(httptest.NewRecorder(), formRequest(bytes.NewReader(formBody(map[string]string{"language": "ja"}, "pack", "p.zip", zipData, nil))), Pack, dst)
	if err != nil {
		t.Fatalf("Receive: %v", err)
	}
	got, _ := os.ReadFile(dst)
	info, _ := os.Stat(dst)
	if up.Path != dst || !bytes.Equal(got, zipData) || up.Size != int64(len(zipData)) || info.Mode().Perm() != 0o600 || up.Fields["language"] != "ja" {
		t.Fatalf("upload %+v, mode %v", up, info.Mode())
	}
	// An existing file is never overwritten.
	if _, err := Receive(httptest.NewRecorder(), formRequest(bytes.NewReader(formBody(nil, "pack", "p.zip", zipData, nil))), Pack, dst); err == nil {
		t.Fatal("Receive overwrote an existing file")
	}
	up.Remove()
	if _, err := os.Stat(dst); !os.IsNotExist(err) {
		t.Fatalf("Remove left the file: %v", err)
	}
	// A refused upload leaves nothing behind.
	small := Pack
	small.MaxBytes = 100
	_, err = Receive(httptest.NewRecorder(), formRequest(bytes.NewReader(formBody(nil, "pack", "p.zip", append(zipData, make([]byte, 200)...), nil))), small, dst)
	if refusalOf(t, err).Code != "too_large" {
		t.Fatalf("over the cap: %v", err)
	}
	if _, err := os.Stat(dst); !os.IsNotExist(err) {
		t.Fatalf("a refused upload left its file: %v", err)
	}
	_, err = Receive(httptest.NewRecorder(), formRequest(bytes.NewReader(formBody(nil, "pack", "p.zip", []byte("not a zip"), nil))), Pack, dst)
	if r := refusalOf(t, err); r.Code != "pack_invalid" {
		t.Fatalf("not a zip: %+v", r)
	}
	if _, err := os.Stat(dst); !os.IsNotExist(err) {
		t.Fatalf("a refused upload left its file: %v", err)
	}
}

func TestReceiveRawBody(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "b.zip")
	zipData := buildZip(t, zentry{name: "manifest.json", body: []byte("{}")})
	r := httptest.NewRequest(http.MethodPost, "/restore", bytes.NewReader(zipData))
	r.Header.Set("Content-Type", "application/zip")
	up, err := Receive(httptest.NewRecorder(), r, Backup, dst)
	if err != nil || up.Size != int64(len(zipData)) {
		t.Fatalf("raw body: %v %+v", err, up)
	}
	small := Backup
	small.MaxBytes = 10
	r = httptest.NewRequest(http.MethodPost, "/restore", &endless{prefix: []byte("PK\x03\x04")})
	_, err = Receive(httptest.NewRecorder(), r, small, filepath.Join(t.TempDir(), "c.zip"))
	if refusalOf(t, err).Code != "backup_too_large" {
		t.Fatalf("raw over cap: %v", err)
	}
	r = httptest.NewRequest(http.MethodPost, "/restore", strings.NewReader("hello"))
	_, err = Receive(httptest.NewRecorder(), r, Backup, filepath.Join(t.TempDir(), "d.zip"))
	if refusalOf(t, err).Code != "backup_invalid" {
		t.Fatalf("raw not a zip: %v", err)
	}
}

func TestReceiveFormMistakes(t *testing.T) {
	cases := []struct {
		name string
		req  *http.Request
		rule Rule
	}{
		{"not multipart", httptest.NewRequest(http.MethodPost, "/", strings.NewReader("x")), Photo},
		{"missing file", formRequest(bytes.NewReader(formBody(map[string]string{"workspace": "1"}, "", "", nil, nil))), Photo},
		{"two files", formRequest(bytes.NewReader(twoFiles())), Photo},
		{"long field", formRequest(bytes.NewReader(formBody(map[string]string{"workspace": strings.Repeat("1", MaxFieldBytes+1)}, "file", "a.png", pngHead, nil))), Photo},
		{"too many parts", formRequest(bytes.NewReader(manyParts(MaxParts + 1))), Photo},
	}
	for _, c := range cases {
		_, err := Receive(httptest.NewRecorder(), c.req, c.rule, "")
		if r := refusalOf(t, err); r.Status != http.StatusBadRequest || r.Code != "bad_request" {
			t.Errorf("%s: refusal %+v", c.name, r)
		}
	}
	// An optional file may be absent.
	up, err := Receive(httptest.NewRecorder(), formRequest(bytes.NewReader(formBody(map[string]string{"kind": "url", "url": "https://example.com/"}, "", "", nil, nil))), TextImport, "")
	if err != nil || up.Present || up.Fields["url"] != "https://example.com/" {
		t.Fatalf("optional file: %v %+v", err, up)
	}
}

func twoFiles() []byte {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	mw.SetBoundary(boundary)
	for i := 0; i < 2; i++ {
		w, _ := mw.CreateFormFile("file", "a.png")
		w.Write(pngHead)
	}
	mw.Close()
	return buf.Bytes()
}

func manyParts(n int) []byte {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	mw.SetBoundary(boundary)
	for i := 0; i < n; i++ {
		mw.WriteField(fmt.Sprintf("f%d", i), "x")
	}
	mw.Close()
	return buf.Bytes()
}

// A client that stops sending is cut after the idle window, and one that
// drips forever after the total deadline: both get 408 upload_timeout.
func TestReceiveDeadlines(t *testing.T) {
	rule := TextImport
	rule.Idle = 300 * time.Millisecond
	rule.Total = 1500 * time.Millisecond
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := Receive(w, r, rule, "")
		var e *Error
		if errors.As(err, &e) {
			w.WriteHeader(e.Status)
			io.WriteString(w, e.Code)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	send := func(drip bool, content string) (string, time.Duration) {
		conn, err := net.Dial("tcp", srv.Listener.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		head := "--" + boundary + "\r\nContent-Disposition: form-data; name=\"file\"; filename=\"a.txt\"\r\n\r\n" + content
		fmt.Fprintf(conn, "POST / HTTP/1.1\r\nHost: x\r\nContent-Type: multipart/form-data; boundary=%s\r\nContent-Length: 100000\r\n\r\n%s", boundary, head)
		start := time.Now()
		done := make(chan struct{})
		if drip {
			go func() {
				tick := time.NewTicker(100 * time.Millisecond)
				defer tick.Stop()
				for {
					select {
					case <-done:
						return
					case <-tick.C:
						if _, err := conn.Write([]byte("a")); err != nil {
							return
						}
					}
				}
			}()
		}
		conn.SetReadDeadline(time.Now().Add(10 * time.Second))
		reply, _ := io.ReadAll(conn)
		close(done)
		return string(reply), time.Since(start)
	}
	if reply, took := send(false, "hello"); !strings.Contains(reply, "408") || !strings.Contains(reply, "upload_timeout") || took > 3*time.Second {
		t.Fatalf("idle client: %q after %v", reply, took)
	}
	if reply, took := send(true, "hello"); !strings.Contains(reply, "upload_timeout") || took < rule.Total-200*time.Millisecond || took > 5*time.Second {
		t.Fatalf("dripping client: %q after %v", reply, took)
	}
	// A refused type is answered within the grace, the rest of the body not
	// waited for (net/http reads at most 256 KiB of it).
	if reply, took := send(false, string(pngHead)+strings.Repeat("\x00", 600)); !strings.Contains(reply, "import_unsupported") || took > refusalGrace+500*time.Millisecond {
		t.Fatalf("refused type: %q after %v", reply, took)
	}
}
