package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"compress/gzip"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"qinqin/tools/internal/packkit"
)

// packFiles is what a pack directory holds besides its data file.
type packFiles struct {
	manifest             packkit.Manifest
	license, attribution string
	report               string
	dataName             string // e.g. jmdict.xml.gz
	data                 []byte // gzip bytes of the data file
}

// writePack writes the pack into dir, which must be absent or empty, so
// nothing stale (a plain jmdict.xml beside the new .gz, which the
// importer would read first) survives.
func writePack(dir string, p packFiles) error {
	return packkit.WritePack(dir, p.manifest, map[string][]byte{
		"LICENSE":        []byte(p.license),
		"ATTRIBUTION.md": []byte(p.attribution),
		"REPORT.md":      []byte(p.report),
		p.dataName:       p.data,
	})
}

// gzipWriter compresses into a buffer with no file name and no time in
// the header, so the same input always gives the same bytes.
type gzipWriter struct {
	buf bytes.Buffer
	zw  *gzip.Writer
	bw  *bufio.Writer
}

func newGzipWriter() *gzipWriter {
	g := &gzipWriter{}
	g.zw, _ = gzip.NewWriterLevel(&g.buf, gzip.BestCompression) // a valid level: no error
	g.bw = bufio.NewWriterSize(g.zw, 1<<16)
	return g
}

func (g *gzipWriter) Write(p []byte) (int, error) { return g.bw.Write(p) }

// bytes flushes and closes the stream and returns the gzip file.
func (g *gzipWriter) bytes() ([]byte, error) {
	if err := g.bw.Flush(); err != nil {
		return nil, err
	}
	if err := g.zw.Close(); err != nil {
		return nil, err
	}
	return g.buf.Bytes(), nil
}

// openSource opens an upstream file: gzip by its magic bytes, a zip (when
// allowZip) by its magic bytes, else plain. From a zip it reads the
// largest member named *.u8 or *.txt.
func openSource(path string, allowZip bool) (io.ReadCloser, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	br := bufio.NewReaderSize(f, 1<<16)
	magic, _ := br.Peek(4)
	switch {
	case bytes.HasPrefix(magic, []byte{0x1f, 0x8b}):
		zr, err := gzip.NewReader(br)
		if err != nil {
			f.Close()
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		return readCloser{zr, func() error { return errors.Join(zr.Close(), f.Close()) }}, nil
	case allowZip && bytes.HasPrefix(magic, []byte("PK\x03\x04")):
		f.Close()
		return openZipMember(path)
	}
	return readCloser{br, f.Close}, nil
}

func openZipMember(path string) (io.ReadCloser, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	var best *zip.File
	for _, m := range zr.File {
		name := strings.ToLower(m.Name)
		if m.FileInfo().IsDir() || !(strings.HasSuffix(name, ".u8") || strings.HasSuffix(name, ".txt")) {
			continue
		}
		if best == nil || m.UncompressedSize64 > best.UncompressedSize64 {
			best = m
		}
	}
	if best == nil {
		zr.Close()
		return nil, fmt.Errorf("%s: no .u8 or .txt file in the zip", path)
	}
	r, err := best.Open()
	if err != nil {
		zr.Close()
		return nil, err
	}
	return readCloser{r, func() error { return errors.Join(r.Close(), zr.Close()) }}, nil
}

type readCloser struct {
	io.Reader
	close func() error
}

func (r readCloser) Close() error { return r.close() }
