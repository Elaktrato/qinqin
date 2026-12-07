package api

import (
	"context"
	"fmt"
	"net/http"

	"qinqin/internal/auth"
	"qinqin/internal/model"
)

// caller is what the router resolved for a route before its handler runs:
// the session (or access token) principal and, on a group-admin route, the
// group {id} the caller administers.
type caller struct {
	p     *auth.Principal
	group int64
}

// callerKey carries the caller enforceAccess resolved to the handler.
type callerKey struct{}

// callerOf is the caller the router resolved for r, or nil (a public route,
// or a request that did not come through the router).
func callerOf(r *http.Request) *caller {
	c, _ := r.Context().Value(callerKey{}).(*caller)
	return c
}

// mustCaller is callerOf for the accessors: a handler that reads the caller
// on a route the router did not wrap is a programming error (recoverPanics
// answers 500, the route walks report it).
func mustCaller(r *http.Request) *caller {
	c := callerOf(r)
	if c == nil {
		panic("api: the caller is read on a route without access (a public route?)")
	}
	return c
}

// principalOf is the principal the route's access let through.
func principalOf(r *http.Request) *auth.Principal { return mustCaller(r).p }

// userOf is the user of the principal the route's access let through.
func userOf(r *http.Request) *model.User { return &mustCaller(r).p.User }

// groupOf is the group {id} of a group-admin route, its caller a group admin
// of it.
func groupOf(r *http.Request) int64 { return mustCaller(r).group }

// customAdminRoutes are the admin-signed-in rows that refuse a signed-in
// non-admin with the AI routes' own answer (requireCustomAdmin); the other
// admin-signed-in rows answer as storageAdminPrincipal.
var customAdminRoutes = map[string]bool{
	"POST /api/ai/custom-providers":        true,
	"PATCH /api/ai/custom-providers/{id}":  true,
	"DELETE /api/ai/custom-providers/{id}": true,
}

// enforceAccess wraps a route's handler with its declared access (#417): the
// gate helper of rt.access runs first and writes the refusal (401, 403, the
// restriction's 403 unless rt.allow names it, 404 for a group the caller is
// not in), then the handler runs with the caller in its context. On a route
// that takes no access token an access token principal is refused too (the
// token gate refuses one before; this holds even if it did not). A public
// route is passed through. handler() mounts it innermost, so the check runs
// where each handler ran its own gate call before.
func (s *server) enforceAccess(rt route) http.HandlerFunc {
	next := rt.handler
	if rt.access == accPublic {
		return next
	}
	check := s.accessCheck(rt)
	refuseTokens := rt.token.scope == tokNone
	return func(w http.ResponseWriter, r *http.Request) {
		c := check(w, r)
		if c == nil {
			return
		}
		if refuseTokens && c.p.ViaToken() {
			writeError(w, http.StatusForbidden, "token_not_allowed", "Access tokens cannot be used on this route.")
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), callerKey{}, c)))
	}
}

// accessCheck is the gate helper of a route's access; nil from it means a
// response was written. A route without a known access cannot be mounted.
func (s *server) accessCheck(rt route) func(http.ResponseWriter, *http.Request) *caller {
	principal := func(p *auth.Principal) *caller {
		if p == nil {
			return nil
		}
		return &caller{p: p}
	}
	switch rt.access {
	case accUser:
		return func(w http.ResponseWriter, r *http.Request) *caller { return principal(s.requirePrincipal(w, r)) }
	case accSession:
		allow := rt.allow
		return func(w http.ResponseWriter, r *http.Request) *caller {
			return principal(s.requirePrincipal(w, r, allow...))
		}
	case accAdmin:
		return func(w http.ResponseWriter, r *http.Request) *caller { return principal(s.requireAdminPrincipal(w, r)) }
	case accAdminSignedIn:
		if customAdminRoutes[rt.pattern] {
			return func(w http.ResponseWriter, r *http.Request) *caller {
				p, _ := s.requireCustomAdmin(w, r)
				return principal(p)
			}
		}
		return func(w http.ResponseWriter, r *http.Request) *caller { return principal(s.storageAdminPrincipal(w, r)) }
	case accGroupAdmin:
		return func(w http.ResponseWriter, r *http.Request) *caller {
			p, id, ok := s.groupAdminPrincipal(w, r)
			if !ok {
				return nil
			}
			return &caller{p: p, group: id}
		}
	}
	panic(fmt.Sprintf("api: route %s declares no access (%q)", rt.pattern, rt.access))
}
