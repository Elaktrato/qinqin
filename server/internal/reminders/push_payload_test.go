package reminders

import (
	"context"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// Web Push encryption (ECDH P-256, RFC 8291) and its VAPID signature (ECDSA
// P-256, RFC 8292) are classical and fixed by the standard, so what a push
// carries must be worth nothing to someone who records it now and breaks it
// later (#422, docs/wiki/Cryptography.md): a kind, a count and a route, never
// card text, names or message content. The service worker builds the text.

// pushRoute is an app path without a query: nothing personal fits in it.
var pushRoute = regexp.MustCompile(`^/[a-z][a-z-]*$`)

func checkMinimalPayload(t *testing.T, raw []byte) Kind {
	t.Helper()
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("payload %s: %v", raw, err)
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if strings.Join(keys, ",") != "count,kind,route,v" {
		t.Errorf("payload %s has fields %v; want only v, kind, count and route", raw, keys)
	}
	var p struct {
		V     int     `json:"v"`
		Kind  Kind    `json:"kind"`
		Count *uint32 `json:"count"`
		Route string  `json:"route"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		t.Errorf("payload %s: %v (count must be null or a whole number)", raw, err)
	}
	if p.V != 1 || !regexp.MustCompile(`^[a-z]+$`).MatchString(string(p.Kind)) || !pushRoute.MatchString(p.Route) {
		t.Errorf("payload %s: want v 1, a kind word and an app path", raw)
	}
	for _, personal := range []string{"ann", "example.org", "@"} {
		if strings.Contains(string(raw), personal) {
			t.Errorf("payload %s carries %q", raw, personal)
		}
	}
	return p.Kind
}

func TestEveryPushPayloadCarriesOnlyKindCountAndRoute(t *testing.T) {
	w := newWorld(t, `{"version":1,"enabled":true,"times":["18:00"],"channels":{"email":false,"push":true}}`)
	ctx := context.Background()
	if _, _, err := AddSubscription(ctx, w.db, w.user, NewSubscription{Endpoint: "https://push.example/ann", P256dh: make([]byte, 65), Auth: make([]byte, 16)}, w.now); err != nil {
		t.Fatal(err)
	}
	// Every way the server sends a push: the scheduled reminders, the test
	// button, the notices (journal sharing, the only caller of SendNotice in
	// serving code) and the inbox's count (SendCount); the source check below
	// keeps that list honest.
	w.s.Tick(ctx)
	if _, _, err := SendTest(ctx, w.db, w.push, w.user, w.now); err != nil {
		t.Fatal(err)
	}
	if _, _, err := SendNotice(ctx, w.db, w.push, w.user, KindJournal, "/shared-journal", w.now); err != nil {
		t.Fatal(err)
	}
	// The inbox's push (package notify, #365): a count and its route.
	if _, _, err := SendCount(ctx, w.db, w.push, w.user, KindInbox, 3, "/notifications", w.now); err != nil {
		t.Fatal(err)
	}
	seen := map[Kind]bool{}
	for _, g := range w.push.got {
		_, raw, _ := strings.Cut(g, " ")
		seen[checkMinimalPayload(t, []byte(raw))] = true
	}
	for _, k := range sentKinds(t) {
		if !seen[k] {
			t.Errorf("the server can send a %q push, but this test never saw one: add its path above", k)
		}
	}
}

// sentKinds lists every push kind the server's code names: the Kind
// constants and Kind("…") conversions of this package, which are all
// SendNotice and the scheduler accept.
func sentKinds(t *testing.T) []Kind {
	t.Helper()
	var out []Kind
	str := func(e ast.Expr) {
		if lit, ok := e.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			s, _ := strconv.Unquote(lit.Value)
			out = append(out, Kind(s))
		}
	}
	files, _ := filepath.Glob("*.go")
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.ValueSpec:
				if id, ok := n.Type.(*ast.Ident); ok && id.Name == "Kind" {
					for _, v := range n.Values {
						str(v)
					}
				}
			case *ast.CallExpr:
				if id, ok := n.Fun.(*ast.Ident); ok && id.Name == "Kind" && len(n.Args) == 1 {
					str(n.Args[0])
				}
			}
			return true
		})
	}
	if len(out) < 5 {
		t.Fatalf("found push kinds %v; the scan is broken", out)
	}
	return out
}

// Callers outside this package pass a Kind constant and a constant route to
// SendNotice and SendCount, never one built from a request or from stored
// content; and
// nothing else in the server posts a web push.
func TestPushNoticesUseConstantKindsAndRoutes(t *testing.T) {
	root := filepath.Join("..", "..")
	calls, countCalls := 0, 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, src, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", rel, err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			switch sel.Sel.Name {
			case "SendNotice", "SendCount":
				if strings.HasPrefix(rel, "internal/reminders/") {
					return true // SendTest: the "test" kind, covered above
				}
				// SendNotice(ctx, db, sender, user, kind, route, now);
				// SendCount(ctx, db, sender, user, kind, count, route, now).
				want, route := 7, 5
				if sel.Sel.Name == "SendCount" {
					want, route = 8, 6
					countCalls++
				} else {
					calls++
				}
				if len(call.Args) != want {
					t.Errorf("%s: %s with %d arguments", rel, sel.Sel.Name, len(call.Args))
					return true
				}
				for _, a := range []ast.Expr{call.Args[4], call.Args[route]} {
					switch a := a.(type) {
					case *ast.BasicLit, *ast.Ident:
					case *ast.SelectorExpr:
						if _, ok := a.X.(*ast.Ident); !ok {
							t.Errorf("%s: %s kind and route must be constants", rel, sel.Sel.Name)
						}
					default:
						t.Errorf("%s: %s kind and route must be constants", rel, sel.Sel.Name)
					}
				}
			case "Send":
				// Only this package hands a payload to a web push sender.
				if len(call.Args) == 4 && !strings.HasPrefix(rel, "internal/reminders/") && !strings.HasPrefix(rel, "internal/webpush/") {
					if opt, ok := call.Args[3].(*ast.CompositeLit); ok {
						if s, ok := opt.Type.(*ast.SelectorExpr); ok && s.Sel.Name == "Options" {
							t.Errorf("%s posts a web push itself; go through reminders.SendNotice", rel)
						}
					}
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if calls == 0 || countCalls == 0 {
		t.Fatalf("found %d SendNotice and %d SendCount calls; the scan is broken", calls, countCalls)
	}
}
