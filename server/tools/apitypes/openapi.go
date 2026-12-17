package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// The OpenAPI 3.1 document of the whole API (docs/api/openapi.json): every
// route of the route table with its handler's doc comment, its parameters,
// the JSON body it reads and the 2xx answers it writes (read back from the
// rendered TypeScript, schema.go), and who may call it (the permission
// table, docs/contracts/auth/permissions.json). scripts/gen-api-docs.mjs
// renders the wiki's API endpoints page from it.

// specPath is the generated document, from server/.
const specPath = "../docs/api/openapi.json"

// permissionsPath is the permission table, kept equal to the route table by
// internal/api's TestPermissionsFixture.
const permissionsPath = "../docs/contracts/auth/permissions.json"

// apiModel is what render found, with the interface names assigned.
type apiModel struct {
	routes []routeDoc
	types  map[string]string // interface name -> its TypeScript object type
}

type routeDoc struct {
	pattern string
	answer  string // the TypeScript union of the 2xx JSON answers ("" none; "void" a 204)
	body    string // the JSON body it reads ("" none)
	other   bool   // a 2xx answer that is not JSON the walk can type
	noBody  bool   // a 204
	status  []int64
	doc     string
}

// name swaps the placeholders for the interface names.
func (m *apiModel) name(names map[string]string, bodies map[string]string) {
	fix := func(s string) string {
		for k, n := range names {
			s = strings.ReplaceAll(s, placeholder(k), n)
		}
		return s
	}
	for i := range m.routes {
		m.routes[i].answer = fix(m.routes[i].answer)
		m.routes[i].body = fix(m.routes[i].body)
	}
	for k, n := range names {
		m.types[n] = "{\n" + fix(bodies[k]) + "}"
	}
}

// permission is one row of the permission table.
type permission struct {
	Pattern string   `json:"pattern"`
	Access  string   `json:"access"`
	Allow   []string `json:"allow,omitempty"`
	Token   *struct {
		Scope     string `json:"scope"`
		Workspace string `json:"workspace"`
	} `json:"token"`
	Owner string `json:"owner"`
}

func readPermissions(path string) (map[string]permission, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var file struct {
		Routes []permission `json:"routes"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	out := map[string]permission{}
	for _, p := range file.Routes {
		out[p.Pattern] = p
	}
	return out, nil
}

// routeRef is a route named in a doc comment: a method and a path, with an
// optional query part ("GET /api/x?status=open|closed").
const routeRef = `(?:(?:GET|POST|PUT|PATCH|DELETE|HEAD)\s+)?/[^\s,;]*`

// servesLead is the doc comment's opening, after the handler's name:
// "serves GET /api/x, POST /api/y and /z {body}".
var servesLead = regexp.MustCompile(`^(?:serves|handles)\s+` + routeRef + `(?:(?:,\s*|\s+and\s+|\s+or\s+|,\s+and\s+)` + routeRef + `)*(?:\s*\{[^}]*\})?[\s:;,.]*`)

// minWords is how many words a description must have beyond the routes it
// names: "serves GET /api/x." alone documents nothing.
const minWords = 3

// docText is a handler's doc comment as API documentation: the paragraphs
// joined into lines, the handler's name dropped and the next word
// capitalized ("handleX serves GET /x: ..." -> "Serves GET /x: ...").
// rest is what the comment says beyond the routes it names.
func docText(doc string) (text, rest string) {
	var paras []string
	for _, p := range strings.Split(strings.TrimSpace(doc), "\n\n") {
		paras = append(paras, strings.Join(strings.Fields(p), " "))
	}
	text = strings.Join(paras, "\n\n")
	if name, after, ok := strings.Cut(text, " "); ok && isIdent(name) {
		text = after
	}
	if text == "" {
		return "", ""
	}
	rest = text[len(servesLead.FindString(text)):]
	r := []rune(text)
	r[0] = unicode.ToUpper(r[0])
	return string(r), rest
}

func isIdent(s string) bool {
	for i, r := range s {
		if !(r == '_' || unicode.IsLetter(r) || (i > 0 && unicode.IsDigit(r))) {
			return false
		}
	}
	return s != ""
}

// wordCount counts the words with a letter in them.
func wordCount(s string) int {
	n := 0
	for _, f := range strings.Fields(s) {
		if strings.IndexFunc(f, unicode.IsLetter) >= 0 {
			n++
		}
	}
	return n
}

// pathParams lists the {name} wildcards of a path pattern ({name...} too).
func pathParams(path string) []string {
	var out []string
	for _, m := range regexp.MustCompile(`\{([^}]+)\}`).FindAllStringSubmatch(path, -1) {
		out = append(out, strings.TrimSuffix(m[1], "..."))
	}
	return out
}

// pathRegexp matches the path in a doc comment, whatever its wildcards are called.
func pathRegexp(path string) string {
	parts := regexp.MustCompile(`\{[^}]+\}`).Split(path, -1)
	for i := range parts {
		parts[i] = regexp.QuoteMeta(parts[i])
	}
	return strings.Join(parts, `\{[^}/]+\}`)
}

var queryName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*$`)

// queryParams are the query parameters the doc comment writes after the
// route's path ("/api/x?status=open|closed&limit=", "[?reason=]").
func queryParams(doc, path string) []string {
	re := regexp.MustCompile(pathRegexp(path) + `\[?\?([^\s,;:)]+)`)
	var out []string
	for _, m := range re.FindAllStringSubmatch(doc, -1) {
		for _, kv := range strings.Split(m[1], "&") {
			name, _, _ := strings.Cut(strings.Trim(kv, "[]"), "=")
			if queryName.MatchString(name) && !slices.Contains(out, name) {
				out = append(out, name)
			}
		}
	}
	return out
}

// operationID is a route's stable id: its method and path in lower snake case.
func operationID(pattern string) string {
	var b strings.Builder
	under := false
	for _, r := range strings.ToLower(pattern) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			under = false
		} else if !under {
			b.WriteByte('_')
			under = true
		}
	}
	return strings.Trim(b.String(), "_")
}

// tagOf is a route's area: the path's first segment after /api ("static" for
// the files outside it).
func tagOf(path string) string {
	segs := strings.Split(strings.Trim(path, "/"), "/")
	if segs[0] == "api" && len(segs) > 1 {
		return segs[1]
	}
	return "static"
}

// summaryLen caps a summary; a longer first clause is cut at a word.
const summaryLen = 100

// summaryOf is a short summary from what a description says beyond the
// routes it names: its first clause, capitalized.
func summaryOf(rest string) string {
	first, _, _ := strings.Cut(rest, "\n\n")
	// Notes before the text: "(#135, ...)", "(group admins)", "[?reason=]", "{body}:".
	for {
		t := strings.TrimLeft(first, " :;,.")
		cut := false
		for _, pair := range []string{"()", "[]", "{}"} {
			if strings.HasPrefix(t, pair[:1]) {
				if i := strings.Index(t, pair[1:]); i >= 0 {
					t, cut = t[i+1:], true
				}
			}
		}
		first = t
		if !cut {
			break
		}
	}
	for _, sep := range []string{". ", "; "} {
		if i := strings.Index(first, sep); i >= 0 {
			first = first[:i]
		}
	}
	first = strings.TrimSuffix(strings.TrimSpace(first), ".")
	if r := []rune(first); len(r) > summaryLen {
		cut := string(r[:summaryLen])
		if i := strings.LastIndex(cut, " "); i > 0 {
			cut = cut[:i]
		}
		first = strings.TrimRight(cut, ",:;( ") + "…"
	}
	// A status alone ("204", "201 with the note") or a fragment says less than the path.
	r := []rune(first)
	if wordCount(first) < 3 || len(r) == 0 || !unicode.IsLetter(r[0]) {
		return ""
	}
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

// buildSpec writes the OpenAPI document; problems lists the routes whose
// handler has no description of its own.
func buildSpec(m *apiModel, perms map[string]permission) ([]byte, []string, error) {
	schemas := map[string]any{}
	ref := func(name string) map[string]any {
		return map[string]any{"$ref": "#/components/schemas/" + name}
	}
	for name, ts := range m.types {
		s, err := tsSchema(ts, ref)
		if err != nil {
			return nil, nil, fmt.Errorf("type %s: %w", name, err)
		}
		schemas[name] = s
	}
	schemas["Error"] = map[string]any{
		"type":        "object",
		"description": "Every error answer: a code from the catalogue (docs/contracts/auth/errors.json, the wiki's API errors page) and an English sentence; some codes add members.",
		"properties": map[string]any{
			"error":   map[string]any{"type": "string"},
			"message": map[string]any{"type": "string"},
		},
		"required": []string{"error", "message"},
	}
	paths := map[string]map[string]any{}
	tags := map[string]bool{}
	var problems []string
	for _, r := range m.routes {
		method, path, _ := strings.Cut(r.pattern, " ")
		text, rest := docText(r.doc)
		switch {
		case r.doc == "":
			problems = append(problems, r.pattern+": the handler has no doc comment")
		case wordCount(rest) < minWords:
			problems = append(problems, r.pattern+": the handler's doc comment only names the route; say what it does")
		}
		perm, ok := perms[r.pattern]
		if !ok {
			return nil, nil, fmt.Errorf("%s: no row in %s (regenerate it: UPDATE_PERMISSIONS_FIXTURE=1 go test ./internal/api/)", r.pattern, permissionsPath)
		}
		op, err := operation(r, method, path, text, rest, perm, ref)
		if err != nil {
			return nil, nil, err
		}
		tags[tagOf(path)] = true
		if paths[path] == nil {
			paths[path] = map[string]any{}
		}
		key := strings.ToLower(method)
		if method == "" {
			key = "get"
		}
		paths[path][key] = op
	}
	var tagList []map[string]string
	for _, t := range slices.Sorted(func(yield func(string) bool) {
		for t := range tags {
			if !yield(t) {
				return
			}
		}
	}) {
		tagList = append(tagList, map[string]string{"name": t})
	}
	doc := map[string]any{
		"openapi": "3.1.0",
		"info": map[string]any{
			"title":       "qinqin API",
			"version":     "develop",
			"license":     map[string]any{"name": "MIT", "identifier": "MIT"},
			"description": "GENERATED by server/tools/apitypes from the Go route table. Do not edit by hand. GET /api/version answers the running server's contract version.",
		},
		"servers": []any{map[string]any{"url": "/", "description": "The qinqin server itself: every path is relative to its address."}},
		"tags":    tagList,
		"paths":   paths,
		"components": map[string]any{
			"schemas": schemas,
			"securitySchemes": map[string]any{
				"session":     map[string]any{"type": "http", "scheme": "bearer", "description": "A session token (Authorization: Bearer), or the web app's HttpOnly session cookie."},
				"accessToken": map[string]any{"type": "http", "scheme": "bearer", "description": "A personal access token, on the routes whose x-qinqin-token allows one."},
			},
			"responses": map[string]any{
				"Error": map[string]any{
					"description": "An error: the status and code say which (the wiki's API errors page).",
					"content":     map[string]any{"application/json": map[string]any{"schema": ref("Error")}},
				},
			},
		},
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "\t")
	if err := enc.Encode(doc); err != nil {
		return nil, nil, err
	}
	return b.Bytes(), problems, nil
}

// operation is one route's OpenAPI operation.
func operation(r routeDoc, method, path, text, rest string, perm permission, ref func(string) map[string]any) (map[string]any, error) {
	op := map[string]any{
		"operationId":     operationID(r.pattern),
		"tags":            []string{tagOf(path)},
		"description":     text,
		"x-qinqin-access": perm.Access,
		"x-qinqin-owner":  perm.Owner,
	}
	if s := summaryOf(rest); s != "" {
		op["summary"] = s
	}
	if len(perm.Allow) > 0 {
		op["x-qinqin-allow"] = perm.Allow
	}
	switch {
	case perm.Access == "public":
		op["security"] = []any{}
	case perm.Token != nil:
		op["security"] = []any{map[string]any{"session": []string{}}, map[string]any{"accessToken": []string{}}}
		op["x-qinqin-token"] = map[string]string{"scope": perm.Token.Scope, "workspace": perm.Token.Workspace}
	default:
		op["security"] = []any{map[string]any{"session": []string{}}}
	}
	var params []any
	for _, p := range pathParams(path) {
		params = append(params, map[string]any{"name": p, "in": "path", "required": true, "schema": map[string]any{"type": "string"}})
	}
	for _, q := range queryParams(r.doc, path) {
		params = append(params, map[string]any{"name": q, "in": "query", "schema": map[string]any{"type": "string"}})
	}
	if len(params) > 0 {
		op["parameters"] = params
	}
	if r.body != "" {
		s, err := tsSchema(r.body, ref)
		if err != nil {
			return nil, fmt.Errorf("%s: body: %w", r.pattern, err)
		}
		op["requestBody"] = map[string]any{"content": map[string]any{"application/json": map[string]any{"schema": s}}}
	}
	errRef := map[string]any{"$ref": "#/components/responses/Error"}
	responses := map[string]any{"4XX": errRef, "5XX": errRef}
	answer := strings.TrimSpace(strings.TrimSuffix(strings.ReplaceAll(r.answer, "| void", ""), "void"))
	answer = strings.TrimSpace(strings.TrimSuffix(answer, "|"))
	if answer != "" {
		s, err := tsSchema(answer, ref)
		if err != nil {
			return nil, fmt.Errorf("%s: answer: %w", r.pattern, err)
		}
		status := r.status
		if len(status) == 0 {
			status = []int64{200}
		}
		for _, st := range status {
			responses[strconv.FormatInt(st, 10)] = map[string]any{
				"description": http.StatusText(int(st)),
				"content":     map[string]any{"application/json": map[string]any{"schema": s}},
			}
		}
	}
	if r.noBody {
		responses["204"] = map[string]any{"description": "No Content"}
	}
	if _, ok := responses["200"]; !ok && (r.other || (answer == "" && !r.noBody)) {
		responses["200"] = map[string]any{"description": "Not JSON the generator can type: a file, bytes, a stream, a redirect or JSON written ahead of time (see the description)."}
	}
	op["responses"] = responses
	return op, nil
}
