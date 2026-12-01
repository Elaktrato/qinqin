package epub_test

import (
	"archive/zip"
	"bytes"
	"errors"
	"strings"
	"testing"

	"qinqin/internal/intake"
	"qinqin/internal/library/epub"
)

// #324: an epub passes the intake's archive rules before a member is
// read: a second copy of a chapter (the map kept the last one, unchecked
// by the order the reader saw) and a deflate bomb are refused.
func TestParseRefusesDuplicatesAndBombs(t *testing.T) {
	good := simple(t, "<p>你好</p>")
	zr, err := zip.NewReader(bytes.NewReader(good), int64(len(good)))
	if err != nil {
		t.Fatal(err)
	}
	build := func(extra string, body []byte) []byte {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		for _, f := range zr.File {
			rc, _ := f.Open()
			w, _ := zw.Create(f.Name)
			var b bytes.Buffer
			b.ReadFrom(rc)
			rc.Close()
			w.Write(b.Bytes())
		}
		w, _ := zw.Create(extra)
		w.Write(body)
		zw.Close()
		return buf.Bytes()
	}
	cases := map[string]struct {
		data   []byte
		reason intake.Reason
	}{
		"duplicate chapter": {build("OEBPS/c0.xhtml", []byte(xhtml("<p>"+strings.Repeat("偽", 10)+"</p>"))), intake.ReasonDuplicate},
		"bomb":              {build("OEBPS/bomb.bin", make([]byte, 8<<20)), intake.ReasonRatio},
	}
	for name, c := range cases {
		_, _, err := parse(t, c.data)
		var ae *intake.ArchiveError
		if !errors.Is(err, epub.ErrInvalid) || !errors.As(err, &ae) || ae.Reason != c.reason {
			t.Errorf("%s: %v, want ErrInvalid with reason %s", name, err, c.reason)
		}
	}
}

// The epub caps are the contract's epub archive kind
// (docs/contracts/uploads/intake.json).
func TestLimitsAreTheContractsEpubKind(t *testing.T) {
	l := epub.DefaultLimits()
	k := intake.EpubZip
	if l.Entries != k.MaxEntries || l.Entry != k.MaxEntry || l.Total != k.MaxTotal {
		t.Fatalf("epub limits %+v, contract %+v", l, k)
	}
}
