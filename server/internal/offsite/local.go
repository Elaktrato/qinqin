package offsite

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Local is a directory on the server (a mounted NAS share, a second disk),
// named by QINQIN_BACKUP_LOCAL_DIR only.
type Local struct{ Dir string }

// ErrLocalDir means the local directory is unusable.
var ErrLocalDir = errors.New("offsite: QINQIN_BACKUP_LOCAL_DIR must be an absolute, existing directory outside the data directory")

// CheckLocalDir validates the environment's directory against the data
// directory: absolute, an existing directory (symbolic links resolved), not
// inside the data directory and not containing it.
func CheckLocalDir(dir, dataDir string) (string, error) {
	if dir == "" || !filepath.IsAbs(dir) {
		return "", ErrLocalDir
	}
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", ErrLocalDir
	}
	st, err := os.Stat(real)
	if err != nil || !st.IsDir() {
		return "", ErrLocalDir
	}
	data, err := filepath.Abs(dataDir)
	if err == nil {
		if d, err := filepath.EvalSymlinks(data); err == nil {
			data = d
		}
		if within(real, data) || within(data, real) {
			return "", ErrLocalDir
		}
	}
	return real, nil
}

func within(p, root string) bool {
	rel, err := filepath.Rel(root, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// Prepare checks the directory is still there.
func (l Local) Prepare(context.Context) error {
	st, err := os.Stat(l.Dir)
	if err != nil || !st.IsDir() {
		return fail(CodeLocalDir, ErrLocalDir)
	}
	return nil
}

// Put writes a hidden temporary file and renames it into place.
func (l Local) Put(ctx context.Context, name string, body io.Reader, size int64, _ string) error {
	var rnd [6]byte
	rand.Read(rnd[:])
	tmp := filepath.Join(l.Dir, ".part-"+hex.EncodeToString(rnd[:]))
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fail(CodeLocalDir, err)
	}
	n, err := io.Copy(f, io.LimitReader(body, size))
	if err == nil && n != size {
		err = fmt.Errorf("offsite: wrote %d of %d bytes", n, size)
	}
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = ctx.Err()
	}
	if err == nil {
		err = os.Rename(tmp, filepath.Join(l.Dir, name))
	}
	if err != nil {
		os.Remove(tmp)
		return fail(CodeLocalDir, err)
	}
	return nil
}

// Get opens one file.
func (l Local) Get(_ context.Context, name string) (io.ReadCloser, error) {
	f, err := os.Open(filepath.Join(l.Dir, name))
	if errors.Is(err, os.ErrNotExist) {
		return nil, fail(CodeNotFound, err)
	}
	if err != nil {
		return nil, fail(CodeLocalDir, err)
	}
	return f, nil
}

// Delete removes one file (a missing one is not an error).
func (l Local) Delete(_ context.Context, name string) error {
	if err := os.Remove(filepath.Join(l.Dir, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fail(CodeLocalDir, err)
	}
	return nil
}

// List names the regular files of the directory.
func (l Local) List(context.Context) ([]string, error) {
	ents, err := os.ReadDir(l.Dir)
	if err != nil {
		return nil, fail(CodeLocalDir, err)
	}
	var out []string
	for _, e := range ents {
		if e.Type().IsRegular() {
			out = append(out, e.Name())
		}
	}
	return out, nil
}
