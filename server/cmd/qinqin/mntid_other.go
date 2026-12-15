//go:build !linux

package main

import "os"

// mountID is not reported outside Linux; the walk falls back to the device
// and the mount points by path.
func mountID(*os.File, string) (uint64, bool, error) { return 0, false, nil }
