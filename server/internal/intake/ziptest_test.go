package intake

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"io/fs"
	"testing"
)

// zentry is one member of a test zip.
type zentry struct {
	name   string
	body   []byte
	mode   fs.FileMode // 0: a regular 0644 file (a directory when name ends in "/")
	method uint16      // 0: deflate (or stored)
	stored bool
	flags  uint16
}

// buildZip writes the entries with archive/zip, which writes duplicates,
// odd names and any mode as told.
func buildZip(t testing.TB, entries ...zentry) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range entries {
		h := &zip.FileHeader{Name: e.name, Method: zip.Deflate}
		if e.method != 0 {
			h.Method = e.method
		}
		if e.stored {
			h.Method = zip.Store
		}
		if e.mode != 0 {
			h.SetMode(e.mode)
		}
		h.Flags |= e.flags
		w, err := zw.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(e.body); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// overlapZip builds a zip whose central directory lists n entries that all
// point at the same compressed data (the overlapping-entry bomb shape).
func overlapZip(t testing.TB, n int, body []byte) []byte {
	t.Helper()
	data := buildZip(t, zentry{name: "a", body: body})
	// Locate the end-of-central-directory record and the one central record.
	eocd := bytes.LastIndex(data, []byte("PK\x05\x06"))
	if eocd < 0 {
		t.Fatal("no EOCD")
	}
	cdSize := binary.LittleEndian.Uint32(data[eocd+12:])
	cdOff := binary.LittleEndian.Uint32(data[eocd+16:])
	rec := data[cdOff : cdOff+cdSize]
	var out bytes.Buffer
	out.Write(data[:cdOff])
	for i := 0; i < n; i++ {
		r := append([]byte(nil), rec...)
		// The name is one byte at offset 46: give every copy its own.
		r[46] = byte('a' + i%26)
		if i >= 26 {
			t.Fatal("overlapZip: at most 26 entries")
		}
		out.Write(r)
	}
	end := append([]byte(nil), data[eocd:]...)
	binary.LittleEndian.PutUint16(end[8:], uint16(n))
	binary.LittleEndian.PutUint16(end[10:], uint16(n))
	binary.LittleEndian.PutUint32(end[12:], uint32(n)*cdSize)
	out.Write(end)
	return out.Bytes()
}

func readerOf(t testing.TB, data []byte) *zip.Reader {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	return zr
}
