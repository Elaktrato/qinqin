package main

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
)

// From expressions to shapes: through helper parameters, local maps,
// interface variables and same-package calls.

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
	// A helper's parameter map may get keys in the helper before it is
	// written: they join the caller's argument's members.
	if id, ok := ast.Unparen(x).(*ast.Ident); ok {
		if v, ok := w.info.Uses[id].(*types.Var); ok && len(w.extra[v]) > 0 {
			if arg, pe, ok := e.lookup(v); ok {
				base, ok := w.shapeOf(arg, pe).(*litShape)
				if !ok {
					return typeShape{w.info.TypeOf(x)}
				}
				more := w.extraFields(w.extra[v], e)
				if more == nil {
					return typeShape{w.info.TypeOf(x)}
				}
				return &litShape{fields: mergeFields(append(append([]litField{}, base.fields...), more...)), mapType: base.mapType}
			}
		}
	}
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
			// Each rule below holds only when it saw every assignment to the
			// variable; otherwise its Go type is all the walk can say.
			all := w.assigns[obj] + w.varDecls[obj]
			if cls := w.locals[obj]; len(cls) > 0 && len(cls) == all {
				// One literal, or several (`m := map…{}; if x { m = map…{} }`):
				// the answer is any of them, each with the keys set later.
				var alts []shape
				for _, cl := range cls {
					s := w.litShape(cl, w.extra[obj], e)
					if s == nil {
						alts = nil
						break
					}
					alts = append(alts, s)
				}
				if len(alts) == 1 {
					return alts[0]
				}
				if len(alts) > 1 {
					return &unionShape{alts}
				}
			}
			if cs := w.calls[obj]; len(cs) > 0 && len(cs) == all {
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
			if vals, ok := w.ifaces[obj]; ok && len(vals) == all && isInterface(t) && !w.visitingVar[obj] {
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
	more := w.extraFields(extra, e)
	if more == nil && len(extra) > 0 {
		return nil
	}
	return &litShape{fields: mergeFields(append(fields, more...)), mapType: w.info.TypeOf(cl)}
}

// extraFields reads the keys set on a map after its literal; nil when one
// can't be read.
func (w *walker) extraFields(extra []litField, e *env) []litField {
	out := []litField{}
	for _, f := range extra {
		switch {
		case f.spread != nil:
			if sx, _ := w.resolve(f.spread, e); isNil(w.info, sx) {
				continue
			}
			src := objectFields(w.shapeOf(f.spread, e))
			if src == nil {
				return nil
			}
			out = append(out, src...)
		case f.typ != nil:
			f.val = typeShape{f.typ}
			out = append(out, f)
		case f.expr != nil:
			f.val = w.shapeOf(f.expr, e)
			out = append(out, f)
		default:
			return nil
		}
	}
	return out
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

// objectFields is the members of an object shape, or of a union of them
// (a member missing from one, or optional in one, is optional); nil when it
// is not one.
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
		optional := map[string]bool{}
		var out []litField
		for _, fs := range all {
			seen := map[string]bool{}
			for _, f := range fs {
				if !seen[f.name] {
					seen[f.name] = true
					count[f.name]++
				}
				optional[f.name] = optional[f.name] || f.optional
				out = append(out, f)
			}
		}
		out = mergeFields(out)
		for i := range out {
			out[i].optional = optional[out[i].name] || count[out[i].name] < len(all)
		}
		return out
	}
	return nil
}

func isNil(info *types.Info, x ast.Expr) bool {
	tv, ok := info.Types[x]
	return ok && tv.IsNil()
}

// addAnswer and addBody record a shape; the emitter drops the ones that
// come out the same. A pointer written as a whole answer counts as the value
// it points to: a handler answers what it found, and a nil answer would be a
// bug, not a shape the clients should handle.
func (ri *routeInfo) addAnswer(s shape) {
	if ts, ok := s.(typeShape); ok {
		if p, ok := types.Unalias(ts.t).(*types.Pointer); ok {
			s = typeShape{p.Elem()}
		}
	}
	ri.answers = append(ri.answers, s)
}

func (ri *routeInfo) addBody(s shape) { ri.bodies = append(ri.bodies, s) }

func (ri *routeInfo) addStatus(st int64) {
	if !slices.Contains(ri.status, st) {
		ri.status = append(ri.status, st)
		slices.Sort(ri.status)
	}
}
