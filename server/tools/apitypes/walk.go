package main

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

// The walk: every row of the route table (a composite literal of type route
// in the api package), its handler resolved to a function body, and the 2xx
// JSON answers and the request bodies that body (and the same-package
// helpers it hands its ResponseWriter to) writes and reads.

// apiPkg is the package that holds the route table.
const apiPkg = "qinqin/internal/api"

// maxDepth bounds how far the walk follows helpers from a handler.
const maxDepth = 6

// routeInfo is what the walk found for one route.
type routeInfo struct {
	pattern string
	answers []shape // 2xx JSON answers, one per distinct shape
	noBody  bool    // a 2xx answer without a body (204, or a bare 200)
	bodies  []shape // request bodies the handler decodes
	other   bool    // a 2xx answer the walk can't type (bytes, a stream, a file)
}

// env maps a helper's parameters to the caller's arguments, so a helper
// that writes its parameter answers the caller's argument's shape.
type env struct {
	args   map[*types.Var]ast.Expr
	parent *env
}

func (e *env) lookup(v *types.Var) (ast.Expr, *env, bool) {
	if e == nil {
		return nil, nil, false
	}
	x, ok := e.args[v]
	return x, e.parent, ok
}

type walker struct {
	pkg         *packages.Package
	info        *types.Info
	decls       map[*types.Func]*ast.FuncDecl
	route       types.Type
	respW       types.Type
	locals      map[*types.Var]*ast.CompositeLit // map variables made from a literal
	extra       map[*types.Var][]litField        // and the keys set on them afterwards
	spreads     map[*ast.AssignStmt]bool         // the assignments of a range spread
	ifaces      map[*types.Var][]ast.Expr        // the values set on an interface variable (nil: declared without one)
	visitingVar map[*types.Var]bool
	calls       map[*types.Var][]*ast.CallExpr // the calls a map or interface variable is set from
	marshals    map[*types.Var][]ast.Expr      // what json.Marshal made a variable's bytes from
	assigns     map[*types.Var]int             // how often each variable is assigned
	visited     map[ast.Node]bool
}

// loadRoutes loads the package apiPkg from dir (a module) and walks
// its route table.
func loadRoutes(dir, apiPkg string) ([]routeInfo, *loaded, error) {
	cfg := &packages.Config{
		Dir:  dir,
		Mode: packages.NeedName | packages.NeedTypes | packages.NeedSyntax | packages.NeedTypesInfo | packages.NeedImports | packages.NeedDeps,
	}
	pkgs, err := packages.Load(cfg, apiPkg)
	if err != nil {
		return nil, nil, err
	}
	if len(pkgs) != 1 {
		return nil, nil, fmt.Errorf("apitypes: loaded %d packages for %s", len(pkgs), apiPkg)
	}
	p := pkgs[0]
	if len(p.Errors) > 0 {
		return nil, nil, fmt.Errorf("apitypes: %s: %v", apiPkg, p.Errors[0])
	}
	w := &walker{
		pkg:         p,
		info:        p.TypesInfo,
		decls:       map[*types.Func]*ast.FuncDecl{},
		locals:      map[*types.Var]*ast.CompositeLit{},
		extra:       map[*types.Var][]litField{},
		spreads:     map[*ast.AssignStmt]bool{},
		ifaces:      map[*types.Var][]ast.Expr{},
		visitingVar: map[*types.Var]bool{},
		calls:       map[*types.Var][]*ast.CallExpr{},
		marshals:    map[*types.Var][]ast.Expr{},
		assigns:     map[*types.Var]int{},
	}
	routeObj := p.Types.Scope().Lookup("route")
	if routeObj == nil {
		return nil, nil, fmt.Errorf("apitypes: no type route in %s", apiPkg)
	}
	w.route = routeObj.Type()
	httpPkg := findImport(p.Types, "net/http")
	if httpPkg == nil {
		return nil, nil, fmt.Errorf("apitypes: %s does not import net/http", apiPkg)
	}
	w.respW = httpPkg.Scope().Lookup("ResponseWriter").Type()
	for _, f := range p.Syntax {
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok {
				if fn, ok := w.info.Defs[fd.Name].(*types.Func); ok {
					w.decls[fn] = fd
				}
			}
		}
		w.collectLocals(f)
	}
	var out []routeInfo
	seen := map[string]bool{}
	for _, f := range p.Syntax {
		var ferr error
		ast.Inspect(f, func(n ast.Node) bool {
			cl, ok := n.(*ast.CompositeLit)
			if !ok || ferr != nil || !types.Identical(w.info.TypeOf(cl), w.route) {
				return true
			}
			if len(cl.Elts) < 2 {
				ferr = fmt.Errorf("apitypes: %s: a route row with fewer than two fields", p.Fset.Position(cl.Pos()))
				return false
			}
			pv := w.info.Types[cl.Elts[0]].Value
			if pv == nil || pv.Kind() != constant.String {
				ferr = fmt.Errorf("apitypes: %s: a route pattern that is not a constant", p.Fset.Position(cl.Pos()))
				return false
			}
			pattern := constant.StringVal(pv)
			if seen[pattern] {
				ferr = fmt.Errorf("apitypes: route %q twice in the table", pattern)
				return false
			}
			seen[pattern] = true
			ri, err := w.walkRoute(pattern, cl.Elts[1])
			if err != nil {
				ferr = err
				return false
			}
			out = append(out, ri)
			return false
		})
		if ferr != nil {
			return nil, nil, ferr
		}
	}
	sort.Slice(out, func(i, j int) bool { return routeLess(out[i].pattern, out[j].pattern) })
	all := map[string]*types.Package{}
	packages.Visit(pkgs, nil, func(p *packages.Package) { all[p.PkgPath] = p.Types })
	lookup := func(path, name string) *types.Named {
		p := all[path]
		if p == nil {
			return nil
		}
		o, ok := p.Scope().Lookup(name).(*types.TypeName)
		if !ok {
			return nil
		}
		n, _ := types.Unalias(o.Type()).(*types.Named)
		return n
	}
	return out, &loaded{lookup: lookup, funcAt: funcAt(pkgs)}, nil
}

// loaded is what the emitter needs of the loaded packages.
type loaded struct {
	lookup func(path, name string) *types.Named
	funcAt func(token.Pos) string
}

// funcAt finds the function whose declaration holds a position.
func funcAt(pkgs []*packages.Package) func(token.Pos) string {
	return func(pos token.Pos) string {
		name := ""
		packages.Visit(pkgs, nil, func(p *packages.Package) {
			for _, f := range p.Syntax {
				if pos < f.Pos() || pos > f.End() {
					continue
				}
				for _, d := range f.Decls {
					if fd, ok := d.(*ast.FuncDecl); ok && pos >= fd.Pos() && pos <= fd.End() {
						name = fd.Name.Name
					}
				}
			}
		})
		return name
	}
}

// routeLess orders patterns by path, then method.
func routeLess(a, b string) bool {
	am, ap, _ := strings.Cut(a, " ")
	bm, bp, _ := strings.Cut(b, " ")
	if ap != bp {
		return ap < bp
	}
	return am < bm
}

func findImport(p *types.Package, path string) *types.Package {
	for _, imp := range p.Imports() {
		if imp.Path() == path {
			return imp
		}
	}
	return nil
}

// collectLocals records the map variables a function makes from a literal,
// and the constant keys it sets on them afterwards (`out["k"] = v`).
func (w *walker) collectLocals(f *ast.File) {
	ast.Inspect(f, func(n ast.Node) bool {
		switch s := n.(type) {
		case *ast.RangeStmt:
			w.collectSpread(s)
		case *ast.AssignStmt:
			for _, l := range s.Lhs {
				if id, ok := l.(*ast.Ident); ok {
					if v, ok := w.objectOf(id).(*types.Var); ok {
						w.assigns[v]++
					}
				}
			}
			if c, ok := ast.Unparen(s.Rhs[0]).(*ast.CallExpr); ok && len(s.Rhs) == 1 && len(c.Args) == 1 && calleeName(c.Fun) == "Marshal" && w.isPkgFunc(c.Fun, "encoding/json") {
				if id, ok := s.Lhs[0].(*ast.Ident); ok {
					if v, ok := w.objectOf(id).(*types.Var); ok {
						w.marshals[v] = append(w.marshals[v], c.Args[0])
					}
				}
			}
			if c, ok := ast.Unparen(s.Rhs[0]).(*ast.CallExpr); ok && len(s.Rhs) == 1 {
				if id, ok := s.Lhs[0].(*ast.Ident); ok {
					if v, ok := w.objectOf(id).(*types.Var); ok && (isMap(v.Type()) || isInterface(v.Type())) {
						w.calls[v] = append(w.calls[v], c)
					}
				}
			}
			if len(s.Lhs) != len(s.Rhs) {
				return true
			}
			for i, lhs := range s.Lhs {
				switch l := lhs.(type) {
				case *ast.Ident:
					if v, ok := w.objectOf(l).(*types.Var); ok && isInterface(v.Type()) && !v.IsField() {
						w.ifaces[v] = append(w.ifaces[v], s.Rhs[i])
					}
					if cl, ok := ast.Unparen(s.Rhs[i]).(*ast.CompositeLit); ok && isMap(w.info.TypeOf(cl)) {
						if v, ok := w.objectOf(l).(*types.Var); ok {
							w.locals[v] = cl
						}
					}
				case *ast.IndexExpr:
					id, ok := l.X.(*ast.Ident)
					if !ok {
						continue
					}
					v, ok := w.objectOf(id).(*types.Var)
					if !ok {
						continue
					}
					kv := w.info.Types[l.Index].Value
					if w.spreads[s] {
						continue // collectSpread recorded it
					}
					if kv == nil || kv.Kind() != constant.String {
						w.extra[v] = append(w.extra[v], litField{name: "", val: nil}) // a key the walk can't read
						continue
					}
					w.extra[v] = append(w.extra[v], litField{name: constant.StringVal(kv), optional: true, expr: s.Rhs[i]})
				}
			}
		case *ast.ValueSpec:
			for i, name := range s.Names {
				if v, ok := w.info.Defs[name].(*types.Var); ok && isInterface(v.Type()) {
					if i < len(s.Values) {
						w.ifaces[v] = append(w.ifaces[v], s.Values[i])
					} else {
						w.ifaces[v] = append(w.ifaces[v], nil) // the zero value: null
					}
				}
				if i < len(s.Values) {
					if cl, ok := ast.Unparen(s.Values[i]).(*ast.CompositeLit); ok && isMap(w.info.TypeOf(cl)) {
						if v, ok := w.info.Defs[name].(*types.Var); ok {
							w.locals[v] = cl
						}
					}
				}
			}
		}
		return true
	})
}

// collectSpread records `for k, v := range src { m[k] = v }`: m gets src's
// members.
func (w *walker) collectSpread(r *ast.RangeStmt) {
	k, ok1 := r.Key.(*ast.Ident)
	v, ok2 := r.Value.(*ast.Ident)
	if !ok1 || !ok2 || r.Body == nil {
		return
	}
	for _, st := range r.Body.List {
		a, ok := st.(*ast.AssignStmt)
		if !ok || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			continue
		}
		ix, ok := a.Lhs[0].(*ast.IndexExpr)
		if !ok {
			continue
		}
		m, ok := ix.X.(*ast.Ident)
		ki, ok2 := ix.Index.(*ast.Ident)
		vi, ok3 := a.Rhs[0].(*ast.Ident)
		if !ok || !ok2 || !ok3 || w.objectOf(ki) != w.objectOf(k) || w.objectOf(vi) != w.objectOf(v) {
			continue
		}
		if mv, ok := w.objectOf(m).(*types.Var); ok {
			w.spreads[a] = true
			w.extra[mv] = append(w.extra[mv], litField{spread: r.X})
		}
	}
}

func (w *walker) objectOf(id *ast.Ident) types.Object {
	if o := w.info.Defs[id]; o != nil {
		return o
	}
	return w.info.Uses[id]
}

func isMap(t types.Type) bool {
	_, ok := types.Unalias(t).Underlying().(*types.Map)
	return ok
}

// walkRoute resolves a row's handler and walks it.
func (w *walker) walkRoute(pattern string, h ast.Expr) (routeInfo, error) {
	ri := routeInfo{pattern: pattern}
	w.visited = map[ast.Node]bool{}
	bodies := w.handlerBodies(h)
	if len(bodies) == 0 {
		return ri, fmt.Errorf("apitypes: route %q: can't resolve its handler %s", pattern, w.pkg.Fset.Position(h.Pos()))
	}
	for _, b := range bodies {
		w.walkBody(&ri, b.body, b.params, nil, 0)
	}
	return ri, nil
}

// funcBody is a function's body with its parameters (a FuncDecl or a FuncLit).
type funcBody struct {
	body   *ast.BlockStmt
	params *ast.FieldList
}

// handlerBodies finds the bodies a handler expression runs: a function or
// method, or a call that returns a function literal (the literal) or
// wraps a handler passed to it (that handler).
func (w *walker) handlerBodies(h ast.Expr) []funcBody {
	h = ast.Unparen(h)
	switch x := h.(type) {
	case *ast.FuncLit:
		return []funcBody{{x.Body, x.Type.Params}}
	case *ast.Ident, *ast.SelectorExpr:
		if fd := w.funcDecl(x); fd != nil && fd.Body != nil {
			return []funcBody{{fd.Body, fd.Type.Params}}
		}
	case *ast.CallExpr:
		var out []funcBody
		for _, a := range x.Args {
			if _, ok := types.Unalias(w.info.TypeOf(a)).Underlying().(*types.Signature); ok {
				out = append(out, w.handlerBodies(a)...)
			}
		}
		if fd := w.funcDecl(x.Fun); fd != nil && fd.Body != nil {
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				if r, ok := n.(*ast.ReturnStmt); ok {
					for _, e := range r.Results {
						if fl, ok := ast.Unparen(e).(*ast.FuncLit); ok {
							out = append(out, funcBody{fl.Body, fl.Type.Params})
						}
					}
				}
				return true
			})
		}
		return out
	}
	return nil
}

// funcDecl is the declaration of the same-package function or method e names.
func (w *walker) funcDecl(e ast.Expr) *ast.FuncDecl {
	var id *ast.Ident
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		id = x
	case *ast.SelectorExpr:
		id = x.Sel
	case *ast.IndexExpr: // a generic function instantiated
		return w.funcDecl(x.X)
	default:
		return nil
	}
	fn, ok := w.info.Uses[id].(*types.Func)
	if !ok {
		return nil
	}
	return w.decls[fn.Origin()]
}

// walkBody records the answers and bodies of one function body; e maps its
// parameters to the caller's arguments.
func (w *walker) walkBody(ri *routeInfo, body *ast.BlockStmt, params *ast.FieldList, e *env, depth int) {
	if body == nil || depth > maxDepth {
		return
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncLit:
			// A closure runs as part of the handler (a deferred or a
			// helper func); a goroutine's writes come too late to answer.
			return true
		case *ast.GoStmt:
			return false
		case *ast.CallExpr:
			w.walkCall(ri, x, e, depth)
		}
		return true
	})
}

func (w *walker) walkCall(ri *routeInfo, c *ast.CallExpr, e *env, depth int) {
	name := calleeName(c.Fun)
	switch {
	case name == "writeError" && w.isAPIFunc(c.Fun):
		return // an error answer, whatever its status
	case name == "writeJSON" && w.isAPIFunc(c.Fun) && len(c.Args) == 3:
		if st, ok := w.status(c.Args[1], e); ok && !is2xx(st) {
			return
		}
		ri.addAnswer(w.shapeOf(c.Args[2], e))
		return
	case (name == "decodeBody" || name == "decodeJSON") && w.isAPIFunc(c.Fun) && len(c.Args) >= 3:
		ri.addBody(w.pointee(c.Args[2], e))
		return
	case name == "Unmarshal" && w.isPkgFunc(c.Fun, "encoding/json") && len(c.Args) == 2:
		if w.mentionsRequestBody(c.Args[0]) {
			ri.addBody(w.pointee(c.Args[1], e))
		}
		return
	case name == "WriteHeader" && len(c.Args) == 1 && w.isRespWriterMethod(c.Fun):
		// 204 answers no body; another status's body is whatever is
		// written after it.
		if st, ok := w.status(c.Args[0], e); ok && st == 204 {
			ri.noBody = true
		}
		return
	case name == "Write" && w.isRespWriterMethod(c.Fun) && len(c.Args) == 1:
		// Bytes json.Marshal made (an answer encoded ahead, to cache or
		// hash it) answer that value; other bytes the walk can't type.
		if vals := w.marshalled(c.Args[0], e); vals != nil {
			for _, v := range vals {
				ri.addAnswer(v)
			}
			return
		}
		ri.other = true
		return
	case name == "Encode" && w.isEncoderToW(c.Fun):
		ri.other = true
		return
	}
	// The ResponseWriter handed to another package (fmt.Fprintf, io.Copy,
	// http.ServeContent, http.Redirect, a gzip writer): a body the walk
	// can't type. A few calls only touch the headers or the request.
	if w.passesWriter(c) && !w.isAPICallee(c.Fun) {
		if !writerOnlyReads[w.qualName(c.Fun)] {
			ri.other = true
		}
		return
	}
	// Follow a same-package helper that gets the ResponseWriter or the request.
	if !w.passesWriter(c) {
		return
	}
	fd := w.funcDecl(c.Fun)
	var fb funcBody
	if fd != nil {
		fb = funcBody{fd.Body, fd.Type.Params}
	} else if fl, ok := ast.Unparen(c.Fun).(*ast.FuncLit); ok {
		fb = funcBody{fl.Body, fl.Type.Params}
	} else {
		return
	}
	if fb.body == nil || w.visited[fb.body] {
		return
	}
	w.visited[fb.body] = true
	defer delete(w.visited, fb.body)
	w.walkBody(ri, fb.body, fb.params, w.bind(fb.params, c, e), depth+1)
}

// bind maps the helper's parameters to the call's arguments.
func (w *walker) bind(params *ast.FieldList, c *ast.CallExpr, parent *env) *env {
	ne := &env{args: map[*types.Var]ast.Expr{}, parent: parent}
	if params == nil {
		return ne
	}
	i := 0
	for _, f := range params.List {
		for _, n := range f.Names {
			if i < len(c.Args) {
				if v, ok := w.info.Defs[n].(*types.Var); ok {
					if _, variadic := f.Type.(*ast.Ellipsis); !variadic {
						ne.args[v] = c.Args[i]
					}
				}
			}
			i++
		}
		if len(f.Names) == 0 {
			i++
		}
	}
	return ne
}

func calleeName(f ast.Expr) string {
	switch x := ast.Unparen(f).(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return x.Sel.Name
	case *ast.IndexExpr:
		return calleeName(x.X)
	}
	return ""
}

func (w *walker) isAPIFunc(f ast.Expr) bool {
	id, ok := ast.Unparen(f).(*ast.Ident)
	if !ok {
		return false
	}
	fn, ok := w.info.Uses[id].(*types.Func)
	return ok && fn.Pkg() == w.pkg.Types
}

// writerOnlyReads are the functions of other packages that get the
// ResponseWriter without writing a body: a capped body read, a header, an
// error answer.
var writerOnlyReads = map[string]bool{
	"net/http.MaxBytesReader":        true,
	"net/http.SetCookie":             true,
	"net/http.Error":                 true,
	"net/http.NewResponseController": true,
	"qinqin/internal/intake.Receive": true,
}

// qualName is a package function's path-qualified name ("" for others).
func (w *walker) qualName(f ast.Expr) string {
	s, ok := ast.Unparen(f).(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	fn, ok := w.info.Uses[s.Sel].(*types.Func)
	if !ok || fn.Pkg() == nil {
		return ""
	}
	return fn.Pkg().Path() + "." + fn.Name()
}

// isAPICallee: the callee is declared in the api package (a function, a
// method, or a function literal there).
func (w *walker) isAPICallee(f ast.Expr) bool {
	if _, ok := ast.Unparen(f).(*ast.FuncLit); ok {
		return true
	}
	return w.funcDecl(f) != nil
}

func (w *walker) isPkgFunc(f ast.Expr, path string) bool {
	s, ok := ast.Unparen(f).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	fn, ok := w.info.Uses[s.Sel].(*types.Func)
	return ok && fn.Pkg() != nil && fn.Pkg().Path() == path
}

func (w *walker) isRespWriterMethod(f ast.Expr) bool {
	s, ok := ast.Unparen(f).(*ast.SelectorExpr)
	return ok && types.Implements(w.info.TypeOf(s.X), w.respW.Underlying().(*types.Interface))
}

// isEncoderToW: json.NewEncoder(w).Encode(...), the encoder writing to the response.
func (w *walker) isEncoderToW(f ast.Expr) bool {
	s, ok := ast.Unparen(f).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	if c, ok := ast.Unparen(s.X).(*ast.CallExpr); ok && calleeName(c.Fun) == "NewEncoder" {
		return w.writesTo(c, 0)
	}
	return false
}

// writesTo: the call's argument i is the ResponseWriter.
func (w *walker) writesTo(c *ast.CallExpr, i int) bool {
	return i < len(c.Args) && types.Identical(w.info.TypeOf(c.Args[i]), w.respW)
}

func (w *walker) passesWriter(c *ast.CallExpr) bool {
	for _, a := range c.Args {
		if t := w.info.TypeOf(a); t != nil && types.Identical(t, w.respW) {
			return true
		}
	}
	return false
}

// mentionsRequestBody: the bytes being unmarshalled were read from the request.
func (w *walker) mentionsRequestBody(e ast.Expr) bool {
	// json.Unmarshal(body, &v) in a handler: the walk can't tell where the
	// bytes came from in general; only a variable named body or raw counts.
	id, ok := ast.Unparen(e).(*ast.Ident)
	return ok && (id.Name == "body" || id.Name == "raw")
}

// status is the constant value of a status expression, through helper parameters.
func (w *walker) status(x ast.Expr, e *env) (int64, bool) {
	if tv, ok := w.info.Types[x]; ok && tv.Value != nil {
		v, ok := constant.Int64Val(tv.Value)
		return v, ok
	}
	if id, ok := ast.Unparen(x).(*ast.Ident); ok {
		if v, ok := w.info.Uses[id].(*types.Var); ok {
			if arg, pe, ok := e.lookup(v); ok {
				return w.status(arg, pe)
			}
		}
	}
	return 0, false
}

func is2xx(s int64) bool { return s >= 200 && s < 300 }

// pointee is the shape of what &v decodes into.
func (w *walker) pointee(x ast.Expr, e *env) shape {
	x = ast.Unparen(x)
	if u, ok := x.(*ast.UnaryExpr); ok && u.Op == token.AND {
		return w.shapeOf(u.X, e)
	}
	if id, ok := x.(*ast.Ident); ok {
		if v, ok := w.info.Uses[id].(*types.Var); ok {
			if arg, pe, ok := e.lookup(v); ok {
				return w.pointee(arg, pe)
			}
		}
	}
	t := w.info.TypeOf(x)
	if p, ok := types.Unalias(t).(*types.Pointer); ok {
		return typeShape{p.Elem()}
	}
	return typeShape{t}
}

// marshalled is the shapes of the values json.Marshal made the bytes b
// from, when b is a variable set only from json.Marshal; nil otherwise.
func (w *walker) marshalled(b ast.Expr, e *env) []shape {
	b, e = w.resolve(b, e)
	id, ok := ast.Unparen(b).(*ast.Ident)
	if !ok {
		return nil
	}
	v, ok := w.info.Uses[id].(*types.Var)
	if !ok || len(w.marshals[v]) == 0 || len(w.marshals[v]) != w.assigns[v] {
		return nil
	}
	var out []shape
	for _, x := range w.marshals[v] {
		out = append(out, w.shapeOf(x, e))
	}
	return out
}

// resolve follows a helper's parameter to the caller's argument.
func (w *walker) resolve(x ast.Expr, e *env) (ast.Expr, *env) {
	for {
		id, ok := ast.Unparen(x).(*ast.Ident)
		if !ok {
			return x, e
		}
		v, ok := w.info.Uses[id].(*types.Var)
		if !ok {
			return x, e
		}
		arg, pe, ok := e.lookup(v)
		if !ok {
			return x, e
		}
		x, e = arg, pe
	}
}

// shapeOf is the shape an expression encodes as: a map literal with
// constant keys becomes an object with those members; a local map made
// from one, or an interface variable, the members or values set on it; a
// same-package call answering a map or an interface, what it returns.
func (w *walker) shapeOf(x ast.Expr, e *env) shape {
	x, e = w.resolve(x, e)
	x = ast.Unparen(x)
	t := w.info.TypeOf(x)
	switch v := x.(type) {
	case *ast.CompositeLit:
		if isMap(t) {
			if s := w.litShape(v, nil, e); s != nil {
				return s
			}
		}
	case *ast.Ident:
		if obj, ok := w.info.Uses[v].(*types.Var); ok {
			if cl, ok := w.locals[obj]; ok {
				if s := w.litShape(cl, w.extra[obj], e); s != nil {
					return s
				}
			}
			if cs := w.calls[obj]; len(cs) > 0 && len(w.ifaces[obj]) == len(cs) || len(cs) > 0 && w.locals[obj] == nil && len(w.ifaces[obj]) == 0 {
				// The variable only ever holds what these calls return.
				var alts []shape
				for _, c := range cs {
					s := w.returnShape(c, e)
					if s == nil {
						return typeShape{t}
					}
					alts = append(alts, s)
				}
				return &unionShape{alts}
			}
			if vals, ok := w.ifaces[obj]; ok && isInterface(t) && !w.visitingVar[obj] {
				w.visitingVar[obj] = true
				defer delete(w.visitingVar, obj)
				var alts []shape
				for _, val := range vals {
					if val == nil {
						alts = append(alts, typeShape{types.Typ[types.UntypedNil]})
						continue
					}
					alts = append(alts, w.shapeOf(val, e))
				}
				return &unionShape{alts}
			}
		}
	case *ast.CallExpr:
		if isMap(t) || isInterface(t) {
			if s := w.returnShape(v, e); s != nil {
				return s
			}
		}
	}
	return typeShape{t}
}

// returnShape is the union of what a same-package function returns first,
// its nil (error) returns left out; nil when it is not one.
func (w *walker) returnShape(c *ast.CallExpr, e *env) shape {
	fd := w.funcDecl(c.Fun)
	if fd == nil || fd.Body == nil || w.visited[fd.Body] {
		return nil
	}
	w.visited[fd.Body] = true
	defer delete(w.visited, fd.Body)
	ce := w.bind(fd.Type.Params, c, e)
	var alts []shape
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		switch r := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			if len(r.Results) > 0 && !isNil(w.info, r.Results[0]) {
				alts = append(alts, w.shapeOf(r.Results[0], ce))
			}
		}
		return true
	})
	if len(alts) == 0 {
		return nil
	}
	return &unionShape{alts}
}

func isInterface(t types.Type) bool {
	_, ok := types.Unalias(t).Underlying().(*types.Interface)
	return ok && t != nil
}

// litShape is a map literal's object shape, nil when a key is not a constant.
func (w *walker) litShape(cl *ast.CompositeLit, extra []litField, e *env) shape {
	var fields []litField
	for _, el := range cl.Elts {
		kv, ok := el.(*ast.KeyValueExpr)
		if !ok {
			return nil
		}
		k := w.info.Types[kv.Key].Value
		if k == nil || k.Kind() != constant.String {
			return nil
		}
		fields = append(fields, litField{name: constant.StringVal(k), val: w.shapeOf(kv.Value, e)})
	}
	for _, f := range extra {
		if f.spread != nil {
			if sx, _ := w.resolve(f.spread, e); isNil(w.info, sx) {
				continue
			}
			src := objectFields(w.shapeOf(f.spread, e))
			if src == nil {
				return nil
			}
			fields = append(fields, src...)
			continue
		}
		if f.expr == nil {
			return nil
		}
		f.val = w.shapeOf(f.expr, e)
		fields = append(fields, f)
	}
	return &litShape{fields: mergeFields(fields), mapType: w.info.TypeOf(cl)}
}

// mergeFields joins fields of the same name (a key set in two branches):
// required when any setting is, the value a union of the settings'.
func mergeFields(in []litField) []litField {
	var out []litField
	idx := map[string]int{}
	for _, f := range in {
		if i, ok := idx[f.name]; ok {
			out[i].optional = out[i].optional && f.optional
			out[i].alts = append(out[i].alts, f.val)
			continue
		}
		idx[f.name] = len(out)
		f.alts = nil
		out = append(out, f)
	}
	return out
}

// addAnswer and addBody record a shape; the emitter drops the ones that
// come out the same.
// objectFields is the members of an object shape, or of a union of them
// (a member not in every one optional); nil when it is not one.
func objectFields(s shape) []litField {
	switch v := s.(type) {
	case *litShape:
		return v.fields
	case *unionShape:
		var all [][]litField
		for _, a := range v.alts {
			f := objectFields(a)
			if f == nil {
				return nil
			}
			all = append(all, f)
		}
		count := map[string]int{}
		var out []litField
		for _, fs := range all {
			for _, f := range fs {
				count[f.name]++
				out = append(out, f)
			}
		}
		for i := range out {
			if count[out[i].name] < len(all) {
				out[i].optional = true
			}
		}
		return mergeFields(out)
	}
	return nil
}

func isNil(info *types.Info, x ast.Expr) bool {
	tv, ok := info.Types[x]
	return ok && tv.IsNil()
}

// A pointer written as a whole answer counts as the value it points to: a
// handler answers what it found, and a nil answer would be a bug, not a
// shape the clients should handle.
func (ri *routeInfo) addAnswer(s shape) {
	if ts, ok := s.(typeShape); ok {
		if p, ok := types.Unalias(ts.t).(*types.Pointer); ok {
			s = typeShape{p.Elem()}
		}
	}
	ri.answers = append(ri.answers, s)
}

func (ri *routeInfo) addBody(s shape) { ri.bodies = append(ri.bodies, s) }
