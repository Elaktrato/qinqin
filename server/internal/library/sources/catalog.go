package sources

import (
	"context"
	"sync"
	"time"
)

// Catalog is a source's catalog, loaded on first use and kept for TTL.
// Loads are single-flight and run detached from any one caller's context,
// bounded by LoadTimeout; waiters give up when their own ctx ends. A failed
// load is remembered for NegativeTTL, and while a stale catalog exists it is
// served instead of the error.
type Catalog[T any] struct {
	Now         func() time.Time
	Load        func(ctx context.Context) (T, error)
	TTL         time.Duration
	NegativeTTL time.Duration
	LoadTimeout time.Duration

	mu        sync.Mutex
	cat       T
	have      bool // cat holds a loaded catalog (possibly stale)
	expires   time.Time
	flight    *catalogFlight[T]
	failErr   error     // negative cache of the last failed load
	failUntil time.Time // until when failErr is returned without retrying
}

// catalogFlight is one in-progress catalog load shared by all waiters.
type catalogFlight[T any] struct {
	done chan struct{}
	cat  T
	err  error
}

// Get returns the catalog, loading it when it is missing or expired.
func (c *Catalog[T]) Get(ctx context.Context) (T, error) {
	c.mu.Lock()
	now := c.Now()
	if c.have && now.Before(c.expires) {
		cat := c.cat
		c.mu.Unlock()
		return cat, nil
	}
	if c.failErr != nil && now.Before(c.failUntil) {
		cat, have, err := c.cat, c.have, c.failErr
		c.mu.Unlock()
		if have {
			return cat, nil
		}
		var zero T
		return zero, err
	}
	f := c.flight
	if f == nil {
		f = &catalogFlight[T]{done: make(chan struct{})}
		c.flight = f
		go c.load(f)
	}
	c.mu.Unlock()
	select {
	case <-f.done:
		return f.cat, f.err
	case <-ctx.Done():
		var zero T
		return zero, ctx.Err()
	}
}

func (c *Catalog[T]) load(f *catalogFlight[T]) {
	ctx, cancel := context.WithTimeout(context.Background(), c.LoadTimeout)
	defer cancel()
	cat, err := c.Load(ctx)
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.Now()
	if err == nil {
		c.cat, c.have, c.expires, c.failErr = cat, true, now.Add(c.TTL), nil
		f.cat = cat
	} else {
		c.failErr, c.failUntil = err, now.Add(c.NegativeTTL)
		if c.have { // keep serving the stale catalog
			f.cat = c.cat
		} else {
			f.err = err
		}
	}
	c.flight = nil
	close(f.done)
}
