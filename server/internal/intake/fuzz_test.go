package intake

import (
	"bytes"
	"io"
	"io/fs"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func FuzzSniff(f *testing.F) {
	for _, s := range []string{"PK\x03\x04", "\x89PNG\r\n\x1a\n", "\xff\xd8\xff", "RIFF\x00\x00\x00\x00WEBP", "你好", "\xff\xfea\x00", ""} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, head []byte) {
		got := Sniff(head)
		if got != Sniff(append(append([]byte(nil), head...), bytes.Repeat([]byte{0}, 600)...)) && len(head) >= SniffLen {
			t.Fatalf("Sniff depends on bytes past SniffLen")
		}
		if got == TypeText && bytes.IndexByte(head[:min(len(head), SniffLen)], 0) >= 0 &&
			!bytes.HasPrefix(head, []byte{0xFF, 0xFE}) && !bytes.HasPrefix(head, []byte{0xFE, 0xFF}) {
			t.Fatalf("text with a NUL: %q", head)
		}
	})
}

func FuzzDisplayName(f *testing.F) {
	for _, s := range []string{"book.txt", `C:\a\b.epub`, "a\u202Eb", "\xff", strings.Repeat("長", 120)} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, in string) {
		out := DisplayName(in)
		if !utf8.ValidString(out) || len(out) > MaxDisplayName || strings.ContainsAny(out, `/\`) {
			t.Fatalf("DisplayName(%q) = %q", in, out)
		}
		for _, r := range out {
			if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
				t.Fatalf("DisplayName(%q) kept %U", in, r)
			}
		}
		if out != strings.TrimSpace(out) || DisplayName(out) != out {
			t.Fatalf("DisplayName(%q) = %q is not stable", in, out)
		}
	})
}

func FuzzCleanMember(f *testing.F) {
	for _, s := range []string{"a/b.json", "../x", "/abs", "C:/x", "a\\b", "a//b", "./a", "dir/"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, name string) {
		got, ok := cleanMember(name)
		if !ok {
			return
		}
		if got == "" || strings.HasPrefix(got, "/") || strings.ContainsAny(got, "\\\x00") {
			t.Fatalf("accepted %q as %q", name, got)
		}
		for _, p := range strings.Split(got, "/") {
			if p == "" || p == "." || p == ".." {
				t.Fatalf("accepted %q with part %q", name, p)
			}
		}
	})
}

// FuzzCheckZip: no input panics, and an archive CheckZip accepts reads
// back within its limits.
func FuzzCheckZip(f *testing.F) {
	f.Add(buildZip(f, zentry{name: "manifest.json", body: []byte(`{"id":"x"}`)}, zentry{name: "d/"}, zentry{name: "d/a", body: []byte("abc")}))
	f.Add(buildZip(f, zentry{name: "a"}, zentry{name: "a"}))
	f.Add(buildZip(f, zentry{name: "l", mode: fs.ModeSymlink | 0o777, body: []byte("/etc")}))
	f.Add(overlapZip(f, 3, []byte(strings.Repeat("x", 300))))
	f.Add([]byte("PK\x05\x06" + strings.Repeat("\x00", 18)))
	lim := ZipLimits{MaxEntries: 50, MaxEntry: 1 << 20, MaxTotal: 2 << 20, MaxRatio: 200}
	f.Fuzz(func(t *testing.T, data []byte) {
		zr, err := NewZipReader(bytes.NewReader(data), int64(len(data)), lim)
		if err != nil {
			return
		}
		var total int64
		for _, zf := range zr.File {
			rc, err := zf.Open()
			if err != nil {
				continue
			}
			n, _ := io.Copy(io.Discard, io.LimitReader(rc, lim.MaxEntry+1))
			rc.Close()
			if n > lim.MaxEntry || n > int64(zf.UncompressedSize64) {
				t.Fatalf("member %q read %d bytes past its limits", zf.Name, n)
			}
			total += n
		}
		if total > lim.MaxTotal {
			t.Fatalf("archive read %d bytes, limit %d", total, lim.MaxTotal)
		}
	})
}
