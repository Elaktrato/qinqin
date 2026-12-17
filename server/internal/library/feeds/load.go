package feeds

import (
	"context"
	"slices"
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
	// maxEntries caps the cache's feeds, maxPerUser one user's and maxCacheBytes their text.
	maxEntries    = 500
	maxPerUser    = 16
	maxCacheBytes = 64 << 20
	maxAliases    = 4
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
	// A feed some servers send as text/html is still read as a feed; a page is read for the feed it announces.
	feed, err := Parse(page.Body, page.URL, page.ContentType)
	if err == nil || !IsHTML(page.Body, page.ContentType) {
		return feed, page.URL, err
	}
	next := Discover(page.Body, page.URL)
	if next == "" {
		return Feed{}, "", ErrNotFeed
	}
	if page, err = f.Fetch(ctx, next); err != nil {
		return Feed{}, "", err
	}
	if feed, err = Parse(page.Body, page.URL, page.ContentType); err != nil {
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
	at   time.Time
	size int
	// aliases are the addresses asked for that led here (at most maxAliases, the newest kept).
	aliases []string
}

// Cache keeps fetched feeds in memory per user, under the address they were read from, with the address asked for
// as an alias. A feed may carry a private address with a token, so it is never shared between users. It holds at
// most maxPerUser feeds a user, maxEntries in all and about maxCacheBytes of text; the oldest go first.
type Cache struct {
	mu    sync.Mutex
	now   func() time.Time
	feeds map[cacheKey]*entry
	alias map[cacheKey]string
	total int
}

// NewCache returns an empty cache on the clock now (nil: time.Now).
func NewCache(now func() time.Time) *Cache {
	if now == nil {
		now = time.Now
	}
	return &Cache{now: now, feeds: map[cacheKey]*entry{}, alias: map[cacheKey]string{}}
}

// Get returns the feed fetched for user from raw, the address it was read from and when it was fetched, while it
// is younger than TTL; with refresh, only while it is younger than RefreshAfter.
func (c *Cache) Get(user int64, raw string, refresh bool) (Feed, string, time.Time, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	final := raw
	if a, ok := c.alias[cacheKey{user, raw}]; ok {
		final = a
	}
	e, ok := c.feeds[cacheKey{user, final}]
	if !ok {
		return Feed{}, "", time.Time{}, false
	}
	age := c.now().Sub(e.at)
	if age >= TTL || (refresh && age >= RefreshAfter) {
		return Feed{}, "", time.Time{}, false
	}
	return e.feed, final, e.at, true
}

// Put keeps a feed fetched for user from raw (read from final) and returns the time it was kept.
func (c *Cache) Put(user int64, raw, final string, feed Feed) time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	key := cacheKey{user, final}
	e := &entry{feed: feed, at: now, size: feedSize(feed)}
	if old, ok := c.feeds[key]; ok {
		c.total -= old.size
		e.aliases = old.aliases
	}
	c.feeds[key] = e
	c.total += e.size
	if raw != final {
		c.unalias(user, raw)
		c.alias[cacheKey{user, raw}] = final
		e.aliases = append(e.aliases, raw)
		if len(e.aliases) > maxAliases {
			delete(c.alias, cacheKey{user, e.aliases[0]})
			e.aliases = e.aliases[1:]
		}
	}
	c.trim(user, now)
	return now
}

// unalias removes raw from the feed it pointed to.
func (c *Cache) unalias(user int64, raw string) {
	k := cacheKey{user, raw}
	final, ok := c.alias[k]
	if !ok {
		return
	}
	delete(c.alias, k)
	if e, ok := c.feeds[cacheKey{user, final}]; ok {
		e.aliases = slices.DeleteFunc(e.aliases, func(a string) bool { return a == raw })
	}
}

// feedSize is about how many bytes a parsed feed holds.
func feedSize(f Feed) int {
	n := 1024 + len(f.Title) + len(f.SiteURL)
	for _, it := range f.Items {
		n += 256 + len(it.Key) + len(it.Title) + len(it.Link) + len(it.Summary) + len(it.Content)
	}
	return n
}

// trim drops the expired feeds, user's oldest beyond maxPerUser, and then the oldest of all while the cache is over
// maxEntries or maxCacheBytes; a feed's aliases go with it.
func (c *Cache) trim(user int64, now time.Time) {
	var mine []cacheKey
	for k, e := range c.feeds {
		if now.Sub(e.at) >= TTL {
			c.drop(k)
		} else if k.user == user {
			mine = append(mine, k)
		}
	}
	for len(mine) > maxPerUser {
		i := c.oldest(mine)
		c.drop(mine[i])
		mine = append(mine[:i], mine[i+1:]...)
	}
	for len(c.feeds) > maxEntries || c.total > maxCacheBytes {
		all := make([]cacheKey, 0, len(c.feeds))
		for k := range c.feeds {
			all = append(all, k)
		}
		if len(all) <= 1 {
			break
		}
		c.drop(all[c.oldest(all)])
	}
}

func (c *Cache) oldest(keys []cacheKey) int {
	best := 0
	for i, k := range keys {
		if c.feeds[k].at.Before(c.feeds[keys[best]].at) {
			best = i
		}
	}
	return best
}

func (c *Cache) drop(k cacheKey) {
	if e, ok := c.feeds[k]; ok {
		c.total -= e.size
		for _, a := range e.aliases {
			delete(c.alias, cacheKey{k.user, a})
		}
		delete(c.feeds, k)
	}
}
