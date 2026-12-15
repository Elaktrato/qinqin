package api

import (
	"bufio"
	"bytes"
	"go/ast"
	"go/build"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// The audit sweep (#583): every write route an administrator or a group
// admin calls reaches an audit row (auth.Audit), or is listed in
// unauditedAdminWrites with the reason it needs none. A new admin route
// that changes something without a row fails here until it writes one or
// says why it does not.
//
// "Reaches" is a static call graph over the non-test sources of
// server/internal, built with go/types: a call of, or a reference to, a
// function or method is an edge (closures count as their enclosing
// function); a call through an interface reaches every method of that name
// in server/internal whose type implements the interface. A route still
// needs its own test for the row it writes, as the #583 tests do.

// unauditedAdminWrites are the admin and group-admin write routes that
// write no audit row, each with the reason. Keep it short: a route that
// changes who can do what, what every user sees, or where data goes is
// audited.
var unauditedAdminWrites = map[string]string{
	// Dry runs and checks: they change nothing.
	"POST /api/admin/update/check":             "asks the update provider for the newest version; changes nothing",
	"POST /api/admin/update/provider/test":     "tries the update provider's connection; changes nothing",
	"POST /api/admin/settings/smtp/test":       "sends one fixed test message; changes no setting",
	"POST /api/admin/inactivity/preview":       "lists who a policy would reach; changes nothing",
	"POST /api/admin/users/bulk/preview":       "lists who a bulk action would reach; changes nothing",
	"POST /api/groups/{id}/dictionaries/check": "a dry run of the import: nothing is stored",
	"POST /api/admin/storage/refresh":          "recounts the storage report; changes no data",
	// Steps whose outcome is audited elsewhere.
	"POST /api/admin/backup":                 "issues a single-use ticket; the download writes server_backup_created",
	"POST /api/admin/packs":                  "stages an upload for review; the install writes pack_installed",
	"DELETE /api/admin/packs/staged/{token}": "discards a staged upload that was never installed",
	"DELETE /api/admin/packs/available/{id}": "cancels a download before anything is installed",
	"DELETE /api/admin/speech/cache":         "removes cached clips, made again on the next request",
	// A group's own study plan: shown to its members, it changes no access
	// and reaches no one outside the group; the assignment keeps its author.
	"POST /api/groups/{id}/assignments":                  "the group's homework, kept with its author",
	"PATCH /api/groups/{id}/assignments/{assignmentId}":  "the group's homework, kept with its author",
	"DELETE /api/groups/{id}/assignments/{assignmentId}": "the group's homework, kept with its author",
	"PUT /api/groups/{id}/challenge-settings":            "whether members may start the group's challenges",
}

const auditFunc = "qinqin/internal/auth.Audit"

// funcKey names a function as "<package path>.<name>" or
// "<package path>.<receiver type>.<name>" (no pointer star), the form
// runtime names also reduce to.
func funcKey(fn *types.Func) string {
	if fn.Pkg() == nil {
		return fn.Name()
	}
	sig, _ := fn.Type().(*types.Signature)
	if sig != nil && sig.Recv() != nil {
		t := sig.Recv().Type()
		if p, ok := t.(*types.Pointer); ok {
			t = p.Elem()
		}
		if n, ok := t.(*types.Named); ok {
			return fn.Pkg().Path() + "." + n.Obj().Name() + "." + fn.Name()
		}
		return fn.Pkg().Path() + ".?." + fn.Name() // an interface's method
	}
	return fn.Pkg().Path() + "." + fn.Name()
}

// auditGraph is the static call graph of server/internal.
type auditGraph struct {
	edges map[string]map[string]bool
	// ifaces: interface method calls, resolved after every package is checked.
	ifaces map[string][]*types.Func
	// methods: every concrete method of server/internal by name.
	methods map[string][]*types.Func
}

// exportData maps every package that server/internal depends on to its
// compiled export data in the build cache (go list -export), so each
// package is type-checked from its own source with compiled imports.
func exportData(t *testing.T) map[string]string {
	t.Helper()
	cmd := exec.Command("go", "list", "-export", "-deps", "-f", "{{.ImportPath}} {{.Export}}", "./...")
	cmd.Dir = filepath.Join("..", "..")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list -export: %v\n%s", err, stderr.String())
	}
	m := map[string]string{}
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		path, file, ok := strings.Cut(sc.Text(), " ")
		if ok && file != "" {
			m[path] = file
		}
	}
	return m
}

func buildAuditGraph(t *testing.T) *auditGraph {
	t.Helper()
	exports := exportData(t)
	fset := token.NewFileSet()
	imp := importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
		f, ok := exports[path]
		if !ok {
			return nil, os.ErrNotExist
		}
		return os.Open(f)
	})
	g := &auditGraph{edges: map[string]map[string]bool{}, ifaces: map[string][]*types.Func{}, methods: map[string][]*types.Func{}}
	var dirs []string
	err := filepath.Walk("..", func(path string, info os.FileInfo, err error) error {
		if err == nil && info.IsDir() {
			dirs = append(dirs, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range dirs {
		bp, err := build.ImportDir(dir, 0) // the files this platform builds
		if err != nil || bp.Name == "main" {
			continue // no Go files, or a command
		}
		var files []*ast.File
		for _, name := range bp.GoFiles {
			f, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			files = append(files, f)
		}
		rel, _ := filepath.Rel("..", dir)
		path := "qinqin/internal/" + filepath.ToSlash(rel)
		info := &types.Info{Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
		conf := types.Config{Importer: imp, Error: func(error) {}}
		if _, err := conf.Check(path, fset, files, info); err != nil {
			t.Fatalf("type-check %s: %v", path, err)
		}
		g.addPackage(files, info)
	}
	return g
}

func (g *auditGraph) addPackage(files []*ast.File, info *types.Info) {
	for _, f := range files {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			self, _ := info.Defs[fd.Name].(*types.Func)
			if self == nil {
				continue
			}
			from := funcKey(self)
			if fd.Recv != nil {
				g.methods[self.Name()] = append(g.methods[self.Name()], self)
			}
			if g.edges[from] == nil {
				g.edges[from] = map[string]bool{}
			}
			stored := storedFuncLits(fd.Body)
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				if lit, ok := n.(*ast.FuncLit); ok && stored[lit] {
					return false
				}
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				id := calledIdent(call.Fun)
				if id == nil {
					return true
				}
				fn, ok := info.Uses[id].(*types.Func)
				if !ok {
					return true
				}
				to := funcKey(fn)
				g.edges[from][to] = true
				if sig, _ := fn.Type().(*types.Signature); sig != nil && sig.Recv() != nil && types.IsInterface(sig.Recv().Type()) {
					g.ifaces[from] = append(g.ifaces[from], fn)
				}
				return true
			})
		}
	}
}

// storedFuncLits are the closures a function stores in a struct (a field
// of a composite literal, or assigned to a field) rather than calls or
// passes on: the struct's owner may call them later, from another route,
// so they are not part of this function's own calls. A route whose audit
// row is written by such a stored callback lists the reason in
// unauditedAdminWrites.
func storedFuncLits(body *ast.BlockStmt) map[*ast.FuncLit]bool {
	out := map[*ast.FuncLit]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CompositeLit:
			for _, e := range x.Elts {
				if kv, ok := e.(*ast.KeyValueExpr); ok {
					if lit, ok := kv.Value.(*ast.FuncLit); ok {
						out[lit] = true
					}
				}
			}
		case *ast.AssignStmt:
			for i, lhs := range x.Lhs {
				if _, ok := lhs.(*ast.SelectorExpr); ok && i < len(x.Rhs) {
					if lit, ok := x.Rhs[i].(*ast.FuncLit); ok {
						out[lit] = true
					}
				}
			}
		}
		return true
	})
	return out
}

// calledIdent is the name a call expression calls: f(), x.f(), f[T]().
func calledIdent(fun ast.Expr) *ast.Ident {
	switch x := fun.(type) {
	case *ast.Ident:
		return x
	case *ast.SelectorExpr:
		return x.Sel
	case *ast.IndexExpr:
		return calledIdent(x.X)
	case *ast.IndexListExpr:
		return calledIdent(x.X)
	case *ast.ParenExpr:
		return calledIdent(x.X)
	}
	return nil
}

// resolveInterfaces adds an edge from each interface method call to every
// concrete method of that name whose type implements the interface.
func (g *auditGraph) resolveInterfaces() {
	for from, calls := range g.ifaces {
		for _, call := range calls {
			iface, _ := call.Type().(*types.Signature).Recv().Type().Underlying().(*types.Interface)
			if iface == nil {
				continue
			}
			for _, m := range g.methods[call.Name()] {
				recv := m.Type().(*types.Signature).Recv().Type()
				if types.Implements(recv, iface) || types.Implements(types.NewPointer(recv), iface) {
					g.edges[from][funcKey(m)] = true
				}
			}
		}
	}
}

// reachesAudit reports whether fn reaches auth.Audit.
func (g *auditGraph) reachesAudit(fn string) bool {
	seen := map[string]bool{}
	stack := []string{fn}
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if cur == auditFunc {
			return true
		}
		if seen[cur] {
			continue
		}
		seen[cur] = true
		for to := range g.edges[cur] {
			stack = append(stack, to)
		}
	}
	return false
}

// closureSuffix is the ".func1", ".func2.1" a closure adds to the runtime
// name of the function it is declared in.
var closureSuffix = regexp.MustCompile(`(\.func\d+(\.\d+)*)+$`)

// handlerKey turns a handler's runtime name
// ("qinqin/internal/api.(*dictAPI).handleX-fm", "...quotaRoute.func1") into
// the funcKey of the declared function it comes from.
func handlerKey(h any) string {
	name := runtime.FuncForPC(reflect.ValueOf(h).Pointer()).Name()
	name = strings.TrimSuffix(name, "-fm")
	name = closureSuffix.ReplaceAllString(name, "")
	return strings.NewReplacer("(*", "", ")", "").Replace(name)
}

func TestAdminWritesAreAudited(t *testing.T) {
	g := buildAuditGraph(t)
	g.resolveInterfaces()
	if !g.reachesAudit("qinqin/internal/auth.Users.Create") {
		t.Fatal("the sweep does not see auth.Users.Create's audit row: the call graph is broken")
	}
	s := newServer(nil, "", nil)
	var seen []string
	for _, rt := range s.routes() {
		method, _, _ := strings.Cut(rt.pattern, " ")
		if method == "GET" || method == "HEAD" {
			continue
		}
		if rt.access != accAdmin && rt.access != accAdminSignedIn && rt.access != accGroupAdmin {
			continue
		}
		seen = append(seen, rt.pattern)
		key := handlerKey(rt.handler)
		if _, ok := g.edges[key]; !ok {
			t.Errorf("%s: handler %s is not in the call graph", rt.pattern, key)
			continue
		}
		reason, listed := unauditedAdminWrites[rt.pattern]
		audited := g.reachesAudit(key)
		switch {
		case !audited && !listed:
			t.Errorf("%s (%s) writes no audit row: audit it (auth.Audit) or list it in unauditedAdminWrites with the reason", rt.pattern, key)
		case audited && listed:
			t.Errorf("%s (%s) is audited now: take it off unauditedAdminWrites (%q)", rt.pattern, key, reason)
		}
	}
	for p := range unauditedAdminWrites {
		if !slices.Contains(seen, p) {
			t.Errorf("unauditedAdminWrites lists %q, which is not an admin or group-admin write route", p)
		}
	}
}
