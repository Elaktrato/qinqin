package engine

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"syscall"

	"golang.org/x/sys/unix"
)

// packFiles are a pack's files opened for one sidecar (#622). The sidecar
// gets them as descriptors, from fd 3 on, and its loads name them as
// /proc/self/fd/N: it opens nothing under the data directory by path, so
// it runs as the helpers' user, who cannot enter that directory.
type packFiles struct {
	files []*os.File
	// paths maps a load's path (the pack's own) to the sidecar's.
	paths map[string]string
	// key names the files: a sidecar started with other files is started
	// again for this pack.
	key string
}

// openPack opens the files of the pack's full load: its model, its two
// voices and, when it has one, the dictionary's folder. share, for a
// sidecar of another user, gives others read access to the files and
// search access to the folder (read for its files): the server's umask
// (#328) left them its own, and opening /proc/self/fd/N checks the file's
// own mode. Their folders above stay the server's alone, so only a holder
// of the descriptors reaches them.
func openPack(full loadRequest, share bool) (*packFiles, error) {
	pf := &packFiles{paths: map[string]string{}}
	names := []string{full.Model, full.Vits}
	if full.Voices != nil {
		names = append(names, full.Voices.Female, full.Voices.Male)
	}
	if full.Dict != "" {
		names = append(names, full.Dict)
	}
	for _, name := range names {
		if name == "" {
			continue
		}
		// Never through a link: the pack's files are the server's own.
		f, err := os.OpenFile(name, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
		if err == nil && share {
			err = shareFile(f, name == full.Dict)
		}
		if err != nil {
			pf.close()
			return nil, err
		}
		pf.paths[name] = "/proc/self/fd/" + strconv.Itoa(3+len(pf.files))
		pf.files = append(pf.files, f)
	}
	pf.key = full.files()
	return pf, nil
}

// close closes the server's copies (the sidecar holds its own).
func (pf *packFiles) close() {
	for _, f := range pf.files {
		f.Close()
	}
}

// files names the pack files of a load (its threads aside).
func (r loadRequest) files() string {
	var v loadVoices
	if r.Voices != nil {
		v = *r.Voices
	}
	return fmt.Sprintf("%q %q %q %q %q", r.Model, v.Female, v.Male, r.Dict, r.Vits)
}

// errNotShared is a pack file whose mode cannot be widened.
var errNotShared = errors.New("speech engine: a pack file cannot be shared with the helpers' user")

// shareFile adds read access for others to a regular file, or search
// access to a folder and read access to the regular files in it. It never
// follows a link (every file is opened with O_NOFOLLOW), changes only
// regular files and folders, and refuses a file with a second hard link.
func shareFile(f *os.File, dir bool) error {
	var st unix.Stat_t
	if err := unix.Fstat(int(f.Fd()), &st); err != nil {
		return err
	}
	kind := st.Mode & unix.S_IFMT
	if !dir {
		if kind != unix.S_IFREG {
			return errNotShared
		}
		return widen(int(f.Fd()), st, 0o004)
	}
	if kind != unix.S_IFDIR {
		return errNotShared
	}
	if err := widen(int(f.Fd()), st, 0o001); err != nil {
		return err
	}
	entries, err := f.ReadDir(-1)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if !e.Type().IsRegular() {
			continue
		}
		fd, err := unix.Openat(int(f.Fd()), e.Name(), unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_CLOEXEC|unix.O_NONBLOCK, 0)
		if err != nil {
			return err
		}
		var est unix.Stat_t
		err = unix.Fstat(fd, &est)
		if err == nil && est.Mode&unix.S_IFMT == unix.S_IFREG {
			err = widen(fd, est, 0o004)
		}
		unix.Close(fd)
		if err != nil {
			return err
		}
	}
	return nil
}

// widen adds bits to a mode that lacks them. A file with more than one
// link is refused: the inode may also stand where the server's other data
// is.
func widen(fd int, st unix.Stat_t, bits uint32) error {
	perm := st.Mode & 0o7777
	if perm&bits == bits {
		return nil
	}
	if st.Mode&unix.S_IFMT == unix.S_IFREG && st.Nlink != 1 {
		return errNotShared
	}
	if err := unix.Fchmod(fd, perm|bits); err != nil {
		return fmt.Errorf("%w: %v", errNotShared, err)
	}
	return nil
}
