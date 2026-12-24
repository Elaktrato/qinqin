package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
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
	answers map[int64]string // the TypeScript union of the JSON answers, by 2xx status
	body    string           // the JSON body it reads ("" none)
	other   bool             // a 2xx answer that is not JSON the walk can type
	noBody  bool             // a 204
	query   []string         // the query parameters the handler reads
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
		for st, a := range m.routes[i].answers {
			m.routes[i].answers[st] = fix(a)
		}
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

// routeRef is a route named in a doc comment: methods and a path, with an
// optional query part ("GET /api/x?status=open|closed", "GET and POST /x").
const routeRef = `(?:(?:GET|POST|PUT|PATCH|DELETE|HEAD)(?:\s*,\s*|\s+and\s+|\s+or\s+|\s+))*/(?:\[[^\]]*\]|[^\s,;\[])*`

// servesRoutes is the doc comment's opening, after the handler's name:
// "serves GET /api/x, POST /api/y and /z".
var servesRoutes = regexp.MustCompile(`^(?:serves|handles)\s+` + routeRef + `(?:(?:,\s*|\s+and\s+|\s+or\s+|,\s+and\s+)` + routeRef + `)*`)

// leadLen is the length of the doc comment's opening: the routes it names,
// then the bodies it shows ("{a, b: {c}}", "{a} or {b}").
func leadLen(text string) int {
	n := len(servesRoutes.FindString(text))
	for {
		rest := text[n:]
		t := strings.TrimLeft(rest, " ")
		t = strings.TrimPrefix(t, "or ")
		if !strings.HasPrefix(t, "{") {
			break
		}
		end := closing(t)
		if end < 0 {
			break
		}
		n += len(rest) - len(t) + end + 1
	}
	return n
}

// closing is the index of the brace that closes the one s starts with, -1 if none.
func closing(s string) int { return matching(s) }

// queryNote is a query written after the routes ("?workspace=", "?as=friend|group").
var queryNote = regexp.MustCompile(`^\?[^\s:;,]*`)

// matching is the index of the bracket that closes the one s starts with
// (any of (), [] and {} nest), -1 if none.
func matching(s string) int {
	depth := 0
	for i, c := range s {
		switch c {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth--; depth == 0 {
				return i
			}
		}
	}
	return -1
}

// stripNotes drops the notes before a description's text: "(#135, ...)",
// "(group admins)", "[?reason=]", "{body}", and the punctuation after them.
func stripNotes(s string) string {
	for {
		t := strings.TrimLeft(s, " :;,.")
		cut := false
		if q := queryNote.FindString(t); q != "" {
			t, cut = t[len(q):], true
		} else if t != "" && strings.ContainsRune("([{", rune(t[0])) {
			if i := matching(t); i >= 0 {
				t, cut = t[i+1:], true
			}
		}
		s = t
		if !cut {
			return s
		}
	}
}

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
		var b strings.Builder
		for _, line := range strings.Split(p, "\n") {
			line = strings.Join(strings.Fields(line), " ")
			if line == "" {
				continue
			}
			// A path or a value list wrapped at "/" or "|" goes on without a space.
			if prev := b.String(); prev != "" && !strings.HasSuffix(prev, "/") && !strings.HasSuffix(prev, "|") {
				b.WriteByte(' ')
			}
			b.WriteString(line)
		}
		paras = append(paras, b.String())
	}
	text = strings.Join(paras, "\n\n")
	if name, after, ok := strings.Cut(text, " "); ok && isIdent(name) {
		text = after
	}
	if text == "" {
		return "", ""
	}
	rest = strings.TrimLeft(text[leadLen(text):], " :;,.")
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

var wildRest = regexp.MustCompile(`\{([^}]+)\.\.\.\}`)

var queryName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*$`)

var queryMention = regexp.MustCompile(`[?&]([A-Za-z][A-Za-z0-9_]*)=`)

// queryParams are the query parameters of a route: those its doc comment
// writes ("?status=open|closed&limit=", "[?reason=]", "(each ?workspace=)"),
// then those the handler reads that the comment does not name.
func queryParams(doc string, read []string) []string {
	var out []string
	for _, m := range queryMention.FindAllStringSubmatch(doc, -1) {
		if !slices.Contains(out, m[1]) {
			out = append(out, m[1])
		}
	}
	for _, q := range read {
		if queryName.MatchString(q) && !slices.Contains(out, q) {
			out = append(out, q)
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

// firstClause cuts s at its first ". " or "; " outside brackets.
func firstClause(s string) string {
	depth := 0
	for i := 0; i+1 < len(s); i++ {
		switch s[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case '.', ';':
			if depth <= 0 && s[i+1] == ' ' {
				return s[:i]
			}
		}
	}
	return s
}

// firstUnclosed is the index of the first bracket s opens and does not close, -1 if none.
func firstUnclosed(s string) int {
	var open []int
	for i, c := range s {
		switch c {
		case '(', '[', '{':
			open = append(open, i)
		case ')', ']', '}':
			if len(open) > 0 {
				open = open[:len(open)-1]
			}
		}
	}
	if len(open) == 0 {
		return -1
	}
	return open[0]
}

// summaryLen caps a summary; a longer first clause is cut at a word.
const summaryLen = 100

// summaryOf is a short summary from what a description says beyond the
// routes it names: its first clause, capitalized.
func summaryOf(rest string) string {
	first, _, _ := strings.Cut(rest, "\n\n")
	first = stripNotes(first)
	first = firstClause(first)
	first = strings.TrimSuffix(strings.TrimSpace(first), ".")
	if r := []rune(first); len(r) > summaryLen {
		cut := string(r[:summaryLen])
		if i := strings.LastIndex(cut, " "); i > 0 {
			cut = cut[:i]
		}
		// Never end inside brackets: cut before the first one left open.
		if i := firstUnclosed(cut); i > 0 {
			cut = cut[:i]
		}
		first = strings.TrimRight(cut, ",:;([{ ") + "…"
	}
	// A status alone ("204", "201 with the note") or a fragment says less than the path.
	r := []rune(first)
	if wordCount(first) < 3 || len(r) == 0 || !unicode.IsLetter(r[0]) {
		return ""
	}
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

// dropRequired removes the required lists of a request body's schema: the
// TypeScript says what the server always sends, but a decoded body may leave
// any member out (it reads as its zero value; the handler refuses what it
// needs). Named types are left alone here (see bodyOnly).
func dropRequired(s any) {
	switch v := s.(type) {
	case map[string]any:
		delete(v, "required")
		for _, x := range v {
			dropRequired(x)
		}
	case *orderedProps:
		for _, x := range v.vals {
			dropRequired(x)
		}
	case []any:
		for _, x := range v {
			dropRequired(x)
		}
	}
}

// refsIn collects the schema names a schema refers to, following them.
func refsIn(s any, schemas map[string]any, seen map[string]bool) {
	switch v := s.(type) {
	case map[string]any:
		if r, ok := v["$ref"].(string); ok {
			name := strings.TrimPrefix(r, "#/components/schemas/")
			if !seen[name] {
				seen[name] = true
				refsIn(schemas[name], schemas, seen)
			}
		}
		for _, x := range v {
			refsIn(x, schemas, seen)
		}
	case *orderedProps:
		for _, x := range v.vals {
			refsIn(x, schemas, seen)
		}
	case []any:
		for _, x := range v {
			refsIn(x, schemas, seen)
		}
	}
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
	ids := map[string]string{}
	for _, r := range m.routes {
		id := operationID(r.pattern)
		if other, ok := ids[id]; ok {
			return nil, nil, fmt.Errorf("%s and %s both get the operationId %s", other, r.pattern, id)
		}
		ids[id] = r.pattern
		method, path, ok := strings.Cut(r.pattern, " ")
		if !ok {
			return nil, nil, fmt.Errorf("%s: a route without a method", r.pattern)
		}
		// OpenAPI has no {name...} wildcard nor {$}: the path keeps the name alone.
		path = strings.ReplaceAll(wildRest.ReplaceAllString(path, "{$1}"), "{$}", "")
		text, rest := docText(r.doc)
		switch {
		case r.doc == "":
			problems = append(problems, r.pattern+": the handler has no doc comment")
		case wordCount(stripNotes(rest)) < minWords:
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
		paths[path][strings.ToLower(method)] = op
	}
	// A named type only request bodies use loses its required list too; one
	// an answer also uses keeps it (its description says so).
	fromAnswers, fromBodies := map[string]bool{}, map[string]bool{}
	for _, item := range paths {
		for _, o := range item {
			op := o.(map[string]any)
			refsIn(op["responses"], schemas, fromAnswers)
			refsIn(op["requestBody"], schemas, fromBodies)
		}
	}
	for name := range fromBodies {
		if fromAnswers[name] {
			sc := schemas[name].(map[string]any)
			if _, ok := sc["required"]; ok {
				sc["description"] = "In a request body any member may be left out: the server reads it as its zero value."
			}
			continue
		}
		dropRequired(schemas[name])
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
			"license":     map[string]any{"name": "AGPL-3.0-or-later", "identifier": "AGPL-3.0-or-later"},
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
	for _, q := range queryParams(r.doc, r.query) {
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
		dropRequired(s)
		op["requestBody"] = map[string]any{"content": map[string]any{"application/json": map[string]any{"schema": s}}}
	}
	errRef := map[string]any{"$ref": "#/components/responses/Error"}
	responses := map[string]any{"4XX": errRef, "5XX": errRef}
	for _, st := range slices.Sorted(maps.Keys(r.answers)) {
		s, err := tsSchema(r.answers[st], ref)
		if err != nil {
			return nil, fmt.Errorf("%s: answer: %w", r.pattern, err)
		}
		responses[strconv.FormatInt(st, 10)] = map[string]any{
			"description": http.StatusText(int(st)),
			"content":     map[string]any{"application/json": map[string]any{"schema": s}},
		}
	}
	if r.noBody {
		responses["204"] = map[string]any{"description": "No Content"}
	}
	if _, ok := responses["200"]; !ok && (r.other || (len(r.answers) == 0 && !r.noBody)) {
		responses["200"] = map[string]any{"description": "Not JSON the generator can type: a file, bytes, a stream, a redirect or JSON written ahead of time (see the description)."}
	}
	op["responses"] = responses
	return op, nil
}
