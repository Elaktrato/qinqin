package readnext

// LockCountingForTest holds the counting slot, as a request counting a text does.
func (m *Memory) LockCountingForTest() { m.counting.Lock() }

// UnlockCountingForTest gives it back.
func (m *Memory) UnlockCountingForTest() { m.counting.Unlock() }
