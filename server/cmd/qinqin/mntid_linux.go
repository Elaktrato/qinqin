//go:build linux

package main

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

// mountID is the id of the mount that name (in the directory dir, not
// following a last link; "" for dir itself) lives on, from statx (Linux 5.8
// and later); ok is false where the kernel does not report it.
func mountID(dir *os.File, name string) (id uint64, ok bool, err error) {
	var st unix.Statx_t
	flags := unix.AT_SYMLINK_NOFOLLOW
	if name == "" {
		flags |= unix.AT_EMPTY_PATH
	}
	if err := unix.Statx(int(dir.Fd()), name, flags, unix.STATX_MNT_ID, &st); err != nil {
		// No statx (an old kernel) or one a seccomp profile refuses: the
		// caller falls back to the mount table and the device.
		if errors.Is(err, unix.ENOSYS) || errors.Is(err, unix.EPERM) {
			return 0, false, nil
		}
		return 0, false, err
	}
	if st.Mask&unix.STATX_MNT_ID == 0 {
		return 0, false, nil
	}
	return st.Mnt_id, true, nil
}
