package atrest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// secretName matches identifiers that name a secret value.
var secretName = regexp.MustCompile(`(?i)(password|passwd|passphrase|secret|token|apikey|api_key|credential|cookie|bearer|authorization|plain)`)

// logAllowed are log arguments that match secretName but are not secrets:
// "file: argument" with the reason.
var logAllowed = map[string]string{
	// The bootstrap administrator's generated password is printed once, by
	// design: it is the only way to learn it (docs/wiki/Admin-deploying.md).
	"cmd/qinqin/bootstrap_env.go: password":          "shown once on purpose",
	"internal/config/services.go: auth.MaxTokenDays": "a number of days",
}

// No log call in the server passes a value whose name says it is a secret
// (#328). Format strings are not checked, only the arguments: a new
// log.Printf("…%s", password) fails here until it is removed or listed in
// logAllowed with a reason.
func TestNoLogCallPassesASecret(t *testing.T) {
	root := filepath.Join("..", "..")
	fset := token.NewFileSet()
	seen := map[string]bool{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "testdata" || d.Name() == "node_modules" || (path != root && strings.HasPrefix(d.Name(), ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || !isLogCall(call.Fun) {
				return true
			}
			for _, arg := range call.Args {
				if lit, ok := arg.(*ast.BasicLit); ok && lit.Kind == token.STRING {
					continue
				}
				text := exprText(arg)
				if !secretName.MatchString(text) {
					continue
				}
				key := rel + ": " + text
				if _, ok := logAllowed[key]; ok {
					seen[key] = true
					continue
				}
				t.Errorf("%s: a log call passes %q, whose name says it is a secret; log a code or a count instead (or list it in logAllowed with a reason)",
					fset.Position(arg.Pos()), text)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for k := range logAllowed {
		if !seen[k] {
			t.Errorf("logAllowed lists %q, which no log call passes any more", k)
		}
	}
}

// isLogCall: log.Printf and friends, and every function or field named
// logf or Logf (the injected loggers).
func isLogCall(fun ast.Expr) bool {
	switch f := fun.(type) {
	case *ast.SelectorExpr:
		if x, ok := f.X.(*ast.Ident); ok && x.Name == "log" {
			switch f.Sel.Name {
			case "Printf", "Print", "Println", "Fatalf", "Fatal", "Fatalln", "Panicf", "Panic":
				return true
			}
		}
		return f.Sel.Name == "logf" || f.Sel.Name == "Logf"
	case *ast.Ident:
		return f.Name == "logf" || f.Name == "Logf"
	}
	return false
}

// exprText renders the identifiers of an argument (selectors joined with
// dots, calls with their function), enough to match names.
func exprText(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return exprText(x.X) + "." + x.Sel.Name
	case *ast.CallExpr:
		parts := []string{exprText(x.Fun) + "("}
		for _, a := range x.Args {
			parts = append(parts, exprText(a))
		}
		return strings.Join(parts, " ") + ")"
	case *ast.StarExpr:
		return exprText(x.X)
	case *ast.UnaryExpr:
		return exprText(x.X)
	case *ast.IndexExpr:
		return exprText(x.X) + "[" + exprText(x.Index) + "]"
	case *ast.BinaryExpr:
		return exprText(x.X) + " " + exprText(x.Y)
	case *ast.BasicLit:
		return ""
	case *ast.ParenExpr:
		return exprText(x.X)
	}
	return ""
}
