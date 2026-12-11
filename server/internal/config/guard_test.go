package config

import (
	"go/ast"
	"strconv"
	"testing"
)

// No package under server/internal reads the environment (#420): the
// configuration is read once, by config.Load in `qinqin serve` (and the
// commands in cmd/qinqin), and handed in as values. This test parses every
// non-test Go file under internal/ and fails on a call to os.Getenv,
// os.LookupEnv or os.Environ (os.ExpandEnv and os.Setenv too, for the same
// reason). config itself takes a getenv function and needs no exception.
//
// Allow-list: _test.go files only. They read test switches
// (UPDATE_ROUTES_FIXTURE, QINQIN_REAL_DATA_TESTS, the benchmarks'
// QINQIN_*_BENCH) and the TESSDATA_PREFIX of the machine that runs the real
// Tesseract tests; they never run in a server.
func TestNoEnvironmentReads(t *testing.T) {
	banned := map[string]bool{"Getenv": true, "LookupEnv": true, "Environ": true, "ExpandEnv": true, "Setenv": true}
	files := 0
	goFiles(t, serverRoot+"/internal", func(rel string, f *ast.File) {
		files++
		osName := ""
		for _, imp := range f.Imports {
			if p, _ := strconv.Unquote(imp.Path.Value); p == "os" {
				osName = "os"
				if imp.Name != nil {
					osName = imp.Name.Name
				}
			}
		}
		if osName == "" || osName == "_" {
			return
		}
		ast.Inspect(f, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if x, ok := sel.X.(*ast.Ident); ok && x.Name == osName && banned[sel.Sel.Name] {
				t.Errorf("%s uses os.%s: take the value from config.Config instead (#420)", rel, sel.Sel.Name)
			}
			return true
		})
	})
	if files < 300 {
		t.Fatalf("scanned only %d files under internal/; is the walk broken?", files)
	}
}
