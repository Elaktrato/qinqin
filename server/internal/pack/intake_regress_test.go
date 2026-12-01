package pack

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/internal/intake"
)

// #324: every pack zip passes intake.CheckZip before a member is written.
func TestExtractZipAtRefusesWhatTheIntakeRefuses(t *testing.T) {
	lim := ZipLimits{MaxFiles: 100, MaxBytes: 64 << 20}
	cases := []struct {
		name    string
		entries []zipEntry
		reason  intake.Reason
	}{
		// A later duplicate used to overwrite the first, checked member.
		{"duplicate", []zipEntry{{name: "manifest.json", body: []byte(`{"id":"a"}`)}, {name: "manifest.json", body: []byte(`{"id":"b"}`)}}, intake.ReasonDuplicate},
		{"duplicate by case", []zipEntry{{name: "data/A.json", body: []byte("1")}, {name: "data/a.json", body: []byte("2")}}, intake.ReasonDuplicate},
		// A file where a folder is used to be a 500 from MkdirAll.
		{"file where a folder is", []zipEntry{{name: "data", body: []byte("1")}, {name: "data/x.json", body: []byte("2")}}, intake.ReasonDuplicate},
		{"backslash", []zipEntry{{name: `..\..\evil`, body: []byte("1")}}, intake.ReasonName},
		{"drive letter", []zipEntry{{name: "C:/evil", body: []byte("1")}}, intake.ReasonName},
		{"zip bomb", []zipEntry{{name: "bomb", body: make([]byte, 8<<20)}}, intake.ReasonRatio},
	}
	for _, c := range cases {
		dir := t.TempDir()
		data := makeZip(t, c.entries...)
		err := ExtractZipAt(strings.NewReader(string(data)), int64(len(data)), dir, lim)
		var ae *intake.ArchiveError
		if !errors.Is(err, ErrInvalidPack) || !errors.As(err, &ae) || ae.Reason != c.reason {
			t.Errorf("%s: err = %v, want ErrInvalidPack with reason %s", c.name, err, c.reason)
		}
		// Nothing was written: the check runs before any member.
		left, _ := os.ReadDir(dir)
		if len(left) != 0 {
			t.Errorf("%s: wrote %d entries before refusing", c.name, len(left))
		}
	}
	if _, err := os.Stat(filepath.Join(os.TempDir(), "evil")); err == nil {
		t.Fatal("a traversal reached the temp dir")
	}
}
