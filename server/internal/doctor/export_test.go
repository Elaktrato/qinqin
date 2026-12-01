package doctor

// SetWALLimitForTest lowers the WAL warning threshold.
func SetWALLimitForTest(n int64) (restore func()) {
	old := walLimit
	walLimit = n
	return func() { walLimit = old }
}
