package main

import (
	"encoding/json"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// fixtureSpec builds the OpenAPI document of the small route table in
// testdata/fix, every route public but /status (signed in, with a token).
func fixtureSpec(t *testing.T) (map[string]any, []string) {
	t.Helper()
	_, _, model, err := generate("testdata/fix", "fix/api", false)
	if err != nil {
		t.Fatal(err)
	}
	perms := map[string]permission{}
	for _, r := range model.routes {
		perms[r.pattern] = permission{Pattern: r.pattern, Access: "public", Owner: "server"}
	}
	p := perms["GET /status"]
	p.Access, p.Owner = "user", "self"
	p.Token = &struct {
		Scope     string `json:"scope"`
		Workspace string `json:"workspace"`
	}{"read", "any"}
	perms["GET /status"] = p
	raw, problems, err := buildSpec(model, perms)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	return doc, problems
}

// op is one operation of the document, as decoded JSON.
func op(t *testing.T, doc map[string]any, method, path string) map[string]any {
	t.Helper()
	item, ok := doc["paths"].(map[string]any)[path].(map[string]any)
	if !ok {
		t.Fatalf("no path %s", path)
	}
	o, ok := item[method].(map[string]any)
	if !ok {
		t.Fatalf("no %s %s", method, path)
	}
	return o
}

func TestSpecDescriptions(t *testing.T) {
	doc, problems := fixtureSpec(t)
	s := op(t, doc, "get", "/struct")
	if s["description"] != "Serves GET /struct?limit=&kind=: a whole Thing, with every member rule." {
		t.Errorf("description %q", s["description"])
	}
	if s["summary"] != "A whole Thing, with every member rule" {
		t.Errorf("summary %q", s["summary"])
	}
	var names []string
	for _, p := range s["parameters"].([]any) {
		names = append(names, p.(map[string]any)["name"].(string)+"@"+p.(map[string]any)["in"].(string))
	}
	if want := []string{"limit@query", "kind@query"}; !slices.Equal(names, want) {
		t.Errorf("parameters %v, want %v", names, want)
	}
	// A handler a function makes: the maker's doc. A wrapper: the wrapped handler's.
	if d := op(t, doc, "put", "/wrapped")["description"]; d != "Makes the handler of PUT /wrapped: the kind it was made for." {
		t.Errorf("PUT /wrapped description %q", d)
	}
	if d := op(t, doc, "delete", "/wrapped")["description"]; !strings.HasPrefix(d.(string), "Serves DELETE /thing and DELETE /wrapped") {
		t.Errorf("DELETE /wrapped description %q", d)
	}
	// No doc comment, or one that only names the route, is a problem.
	joined := strings.Join(problems, "\n")
	for _, want := range []string{"GET /literal: the handler has no doc comment", "POST /body: the handler's doc comment only names the route"} {
		if !strings.Contains(joined, want) {
			t.Errorf("problems lack %q:\n%s", want, joined)
		}
	}
	for _, documented := range []string{"GET /struct:", "PUT /wrapped:", "DELETE /thing:", "DELETE /wrapped:"} {
		if strings.Contains(joined, documented) {
			t.Errorf("%s is documented, but listed:\n%s", documented, joined)
		}
	}
}

func TestSpecShapes(t *testing.T) {
	doc, _ := fixtureSpec(t)
	schemas := doc["components"].(map[string]any)["schemas"].(map[string]any)
	thing := schemas["Thing"].(map[string]any)
	props := thing["properties"].(map[string]any)
	for name, want := range map[string]any{
		"parent": map[string]any{"anyOf": []any{map[string]any{"$ref": "#/components/schemas/Thing"}, map[string]any{"type": "null"}}},
		"note":   map[string]any{"type": "string"}, // omitzero: left out, never null
		"tags":   map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "array", "items": map[string]any{"type": "number"}}},
		"raw":    map[string]any{},
		"span":   map[string]any{"type": "array", "prefixItems": []any{map[string]any{"type": "number"}, map[string]any{"type": "number"}}, "minItems": 2.0, "maxItems": 2.0},
	} {
		if !reflect.DeepEqual(props[name], want) {
			t.Errorf("Thing.%s = %v, want %v", name, props[name], want)
		}
	}
	// Members keep the struct's order; optional ones are left out of required.
	raw, _ := json.Marshal(thing["required"])
	if strings.Contains(string(raw), `"name"`) || strings.Contains(string(raw), `"more"`) {
		t.Errorf("optional members in required: %s", raw)
	}
	s := op(t, doc, "get", "/struct")
	ok := s["responses"].(map[string]any)["200"].(map[string]any)
	if ref := ok["content"].(map[string]any)["application/json"].(map[string]any)["schema"]; !reflect.DeepEqual(ref, map[string]any{"$ref": "#/components/schemas/Thing"}) {
		t.Errorf("GET /struct answer %v", ref)
	}
	if _, ok := op(t, doc, "post", "/body")["requestBody"]; !ok {
		t.Error("POST /body has no requestBody")
	}
	// A body may leave members out: a type only bodies use has no required list.
	if b, ok := schemas["BodyIn"].(map[string]any); !ok {
		t.Errorf("no BodyIn schema: %v", slices.Collect(maps.Keys(schemas)))
	} else if _, ok := b["required"]; ok {
		t.Errorf("BodyIn has required: %v", b)
	}
	if _, ok := op(t, doc, "post", "/body")["responses"].(map[string]any)["204"]; !ok {
		t.Error("POST /body has no 204")
	}
	// A status from a variable is 200; a file answer says it is not JSON.
	if _, ok := op(t, doc, "get", "/file")["responses"].(map[string]any)["200"].(map[string]any)["content"]; ok {
		t.Error("GET /file answers JSON")
	}
	st := op(t, doc, "get", "/status")
	if st["x-qinqin-access"] != "user" || st["x-qinqin-owner"] != "self" || len(st["security"].([]any)) != 2 {
		t.Errorf("GET /status access %v %v %v", st["x-qinqin-access"], st["x-qinqin-owner"], st["security"])
	}
	if sec := s["security"].([]any); len(sec) != 0 {
		t.Errorf("a public route has security %v", sec)
	}
}

func TestSpecFailsWithoutPermission(t *testing.T) {
	_, _, model, err := generate("testdata/fix", "fix/api", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := buildSpec(model, map[string]permission{}); err == nil || !strings.Contains(err.Error(), "no row in") {
		t.Errorf("err %v", err)
	}
}

func TestTSSchema(t *testing.T) {
	ref := func(n string) map[string]any { return map[string]any{"$ref": n} }
	for _, c := range []struct{ ts, want string }{
		{"string", `{"type":"string"}`},
		{"string | number | null", `{"type":["string","number","null"]}`},
		{"(A | null)[]", `{"items":{"anyOf":[{"$ref":"A"},{"type":"null"}]},"type":"array"}`},
		{"Record<string, never>", `{"additionalProperties":false,"type":"object"}`},
		{"Record<string, unknown>", `{"additionalProperties":{},"type":"object"}`},
		{"[number, string]", `{"maxItems":2,"minItems":2,"prefixItems":[{"type":"number"},{"type":"string"}],"type":"array"}`},
		{"{\n\tb: string;\n\t'a-b'?: A[];\n\tc: { d: boolean }\n}", `{"properties":{"b":{"type":"string"},"a-b":{"items":{"$ref":"A"},"type":"array"},"c":{"properties":{"d":{"type":"boolean"}},"required":["d"],"type":"object"}},"required":["b","c"],"type":"object"}`},
	} {
		s, err := tsSchema(c.ts, ref)
		if err != nil {
			t.Fatalf("%q: %v", c.ts, err)
		}
		got, _ := json.Marshal(s)
		if string(got) != c.want {
			t.Errorf("%q:\n got %s\nwant %s", c.ts, got, c.want)
		}
	}
	for _, bad := range []string{"", "{ a: string", "Record<number, string>", "string |", "[string"} {
		if _, err := tsSchema(bad, ref); err == nil {
			t.Errorf("%q parsed", bad)
		}
	}
}

func TestDocText(t *testing.T) {
	for _, c := range []struct{ doc, text, rest string }{
		{"handleX serves GET /api/x?a=1: the x.\n", "Serves GET /api/x?a=1: the x.", "the x."},
		{"handleX serves PUT /api/x {a, b}: stores a\nand b.\n\nSecond paragraph.\n", "Serves PUT /api/x {a, b}: stores a and b.\n\nSecond paragraph.", "stores a and b.\n\nSecond paragraph."},
		{"handleX serves GET /a, POST /b and /c.\n", "Serves GET /a, POST /b and /c.", ""},
	} {
		text, rest := docText(c.doc)
		if text != c.text || rest != c.rest {
			t.Errorf("docText(%q) = %q, %q; want %q, %q", c.doc, text, rest, c.text, c.rest)
		}
	}
	for _, c := range []struct{ rest, want string }{
		{"(#135): the homophones of the entry. More.", "The homophones of the entry"},
		{"204, also when there was none.", ""},
		{"{muted}: the caller mutes a friend; the rest.", "The caller mutes a friend"},
		{"?workspace=: (a [b] c) {d: {e}} the notes go.", "The notes go"},
		{"one page of rows since a cursor, read in order of their change, from the first one on (handleSyncPullV2, docs).", "One page of rows since a cursor, read in order of their change, from the first one on…"},
		{"registers it (201 {id}; 200 {id} when known); 409 when full.", "Registers it (201 {id}; 200 {id} when known)"},
		{strings.Repeat("word ", 40), strings.TrimSpace("Word "+strings.Repeat("word ", 18)) + " word…"},
	} {
		if got := summaryOf(c.rest); got != c.want {
			t.Errorf("summaryOf(%q) = %q, want %q", c.rest, got, c.want)
		}
	}
	if got := queryParams("serves GET /api/x/{id}?status=open|closed&limit=: and (each [?reason=])", []string{"limit", "page"}); !slices.Equal(got, []string{"status", "limit", "reason", "page"}) {
		t.Errorf("queryParams %v", got)
	}
}

// The committed OpenAPI document is what the route table makes today.
func TestSpecUpToDate(t *testing.T) {
	if testing.Short() {
		t.Skip("loads and type-checks the api package")
	}
	_, _, model, err := generate("../..", apiPkg, true)
	if err != nil {
		t.Fatal(err)
	}
	perms, err := readPermissions("../../" + permissionsPath)
	if err != nil {
		t.Fatal(err)
	}
	want, problems, err := buildSpec(model, perms)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) > 0 {
		t.Fatalf("undocumented routes:\n%s", strings.Join(problems, "\n"))
	}
	have, err := os.ReadFile("../../" + specPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(have) != string(want) {
		t.Fatalf("%s is stale: regenerate from server/ with `go run ./tools/apitypes`", specPath)
	}
}

func TestSpecPaths(t *testing.T) {
	m := &apiModel{types: map[string]string{}, routes: []routeDoc{
		{pattern: "GET /files/{path...}", doc: "handleFiles serves GET /files/{path...}: one file under the root.", answers: map[int64]string{}, other: true},
		{pattern: "GET /{$}", doc: "handleRoot serves GET /{$}: the start page itself.", answers: map[int64]string{}, other: true},
	}}
	perms := map[string]permission{}
	for _, r := range m.routes {
		perms[r.pattern] = permission{Pattern: r.pattern, Access: "public", Owner: "server"}
	}
	raw, problems, err := buildSpec(m, perms)
	if err != nil || len(problems) > 0 {
		t.Fatal(err, problems)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	paths := doc["paths"].(map[string]any)
	f, ok := paths["/files/{path}"].(map[string]any)
	if !ok {
		t.Fatalf("paths %v", slices.Collect(maps.Keys(paths)))
	}
	p := f["get"].(map[string]any)["parameters"].([]any)[0].(map[string]any)
	if p["name"] != "path" || p["in"] != "path" {
		t.Errorf("wildcard parameter %v", p)
	}
	if _, ok := paths["/"]; !ok {
		t.Errorf("{$} not dropped: %v", slices.Collect(maps.Keys(paths)))
	}
	m.routes = []routeDoc{{pattern: "/nomethod", doc: "handleX serves /nomethod: something with words."}}
	if _, _, err := buildSpec(m, map[string]permission{"/nomethod": {Access: "public"}}); err == nil || !strings.Contains(err.Error(), "without a method") {
		t.Errorf("err %v", err)
	}
}
