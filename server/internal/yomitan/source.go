package yomitan

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"qinqin/internal/intake"
	"qinqin/internal/pack"
)

// Input caps (docs/contracts/yomitan/README.md, "Limits"). Variables so
// tests can lower them.
var (
	MaxBankBytes  int64 = 256 << 20
	MaxSmallBytes int64 = 4 << 20 // index.json, a tag bank
	MaxImageBytes int64 = 4 << 20
	MaxMembers          = 50_000
	MaxTermRows         = 5_000_000
	MaxTotalBytes int64 = 2 << 30
)

// ZipName is the member a plain Yomitan upload is staged as, beside the
// manifest written for it.
const ZipName = "dictionary.zip"

// Source is the files of one Yomitan dictionary: a directory holding
// index.json, or a zip. It counts the bytes read against MaxTotalBytes.
type Source struct {
	fsys   fs.FS
	closer io.Closer
	names  []string // every regular member, slash-separated
	read   int64
}

// Open opens the Yomitan dictionary of a pack directory: the files
// unpacked in dir (index.json there), or the one .zip file in it.
func Open(dir string) (*Source, error) {
	if _, err := os.Stat(filepath.Join(dir, IndexFile)); err == nil {
		return openDir(dir)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("%w: read the pack: %v", pack.ErrInvalidPack, err)
	}
	var zips []string
	for _, e := range entries {
		if !e.IsDir() && strings.EqualFold(filepath.Ext(e.Name()), ".zip") {
			zips = append(zips, filepath.Join(dir, e.Name()))
		}
	}
	if len(zips) != 1 {
		return nil, fmt.Errorf("%w: want %s with the banks, or exactly one .zip, in the pack (found %d zips)", pack.ErrInvalidPack, IndexFile, len(zips))
	}
	return OpenZip(zips[0])
}

// OpenZip opens a Yomitan zip, checking every member name.
func OpenZip(path string) (*Source, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil, fmt.Errorf("%w: open the zip: %v", pack.ErrInvalidPack, err)
	}
	info, err := os.Stat(path)
	if err != nil {
		zr.Close()
		return nil, fmt.Errorf("%w: open the zip: %v", pack.ErrInvalidPack, err)
	}
	names, err := CheckZip(&zr.Reader, info.Size())
	if err != nil {
		zr.Close()
		return nil, err
	}
	return &Source{fsys: &zr.Reader, closer: zr, names: names}, nil
}

// CheckZip checks the members of a Yomitan zip of size bytes (count,
// clean names, regular files, then the intake's archive rules: no
// duplicates, links or zip bombs, #324) and returns the names of its
// files. The per-bank and per-image caps apply when a member is read.
func CheckZip(zr *zip.Reader, size int64) ([]string, error) {
	if len(zr.File) > MaxMembers {
		return nil, fmt.Errorf("%w: the zip has more than %d members", pack.ErrInvalidPack, MaxMembers)
	}
	var names []string
	for _, f := range zr.File {
		name := strings.TrimSuffix(f.Name, "/")
		if !CleanPath(name) {
			return nil, fmt.Errorf("%w: zip member %q is not a clean relative path", pack.ErrInvalidPack, f.Name)
		}
		if f.FileInfo().IsDir() {
			continue
		}
		if !f.FileInfo().Mode().IsRegular() {
			return nil, fmt.Errorf("%w: zip member %q is not a regular file", pack.ErrInvalidPack, f.Name)
		}
		names = append(names, name)
	}
	lim := intake.YomitanZip
	lim.MaxEntries, lim.MaxTotal = MaxMembers, MaxTotalBytes
	lim.MaxEntry = min(lim.MaxEntry, MaxTotalBytes)
	if err := intake.CheckZip(zr, size, lim); err != nil {
		return nil, fmt.Errorf("%w: %w", pack.ErrInvalidPack, err)
	}
	return names, nil
}

// IsPlainZip reports whether the zip is a plain Yomitan dictionary: an
// index.json at its top and no manifest.json.
func IsPlainZip(zr *zip.Reader) bool {
	var index, manifest bool
	for _, f := range zr.File {
		switch f.Name {
		case IndexFile:
			index = true
		case "manifest.json":
			manifest = true
		}
	}
	return index && !manifest
}

func openDir(dir string) (*Source, error) {
	fsys := os.DirFS(dir)
	var names []string
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("%w: %q is not a regular file", pack.ErrInvalidPack, p)
		}
		names = append(names, p)
		if len(names) > MaxMembers {
			return fmt.Errorf("%w: the dictionary has more than %d files", pack.ErrInvalidPack, MaxMembers)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &Source{fsys: fsys, names: names}, nil
}

// Close closes the zip.
func (s *Source) Close() error {
	if s.closer != nil {
		return s.closer.Close()
	}
	return nil
}

// Has reports whether the dictionary holds the member name.
func (s *Source) Has(name string) bool {
	for _, n := range s.names {
		if n == name {
			return true
		}
	}
	return false
}

// bankName matches a bank member at the top: kind, number.
var bankName = regexp.MustCompile(`^([a-z_]+)_bank_([0-9]{1,9})\.json$`)

// Banks returns the top-level banks of kind ("term", "kanji", "tag",
// "term_meta", "kanji_meta") in the order of their number.
func (s *Source) Banks(kind string) []string {
	type bank struct {
		name string
		n    int
	}
	var out []bank
	for _, name := range s.names {
		m := bankName.FindStringSubmatch(name)
		if m == nil || m[1] != kind {
			continue
		}
		n, _ := strconv.Atoi(m[2])
		out = append(out, bank{name, n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].n != out[j].n {
			return out[i].n < out[j].n
		}
		return out[i].name < out[j].name
	})
	names := make([]string, len(out))
	for i, b := range out {
		names[i] = b.name
	}
	return names
}

// Open opens the member name for reading at most limit bytes (the bytes
// read, whatever the zip claims), counted against MaxTotalBytes.
func (s *Source) Open(name string, limit int64) (io.ReadCloser, error) {
	f, err := s.fsys.Open(name)
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %v", pack.ErrInvalidPack, name, err)
	}
	if info, err := f.Stat(); err == nil && info.Size() > limit {
		f.Close()
		return nil, tooLarge(name, limit)
	}
	return struct {
		io.Reader
		io.Closer
	}{&capReader{src: s, r: f, limit: limit, what: name}, f}, nil
}

// ReadFile reads the member name, at most limit bytes.
func (s *Source) ReadFile(name string, limit int64) ([]byte, error) {
	f, err := s.Open(name, limit)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// ReadIndex reads and decodes index.json.
func (s *Source) ReadIndex() (Index, error) {
	raw, err := s.ReadFile(IndexFile, MaxSmallBytes)
	if err != nil {
		return Index{}, err
	}
	return ParseIndex(raw)
}

// Fingerprint hashes the members a dictionary import reads (the index,
// every bank and every picture candidate), names and bytes, in name
// order; extra is hashed first (the language and the manifest). It reads
// every member once, a picture candidate at most MaxImageBytes (+1, as
// Image reads it) and a bank at most MaxBankBytes (+1), with a total of its
// own capped at MaxTotalBytes: a member the import never opens still
// cannot make it inflate more than the import itself may read.
func (s *Source) Fingerprint(extra string) (string, error) {
	h := sha256.New()
	var total int64
	fmt.Fprintf(h, "%s\x00", extra)
	names := append([]string(nil), s.names...)
	sort.Strings(names)
	for _, name := range names {
		if name != IndexFile && !bankName.MatchString(name) && !imageName(name) {
			continue
		}
		f, err := s.fsys.Open(name)
		if err != nil {
			return "", fmt.Errorf("%w: %s: %v", pack.ErrInvalidPack, name, err)
		}
		fmt.Fprintf(h, "%s\x00", name)
		limit := MaxBankBytes
		if name != IndexFile && !bankName.MatchString(name) {
			limit = MaxImageBytes
		}
		n, err := io.Copy(h, io.LimitReader(f, min(limit+1, MaxTotalBytes+1-total)))
		f.Close()
		if err != nil {
			return "", fmt.Errorf("%w: %s: %v", pack.ErrInvalidPack, name, err)
		}
		if total += n; total > MaxTotalBytes {
			return "", tooLarge("the dictionary", MaxTotalBytes)
		}
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func imageName(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp":
		return true
	}
	return false
}

// Image reads the member name when it is a stored picture: a PNG, JPEG,
// GIF or WebP by its bytes, at most MaxImageBytes. ok is false for any
// other member (or a missing one).
func (s *Source) Image(name string) (data []byte, mime string, ok bool, err error) {
	if !CleanPath(name) || !s.Has(name) {
		return nil, "", false, nil
	}
	data, err = s.ReadFile(name, MaxImageBytes)
	if err != nil {
		var big *sizeError
		if errors.As(err, &big) {
			return nil, "", false, nil // a picture over the cap is not stored
		}
		return nil, "", false, err
	}
	if mime = ImageType(data); mime == "" {
		return nil, "", false, nil
	}
	return data, mime, true, nil
}

// ImageType is the media type of a PNG, JPEG, GIF or WebP by its bytes,
// "" for anything else.
func ImageType(b []byte) string {
	switch {
	case bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")):
		return "image/png"
	case bytes.HasPrefix(b, []byte{0xff, 0xd8, 0xff}):
		return "image/jpeg"
	case bytes.HasPrefix(b, []byte("GIF87a")), bytes.HasPrefix(b, []byte("GIF89a")):
		return "image/gif"
	case len(b) >= 12 && bytes.Equal(b[0:4], []byte("RIFF")) && bytes.Equal(b[8:12], []byte("WEBP")):
		return "image/webp"
	}
	return ""
}

// sizeError is a member over its cap, or the dictionary over MaxTotalBytes.
type sizeError struct {
	what  string
	limit int64
}

func (e *sizeError) Error() string {
	return fmt.Sprintf("%s: %s exceeds the %d MiB limit", pack.ErrInvalidPack, e.what, max(1, e.limit>>20))
}

func (e *sizeError) Is(target error) bool { return target == pack.ErrInvalidPack }

func tooLarge(what string, limit int64) error { return &sizeError{what, limit} }

// capReader reads one member and fails once it passes its limit or the
// dictionary passes MaxTotalBytes.
type capReader struct {
	src   *Source
	r     io.Reader
	limit int64
	n     int64
	what  string
}

func (c *capReader) Read(p []byte) (int, error) {
	n, err := io.LimitReader(c.r, c.limit+1-c.n).Read(p)
	c.n += int64(n)
	c.src.read += int64(n)
	if c.n > c.limit {
		return 0, tooLarge(c.what, c.limit)
	}
	if c.src.read > MaxTotalBytes {
		return 0, tooLarge("the dictionary", MaxTotalBytes)
	}
	return n, err
}
