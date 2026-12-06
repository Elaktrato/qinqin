package netguard

import (
	"crypto/tls"
	"crypto/x509"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The post-quantum guard (#422, docs/wiki/Cryptography.md): every TLS
// connection the server makes keeps Go's default key exchange, which includes
// the hybrid X25519MLKEM768, and a minimum of TLS 1.2 (1.3 where qinqin is
// both ends). The hybrid exchange is a TLS 1.3 feature, so nothing may cap a
// config below 1.3 either.

// bothEnds are the files whose TLS configs talk only to qinqin's own code:
// they require TLS 1.3.
var bothEnds = map[string]bool{
	"internal/mail/mailtest/server.go": true, // the test SMTP server; the client is internal/mail
}

// tlsField names the fields of tls.Config the guard reads.
var tlsFields = map[string]bool{"CurvePreferences": true, "MinVersion": true, "MaxVersion": true, "InsecureSkipVerify": true}

// serverRoot is the server module (this package is internal/netguard).
const serverRoot = "../.."

// goSources yields every non-test Go file of the server module, by its path
// relative to the module.
func goSources(t *testing.T, visit func(rel string, src []byte, f *ast.File)) {
	t.Helper()
	fset := token.NewFileSet()
	err := filepath.WalkDir(serverRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if n := d.Name(); n == "testdata" || n == "vendor" || n == "node_modules" || (strings.HasPrefix(n, ".") && path != serverRoot) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		f, err := parser.ParseFile(fset, path, src, parser.ParseComments)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		rel, _ := filepath.Rel(serverRoot, path)
		visit(filepath.ToSlash(rel), src, f)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// tlsImportName is the local name of crypto/tls in f ("" when not imported).
func tlsImportName(f *ast.File) string {
	for _, im := range f.Imports {
		if p, _ := strconv.Unquote(im.Path.Value); p == "crypto/tls" {
			if im.Name != nil {
				return im.Name.Name
			}
			return "tls"
		}
	}
	return ""
}

// isTLS reports whether e is tlsName.name.
func isTLS(e ast.Expr, tlsName, name string) bool {
	s, ok := e.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	x, ok := s.X.(*ast.Ident)
	return ok && tlsName != "" && x.Name == tlsName && s.Sel.Name == name
}

func TestTLSConfigsKeepThePostQuantumKeyExchangeAndTLS12(t *testing.T) {
	literals := 0
	goSources(t, func(rel string, src []byte, f *ast.File) {
		tlsName := tlsImportName(f)
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CompositeLit:
				if !isTLS(n.Type, tlsName, "Config") {
					return true
				}
				literals++
				fields := map[string]ast.Expr{}
				for _, el := range n.Elts {
					kv, ok := el.(*ast.KeyValueExpr)
					if !ok {
						t.Errorf("%s: a tls.Config literal without field names", rel)
						continue
					}
					if k, ok := kv.Key.(*ast.Ident); ok {
						fields[k.Name] = kv.Value
					}
				}
				min, ok := fields["MinVersion"]
				switch {
				case !ok:
					t.Errorf("%s: a tls.Config without MinVersion (set tls.VersionTLS12, or tls.VersionTLS13 where qinqin is both ends)", rel)
				case bothEnds[rel] && !isTLS(min, tlsName, "VersionTLS13"):
					t.Errorf("%s: qinqin is both ends here: MinVersion must be tls.VersionTLS13", rel)
				case !isTLS(min, tlsName, "VersionTLS12") && !isTLS(min, tlsName, "VersionTLS13"):
					t.Errorf("%s: MinVersion must be tls.VersionTLS12 or tls.VersionTLS13", rel)
				}
				if max, ok := fields["MaxVersion"]; ok && !isTLS(max, tlsName, "VersionTLS13") {
					t.Errorf("%s: MaxVersion below TLS 1.3 turns off the hybrid post-quantum key exchange", rel)
				}
				if cp, ok := fields["CurvePreferences"]; ok {
					list, _ := cp.(*ast.CompositeLit)
					hybrid := false
					if list != nil {
						for _, e := range list.Elts {
							hybrid = hybrid || isTLS(e, tlsName, "X25519MLKEM768")
						}
					}
					if !hybrid {
						t.Errorf("%s: CurvePreferences without tls.X25519MLKEM768 drops the post-quantum key exchange; leave it unset for Go's default", rel)
					}
				}
				if _, ok := fields["InsecureSkipVerify"]; ok {
					t.Errorf("%s: InsecureSkipVerify outside a test", rel)
				}
			case *ast.CallExpr:
				// new(tls.Config) hides its fields from this guard: use a literal.
				if id, ok := n.Fun.(*ast.Ident); ok && id.Name == "new" && len(n.Args) == 1 && isTLS(n.Args[0], tlsName, "Config") {
					t.Errorf("%s: new(tls.Config); write a tls.Config literal with MinVersion", rel)
				}
			case *ast.AssignStmt:
				// Fields are set in the literal, where the checks above see them.
				for _, l := range n.Lhs {
					if s, ok := l.(*ast.SelectorExpr); ok && tlsFields[s.Sel.Name] {
						t.Errorf("%s: assigns .%s after the fact; set it in the tls.Config literal", rel, s.Sel.Name)
					}
				}
			}
			return true
		})
		if offGodebug.Match(src) {
			t.Errorf("%s: turns the post-quantum key exchange off with a GODEBUG setting", rel)
		}
	})
	// The guard must have seen the configs it protects (mail, off-site,
	// update provider, the test SMTP server).
	if literals < 4 {
		t.Fatalf("found %d tls.Config literals; the walk is broken", literals)
	}
}

// offGodebug matches the GODEBUG settings that restore a classical-only
// default key exchange (tlsmlkem: Go 1.24; tlssecpmlkem: Go 1.26).
var offGodebug = regexp.MustCompile(`\btls(secp)?mlkem\s*=\s*0`)

// go.mod's go line sets the GODEBUG defaults: below 1.24 the hybrid key
// exchange is off. No godebug line, image or compose file may turn it off.
func TestGoDefaultsKeepTheHybridKeyExchange(t *testing.T) {
	mod, err := os.ReadFile(filepath.Join(serverRoot, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^go 1\.(\d+)`).FindSubmatch(mod)
	if m == nil {
		t.Fatal("go.mod has no go line")
	}
	if minor, _ := strconv.Atoi(string(m[1])); minor < 24 {
		t.Errorf("go.mod says go 1.%d: X25519MLKEM768 is on by default only from go 1.24", minor)
	}
	repo := filepath.Join(serverRoot, "..")
	files := []string{filepath.Join(serverRoot, "go.mod"), filepath.Join(repo, "Dockerfile"), filepath.Join(repo, "docker-compose.yml")}
	_ = filepath.WalkDir(filepath.Join(repo, "deploy"), func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			files = append(files, path)
		}
		return nil
	})
	for _, p := range files {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("%s: %v", p, err)
		}
		if offGodebug.Match(b) {
			t.Errorf("%s turns the post-quantum key exchange off with a GODEBUG setting", p)
		}
	}
}

// What the guard protects, end to end: a client config of the shape the
// server uses (MinVersion TLS 1.2, no CurvePreferences) negotiates
// X25519MLKEM768 with a server that offers it, under this module's GODEBUG
// defaults.
func TestServerClientConfigNegotiatesX25519MLKEM768(t *testing.T) {
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	srv.TLS = &tls.Config{MinVersion: tls.VersionTLS12}
	srv.StartTLS()
	defer srv.Close()
	roots := x509.NewCertPool()
	roots.AddCert(srv.Certificate())
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: roots}}}
	resp, err := client.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	client.CloseIdleConnections()
	st := resp.TLS
	if st == nil || st.Version != tls.VersionTLS13 || st.CurveID != tls.X25519MLKEM768 {
		t.Fatalf("negotiated %+v; want TLS 1.3 with X25519MLKEM768", st)
	}
}
