package feeds

import (
	"context"
	"sync"
	"time"

	"qinqin/internal/library/textimport"
)

const (
	// TTL is how long a fetched feed is served from memory.
	TTL = 30 * time.Minute
	// RefreshAfter is the age from which a refresh asked for fetches the feed again.
	RefreshAfter = time.Minute
	// MaxBytes caps a feed document.
	MaxBytes = 4 << 20
	// maxEntries caps the cache.
	maxEntries = 500
	// Accept is the Accept header of a feed fetch.
	Accept = "application/rss+xml, application/atom+xml, application/rdf+xml;q=0.9, application/xml;q=0.8, text/xml;q=0.8, text/html;q=0.5, */*;q=0.1"
)

// Fetcher gets one document under the network guard (textimport.Fetcher).
type Fetcher interface {
	Fetch(ctx context.Context, raw string) (textimport.Page, error)
}

// Load fetches and parses the feed at raw. A web page is read for the feed it announces, which is fetched in turn
// (one step). It returns the feed and the address it was read from after redirects. ErrNotFeed: neither the
// document nor the feed a page announces is a feed; the fetcher's errors pass through.
func Load(ctx context.Context, f Fetcher, raw string) (Feed, string, error) {
	page, err := f.Fetch(ctx, raw)
	if err != nil {
		return Feed{}, "", err
	}
	if IsHTML(page.Body, page.ContentType) {
		next := Discover(page.Body, page.URL)
		if next == "" {
			return Feed{}, "", ErrNotFeed
		}
		if page, err = f.Fetch(ctx, next); err != nil {
			return Feed{}, "", err
		}
		if IsHTML(page.Body, page.ContentType) {
			return Feed{}, "", ErrNotFeed
		}
	}
	feed, err := Parse(page.Body, page.URL)
	if err != nil {
		return Feed{}, "", err
	}
	return feed, page.URL, nil
}

type cacheKey struct {
	user int64
	url  string
}

type entry struct {
	feed Feed
	url  string
	at   time.Time
}

// Cache keeps fetched feeds in memory per user and address (the one asked for and the one read after redirects).
// A feed may carry a private address with a token, so it is never shared between users.
type Cache struct {
	mu  sync.Mutex
	now func() time.Time
	m   map[cacheKey]entry
}

// NewCache returns an empty cache on the clock now (nil: time.Now).
func NewCache(now func() time.Time) *Cache {
	if now == nil {
		now = time.Now
	}
	return &Cache{now: now, m: map[cacheKey]entry{}}
}

// Get returns the feed fetched for user from raw, the address it was read from and when it was fetched, while it
// is younger than TTL; with refresh, only while it is younger than RefreshAfter.
func (c *Cache) Get(user int64, raw string, refresh bool) (Feed, string, time.Time, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[cacheKey{user, raw}]
	if !ok {
		return Feed{}, "", time.Time{}, false
	}
	age := c.now().Sub(e.at)
	if age >= TTL || (refresh && age >= RefreshAfter) {
		return Feed{}, "", time.Time{}, false
	}
	return e.feed, e.url, e.at, true
}

// Put keeps a feed fetched for user from raw (read from final) and returns the time it was kept.
func (c *Cache) Put(user int64, raw, final string, feed Feed) time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	if len(c.m) >= maxEntries-1 {
		c.evict(now)
	}
	e := entry{feed: feed, url: final, at: now}
	c.m[cacheKey{user, raw}] = e
	c.m[cacheKey{user, final}] = e
	return now
}

// evict drops the expired entries and, if the cache is still full, the oldest ones down to three quarters.
func (c *Cache) evict(now time.Time) {
	for k, e := range c.m {
		if now.Sub(e.at) >= TTL {
			delete(c.m, k)
		}
	}
	for len(c.m) > maxEntries*3/4 {
		var oldest cacheKey
		var at time.Time
		first := true
		for k, e := range c.m {
			if first || e.at.Before(at) {
				oldest, at, first = k, e.at, false
			}
		}
		delete(c.m, oldest)
	}
}
