package api

import (
	"bufio"
	"bytes"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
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
// server/internal, built with go/types (every internal package checked from
// source, in dependency order, so a type is one object everywhere):
//   - a call of, or a reference to, a function or method is an edge from
//     the function (or closure) it is written in;
//   - a closure is a node of its own, keyed by its file and line, reached
//     from the function it is written in unless it is stored;
//   - a closure or method value stored in a struct (a composite literal's
//     field, or assigned to a field) is no edge: the struct's owner may call
//     it later, from another route;
//   - a call through an interface reaches every method of that name in
//     server/internal whose type implements the interface.
//
// A route still needs its own test for the row it writes, as the #583
// tests do.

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

// litKey names a closure by its file, relative to server/ ("internal/api/x.go"),
// and the line of its func keyword, which is where the runtime places the
// closure's entry.
func litKey(file string, line int) string {
	return fmt.Sprintf("closure %s:%d", moduleFile(file), line)
}

// moduleFile is file relative to server/, whether it is absolute (the
// parser's, a runtime name of a normal build) or module-relative (a runtime
// name of a -trimpath build: "qinqin/internal/api/x.go").
func moduleFile(file string) string {
	file = filepath.ToSlash(file)
	if rest, ok := strings.CutPrefix(file, "qinqin/"); ok {
		return rest
	}
	if root, err := filepath.Abs(filepath.Join("..", "..")); err == nil {
		if rel, err := filepath.Rel(root, filepath.FromSlash(file)); err == nil {
			return filepath.ToSlash(rel)
		}
	}
	return file
}

// auditGraph is the static call graph of server/internal.
type auditGraph struct {
	edges map[string]map[string]bool
	// ifaces: interface method calls, resolved after every package is checked.
	ifaces map[string][]*types.Func
	// methods: every concrete method of server/internal by name.
	methods map[string][]*types.Func
	// closures counts the closures that start on each line: the runtime
	// names a closure by its line only, so a handler written on a line with
	// another closure cannot be told apart from it.
	closures map[string]int
}

// internalPackage is one package of server/internal as go list sees it.
type internalPackage struct {
	path, dir string
	files     []string // the Go files this platform builds, no tests
}

// listPackages runs go list once: the packages server/internal depends on
// with their compiled export data (the build cache; standard library and
// modules), and the internal packages themselves in dependency order.
func listPackages(t *testing.T) (exports map[string]string, internal []internalPackage) {
	t.Helper()
	cmd := exec.Command("go", "list", "-export", "-deps", "-f", "{{.ImportPath}}\t{{.Export}}\t{{.Dir}}\t{{join .GoFiles \",\"}}", "./internal/...")
	cmd.Dir = filepath.Join("..", "..")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list -export: %v\n%s", err, stderr.String())
	}
	exports = map[string]string{}
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		f := strings.Split(sc.Text(), "\t")
		if len(f) != 4 {
			t.Fatalf("go list line %q", sc.Text())
		}
		if f[1] != "" {
			exports[f[0]] = f[1]
		}
		if strings.HasPrefix(f[0], "qinqin/internal/") && f[3] != "" {
			internal = append(internal, internalPackage{path: f[0], dir: f[2], files: strings.Split(f[3], ",")})
		}
	}
	return exports, internal
}

// internalImporter gives the source-checked package for an internal path
// and compiled export data for the rest.
type internalImporter struct {
	checked map[string]*types.Package
	gc      types.Importer
}

func (im internalImporter) Import(path string) (*types.Package, error) {
	if p, ok := im.checked[path]; ok {
		return p, nil
	}
	return im.gc.Import(path)
}

func buildAuditGraph(t *testing.T) *auditGraph {
	t.Helper()
	exports, internal := listPackages(t)
	fset := token.NewFileSet()
	im := internalImporter{checked: map[string]*types.Package{}, gc: importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
		f, ok := exports[path]
		if !ok {
			return nil, os.ErrNotExist
		}
		return os.Open(f)
	})}
	g := &auditGraph{edges: map[string]map[string]bool{}, ifaces: map[string][]*types.Func{}, methods: map[string][]*types.Func{}, closures: map[string]int{}}
	for _, ip := range internal {
		var files []*ast.File
		for _, name := range ip.files {
			f, err := parser.ParseFile(fset, filepath.Join(ip.dir, name), nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			files = append(files, f)
		}
		info := &types.Info{Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{}}
		pkg, err := (&types.Config{Importer: im}).Check(ip.path, fset, files, info)
		if err != nil {
			t.Fatalf("type-check %s: %v", ip.path, err)
		}
		im.checked[ip.path] = pkg
		g.addPackage(fset, files, info)
	}
	g.resolveInterfaces()
	return g
}

func (g *auditGraph) edge(from, to string) {
	if g.edges[from] == nil {
		g.edges[from] = map[string]bool{}
	}
	g.edges[from][to] = true
}

func (g *auditGraph) addPackage(fset *token.FileSet, files []*ast.File, info *types.Info) {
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
			if fd.Recv != nil {
				g.methods[self.Name()] = append(g.methods[self.Name()], self)
			}
			key := funcKey(self)
			g.edge(key, key) // every declared function is a node
			g.walk(fset, info, fd.Body, key, stored(fd.Body))
		}
	}
}

// walk adds the edges of the code in n, written in the function owner.
func (g *auditGraph) walk(fset *token.FileSet, info *types.Info, n ast.Node, owner string, kept map[ast.Expr]bool) {
	ast.Inspect(n, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncLit:
			pos := fset.Position(x.Type.Func)
			key := litKey(pos.Filename, pos.Line)
			g.closures[key]++
			g.edge(key, key)
			if !kept[x] {
				g.edge(owner, key)
			}
			g.walk(fset, info, x.Body, key, kept)
			return false
		case ast.Expr:
			if kept[x] {
				return false // a method value kept in a struct
			}
			id, ok := x.(*ast.Ident)
			if !ok {
				return true
			}
			fn, ok := info.Uses[id].(*types.Func)
			if !ok {
				return true
			}
			g.edge(owner, funcKey(fn))
			if sig, _ := fn.Type().(*types.Signature); sig != nil && sig.Recv() != nil && types.IsInterface(sig.Recv().Type()) {
				g.ifaces[owner] = append(g.ifaces[owner], fn)
			}
		}
		return true
	})
}

// stored are the closures and method values a function keeps in a struct:
// a composite literal's field value, or the value assigned to a field.
func stored(body *ast.BlockStmt) map[ast.Expr]bool {
	out := map[ast.Expr]bool{}
	keep := func(e ast.Expr) {
		switch e.(type) {
		case *ast.FuncLit, *ast.SelectorExpr, *ast.Ident:
			out[e] = true
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CompositeLit:
			for _, e := range x.Elts {
				if kv, ok := e.(*ast.KeyValueExpr); ok {
					keep(kv.Value)
				}
			}
		case *ast.AssignStmt:
			for i, lhs := range x.Lhs {
				if _, ok := lhs.(*ast.SelectorExpr); ok && len(x.Lhs) == len(x.Rhs) {
					keep(x.Rhs[i])
				}
			}
		}
		return true
	})
	return out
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
					g.edge(from, funcKey(m))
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

// handlerKey is the graph node of a route's handler: the method of a method
// value ("qinqin/internal/api.(*dictAPI).handleX-fm"), or the closure itself
// (a factory's or an inline handler), by its file and line, never the
// function it is written in.
func handlerKey(h any) string {
	fn := runtime.FuncForPC(reflect.ValueOf(h).Pointer())
	name := strings.TrimSuffix(fn.Name(), "-fm")
	last := name[strings.LastIndex(name, ".")+1:]
	if strings.HasPrefix(last, "func") || strings.Trim(last, "0123456789") == "" {
		file, line := fn.FileLine(fn.Entry())
		return litKey(file, line)
	}
	return strings.NewReplacer("(*", "", ")", "").Replace(name)
}

func TestAdminWritesAreAudited(t *testing.T) {
	g := buildAuditGraph(t)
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
		if g.closures[key] > 1 {
			t.Errorf("%s: its handler shares %s with another closure: put it on a line of its own", rt.pattern, key)
			continue
		}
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
