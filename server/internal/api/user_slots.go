package api

import "sync"

// perUserSlots counts what each user has running, for the per-user limits
// on concurrent work (#411): segmentations in flight, package downloads, a
// card export, a book import. The zero value is ready to use.
type perUserSlots struct {
	mu sync.Mutex
	n  map[int64]int
}

// acquire takes one of max slots of user, or reports false when all max
// are taken. release gives the slot back; calling it again does nothing.
func (p *perUserSlots) acquire(user int64, max int) (release func(), ok bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.n[user] >= max {
		return nil, false
	}
	if p.n == nil {
		p.n = map[int64]int{}
	}
	p.n[user]++
	var once sync.Once
	return func() {
		once.Do(func() {
			p.mu.Lock()
			defer p.mu.Unlock()
			if p.n[user]--; p.n[user] <= 0 {
				delete(p.n, user)
			}
		})
	}, true
}

// count is how many slots user holds.
func (p *perUserSlots) count(user int64) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.n[user]
}
