package main

import (
	"go/ast"
	"go/constant"
	"go/types"
)

// What a function does to its local variables, collected once over every
// file: the map literals they start from, the keys set on them later, the
// values set on interface variables, the calls and json.Marshal they hold.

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
				w.collectTupleKeys(s)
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
							w.locals[v] = append(w.locals[v], cl)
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
				if v, ok := w.info.Defs[name].(*types.Var); ok {
					w.varDecls[v]++
				}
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
							w.locals[v] = append(w.locals[v], cl)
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

// collectTupleKeys records `_, m["k"] = f()`: m gets the call's result there.
func (w *walker) collectTupleKeys(s *ast.AssignStmt) {
	if len(s.Rhs) != 1 {
		return
	}
	tuple, ok := w.info.TypeOf(s.Rhs[0]).(*types.Tuple)
	if !ok || tuple.Len() != len(s.Lhs) {
		return
	}
	for i, lhs := range s.Lhs {
		ix, ok := lhs.(*ast.IndexExpr)
		if !ok {
			continue
		}
		id, ok := ix.X.(*ast.Ident)
		if !ok {
			continue
		}
		v, ok := w.objectOf(id).(*types.Var)
		if !ok {
			continue
		}
		kv := w.info.Types[ix.Index].Value
		if kv == nil || kv.Kind() != constant.String {
			w.extra[v] = append(w.extra[v], litField{}) // a key the walk can't read
			continue
		}
		w.extra[v] = append(w.extra[v], litField{name: constant.StringVal(kv), optional: true, typ: tuple.At(i).Type()})
	}
}

// propagateKeys gives a map variable the keys a same-package helper sets on
// it: `s.sessionAnswer(w, r, body, token)` setting body["token"] adds token
// to the caller's body, as optional.
func (w *walker) propagateKeys(files []*ast.File) {
	done := map[[2]*types.Var]bool{}
	for changed := true; changed; {
		changed = false
		for _, f := range files {
			ast.Inspect(f, func(n ast.Node) bool {
				c, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				fd := w.funcDecl(c.Fun)
				if fd == nil {
					return true
				}
				params := paramVars(w.info, fd.Type.Params)
				for i, a := range c.Args {
					id, ok := ast.Unparen(a).(*ast.Ident)
					if !ok || i >= len(params) || params[i] == nil {
						continue
					}
					v, ok := w.info.Uses[id].(*types.Var)
					if !ok || !isMap(v.Type()) || len(w.extra[params[i]]) == 0 || done[[2]*types.Var{v, params[i]}] {
						continue
					}
					done[[2]*types.Var{v, params[i]}] = true
					for _, x := range w.extra[params[i]] {
						x.optional = true
						w.extra[v] = append(w.extra[v], x)
					}
					changed = true
				}
				return true
			})
		}
	}
}

// paramVars lists a function's parameters in order (nil for an unnamed one).
func paramVars(info *types.Info, params *ast.FieldList) []*types.Var {
	var out []*types.Var
	if params == nil {
		return nil
	}
	for _, f := range params.List {
		if len(f.Names) == 0 {
			out = append(out, nil)
		}
		for _, n := range f.Names {
			v, _ := info.Defs[n].(*types.Var)
			out = append(out, v)
		}
	}
	return out
}
