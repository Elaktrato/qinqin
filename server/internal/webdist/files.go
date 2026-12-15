package webdist

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"sync"

	"qinqin/internal/httpcache"
)

// codings are the precompressed copies the web build writes beside a text
// file (adapter-static's precompress: name.br and name.gz), in the order
// preferred when the browser accepts both equally.
var codings = []struct{ coding, suffix string }{
	{"br", ".br"},
	{"gzip", ".gz"},
}

// server serves one build. files caches, per served file name, what serving
// it needs besides its bytes; only names that exist as regular files are
// stored, so the map is bounded by the build.
type server struct {
	fsys  fs.FS
	files sync.Map // name -> *file
}

// representation is one stored form of a file: the file itself (coding "")
// or a precompressed copy. etag is strong: a hash of exactly these bytes.
// size is set for a copy only: it is the Content-Length of a coded answer,
// and ServeContent works out the length of the file itself.
type representation struct {
	name, coding, etag string
	size               int64
}

// file is a served file with the precompressed copies worth sending: those
// smaller than the file itself.
type file struct {
	identity representation
	variants []representation
}

// file returns the cached description of name (size bytes), working it out
// on the first request: the ETag of the file and of each copy. An error is
// not cached, so a failing read is retried by the next request.
func (s *server) file(name string, size int64) (*file, error) {
	if f, ok := s.files.Load(name); ok {
		return f.(*file), nil
	}
	etag, err := s.etag(name)
	if err != nil {
		return nil, err
	}
	f := &file{identity: representation{name: name, etag: etag}}
	for _, c := range codings {
		info, err := fs.Stat(s.fsys, name+c.suffix)
		if err != nil {
			if absent(err) {
				continue
			}
			return nil, err
		}
		if !info.Mode().IsRegular() || info.Size() >= size {
			continue
		}
		etag, err := s.etag(name + c.suffix)
		if err != nil {
			return nil, err
		}
		f.variants = append(f.variants, representation{name: name + c.suffix, coding: c.coding, etag: etag, size: info.Size()})
	}
	actual, _ := s.files.LoadOrStore(name, f)
	return actual.(*file), nil
}

// isCopy reports whether name is a precompressed copy: it ends in a copy's
// suffix and the file it was made from exists as a regular file.
func (s *server) isCopy(name string) (bool, error) {
	for _, c := range codings {
		stem, ok := strings.CutSuffix(name, c.suffix)
		if !ok || stem == "" {
			continue
		}
		info, err := fs.Stat(s.fsys, stem)
		if err != nil {
			if absent(err) {
				return false, nil
			}
			return false, err
		}
		return info.Mode().IsRegular(), nil
	}
	return false, nil
}

// etag hashes the named file: a quoted hex SHA-256 prefix, like the API's.
func (s *server) etag(name string) (string, error) {
	r, err := s.fsys.Open(name)
	if err != nil {
		return "", err
	}
	defer r.Close()
	h := sha256.New()
	if _, err := io.Copy(h, r); err != nil {
		return "", err
	}
	return `"` + hex.EncodeToString(h.Sum(nil)[:16]) + `"`, nil
}

// negotiate picks the precompressed copy to send, nil for the file itself:
// the accepted coding with the highest q (br on a tie). A request with a
// Range or an If-Match/If-Unmodified-Since precondition gets the file
// itself, so ranges keep addressing the plain bytes and every answer from a
// copy is a full 200 or a 304. A file whose type the extension does not
// give is sent as is too (sniffing would read compressed bytes). A copy's
// 200 still carries ServeContent's Accept-Ranges: bytes, which holds: a
// Range request is answered from the plain file, and If-Range against the
// copy's ETag fails, so the client gets the whole plain file.
func (f *file) negotiate(r *http.Request, ctype string) *representation {
	if ctype == "" || r.Header.Get("Range") != "" || r.Header.Get("If-Match") != "" || r.Header.Get("If-Unmodified-Since") != "" {
		return nil
	}
	accept := r.Header.Get("Accept-Encoding")
	var best *representation
	bestQ := 0.0
	for i := range f.variants {
		if q := httpcache.Quality(accept, f.variants[i].coding); q > bestQ {
			best, bestQ = &f.variants[i], q
		}
	}
	return best
}

// readSeekCloser is an open file ServeContent can seek in.
type readSeekCloser interface {
	io.ReadSeeker
	io.Closer
}

// open opens name for ServeContent, which seeks to find the size and to
// answer ranges. Embedded files, os files and fstest files can seek, so the
// bytes are read straight from the binary; a file that cannot is an error.
func (s *server) open(name string) (readSeekCloser, error) {
	f, err := s.fsys.Open(name)
	if err != nil {
		return nil, err
	}
	if rs, ok := f.(readSeekCloser); ok {
		return rs, nil
	}
	_ = f.Close()
	return nil, fmt.Errorf("%s: file cannot seek", name)
}
