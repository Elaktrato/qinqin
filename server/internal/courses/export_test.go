package courses

// Holds reports whether the cache holds a fill of packID (for the tests of Warm).
func (c *Cache) Holds(packID string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, ok := c.entries[packID]
	return ok
}
