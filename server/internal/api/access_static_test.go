package api

import (
	"go/ast"
	"strconv"
	"strings"
	"testing"
)

// accessHelpers are the gate helpers of the route access levels: the router
// calls them (enforceAccess) and so do the helpers built on them, never a
// handler (#417).
var accessHelpers = map[string]bool{
	"requireUser": true, "requireAdmin": true, "requirePrincipal": true, "requireAdminPrincipal": true,
	"storageAdminPrincipal": true, "requireCustomAdmin": true, "groupAdminPrincipal": true,
}

// accessHelperCallers are the only functions that may call them: the router
// and the helpers themselves, each built on the one before, and the
// credential managers' explicit "never an access token" check.
var accessHelperCallers = map[string]bool{
	"accessCheck": true, "requireUser": true, "requireAdmin": true, "storageAdminPrincipal": true,
	"requireCustomAdmin": true, "groupAdminPrincipal": true, "requireTokenManager": true,
}

// No handler checks its route's access by hand: the access helpers are
// called from the router and from each other only.
func TestOnlyTheRouterCallsTheAccessHelpers(t *testing.T) {
	found := 0
	for name, f := range apiSources(t) {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok || !accessHelpers[sel.Sel.Name] {
					return true
				}
				if accessHelperCallers[fn.Name.Name] {
					found++
					return true
				}
				t.Errorf("%s: %s calls %s: declare the route's access instead and read the caller with principalOf, userOf or groupOf", name, fn.Name.Name, sel.Sel.Name)
				return true
			})
		}
	}
	if found < 6 {
		t.Errorf("only %d allowed calls of the access helpers: the scan is broken", found)
	}
}

// A public route's handler has no caller in its context: it must not read
// one (it would answer 500). optionalUser is the public routes' viewer.
func TestPublicHandlersReadNoCaller(t *testing.T) {
	files := apiSources(t)
	public := map[string]bool{}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			cl, ok := n.(*ast.CompositeLit)
			if !ok || len(cl.Elts) != 6 {
				return true
			}
			lit, ok := cl.Elts[0].(*ast.BasicLit)
			if !ok {
				return true
			}
			if p, err := strconv.Unquote(lit.Value); err != nil || !strings.Contains(p, " /") {
				return true
			}
			if acc, ok := cl.Elts[2].(*ast.Ident); !ok || acc.Name != "accPublic" {
				return true
			}
			h := cl.Elts[1]
			if call, ok := h.(*ast.CallExpr); ok {
				h = call.Fun
			}
			switch h := h.(type) {
			case *ast.SelectorExpr:
				public[h.Sel.Name] = true
			case *ast.Ident:
				public[h.Name] = true
			}
			return true
		})
	}
	if len(public) < 50 {
		t.Fatalf("only %d public handlers found: the scan is broken", len(public))
	}
	for name, f := range files {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || !public[fn.Name.Name] {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					if id, ok := call.Fun.(*ast.Ident); ok && (id.Name == "principalOf" || id.Name == "userOf" || id.Name == "groupOf") {
						t.Errorf("%s: public handler %s reads the caller (%s)", name, fn.Name.Name, id.Name)
					}
				}
				return true
			})
		}
	}
}
