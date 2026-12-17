package main

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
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
	answers []shape  // 2xx JSON answers, one per distinct shape
	noBody  bool     // a 204: an answer without a body
	bodies  []shape  // request bodies the handler decodes
	other   bool     // a 2xx answer the walk can't type (bytes, a stream, a file)
	status  []int64  // the 2xx status of each answer, when constant (else 200)
	query   []string // the query parameters the handler reads (url.Values Get or Has)
	doc     string   // the handler's doc comment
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
	locals      map[*types.Var][]*ast.CompositeLit // map variables made from literals, in source order
	extra       map[*types.Var][]litField          // and the keys set on them afterwards
	spreads     map[*ast.AssignStmt]bool           // the assignments of a range spread
	ifaces      map[*types.Var][]ast.Expr          // the values set on an interface variable (nil: declared without one)
	visitingVar map[*types.Var]bool
	calls       map[*types.Var][]*ast.CallExpr // the calls a map or interface variable is set from
	marshals    map[*types.Var][]ast.Expr      // what json.Marshal made a variable's bytes from
	assigns     map[*types.Var]int             // how often each variable is assigned
	varDecls    map[*types.Var]int             // how often each variable is declared with var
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
		locals:      map[*types.Var][]*ast.CompositeLit{},
		extra:       map[*types.Var][]litField{},
		spreads:     map[*ast.AssignStmt]bool{},
		ifaces:      map[*types.Var][]ast.Expr{},
		visitingVar: map[*types.Var]bool{},
		calls:       map[*types.Var][]*ast.CallExpr{},
		marshals:    map[*types.Var][]ast.Expr{},
		assigns:     map[*types.Var]int{},
		varDecls:    map[*types.Var]int{},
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
	w.propagateKeys(p.Syntax)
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

// walkRoute resolves a row's handler and walks it.
func (w *walker) walkRoute(pattern string, h ast.Expr) (routeInfo, error) {
	ri := routeInfo{pattern: pattern, doc: w.handlerDoc(h)}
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

// queryRead is the name a call reads from the query: Get or Has on a
// url.Values (r.URL.Query()) with a constant name, through helper parameters.
func (w *walker) queryRead(c *ast.CallExpr, e *env) (string, bool) {
	sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if !ok || (sel.Sel.Name != "Get" && sel.Sel.Name != "Has") || len(c.Args) != 1 {
		return "", false
	}
	if t := w.info.TypeOf(sel.X); t == nil || types.TypeString(t, nil) != "net/url.Values" {
		return "", false
	}
	x, _ := w.resolve(c.Args[0], e)
	if tv, ok := w.info.Types[x]; ok && tv.Value != nil && tv.Value.Kind() == constant.String {
		return constant.StringVal(tv.Value), true
	}
	return "", false
}

// handlerDoc is the doc comment of the function a handler expression names:
// the function itself, or for a call (a wrapper, or a function that makes
// the handler) the first function argument's, else the called function's.
func (w *walker) handlerDoc(h ast.Expr) string {
	switch x := ast.Unparen(h).(type) {
	case *ast.Ident, *ast.SelectorExpr:
		if fd := w.funcDecl(x); fd != nil && fd.Doc != nil {
			return fd.Doc.Text()
		}
	case *ast.CallExpr:
		// A wrapped handler declared somewhere is documented there, or not
		// at all: the wrapper's own comment is not the route's.
		for _, a := range x.Args {
			if _, ok := types.Unalias(w.info.TypeOf(a)).Underlying().(*types.Signature); ok {
				if w.funcDecl(a) != nil {
					return w.handlerDoc(a)
				}
			}
		}
		if fd := w.funcDecl(x.Fun); fd != nil && fd.Doc != nil {
			return fd.Doc.Text()
		}
	}
	return ""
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
	if q, ok := w.queryRead(c, e); ok {
		if !slices.Contains(ri.query, q) {
			ri.query = append(ri.query, q)
		}
		return
	}
	switch {
	case name == "writeError" && w.isAPIFunc(c.Fun):
		return // an error answer, whatever its status
	case name == "writeJSON" && w.isAPIFunc(c.Fun) && len(c.Args) == 3:
		st, ok := w.status(c.Args[1], e)
		if ok && !is2xx(st) {
			return
		}
		if !ok {
			st = 200
		}
		ri.addAnswer(w.shapeOf(c.Args[2], e))
		ri.status = append(ri.status, st)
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
				ri.status = append(ri.status, 200)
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
	if w.passesWriter(c) && !w.isAPICallee(c.Fun) && !w.isFuncValue(c.Fun) {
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

// isFuncValue: the callee is a variable or parameter holding a function (a
// wrapper's next handler), which the walk follows from the route row instead.
func (w *walker) isFuncValue(f ast.Expr) bool {
	id, ok := ast.Unparen(f).(*ast.Ident)
	if !ok {
		return false
	}
	_, ok = w.info.Uses[id].(*types.Var)
	return ok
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
