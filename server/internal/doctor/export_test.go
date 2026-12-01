package doctor

import "qinqin/internal/storage"

// SetWALLimitForTest lowers the WAL warning threshold.
func SetWALLimitForTest(n int64) (restore func()) {
	old := walLimit
	walLimit = n
	return func() { walLimit = old }
}

// SetDiskForTest makes the data volume report total and free bytes.
func SetDiskForTest(total, free int64) (restore func()) {
	old := diskOf
	diskOf = func(string) *storage.Disk { return &storage.Disk{TotalBytes: total, FreeBytes: free} }
	return func() { diskOf = old }
}
