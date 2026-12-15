// Package reqmemo remembers values read from the database for the length of
// one request, so a check repeated for every item of a list (the server's
// permission defaults, a person's account state) reads the database once
// (#586, #589). Nothing outlives the request: a change made by another
// request or process is seen by the next request.
//
// A context without a memo (background jobs, the command line) reads every
// time, exactly as before.
package reqmemo

import (
	"context"
	"sync"
)

type ctxKey struct{}

type memo struct {
	mu   sync.Mutex
	vals map[any]any
}

// With returns ctx carrying an empty memo.
func With(ctx context.Context) context.Context {
	return context.WithValue(ctx, ctxKey{}, &memo{vals: map[any]any{}})
}

func of(ctx context.Context) *memo {
	m, _ := ctx.Value(ctxKey{}).(*memo)
	return m
}

// Get returns the value remembered under key in ctx's memo, or calls load
// and remembers its value when it succeeds. Without a memo it only calls
// load. key must be comparable and should be of a type private to the
// caller's package, so packages never share an entry. The value is shared
// by every caller of the request: load must return a value nobody changes
// (copy a map or slice before changing it).
func Get[V any](ctx context.Context, key any, load func() (V, error)) (V, error) {
	m := of(ctx)
	if m == nil {
		return load()
	}
	m.mu.Lock()
	if v, ok := m.vals[key]; ok {
		m.mu.Unlock()
		return v.(V), nil
	}
	m.mu.Unlock()
	v, err := load()
	if err != nil {
		return v, err
	}
	m.mu.Lock()
	m.vals[key] = v
	m.mu.Unlock()
	return v, nil
}

// Forget drops what ctx's memo holds under key: a request that changes
// what it remembered calls it after the change.
func Forget(ctx context.Context, key any) {
	if m := of(ctx); m != nil {
		m.mu.Lock()
		delete(m.vals, key)
		m.mu.Unlock()
	}
}
