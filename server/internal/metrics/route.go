package metrics

import (
	"context"
	"net/http"
)

// A ServeMux writes the pattern it matched on the *http.Request it was
// handed. A middleware between an outer mux and an inner one that hands the
// inner one a copy (r.WithContext) hides the inner pattern from everything
// outside it, which still sees the outer mux's pattern ("/api/"). The route
// slot carries the inner pattern out through the context, which every copy
// shares.

// routeSlot is where a nested router notes the pattern it matched.
type routeSlot struct {
	pattern string
	noted   bool
}

type routeSlotKey struct{}

// slotContext is a context that carries a route slot: one allocation for
// both (context.WithValue and a separate slot would be two).
type slotContext struct {
	context.Context
	slot routeSlot
}

func (c *slotContext) Value(key any) any {
	if key == (routeSlotKey{}) {
		return &c.slot
	}
	return c.Context.Value(key)
}

// WithRouteSlot returns r with a route slot in its context, for NoteRoute
// below it and RoutePattern above it. A request that already has one is
// returned as it is.
func WithRouteSlot(r *http.Request) *http.Request {
	if _, ok := r.Context().Value(routeSlotKey{}).(*routeSlot); ok {
		return r
	}
	return r.WithContext(&slotContext{Context: r.Context()})
}

// NoteRoute records pattern as the route a nested router matched for the
// request whose context is ctx ("" when it matched none). Without a slot
// in ctx it does nothing.
func NoteRoute(ctx context.Context, pattern string) {
	if s, ok := ctx.Value(routeSlotKey{}).(*routeSlot); ok {
		s.pattern, s.noted = pattern, true
	}
}

// RoutePattern is the pattern a nested router noted for r, else the one
// the mux that served r wrote on it (r.Pattern): a request for which no
// NoteRoute call was made is labelled with the outer mux's pattern.
func RoutePattern(r *http.Request) string {
	if s, ok := r.Context().Value(routeSlotKey{}).(*routeSlot); ok && s.noted {
		return s.pattern
	}
	return r.Pattern
}
