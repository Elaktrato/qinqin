package intake

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"strings"
	"testing"
)

func TestSniff(t *testing.T) {
	cases := []struct {
		name string
		head []byte
		want Type
	}{
		{"zip", []byte("PK\x03\x04rest"), TypeZip},
		{"empty zip", []byte("PK\x05\x06" + strings.Repeat("\x00", 18)), TypeZip},
		{"gzip", []byte{0x1f, 0x8b, 0x08, 0}, TypeGzip},
		{"png", []byte("\x89PNG\r\n\x1a\n...."), TypePNG},
		{"jpeg", []byte{0xFF, 0xD8, 0xFF, 0xE0, 0, 0x10}, TypeJPEG},
		{"gif", []byte("GIF89a...."), TypeGIF},
		{"webp", []byte("RIFF\x10\x00\x00\x00WEBPVP8 "), TypeWebP},
		{"wav is not webp", []byte("RIFF\x10\x00\x00\x00WAVEfmt "), TypeWAV},
		{"avi is binary", []byte("RIFF\x10\x00\x00\x00AVI LIST"), TypeBinary},
		{"pdf", []byte("%PDF-1.7\n"), TypeBinary},
		{"elf", []byte("\x7fELF\x02\x01"), TypeBinary},
		{"sqlite", []byte("SQLite format 3\x00"), TypeBinary},
		{"exe", []byte("MZ\x90\x00"), TypeBinary},
		{"text", []byte("你好，世界\n"), TypeText},
		{"empty", nil, TypeText},
		{"shift_jis", []byte{0x82, 0xb1, 0x82, 0xf1}, TypeText},
		{"nul is binary", []byte("abc\x00def"), TypeBinary},
		{"utf16le bom", []byte{0xFF, 0xFE, 'a', 0}, TypeText},
		{"utf16be bom", []byte{0xFE, 0xFF, 0, 'a'}, TypeText},
		{"svg is text", []byte("<svg xmlns=\"http://www.w3.org/2000/svg\"/>"), TypeText},
	}
	for _, c := range cases {
		if got := Sniff(c.head); got != c.want {
			t.Errorf("%s: Sniff = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestDisplayName(t *testing.T) {
	cases := map[string]string{
		"book.txt":                        "book.txt",
		`C:\Users\me\Desktop\book.txt`:    "book.txt",
		"../../etc/passwd":                "passwd",
		"  spaced.srt  ":                  "spaced.srt",
		"evil\u202Etxt.exe":               "eviltxt.exe",
		"iso\u2066late\u2069.txt":         "isolate.txt",
		"ctl\x01\x7f\u0085.txt":           "ctl.txt",
		"bad\xffutf8.txt":                 "bad\uFFFDutf8.txt",
		"":                                "",
		"/":                               "",
		strings.Repeat("長", 200) + ".txt": strings.Repeat("長", 85),
	}
	for in, want := range cases {
		if got := DisplayName(in); got != want {
			t.Errorf("DisplayName(%q) = %q, want %q", in, got, want)
		}
	}
}

var testLimits = ZipLimits{MaxEntries: 10, MaxEntry: 4 << 20, MaxTotal: 8 << 20, MaxRatio: 200}

func reason(err error) Reason {
	var ae *ArchiveError
	if errors.As(err, &ae) {
		return ae.Reason
	}
	return ""
}

func TestCheckZipAcceptsAPlainZip(t *testing.T) {
	data := buildZip(t, zentry{name: "pack/"}, zentry{name: "pack/manifest.json", body: []byte(`{"id":"x"}`)},
		zentry{name: "pack/data/a.json", body: bytes.Repeat([]byte(`{"a":1},`), 1000)},
		zentry{name: "長い名前.png", body: []byte("x"), stored: true})
	if err := CheckZip(readerOf(t, data), int64(len(data)), testLimits); err != nil {
		t.Fatalf("CheckZip: %v", err)
	}
}

func TestCheckZipRefusals(t *testing.T) {
	zeros := make([]byte, 3<<20)
	cases := []struct {
		name    string
		entries []zentry
		want    Reason
	}{
		{"too many entries", manyEntries(11), ReasonEntries},
		{"absolute", []zentry{{name: "/etc/passwd"}}, ReasonName},
		{"traversal", []zentry{{name: "a/../../x"}}, ReasonName},
		{"dotdot only", []zentry{{name: ".."}}, ReasonName},
		{"dot part", []zentry{{name: "./manifest.json"}}, ReasonName},
		{"empty part", []zentry{{name: "a//b"}}, ReasonName},
		{"backslash", []zentry{{name: `a\..\..\x`}}, ReasonName},
		{"drive letter", []zentry{{name: "C:/x"}}, ReasonName},
		{"nul", []zentry{{name: "a\x00b"}}, ReasonName},
		{"control", []zentry{{name: "a\nb"}}, ReasonName},
		{"too long", []zentry{{name: strings.Repeat("a", 1025)}}, ReasonName},
		{"too deep", []zentry{{name: strings.Repeat("a/", 33) + "b"}}, ReasonName},
		{"duplicate", []zentry{{name: "a.json", body: []byte("1")}, {name: "a.json", body: []byte("2")}}, ReasonDuplicate},
		{"duplicate case", []zentry{{name: "A.json"}, {name: "a.JSON"}}, ReasonDuplicate},
		{"file then dir", []zentry{{name: "a"}, {name: "a/b"}}, ReasonDuplicate},
		{"dir then file", []zentry{{name: "a/b"}, {name: "a"}}, ReasonDuplicate},
		{"explicit dir and file", []zentry{{name: "a/"}, {name: "A"}}, ReasonDuplicate},
		{"symlink", []zentry{{name: "link", body: []byte("/etc/passwd"), mode: fs.ModeSymlink | 0o777}}, ReasonLink},
		{"device", []zentry{{name: "dev", mode: fs.ModeDevice | 0o600}}, ReasonSpecial},
		{"pipe", []zentry{{name: "fifo", mode: fs.ModeNamedPipe | 0o600}}, ReasonSpecial},
		{"encrypted", []zentry{{name: "a", body: []byte("x"), flags: 0x1}}, ReasonEncrypted},
		{"entry too large", []zentry{{name: "a", body: make([]byte, 5<<20), stored: true}}, ReasonSize},
		{"total too large", []zentry{{name: "a", body: make([]byte, 3<<20), stored: true},
			{name: "b", body: make([]byte, 3<<20), stored: true}, {name: "c", body: make([]byte, 3<<20), stored: true}}, ReasonSize},
		{"ratio", []zentry{{name: "bomb", body: zeros}}, ReasonRatio},
	}
	for _, c := range cases {
		data := buildZip(t, c.entries...)
		err := CheckZip(readerOf(t, data), int64(len(data)), testLimits)
		if got := reason(err); got != c.want {
			t.Errorf("%s: reason %q (err %v), want %q", c.name, got, err, c.want)
		}
	}
}

func manyEntries(n int) []zentry {
	var out []zentry
	for i := 0; i < n; i++ {
		out = append(out, zentry{name: strings.Repeat("x", i+1)})
	}
	return out
}

func TestCheckZipRefusesAnUnknownMethod(t *testing.T) {
	data := buildZip(t, zentry{name: "a", body: []byte("x"), stored: true})
	// Patch the method in the local and central headers to 12 (bzip2).
	data = bytes.Replace(data, []byte("PK\x03\x04\x14\x00\x00\x00\x00\x00"), []byte("PK\x03\x04\x14\x00\x00\x00\x0c\x00"), 1)
	cd := bytes.LastIndex(data, []byte("PK\x01\x02"))
	data[cd+10] = 12
	err := CheckZip(readerOf(t, data), int64(len(data)), testLimits)
	if reason(err) != ReasonMethod {
		t.Fatalf("method 12: %v", err)
	}
}

func TestCheckZipRefusesOverlappingEntries(t *testing.T) {
	data := overlapZip(t, 3, []byte(strings.Repeat("qinqin ", 100)))
	err := CheckZip(readerOf(t, data), int64(len(data)), testLimits)
	if reason(err) != ReasonOverlap {
		t.Fatalf("overlapping entries: %v", err)
	}
}

func TestCheckZipRefusesARatioOverTheWholeArchive(t *testing.T) {
	// Every entry is under the 1 MiB floor, together far over 200:1.
	var entries []zentry
	for i := 0; i < 8; i++ {
		entries = append(entries, zentry{name: strings.Repeat("e", i+1), body: make([]byte, 1<<20-1)})
	}
	lim := testLimits
	lim.MaxEntries = 100
	data := buildZip(t, entries...)
	if err := CheckZip(readerOf(t, data), int64(len(data)), lim); reason(err) != ReasonRatio {
		t.Fatalf("archive ratio: %v", err)
	}
}

// Go's reader refuses an entry that inflates past its declared size, so
// the declared sizes CheckZip measures are the sizes a reader gets.
func TestDeclaredSizeIsEnforcedByTheReader(t *testing.T) {
	data := buildZip(t, zentry{name: "a", body: bytes.Repeat([]byte("x"), 1000)})
	cd := bytes.LastIndex(data, []byte("PK\x01\x02"))
	binary32(data[cd+24:], 10) // the central directory now claims 10 bytes
	zr := readerOf(t, data)
	if err := CheckZip(zr, int64(len(data)), testLimits); err != nil {
		t.Fatalf("CheckZip: %v", err)
	}
	rc, err := zr.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	n, err := io.Copy(io.Discard, rc)
	if err == nil || n > 10 {
		t.Fatalf("read %d bytes, err %v: want an error at the declared 10", n, err)
	}
}

func binary32(b []byte, v uint32) {
	b[0], b[1], b[2], b[3] = byte(v), byte(v>>8), byte(v>>16), byte(v>>24)
}

func TestOpenZipChecksAndReports(t *testing.T) {
	data := buildZip(t, zentry{name: "a"}, zentry{name: "a"})
	_, err := NewZipReader(bytes.NewReader(data), int64(len(data)), testLimits)
	if reason(err) != ReasonDuplicate {
		t.Fatalf("NewZipReader duplicate: %v", err)
	}
	_, err = NewZipReader(bytes.NewReader([]byte("not a zip")), 9, testLimits)
	if reason(err) != ReasonDamaged {
		t.Fatalf("NewZipReader garbage: %v", err)
	}
	var ae *ArchiveError
	if !errors.As(err, &ae) || ae.Error() == "" {
		t.Fatalf("ArchiveError text: %v", err)
	}
}
