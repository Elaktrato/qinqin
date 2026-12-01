package backup

import (
	"archive/zip"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// #324: a backup passes the intake's archive rules too: a member that
// inflates more than 200:1 (a deflate bomb under a known name) and a
// symbolic link are refused when the archive is opened, before the
// manifest is read.
func TestOpenRefusesBombsAndLinks(t *testing.T) {
	write := func(fh zip.FileHeader, body []byte) string {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		w, _ := zw.CreateHeader(&fh)
		w.Write(body)
		m, _ := zw.Create(NameManifest)
		m.Write(readSample(t, NameManifest))
		zw.Close()
		p := filepath.Join(t.TempDir(), "a.zip")
		os.WriteFile(p, buf.Bytes(), 0o644)
		return p
	}
	link := zip.FileHeader{Name: EventsName(1), Method: zip.Deflate}
	link.SetMode(os.ModeSymlink | 0o777)
	files := sampleFiles(t)
	files[EventsName(1)] = make([]byte, 8<<20)
	cases := map[string]struct {
		path   string
		detail string
	}{
		"bomb": {writeZip(t, files, zopts{}), "compressed more than 200:1"},
		"link": {write(link, []byte("/etc/passwd")), "symbolic links"},
	}
	for name, c := range cases {
		_, err := Open(c.path)
		var ie *InvalidError
		if !errors.As(err, &ie) || ie.Code != CodeInvalid || !strings.Contains(ie.Detail, c.detail) {
			t.Errorf("%s: %v, want %s saying %q", name, err, CodeInvalid, c.detail)
		}
	}
}
