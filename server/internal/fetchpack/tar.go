package fetchpack

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// maxEntries bounds the entries an archive may hold, directories included.
const maxEntries = 256

// extract unpacks the pinned members of the .tar.gz at src into dest, each
// under its pack name. Only regular files that are members of a, each once,
// are written, capped at the member's size and checked against its SHA-256;
// a directory entry with a safe name is skipped; a link, any other entry
// type, an absolute name, a ".." segment or an unknown member is refused,
// and so is a missing member. count gets each written chunk's length.
func extract(src string, a Archive, dest string, count func(int64)) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("not a gzip stream: %v", err)
	}
	defer zr.Close()
	members := map[string]Member{}
	for _, m := range a.Members {
		members[m.Member] = m
	}
	done := map[string]bool{}
	tr := tar.NewReader(zr)
	for entries := 0; ; entries++ {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("read the archive: %v", err)
		}
		if entries == maxEntries {
			return fmt.Errorf("more than %d archive entries", maxEntries)
		}
		name := hdr.Name
		if err := checkEntryName(name); err != nil {
			return err
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			continue // no data
		case tar.TypeReg:
		default:
			return fmt.Errorf("member %q is not a regular file or a directory (type %q)", name, hdr.Typeflag)
		}
		m, ok := members[name]
		if !ok {
			return fmt.Errorf("member %q is not pinned", name)
		}
		if done[name] {
			return fmt.Errorf("member %q twice", name)
		}
		done[name] = true
		if hdr.Size != m.Bytes {
			return fmt.Errorf("member %q: %d bytes, want %d", name, hdr.Size, m.Bytes)
		}
		if err := writeMember(tr, m, dest, count); err != nil {
			return fmt.Errorf("member %q: %v", name, err)
		}
	}
	for _, m := range a.Members {
		if !done[m.Member] {
			return fmt.Errorf("member %q is missing", m.Member)
		}
	}
	return nil
}

// checkEntryName refuses an absolute name, a backslash and "..".
func checkEntryName(name string) error {
	trimmed := strings.TrimSuffix(name, "/")
	if trimmed == "" || strings.HasPrefix(name, "/") || strings.Contains(name, `\`) {
		return fmt.Errorf("archive entry %q is not a relative name", name)
	}
	for _, seg := range strings.Split(trimmed, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return fmt.Errorf("archive entry %q is not a plain relative name", name)
		}
	}
	return nil
}

// writeMember writes one member to dest/<pack name>.tmp through a reader
// capped at its size plus one and a SHA-256 hasher, and renames it.
func writeMember(r io.Reader, m Member, dest string, count func(int64)) error {
	path := filepath.Join(dest, filepath.FromSlash(m.Name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	out, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(out, h, countWriter(count)), io.LimitReader(r, m.Bytes+1))
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil && n != m.Bytes {
		err = fmt.Errorf("got %s bytes, want %d", sizeWord(n, m.Bytes), m.Bytes)
	}
	if err == nil && hex.EncodeToString(h.Sum(nil)) != m.SHA256 {
		err = errors.New("the SHA-256 does not match")
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}
